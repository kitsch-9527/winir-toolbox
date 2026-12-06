# starlark/lib/step.star
# 步骤运行器：统一进度日志 + 结果收集，收编逐 action 复制的 _step()。
#
# 用法：
# load("@std:step", "step")
# ok, result = step.run("collect registry", lambda: reg.query(key = "...").unwrap())
# sources += step.sources("采集 X", lambda: _collect_x(ctx)) # 片段拼接形态：失败回退空表

load("@std:log", "log")
load("@std:errors", "errors")

def _err_text(v):
 # attempt 失败值是结构化 dict {code, kind, params}（错误模型 ，step0 起）。
 # 收敛到 errors.msg（官方库 方言收敛）——params.msg 优先 / Display 派生 / str 兜底。
    return errors.msg(v)

# on_error 两态：
# warn（缺省）= 失败 log.warn + 返回 (False, value)，继续（现行为）
# abort = 失败原样重抛 attempt 结构化 dict（fail 直调 不降级），中止整场
def _run(name, fn, on_error = "warn"):
    log.write("info", {"zh": "步骤开始：" + name, "en": "step start: " + name})
    ok, value = attempt(fn)
    if ok:
        log.write("info", {"zh": "步骤完成：" + name, "en": "step done: " + name})
        return (True, value)
    if on_error == "abort":
        fail(value["code"], value["kind"], **value["params"])
    log.write("warn", {"zh": "步骤失败：" + name + "：" + _err_text(value), "en": "step failed: " + name + ": " + _err_text(value)})
    return (False, value)

def _sources(name, fn, on_error = "warn"):
 # 片段拼接形态（product 样板收敛）：run 包裹 + 成功返回产出列表 / 失败回退空表——
 # 「ok, res = run(...); for s in (res if ok else []): sources.append(s)」三行样板一行化。
 # 失败日志由 run 负责（warn 态双语 warn 已落，不在此重复）；on_error 语义与 run 一致。
    ok, res = _run(name, fn, on_error = on_error)
    if ok:
        return res
    return []

step = struct(run = _run, sources = _sources)
