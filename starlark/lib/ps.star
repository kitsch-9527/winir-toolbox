# starlark/lib/ps.star
# Process operations module
#
# 去透传层：process_* 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# ps.filter 是纯 star 逻辑，保留显式 def。调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:ps", "ps")
# procs = ps.list().unwrap_or([])
# proc = ps.find(name = "explorer.exe").unwrap_or([])
# hits = ps.filter(ps.list().unwrap_or([]), name = "explorer", pid = 0)
#
# ps.filter(rows, name=None, pid=0) -> list（纯函数，返回普通 list，非 Result）：
# 在 rows 上做过滤，无 live 系统查询；pid != 0 → p.pid 精确匹配；
# name 非空 → 大小写不敏感子串命中 p.name；两者都给 → AND；都缺 → 原样返回。
# ps.find 保持 process_find 精确匹配（EqualFold 全名），filter 是补充的子串过滤语义。

load("@std:err", "err")

def _ps_filter(rows, name = None, pid = 0):
 # 纯函数：pid!=0 → p.pid 精确匹配；name 非空 → 大小写不敏感子串命中 p.name；
 # 两者都给 → AND；都缺 → 原样返回（调用方自校验）。
    if pid != 0:
        rows = [p for p in rows if p.get("pid", 0) == pid]
    if name != None and name != "":
        key = name.lower()
        rows = [p for p in rows if key in p.get("name", "").lower()]
    return rows

ps = struct(
    list        = err.wrap(process_list),
    find        = err.wrap(process_find),
    filter      = _ps_filter,
    connections = err.wrap(process_connections),
    modules     = err.wrap(process_modules),
    threads     = err.wrap(process_threads),      # dict{pid, threads, err?}（系统快照：线程表）
    handles     = err.wrap(process_handles),      # dict{pid, handles, err?}（系统快照：句柄表，v1 无对象名）
    openfiles   = err.wrap(process_openfiles),    # dict{pid, files, err?}（系统快照：有名字的文件句柄）
    env         = err.wrap(process_env),          # dict{pid, vars, err?}（系统快照：PEB 环境块）
    protection  = err.wrap(process_protection),   # dict{pid, protected, ..., err?}（系统快照：PPL，Win8.1+）
    windows     = err.wrap(process_windows),      # dict{windows, err?}（系统快照：全局顶层窗口表）
    memory      = err.wrap(process_memory),       # dict{pid, regions, truncated?, err?}（系统快照：内存区域，max_regions 可截）
    file_info   = err.wrap(process_fileinfo),
    signature   = err.wrap(process_signature),
    token       = err.wrap(process_token),
)
