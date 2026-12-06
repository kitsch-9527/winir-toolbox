# samples/lib/process/detail.star —— 原子片段：进程详情包（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# 每个兴趣进程一个 <pid>.json：线程/句柄/打开文件/PEB 环境块/保护级别 + 该 PID 的
# 顶层窗口（全局枚举一次按 pid 过滤，避免逐 pid 重扫桌面）。
# A 族（collect_t 管线）：action 内 out.json 落盘 + 描述符注册；失败 log.warn 不中止。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:ps", "ps")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
PROC_DETAIL = {"module": "process-detail", "render": "json-table"}

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源）
WRITES = [{"dir": "proc_detail/", "mode": "exclusive"}]

def proc_detail(ctx, pids):
 # pids: list[int] 兴趣进程表（产品常量归 action 层，lib 不带名单）。
    workdir = ctx.workdir()
    base = path.join(workdir, "proc_detail")
    fs.mkdir(base)
    sources = []

    wins_by_pid = _windows_by_pid()

    for pid in pids:
        data_path = path.join(base, str(pid) + ".json")
        def _action():
            data = _detail_one(pid, wins_by_pid)
            out.json(data, path = data_path)
            return data
        for s in collect_t(PROC_DETAIL, workdir, data_path, "进程详情 " + str(pid), _action,
                           logger = ctx.log(), group = "proc_detail",
                           name = "采集进程详情 " + str(pid)):
            sources.append(s)
    return sources

def _windows_by_pid():
 # 全局顶层窗口一次枚举 → pid 分组；枚举失败（无桌面会话等）→ 空 dict（窗口字段缺失不致命）。
    wins = ps.windows().unwrap_or({}).get("windows", [])
    by_pid = {}
    for w in wins:
        p = w.get("pid", 0)
        if p not in by_pid:
            by_pid[p] = []
        by_pid[p].append(w)
    return by_pid

def _detail_one(pid, wins_by_pid):
    threads = ps.threads(pid = pid).unwrap_or({})
    handles = ps.handles(pid = pid).unwrap_or({})
    openfiles = ps.openfiles(pid = pid).unwrap_or({})
    env = ps.env(pid = pid).unwrap_or({})
    protection = ps.protection(pid = pid).unwrap_or({})
    regions = ps.memory(pid = pid, max_regions = 4096).unwrap_or({}).get("regions", [])
    return {
        "pid": pid,
        "threads": threads.get("threads", []),
        "handles": handles.get("handles", []),
        "open_files": openfiles.get("files", []),
        "env": env.get("vars", []),
        "protection": protection,
        "windows": wins_by_pid.get(pid, []),
        "memory_summary": _mem_summary(regions),
    }

# _mem_summary(regions) -> dict：内存区域摘要（全量区域表不上报——体积爆炸；
# 取证金矿单列：私有+可执行+committed 区域 = 注入/无文件落地经典指标）。
def _mem_summary(regions):
    summary = {"commit_regions": 0, "reserve_regions": 0, "commit_mb": 0,
               "image_regions": 0, "mapped_regions": 0, "private_regions": 0,
               "private_exec": []}
    for r in regions:
        st = r.get("state", "")
        ty = r.get("type", "")
        if st == "commit":
            summary["commit_regions"] += 1
            summary["commit_mb"] += int(r.get("size", "0"), 10)
        elif st == "reserve":
            summary["reserve_regions"] += 1
        if ty == "image":
            summary["image_regions"] += 1
        elif ty == "mapped":
            summary["mapped_regions"] += 1
        elif ty == "private":
            summary["private_regions"] += 1
            prot = r.get("protect", "")
            if prot.startswith("x") and st == "commit":
                if len(summary["private_exec"]) < 32:
                    summary["private_exec"].append({"base": r.get("base", ""),
                                                    "size": r.get("size", ""),
                                                    "protect": prot})
    summary["commit_mb"] = summary["commit_mb"] // (1024 * 1024)
    return summary
