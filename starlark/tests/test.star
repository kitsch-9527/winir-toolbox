# starlark/tests/test.star —— @std:test 框架自举 selftest（随 TestStdlibSelfTest 自动运行）
# 正常路径用框架自身（test/expect），框架行为断言用 collect/execute + log.assert。
load("@std:log", "log")
load("@std:test", "test", "describe", "suite", "expect")
load("@std:errors", "errors")

# ── 框架行为：逐 test 隔离 + 聚合 ──
def _failing():
    test("pass one", lambda: None)
    test("boom", lambda: log.assert(False, "deliberate fail"))  # 单字符串：语言无关
    test("after", lambda: None)

s = suite.collect(_failing)
r = suite.execute(s)
log.assert(r["passed"] == 2 and r["failed"] == 1 and r["skipped"] == 0,
    {"zh": "execute 聚合：2 通过 1 失败，失败不中断后续用例", "en": "execute: 2 passed 1 failed, failure does not stop later tests"})
log.assert(r["failures"][0]["status"] == "fail" and "deliberate fail" in r["failures"][0]["msg"],
    {"zh": "失败记录携带消息", "en": "failure record carries message"})

# ── 框架行为：fail-at-end（故意失败套件经 attempt 捕获）──
ok, err = attempt(lambda: suite.finalize(suite.execute(s)))
log.assert((not ok) and "1 failed" in err["params"]["msg"],
    {"zh": "finalize 对失败套件抛汇总（fail-at-end）", "en": "finalize fails on failed suite"})

# ── expect matchers ──
def _matchers():
    test("toBe/toEqual deep", lambda: expect([1, {"a": 1}]).toEqual([1, {"a": 1}]))
    test("toContain", lambda: expect([1, 2, 3]).toContain(2))
    test("toHaveLength", lambda: expect("abcd").toHaveLength(4))
    test("toMatch", lambda: expect("Alice").toMatch("^A.*"))
    def _thrower():
        errors.fail("CONFIG_MISSING_KEY", key = "x")
    test("toThrow code", lambda: expect(_thrower).toThrow("CONFIG_MISSING_KEY"))

describe("expect", _matchers)

# ── 故意失败用例（放合成套件，经 execute 断言，不污染文件自身套件）──
def _matcher_fail_suite():
    test("toBe mismatch", lambda: expect(1).toBe(2))
    test("toThrow on non-throw", lambda: expect(lambda: 1).toThrow("X"))

_mf = suite.execute(suite.collect(_matcher_fail_suite))
log.assert(_mf["failed"] == 2,
    {"zh": "matcher 失败→failed==2（toBe 不符 + toThrow 未抛）", "en": "matcher failures -> 2 failed"})
log.assert("expected 2" in _mf["failures"][0]["msg"] and "toThrow failed" in _mf["failures"][1]["msg"],
    {"zh": "matcher 自动英文消息进失败记录", "en": "auto English messages in failure records"})

# ── hooks：describe 作用域 + 嵌套顺序（外层 beforeEach 先跑、内层 afterEach 先跑）──
_order = []
def _hook_suite():
    def _inner():
        suite.beforeEach(lambda: _order.append("iBe"))
        suite.afterEach(lambda: _order.append("iAe"))
        test("inner", lambda: _order.append("iT"))
    describe("inner", _inner)
    suite.beforeAll(lambda: _order.append("ba"))
    suite.afterAll(lambda: _order.append("aa"))
    suite.beforeEach(lambda: _order.append("oBe"))
    suite.afterEach(lambda: _order.append("oAe"))
    test("outer", lambda: _order.append("oT"))

_hs = suite.collect(_hook_suite)
_hr = suite.execute(_hs)
log.assert(_hr["passed"] == 2 and _hr["failed"] == 0,
    {"zh": "hooks 合成套件 2 用例全过", "en": "hooks synthetic suite: 2 passed"})
log.assert(_order == ["ba", "oBe", "oT", "oAe", "oBe", "iBe", "iT", "iAe", "oAe", "aa"],
    {"zh": "钩子顺序：beforeAll→outer(oBe/oT/oAe)→inner(oBe/iBe/iT/iAe/oAe)→afterAll",
     "en": "hook order: outer oBe/oAe also wrap inner test"})

# ── hooks：afterEach 在 test 失败后仍跑 ──
_ae_order = []
def _fail_after_suite():
    suite.beforeEach(lambda: _ae_order.append("be"))
    suite.afterEach(lambda: _ae_order.append("ae"))
    test("boom", lambda: log.assert(False, "boom"))  # 单字符串：语言无关

_far = suite.execute(suite.collect(_fail_after_suite))
log.assert(_far["failed"] == 1 and _ae_order == ["be", "ae"],
    {"zh": "失败后 afterEach 仍跑（be→ae）", "en": "afterEach runs after failure (be->ae)"})

# ── skip / only ──
def _skip_suite():
    test("normal", lambda: None)
    suite.skip("skipped one", lambda: None)
    test("normal2", lambda: None)

def _only_suite():
    test("will skip", lambda: None)
    suite.only("focused", lambda: None)
    test("will skip too", lambda: None)

_sr = suite.execute(suite.collect(_skip_suite))
log.assert(_sr["passed"] == 2 and _sr["skipped"] == 1,
    {"zh": "skip：被跳过计入 skipped 不失败", "en": "skip: counted as skipped"})

_or_ = suite.execute(suite.collect(_only_suite))
log.assert(_or_["passed"] == 1 and _or_["skipped"] == 2,
    {"zh": "only：只跑 focused 其余 skip", "en": "only: runs focused, skips rest"})

# ── mock + 调用 matchers ──
def _mocks():
    m = suite.mock(lambda x: x * 2)
    test("mock records calls", lambda: [m.fn(5), expect(m.calls).toEqual([[5]])])
    m2 = suite.mock(lambda x: x)
    m2.fn(1); m2.fn(2)
    test("mock call count", lambda: expect(m2).toHaveBeenCalledTimes(2))
    test("mock called with", lambda: expect(m2).toHaveBeenCalledWith(2))
    test("mock last call", lambda: expect(m2).toHaveBeenLastCalledWith(2))

describe("mocks", _mocks)

# ── mock：框架行为——调用次数不符应失败（合成套件，经 execute 断言）──
def _mock_fail_suite():
    m = suite.mock(lambda x: x)
    m.fn(1)
    test("wrong count", lambda: expect(m).toHaveBeenCalledTimes(2))

_mfr = suite.execute(suite.collect(_mock_fail_suite))
log.assert(_mfr["failed"] == 1,
    {"zh": "toHaveBeenCalledTimes 次数不符判失败", "en": "toHaveBeenCalledTimes fails on mismatch"})

# ── snapshot ──
def _snaps():
    test("dict snapshot stable", lambda: expect({"b": [1, 2], "a": 1}).toMatchSnapshot())

describe("snapshots", _snaps)

# ── 文件自身套件（必须全绿）：框架断言框架——自身用例走 expect 自举 ──
def _smoke():
    test("smoke true", lambda: expect(1 == 1).toBe(True))

describe("smoke", _smoke)
suite.run()
