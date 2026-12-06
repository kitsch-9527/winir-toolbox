# samples/lib/file/version.star —— 原子片段：VERSION 文件复制
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。源自 hr_common.copy_version。
# A 族（builtin 落盘）→ @lib:collect（官方库 ）：action 含 .unwrap()，collect 内部
# step.run + report.source 装配；失败统一 log.write("warn")（errors.msg 取人话）。
# io+copy 重设计：fs.copy 退役 → @lib:copy.copy_file（dest 显式文件路径）。
# copy_file 三态不抛 → 非 copied 转结构化 COPY_FAILED（collect 捕获 → warn + 不注册，
# 对齐旧 unwrap 抛错语义）。
load("@lib:collect", "collect_t")
load("@lib:copy", "copy")
load("@std:path", "path")
load("@std:errors", "errors")

# 采集点表（collect-table-design v1.0；render 缺省按 .txt 后缀派生 text-view）
VERSION_FILE = {"module": "text-output"}

def _copy_version(src, dst, opts):
    r = copy.copy_file(src, dst, opts)
    if r["status"] != "copied":
        errors.fail("COPY_FAILED", src = src, dst = dst, reason = str(r.get("reason")))

def version(ctx):
    workdir = ctx.workdir(); pack = ctx.pack(); prog = ctx.prog()
 # copy_file 的 dest 是文件路径：VERSION 落盘 pack\VERSION（旧 fs.copy dest=目录 的
 # basename 追加语义显式化）。group = pack 根（installed 态为包名，system 态 rel="" 省略→平铺）。
    return collect_t(VERSION_FILE, workdir, path.join(pack, "VERSION"), "VERSION",
                     lambda: _copy_version(path.join(prog, "VERSION"), path.join(pack, "VERSION"),
                                           {"vss": ctx.vss(copy.DEFAULT_VSS),
                                            "cache": ctx.cache()}),
                     group = path.rel(workdir, pack),
                     name = "复制 VERSION 文件")
