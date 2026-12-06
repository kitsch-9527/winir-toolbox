# starlark/tests/ensure.star —— log.ensure 推导式前置断言测试
# 覆盖：Result 分支（ok 过 / err 推导 code/kind/params 原样重抛 / code 覆盖推导）、
# bool 分支（true 过 / false 显式码 / false 兜底 PRECONDITION_FAILED）。
# 全确定性：err.Ok/Err 构造 Result，attempt 捕获断言，无真实 I/O。
# 运行：toolbox-engage collect starlark/tests/ensure.star
load("@std:test", "test", "describe", "expect", "suite")
load("@std:err", "err")
load("@std:log", "log")

# ── Result ok：通过 ──
def _result_ok():
    test({"zh": "ensure Result ok → 通过", "en": "ensure Result ok passes"}, lambda: _r_ok())

def _r_ok():
    ok, _ = attempt(lambda: log.ensure(lambda: err.Ok(42), zh = "x", en = "x"))
    expect(ok).toBe(True)

# ── Result err：推导 code/kind/params 原样重抛（不降级）──
def _result_err_derive():
    test({"zh": "ensure Result err → 推导 code/kind/params 原样重抛", "en": "ensure Result err derives code/kind/params, raw rethrow"},
         lambda: _r_err_derive())

def _r_err_derive():
    r = err.Err({"code": "REG_QUERY", "kind": "runtime", "params": {"key": "HKLM\\X"}})
    ok, e = attempt(lambda: log.ensure(lambda: r, zh = "q", en = "q"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("REG_QUERY")
    expect(e["kind"]).toBe("runtime")
    expect(e["params"]).toEqual({"key": "HKLM\\X"})

# ── Result err + code 参数覆盖推导 ──
def _result_code_override():
    test({"zh": "ensure Result err + code 参数覆盖推导", "en": "ensure Result err + code overrides derivation"},
         lambda: _r_code_override())

def _r_code_override():
    r = err.Err({"code": "REG_QUERY", "kind": "runtime", "params": {"key": "X"}})
    ok, e = attempt(lambda: log.ensure(lambda: r, code = "ADMIN_REQUIRED", zh = "q", en = "q"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("ADMIN_REQUIRED")

# ── bool true：通过 ──
def _bool_true():
    test({"zh": "ensure bool true → 通过", "en": "ensure bool true passes"}, lambda: _b_true())

def _b_true():
    ok, _ = attempt(lambda: log.ensure(lambda: True, zh = "x", en = "x"))
    expect(ok).toBe(True)

# ── bool false + 显式码 ──
def _bool_false_code():
    test({"zh": "ensure bool false + 显式码 → fail 该码", "en": "ensure bool false + explicit code fails with it"},
         lambda: _b_false_code())

def _b_false_code():
    ok, e = attempt(lambda: log.ensure(lambda: False, code = "ADMIN_REQUIRED", zh = "q", en = "q"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("ADMIN_REQUIRED")
    expect(e["kind"]).toBe("perm")

# ── bool false + 兜底 PRECONDITION_FAILED ──
def _bool_false_fallback():
    test({"zh": "ensure bool false → 兜底 PRECONDITION_FAILED", "en": "ensure bool false falls back to PRECONDITION_FAILED"},
         lambda: _b_false_fallback())

def _b_false_fallback():
    ok, e = attempt(lambda: log.ensure(lambda: False, zh = "q", en = "q"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("PRECONDITION_FAILED")
    expect(e["kind"]).toBe("runtime")

describe("ensure result ok", _result_ok)
describe("ensure result err derive", _result_err_derive)
describe("ensure code override", _result_code_override)
describe("ensure bool true", _bool_true)
describe("ensure bool false explicit code", _bool_false_code)
describe("ensure bool false fallback", _bool_false_fallback)

suite.run()

loaded_ensure = True  # run_all 聚合导入锚点（官方库 ）
