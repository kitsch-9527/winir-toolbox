# samples/lib/windows/windows.star —— 原子片段：全局窗口表（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# 全局顶层窗口（标题/类名/可见/PID/TID/矩形）→ csv（主产物）+ json 侧车。
# 用途：现场 GUI 面取证（用户在看什么窗口/可疑对话框/隐藏窗口），system_scan 窗口管理
# 的用户态对位（无需驱动）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:ps", "ps")
load("@std:out", "out")
load("@std:report", "report")

# 采集点表（collect-table-design v1.0）
WINDOW_LIST = {"module": "window-list", "render": "csv-table"}

CSV_HEADER = "hwnd,title,class_name,visible,pid,tid,rect"

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源）
WRITES = [{"dir": "windows/", "mode": "exclusive"}]

def window_list(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "windows")
    fs.mkdir(base)
    csv_path = path.join(base, "window_list.csv")
    json_path = path.join(base, "window_list.json")
    sources = []

    def _action():
        rows = ps.windows().unwrap_or({}).get("windows", [])
        out.csv(rows, path = csv_path, bom = True, headers = {"zh": CSV_HEADER, "en": CSV_HEADER})
        out.json(rows, path = json_path, indent = 2)
        return rows
    for s in collect_t(WINDOW_LIST, workdir, csv_path, "全局窗口表", _action,
                       logger = ctx.log(), group = "windows",
                       name = "采集全局窗口表"):
        sources.append(s)
 # JSON 侧车随主产物注册（同组同 module；enrich 的 @sha1 管线经 json 消费）
    if len(sources) > 0:
        sources.append(report.source(WINDOW_LIST["module"], path.rel(workdir, json_path),
                                     "全局窗口表（侧车）", render = "json-table", group = "windows"))
    return sources
