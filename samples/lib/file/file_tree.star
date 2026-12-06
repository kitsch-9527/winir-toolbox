# samples/lib/file/file_tree.star —— 原子片段：文件树 + 文件列表
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。产物写入 ctx.pack()，
# 返回 source 描述符（module/output/label）；output 相对 ctx.workdir()（@std:path.rel）。
# 源自 hr_common.collect_file_tree（逐字迁移；ctx 方法集一致）。
# B 族（star 落盘）→ errors.msg + report.source 原语（官方库 ）：保留变换逻辑，
# 失败日志用 errors.msg 取人话 + log.write("warn") 收敛、描述符用 report.source 装配。
load("@std:path", "path")
load("@std:step", "step")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:log", "log")
load("@std:report", "report")
load("@std:errors", "errors")

def file_tree(ctx):
    workdir = ctx.workdir(); pack = ctx.pack(); prog = ctx.prog()
    sources = []
    ok, tree = step.run("采集文件树（fileTree.log）", lambda: fs.tree(path = prog, format = "text").unwrap())
    if ok:
        file.write_text(path = path.join(pack, "fileTree.log"), content = str(tree)).unwrap()
        sources.append(report.source("directory-tree", path.rel(workdir, path.join(pack, "fileTree.log")), "文件树",
                                     render = "file-tree-view", group = path.rel(workdir, pack)))
    else:
 # step.run 失败值 = attempt dict {code, kind, params}；errors.msg 取人话（收敛）
        ctx.log().warn_both(
            {"zh": "文件树采集失败: " + errors.msg(tree),
             "en": "file tree failed: " + errors.msg(tree)},
            "file tree failed: " + errors.msg(tree))
    ok, lst = step.run("采集文件列表（fileList.log）", lambda: fs.list(path = prog).unwrap())
    if ok:
        lines = []
        for e in lst:
            lines.append(str(e.get("mod_time", "")) + "  " + str(e.get("size", "")) + "  " + str(e.get("name", "")))
        file.write_text(path = path.join(pack, "fileList.log"), content = "\n".join(lines)).unwrap()
        sources.append(report.source("text-output", path.rel(workdir, path.join(pack, "fileList.log")), "文件列表",
                                     group = path.rel(workdir, pack)))
    else:
        ctx.log().warn_both(
            {"zh": "文件列表采集失败: " + errors.msg(lst),
             "en": "file list failed: " + errors.msg(lst)},
            "file list failed: " + errors.msg(lst))
    return sources
