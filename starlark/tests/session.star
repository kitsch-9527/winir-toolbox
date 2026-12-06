# starlark/tests/session.star —— @lib:session 直接测试（登记-汇点容器）
#
# 覆盖：new() 形状 / acc_get 同 key 复用 / add_flusher 同 key 去重 /
# flushers 保序 / 闭包晚绑定读累加器终态。
# 全确定性：不触系统、不落盘。
# 运行：toolbox-engage collect starlark/tests/session.star
load("@lib:session", "session")
load("@std:log", "log")

s = session.new()
log.assert(type(s) == "dict" and type(s["flushers"]) == "list" and len(s["flushers"]) == 0,
    {"zh": "session.new 应返回 {flushers: []}", "en": "session.new returns {flushers: []}"})

a = session.acc_get(s, "EventLogs/")
b = session.acc_get(s, "EventLogs/")
a.append("x")
log.assert(len(b) == 1 and b[0] == "x",
    {"zh": "acc_get 同 key 应复用同一累加器", "en": "acc_get reuses the same accumulator for one key"})
other = session.acc_get(s, "Other/")
log.assert(len(other) == 0,
    {"zh": "acc_get 不同 key 应隔离", "en": "acc_get isolates different keys"})

calls = []
def _f1():
    calls.append("f1")
    return ["a"]
def _f2():
    calls.append("f2")
    return ["b"]

session.add_flusher(s, "EventLogs/", _f1)
session.add_flusher(s, "EventLogs/", _f2)   # 同 key 去重：_f2 不应登记
session.add_flusher(s, "Other/", _f2)
fl = session.flushers(s)
log.assert(len(fl) == 2,
    {"zh": "同 key add_flusher 应去重，flushers 应 2 个", "en": "add_flusher dedups by key; flushers has 2"})
log.assert(fl[0]() == ["a"] and fl[1]() == ["b"],
    {"zh": "flushers 应按首次登记序执行", "en": "flushers run in first-registration order"})
log.assert(calls == ["f1", "f2"],
    {"zh": "同 key 的第二个闭包不应执行", "en": "second closure for the same key does not run"})

late = session.acc_get(s, "Late/")
session.add_flusher(s, "Late/", lambda: list(late))
late.append("late")
log.assert(session.flushers(s)[2]() == ["late"],
    {"zh": "flusher 应在执行时读取累加器终态（晚绑定）", "en": "flusher reads the accumulator at flush time"})

log.write("info", {"zh": "session 模块测试通过", "en": "session module tests passed"})

loaded_session = True  # run_all 聚合导入锚点（官方库 ）
