# starlark/tests/step.star —— step.run on_error 两态测试
# 覆盖：成功 (True, val)；缺省 warn（失败返回 (False, 结构化 dict) 不抛，现行为保持）；
# abort（失败原样重抛 attempt 结构化 dict，code/kind/params 不降级）。
# 运行：toolbox-engage collect starlark/tests/step.star
load("@std:test", "test", "describe", "expect", "suite")
load("@std:step", "step")
load("@std:errors", "errors")

# ── 成功路径 ──
def _run_ok():
    test({"zh": "step.run 成功 → (True, val)", "en": "step.run success -> (True, val)"}, lambda: _ok())

def _ok():
    ok, v = attempt(lambda: step.run("t", lambda: 42))
    expect(ok).toBe(True)
    expect(v[0]).toBe(True)
    expect(v[1]).toBe(42)

# ── 缺省 warn：失败返回 (False, dict) 不抛（现行为保持）──
def _warn_default():
    test({"zh": "step.run 失败缺省 on_error=warn → (False, 结构化 dict) 不抛", "en": "step.run failure default warn -> (False, structured dict), no throw"},
         lambda: _warn())

def _warn():
    ok, v = attempt(lambda: step.run("t", lambda: errors.fail("REG_QUERY", key = "X")))
    expect(ok).toBe(True)          # attempt 捕获：step.run 返回而非抛
    expect(v[0]).toBe(False)       # 元组第一元素 = 失败标记
    expect(v[1]["code"]).toBe("REG_QUERY")
    expect(v[1]["kind"]).toBe("runtime")
    expect(v[1]["params"]).toEqual({"key": "X"})

# ── abort：失败原样重抛 ──
def _abort():
    test({"zh": "step.run on_error=abort → 失败原样重抛结构化 dict", "en": "step.run abort -> raw rethrow of structured dict"},
         lambda: _abort_impl())

def _abort_impl():
    ok, e = attempt(lambda: step.run("t", lambda: errors.fail("REG_QUERY", key = "X"), on_error = "abort"))
    expect(ok).toBe(False)         # attempt 捕获：step.run 抛了
    expect(e["code"]).toBe("REG_QUERY")
    expect(e["kind"]).toBe("runtime")
    expect(e["params"]).toEqual({"key": "X"})

describe("step.run success", _run_ok)
describe("step.run default warn", _warn_default)
describe("step.run abort", _abort)

suite.run()

loaded_step = True  # run_all 聚合导入锚点（官方库 ）
