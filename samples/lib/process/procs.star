# samples/lib/process/procs.star —— 原子片段：逐进程采集
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。exes 由产品传（产品常量）。
# 源自 hr_common.collect_procs（命中真实进程 → 仅集成测试）。
# A 族（builtin 落盘）→ @lib:collect（官方库 ）；ps.find 结果经 out.json star 落盘，
# 失败统一 log.write("warn")。
# 减薄（分域纪律）：process_find 不再内建 @sha1——rehash 用 file.info 按需重组合，
# 保留 data.json 的 @sha1 引用（enrich 管线据此做 fileinfo_manifest）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:ps", "ps")
load("@std:file", "file")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
PROC_LIST = {"module": "process-list", "render": "json-table"}

def rehash(rows):
 # 为有 path 且无 @sha1 的行补 @sha1（file.info 的 @sha1 = SHA1[:12]，与原内建一致）。
 # 已有 @sha1 的行不重算（保留调用方显式值）。无 path 行跳过（不抛错）。
 # 循环变量命名避免遮蔽 @std:path 模块（system.star 注释）。
    for p in rows:
        p_path = p.get("path", "")
        if p_path and not p.get("@sha1", ""):
            fi = file.info(path = p_path, sha1 = True).unwrap_or([{}])
            if len(fi) > 0:
                p["@sha1"] = fi[0].get("@sha1", "")
    return rows

def procs(ctx, exes):
    workdir = ctx.workdir(); pack = ctx.pack()
    proc_dir = path.join(pack, "proc")
    fs.mkdir(proc_dir)
 # group 折叠 per-exe 层：产物落 pack/proc/<exe>/data.json，但语义分组是 pack/proc
 # （产品包 + 采集点，report-group-hierarchy-design v1.1；installed 态 = "ExampleAV/proc"）。
    group = path.join(path.rel(workdir, pack), "proc")
    sources = []
    for exe in exes:
        sub = path.join(proc_dir, exe)
        fs.mkdir(sub)
        data_path = path.join(sub, "data.json")   # 勿命名 out：会遮蔽 @std:out 模块（system.star 注释）
        def _action():
            data = ps.find(name = exe).unwrap()
            rehash(data)
            out.json(data, path = data_path)
            return data
        for s in collect_t(PROC_LIST, workdir, data_path, exe + " 进程", _action,
                           logger = ctx.log(), group = group,
                           name = "采集进程 " + exe):
            sources.append(s)
    return sources
