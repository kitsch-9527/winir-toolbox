# starlark/tests/errors.star —— 封闭注册表 + 唯一构造器测试（@std:test 框架迁移）
# 覆盖# fail 冒泡为结构化 dict（attempt 捕获 code/kind/params）。
# fail 捕获用例用 attempt+字段断言保 code+kind+params（不用 code-only toThrow，避免丢断言）。
# 运行：toolbox-engage collect starlark/tests/errors.star
load("@std:test", "test", "describe", "expect", "suite")
load("@std:errors", "errors")
load("@std:err", "err")

# ── 注册表锁（封闭词表 + kind 显式 + make 一致性，验收 4）──
_KINDS = ["usage", "perm", "runtime"]
def _lock_registry():
 # kind 是构造时显式设置的一等字段（非 code 前缀解析）；
 # make 是唯一构造器，从注册表解析 kind——全码 make(code) 必须回原 code/kind。
    for code, kind in errors.CODES.items():
        if kind not in _KINDS:
            return False
        m = errors.make(code)
        if m["code"] != code or m["kind"] != kind:
            return False
    return True

# ── 封闭词表锁：24 码清单（CONFIG_* 6 / ADMIN_REQUIRED / REG_QUERY / PRECONDITION_FAILED / RESULT_* 1 / COPY_FAILED / OPAQUE_ERROR / UNKNOWN_ERROR_CODE
# + io+copy 10 码：FILE_TOO_LARGE / FILTER_EMPTY / SRC_IS_DIR / SRC_IS_FILE / SRC_NOT_FOUND / DEST_IS_DIR / DEST_IS_FILE / DISK_FULL / SHARING_VIOLATION / VSS_UNAVAILABLE
# + DEST_EXISTS：@lib:copy dest 已存在（实现补充注册））──
# CURSOR_MIXED / IO_COPY_FILE_REDIRECT / IO_COPY_BAD_WRITER 已删（句柄层/io 模块退役，io-shrink）
# COPY_FAILED：@lib:copy 三态 error 转结构化（version 片段 collect 失败路径， 补充注册）
# FS_SRC_NOT_FOUND 已删（fs.copy_filtered 退役随删）
# PRECONDITION_FAILED：log.ensure bool 分支兜底（采集编写库）
# REPORT_BAD_DESCRIPTOR：report.source 描述符缺必需键/类型错（形状门禁补充注册）
# RESULT_UNWRAP_ON_ERR 已删（unwrap 原样重抛后永不可发射 语义排除； 裁决）
# 无重复 = dict 天然唯一键；锁语义 = 封闭词表（无遗漏/无多余）+ kind 合法 + make 一致。
_CODES_26 = [
    "CONFIG_MISSING_KEY", "CONFIG_BAD_TYPE", "CONFIG_BAD_CHOICE",
    "CONFIG_EMPTY", "CONFIG_XOR", "CONFIG_MISSING_IF",
    "CONFIG_WRITE_COLLISION", "REPORT_BAD_DESCRIPTOR",
    "ADMIN_REQUIRED", "RESULT_EXPECT_ON_ERR",
    "COPY_FAILED", "REG_QUERY", "PRECONDITION_FAILED",
    "OPAQUE_ERROR", "UNKNOWN_ERROR_CODE",
    "FILE_TOO_LARGE", "FILTER_EMPTY",
    "SRC_IS_DIR", "SRC_IS_FILE", "SRC_NOT_FOUND",
    "DEST_IS_DIR", "DEST_IS_FILE", "DEST_EXISTS",
    "DISK_FULL", "SHARING_VIOLATION", "VSS_UNAVAILABLE",
]
def _closed_26():
    for _c in _CODES_26:
        if _c not in errors.CODES:
            return False
    for _c in errors.CODES:
        if _c not in _CODES_26:
            return False
    return True

def _closed_26_check():
    expect(len(errors.CODES)).toBe(26)
    expect(_closed_26()).toBe(True)

def _registry():
    test({"zh": "注册表锁：全码 kind 合法 + make(code) 一致", "en": "registry lock: kinds valid + make consistent"},
        lambda: expect(_lock_registry()).toBe(True))
    test({"zh": "注册表锁：封闭 26 码清单（无遗漏/无多余）", "en": "registry lock: closed 26-code set"},
        lambda: _closed_26_check())

describe("registry lock", _registry)

# ── make：已知码 → code/kind/params 原样 ──
def _make():
    test({"zh": "make 已知码→code/kind/params", "en": "make known code -> code/kind/params"}, lambda: _make_known())
    test({"zh": "make ADMIN_REQUIRED→kind=perm 空 params", "en": "make ADMIN_REQUIRED -> perm, empty params"}, lambda: _make_admin())
    test({"zh": "make REG_QUERY→kind=runtime（build_env reg 查询）", "en": "make REG_QUERY -> runtime (build_env reg query)"}, lambda: _make_reg_query())
    test({"zh": "make 未知码→UNKNOWN_ERROR_CODE + params.code 保留原码", "en": "make unknown code -> UNKNOWN_ERROR_CODE + original code in params"}, lambda: _make_unknown())
    test({"zh": "make PRECONDITION_FAILED→kind=runtime", "en": "make PRECONDITION_FAILED -> runtime"}, lambda: _make_precondition())
    test({"zh": "make DEST_EXISTS→kind=usage（@lib:copy dest 已存在）", "en": "make DEST_EXISTS -> usage (@lib:copy dest exists)"}, lambda: _make_dest_exists())

def _make_known():
    m = errors.make("CONFIG_MISSING_KEY", key = "name")
    expect(m["code"]).toBe("CONFIG_MISSING_KEY")
    expect(m["kind"]).toBe("usage")
    expect(m["params"]).toEqual({"key": "name"})

def _make_admin():
    m2 = errors.make("ADMIN_REQUIRED")
    expect(m2["code"]).toBe("ADMIN_REQUIRED")
    expect(m2["kind"]).toBe("perm")
    expect(m2["params"]).toEqual({})

def _make_reg_query():
    m_rq = errors.make("REG_QUERY", key = "HKLM\\X")
    expect(m_rq["code"]).toBe("REG_QUERY")
    expect(m_rq["kind"]).toBe("runtime")
    expect(m_rq["params"]).toEqual({"key": "HKLM\\X"})

def _make_unknown():
    mu = errors.make("TEST_BOOM", why = "x")
    expect(mu["code"]).toBe("UNKNOWN_ERROR_CODE")
    expect(mu["kind"]).toBe("runtime")
    expect(mu["params"]["code"]).toBe("TEST_BOOM")

def _make_precondition():
    mp = errors.make("PRECONDITION_FAILED", why = "x")
    expect(mp["code"]).toBe("PRECONDITION_FAILED")
    expect(mp["kind"]).toBe("runtime")
    expect(mp["params"]).toEqual({"why": "x"})

def _make_dest_exists():
    mdx = errors.make("DEST_EXISTS", path = "C:\\x.txt")
    expect(mdx["code"]).toBe("DEST_EXISTS")
    expect(mdx["kind"]).toBe("usage")
    expect(mdx["params"]).toEqual({"path": "C:\\x.txt"})

describe("make", _make)

# ── fail：冒泡为结构化 dict（attempt 捕获 code/kind/params，逐一断言不弱化）──
def _fail():
    test({"zh": "errors.fail 经 attempt 捕获→dict code/kind/params", "en": "errors.fail caught -> dict code/kind/params"}, lambda: _fail_config())
    test({"zh": "errors.fail runtime 码→kind=runtime", "en": "errors.fail runtime code -> kind=runtime"}, lambda: _fail_fs())

def _fail_config():
    ok, e = attempt(lambda: errors.fail("CONFIG_MISSING_KEY", key = "name"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["kind"]).toBe("usage")
    expect(e["params"]).toEqual({"key": "name"})

def _fail_fs():
    ok2, e2 = attempt(lambda: errors.fail("COPY_FAILED", src = "C:\\a.txt", reason = "sharing_violation"))
    expect(ok2).toBe(False)
    expect(e2["code"]).toBe("COPY_FAILED")
    expect(e2["kind"]).toBe("runtime")
    expect(e2["params"]).toEqual({"src": "C:\\a.txt", "reason": "sharing_violation"})

describe("fail", _fail)

# ── errors.msg：统一取人话（官方库 ， 方言收敛）──
# 覆盖：params.msg 存在优先 / 无 msg Display 派生 / 无 params 兜底 str / attempt dict 与 Result Err 双输入。
def _msg():
    test({"zh": "errors.msg attempt dict 有 params.msg → 取 msg", "en": "errors.msg attempt dict with params.msg -> msg"}, lambda: _msg_pm())
    test({"zh": "errors.msg attempt dict 无 msg → Display 派生 FAIL[CODE] k=v", "en": "errors.msg no msg -> Display derive"}, lambda: _msg_display())
    test({"zh": "errors.msg 无 params → 兜底 str(e)", "en": "errors.msg no params -> str(e) fallback"}, lambda: _msg_noparams())
    test({"zh": "errors.msg Result Err 双输入 → 取 msg", "en": "errors.msg Result Err input -> msg"}, lambda: _msg_err_msg())
    test({"zh": "errors.msg Result Err 无 msg → Display 派生", "en": "errors.msg Result Err no msg -> Display derive"}, lambda: _msg_err_display())

def _msg_pm():
    e = {"code": "REG_QUERY", "kind": "runtime", "params": {"msg": "注册表查询失败", "key": "HKLM\\X"}}
    expect(errors.msg(e)).toBe("注册表查询失败")

def _msg_display():
    e = {"code": "REG_QUERY", "kind": "runtime", "params": {"key": "HKLM\\X"}}
    expect(errors.msg(e)).toBe("FAIL[REG_QUERY] key=HKLM\\X")

def _msg_noparams():
    e = {"code": "UNKNOWN_ERROR_CODE", "kind": "runtime"}
    expect(errors.msg(e)).toBe(str(e))

def _msg_err_msg():
    r = err.Err({"code": "REG_QUERY", "kind": "runtime", "params": {"msg": "boom", "key": "X"}})
    expect(errors.msg(r)).toBe("boom")

def _msg_err_display():
    r = err.Err({"code": "COPY_FAILED", "kind": "runtime", "params": {"src": "C:\\a.txt"}})
    expect(errors.msg(r)).toBe("FAIL[COPY_FAILED] src=C:\\a.txt")

describe("errors.msg", _msg)

suite.run()

loaded_errors = True  # run_all 聚合导入锚点（官方库 ）
