# starlark/tests/result.star —— Result<T,E> 函数式测试（@std:test 框架迁移）
# 覆盖# （unwrap / expect / unwrap_or / inspect_err）+ unwrap 原样重抛 + expect
# 无 handler 兜底 + err.safe / err.wrap。
# Err 载荷 = 结构化错误 dict {code, kind, params}（Rust 的 E）。
# toThrow(code) 替代 attempt+查 code；断言自动英文消息，测试名双语 dict。
# 运行：toolbox-engage collect starlark/tests/result.star
load("@std:test", "test", "describe", "expect", "suite")
load("@std:err", "Ok", "Err", "err")
load("@std:errors", "errors")

_ERR = errors.make("CONFIG_MISSING_KEY", key = "x")

# ── 构造 + 字段 + unwrap/expect ──────────────────────────────
def _construction():
    test({"zh": "Ok 构造：ok/err/val/code/kind 字段", "en": "Ok construction: ok/err/val/code/kind"}, lambda: _ok_fields())
    test({"zh": "Err 构造 + code/kind/params/msg 投影", "en": "Err projection: code/kind/params/msg"}, lambda: _err_fields())
    test({"zh": "Err 带 params.msg 时 .msg 优先返回自定义文案", "en": "Err .msg prefers custom params.msg"}, lambda: _err_fields_custom_msg())
    test({"zh": "unwrap ok→val", "en": "unwrap ok -> val"}, lambda: expect(Ok(1).unwrap()).toBe(1))
    test({"zh": "unwrap err 原样重抛保 code/kind", "en": "unwrap err rethrows as-is (code/kind)"}, lambda: _unwrap_rethrow())
    test({"zh": "expect ok→val", "en": "expect ok -> val"}, lambda: expect(Ok(2).expect()).toBe(2))
    test({"zh": "expect err→handler 收到结构化 dict", "en": "expect err -> handler gets structured dict"}, lambda: _expect_handler())
    test({"zh": "expect 无 handler→RESULT_EXPECT_ON_ERR", "en": "expect no handler -> RESULT_EXPECT_ON_ERR"}, lambda: expect(Err(_ERR).expect).toThrow("RESULT_EXPECT_ON_ERR"))

def _ok_fields():
    ok_r = Ok("payload")
    expect(ok_r.ok).toBe(True)
    expect(ok_r.err).toBe(False)
    expect(ok_r.val).toBe("payload")
    expect(ok_r.code).toBe(None)
    expect(ok_r.kind).toBe(None)

def _err_fields():
    err_r = Err(_ERR)
    expect(err_r.ok).toBe(False)
    expect(err_r.err).toBe(True)
    expect(err_r.code).toBe("CONFIG_MISSING_KEY")
    expect(err_r.kind).toBe("usage")
    expect(err_r.params).toEqual({"key": "x"})
    expect(err_r.val["code"]).toBe("CONFIG_MISSING_KEY")
    expect(err_r.msg).toBe("FAIL[CONFIG_MISSING_KEY] key=x")

def _err_fields_custom_msg():
    err_r = Err(errors.make("REG_QUERY", key = "HKLM\\X", msg = "注册表查询失败"))
    expect(err_r.msg).toBe("注册表查询失败")

def _unwrap_rethrow():
 # unwrap 在 Err 上原样重抛 {code, kind, params}——code 与 kind 都不降级。
 # 此路径是独立引擎代码路径（_raise 直调 Go fail builtin），故按原断言同时校验 code+kind
 # （其余抛错用例 code-only 用 toThrow 足够）。
    ok_u, u_err = attempt(Err(_ERR).unwrap)
    expect(ok_u).toBe(False)
    expect(u_err["code"]).toBe("CONFIG_MISSING_KEY")
    expect(u_err["kind"]).toBe("usage")

def _expect_handler():
    seen = []
    def _handler(e):
        seen.append(e)
        return "handled"
    got = Err(_ERR).expect(_handler)
    expect(got).toBe("handled")
    expect(seen).toHaveLength(1)
    expect(seen[0]["code"]).toBe("CONFIG_MISSING_KEY")

describe("construction", _construction)

# ── 方法面（unwrap_or / inspect_err / expect 链）────────────────
def _combinators():
    test({"zh": "unwrap_or err→默认值 / ok→val", "en": "unwrap_or default / ok -> val"}, lambda: _unwrap_or())
    test({"zh": "inspect_err err→handler 收到 dict + 同态返回", "en": "inspect_err err -> handler + same-shape"}, lambda: _inspect_err_path())
    test({"zh": "inspect_err ok→handler 不调", "en": "inspect_err ok -> handler not called"}, lambda: _inspect_ok_path())
    test({"zh": "inspect_err(...).unwrap_or(...) 链", "en": "chain inspect_err -> unwrap_or"}, lambda: _inspect_chain())
    test({"zh": "expect(lambda e: ...) 留痕继续", "en": "expect(lambda e: ...) records and continues"}, lambda: _expect_chain())

def _unwrap_or():
    expect(Err(_ERR).unwrap_or(9)).toBe(9)
    expect(Ok(5).unwrap_or(9)).toBe(5)

def _inspect_err_path():
    seen2 = []
    def _handler2(e):
        seen2.append(e["code"])
    r3 = Err(_ERR).inspect_err(_handler2)
    expect(seen2).toEqual(["CONFIG_MISSING_KEY"])
    expect(r3.ok).toBe(False)
    expect(r3.code).toBe("CONFIG_MISSING_KEY")

def _inspect_ok_path():
    seen3 = []
    def _handler3(e):
        seen3.append(e["code"])
    Ok(7).inspect_err(_handler3)
    expect(seen3).toEqual([])

def _inspect_chain():
    sink = []
    def _record(e):
        sink.append(e["code"])
    res = Err(_ERR).inspect_err(_record).unwrap_or("fallback")
    expect(res).toBe("fallback")
    expect(sink).toEqual(["CONFIG_MISSING_KEY"])

def _expect_chain():
    sink2 = []
    def _err2(msg):
        sink2.append(msg)
        return None
    got2 = Err(_ERR).expect(lambda e: _err2("前缀：" + e["code"]))
    expect(got2).toBe(None)
    expect(sink2).toEqual(["前缀：CONFIG_MISSING_KEY"])

describe("combinators", _combinators)

# ── err.safe / err.wrap（去透传层）──
def _safe_wrap():
    test({"zh": "err.safe 成功→Ok(val)", "en": "err.safe success -> Ok(val)"}, lambda: _safe_ok())
    test({"zh": "err.safe 失败→Err(CONFIG_MISSING_KEY)", "en": "err.safe failure -> Err(CONFIG_MISSING_KEY)"}, lambda: _safe_boom())
    test({"zh": "err.wrap 成功→Ok(val)", "en": "err.wrap success -> Ok(val)"}, lambda: _wrap_ok_path())
    test({"zh": "err.wrap 失败→Err", "en": "err.wrap failure -> Err"}, lambda: _wrap_boom())
    test({"zh": "err.wrap kwargs 透传", "en": "err.wrap forwards kwargs"}, lambda: expect(err.wrap(lambda **kw: kw.get("k"))(k = 3).val).toBe(3))
    test({"zh": "err.wrap 产出的 Result 方法可用", "en": "err.wrap Result supports methods"}, lambda: expect(err.wrap(_err_boom)().unwrap_or("fb")).toBe("fb"))
    test({"zh": "err.wrap 与 err.safe 两径等价", "en": "err.wrap / err.safe parity on both paths"}, lambda: _wrap_parity())

def _err_ok():
    return "payload"

def _err_boom():
    errors.fail("CONFIG_MISSING_KEY", key = "x")

def _safe_ok():
    r_s = err.safe(_err_ok)
    expect(r_s.ok).toBe(True)
    expect(r_s.val).toBe("payload")

def _safe_boom():
    r_f = err.safe(_err_boom)
    expect(r_f.ok).toBe(False)
    expect(r_f.err).toBe(True)
    expect(r_f.code).toBe("CONFIG_MISSING_KEY")
    expect(r_f.kind).toBe("usage")

def _wrap_ok_path():
    _wrap_ok = err.wrap(_err_ok)
    expect(_wrap_ok().ok).toBe(True)
    expect(_wrap_ok().val).toBe("payload")

def _wrap_boom():
    wb = err.wrap(_err_boom)
    expect(wb().ok).toBe(False)
    expect(wb().err).toBe(True)

def _wrap_parity():
    _wrap_ok = err.wrap(_err_ok)
    _wrap_boom = err.wrap(_err_boom)
    expect(err.safe(_err_ok).ok).toBe(_wrap_ok().ok)
    expect(err.safe(_err_boom).err).toBe(_wrap_boom().err)

describe("err.safe / err.wrap", _safe_wrap)

suite.run()

loaded_result = True  # run_all 聚合导入锚点（官方库 ）
