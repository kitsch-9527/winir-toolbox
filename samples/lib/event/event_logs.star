# samples/lib/event/event_logs.star —— 原子片段：事件日志导出（统一 log_type 频道名）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]
# event_logs(ctx, logs, days) -> list
# ctx: @lib:ctx build_ctx 构造的方法集 struct（鸭子类型消费）
# logs: 频道名列表（如 ["System", "Application", "Security", "Setup"]）
# days: 回溯天数（0 = 全部）
# 落盘 <workdir>/EventLogs/<name>.evtx；XP/2003 跳过内化（sysdetect.is_old）。
# 返回 event-log 描述符；单源失败 → warn 记录继续（现场契约：不中止整场）。
# 会话单例：
# 复合会话（ctx.session() 非空）→ 登记请求（频道并集 + days 最宽）+ flush 闭包，
# 执行推迟到 run_plan 汇点（合并态一次执行）；单会话（run/直测，session() 为
# None）→ 原路径直写。singleton 语义单源于本叶子（WRITES 声明）。
# 吸收自 fragments/system.star event 段 + patch inventory export（并入）：
# 统一 log_type 频道名（等价 log=1..4 数字索引，见 internal/capabilities/event/export.go
# 的 EvtTypeMap 映射），XP 跳过内化——调用方不再各自判定 is_old。
# A 族（builtin 落盘）→ @lib:collect（官方库 ）。
load("@lib:collect", "collect_t")
load("@lib:session", "session")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:event", "event")

# 采集点表（collect-table-design v1.0）：module×render 配对单源——GUI 改渲染器名只触此表
EVENT_LOG = {"module": "event-log", "render": "evtx-view"}

# 写入面声明（会话写入面契约）：会话根相对前缀；singleton = 复合会话登记-汇点一次执行
WRITES = [{"dir": "EventLogs/", "mode": "singleton"}]

def _acc_merge_widest(acc, ch, days):
 # 合并：频道并集 + days 取最宽（0=全部 最宽：任一请求 0 → 合并 0，否则 max）
    for e in acc:
        if e[0] == ch:
            if days == 0 or e[1] == 0:
                e[1] = 0
            elif days > e[1]:
                e[1] = days
            return
    acc.append([ch, days])

def event_logs(ctx, logs, days):
 # 会话单例分支：登记不直写（详见文件头契约）；flush 闭包晚绑定共享累加器终态
    sess = ctx.session()
    if sess != None:
        acc = session.acc_get(sess, "EventLogs/")
        for ch in logs:
            _acc_merge_widest(acc, ch, days)
        session.add_flusher(sess, "EventLogs/", lambda: _flush(ctx, sess))
        return []
    return _event_logs_impl(ctx, logs, days)

def _flush(ctx, sess):
 # 汇点（run_plan plan 循环后调用）：读累加器终态 → 合并态一次执行
    acc = session.acc_get(sess, "EventLogs/")
    logs = []
    has_all = False
    mx = 0
    for e in acc:
        logs.append(e[0])
        if e[1] == 0:
            has_all = True
        elif e[1] > mx:
            mx = e[1]
    days = 0
    if not has_all:
        days = mx
    return _event_logs_impl(ctx, logs, days)

def _event_logs_impl(ctx, logs, days):
    sources = []
    if ctx.is_old():                    # run 注入（不再各自重查 system.info()）
        return sources
    dest = path.join(ctx.workdir(), "EventLogs")
    fs.mkdir(dest)
    for name in logs:
        out = path.join(dest, name + ".evtx")
        for s in collect_t(EVENT_LOG, ctx.workdir(), out, "事件日志(" + name + ")",
                           lambda: event.export(output = out, log_type = name, days = days).unwrap(),
                           logger = ctx.log(), group = "EventLogs",
                           name = "事件日志（" + name + ".evtx）"):
            sources.append(s)
    return sources
