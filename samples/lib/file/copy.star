# samples/lib/file/copy.star —— 原子片段：批量/单文件拷贝（@lib:copy 单入口包装）
# 契约：fragment(ctx, ...params)（copy 返回文件清单，copy_file 返回三态结果）。
# copy(ctx, source, dest, filter = None) -> list[{path, size}]
# ctx: @lib:ctx build_ctx 构造的方法集 struct（workdir()/pack()/prog()/log()/config()/cache()，鸭子类型消费）
# 执行 @lib:copy.copy_dir 批量拷贝，返回 status=copied 的成员清单（已滤 .db-wal/.db-shm
# 伴生；path 相对 workdir、带 size）。不注册任何 source。
# 「是否/如何把拷出的文件登记成 report.json 文件夹源」由调用方（产品）负责：多次 copy 后
# 把返回的 files 合并，经 collect(render="copy-view", files=合并) 或 report.source 显式登记
# （report-folder-source-design v1.0 //——执行与登记分离，无跨调用状态）。成员 render
# 由 report.source 统一按后缀派生（v1.1），copy 不产 render。
# register=True 已删除：现 copy 统一「执行 + 返回成员清单」，登记全上移调用方。
# 源自 hr_common.copy_one（4 个 kwargs 收口为单个 filter dict）。
# io+copy 重设计：旧 fs.copy_filtered 退役，改走 @lib:copy.copy_dir——
# filter 直传 v4 方言（{pattern, depth, max_size_mb, max_age}；由 @lib:copy 翻译，
# 引擎形状不再外泄）；vss 会话默认（ctx.vss(copy.DEFAULT_VSS)， 窄访问器）+ 会话缓存
# （ctx.cache()）。
# copy_dir 三态不抛 → error 逐文件 log.write warn（对齐旧 fs.copy_filtered 的 per-file 告警）。
load("@lib:collect", "collect")
load("@lib:copy", copy_lib = "copy")
load("@std:log", "log")
load("@std:path", "path")

def _is_sidecar(path):
 # SQLite 伴生文件（.db-wal/.db-shm）——热库运行态文件，常被锁未拷/非分析目标，不陈列入 folder 源。
    p = path.lower()
    return p.endswith(".db-wal") or p.endswith(".db-shm")

def copy(ctx, source, dest, filter = None):
 # @lib:copy.copy_dir 批量拷贝（v4 filter → copy_dir filter；vss 会话默认 + 缓存穿线）。
 # 返回 status=copied 的成员清单（过滤 wal/shm；path 相对 workdir 带 size）——供调用方
 # 决定是否登记成文件夹源。不做任何 source 登记（登记上移调用方，report-folder-source v1.0）。
    workdir = ctx.workdir()
    opts = {"vss": ctx.vss(copy_lib.DEFAULT_VSS), "cache": ctx.cache(),
            "filter": filter}
    r = copy_lib.copy_dir(source, dest, opts)
    for f in r["files"]:
        if f.get("status") == "error":
            ctx.log().warn_both(
                {"zh": "copy 失败 " + f["src"] + ": " + str(f.get("reason")),
                 "en": "copy failed " + f["src"] + ": " + str(f.get("reason"))},
                "copy failed: src=" + f["src"] +
                " dst=" + f.get("dst", "") +
                " reason=" + str(f.get("reason")))
    files = []
    for f in r["files"]:
        if f.get("status") != "copied":
            continue
        dst = f.get("dst", "")
        if dst == "" or _is_sidecar(dst):
            continue
        files.append({"path": path.rel(workdir, dst), "size": f.get("size", 0)})
    return files

def copy_file(ctx, source, dest):
 # 单文件拷贝（与 copy 同一穿线语义：vss 会话默认 ctx.vss(copy_lib.DEFAULT_VSS) +
 # 会话缓存 ctx.cache()）——产品层不再各自手写穿线（原 _copts 收敛于此）。
 # 返回 @lib:copy.copy_file 三态结果 {src, dst, status, reason}（三态不抛）；错误已随
 # cache 穿线进 uncopied 审计（copy_uncopied.json），是否登记 source 由调用方决定。
    return copy_lib.copy_file(source, dest, {"vss": ctx.vss(copy_lib.DEFAULT_VSS), "cache": ctx.cache()})
