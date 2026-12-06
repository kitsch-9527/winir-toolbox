# starlark/tools/log.star
# Logging and assertion module
#
# write 直接调 Go builtin log_impl；assert 保留包装（msg=None 分支：None 时
# 不把 msg 传给 Go builtin）。S6 去透传：错误直接抛。
# The Go log builtin is named log_impl because this module exports a variable
# named "log" which would shadow the builtin.
#
# Usage:
# load("@std:log", "log")
# log.write("info", "开始采集")
# log.assert(cond, {"zh": "断言失败", "en": "assert failed"})
# log.ensure(lambda: reg.query(...), zh = "...", en = "...") # 结构化前置断言

load("@std:errors", "errors")

def _log_write(level_or_msg, msg = None):
    if msg == None:
        return log_impl("warn", level_or_msg)   # 单参 = warn 级（inspect_err(log.write) 内部用它）
    return log_impl(level_or_msg, msg)          # 原两参不变

def _log_assert(cond, msg = None):
    if msg == None:
        return assert(cond)
    return assert(cond, msg)

# log.ensure —— 推导式前置断言
# pred 返回 Result（最常见：检查采集操作成功）→ not ok 时推导 code/kind/params 原样重抛
# （res.unwrap() 走，不降级）；code 参数可覆盖推导语义。
# pred 返回 bool（环境检查，如 admin）→ 假时 errors.fail(code or PRECONDITION_FAILED)。
# 与 log.assert（语言级断言）同族：assert = 裸 fail，ensure = 结构化 fail。
def _log_ensure(pred, zh = None, en = None, code = None):
    res = pred()
 # Result 分支：识别 err.star 的 Result struct（err.Ok/Err 均有 ok 字段）
    if type(res) == "struct" and getattr(res, "ok", None) != None:
        if res.ok:
            return
        log_impl("warn", {"zh": zh, "en": en})          # 双语现场留痕（对齐 require_admin 一错两用）
        if code != None:
            errors.fail(code, msg = zh)                  # 显式覆盖推导
        res.unwrap()                                     # 原样重抛（Err 时抛 {code,kind,params}，不返回）
 # bool 分支
    if res:
        return
    log_impl("warn", {"zh": zh, "en": en})
    errors.fail(code or "PRECONDITION_FAILED", msg = zh)

log = struct(
    write  = _log_write,
    assert = _log_assert,
    ensure = _log_ensure,
)
