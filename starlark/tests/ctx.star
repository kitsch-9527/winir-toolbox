# starlark/tests/ctx.star —— @lib:ctx 采集上下文测试（官方库）
# 覆盖 build_ctx 不变量（installed⇒pack+prog / system⇒pack 缺省 workdir+prog 空串）、
# 判别助手 is_system/is_installed/prog_or、未知 config 键静默忽略、构造失败错误码
# （CONFIG_MISSING_KEY / CONFIG_XOR / CONFIG_BAD_CHOICE）、is_old 构造时物化一次、
# ctx.cache() 会话 dict 访问器契约（完整行为在 tests/cache.star fixture）。
# 全确定性：fake rep（固定 dir + log 三空函数），无真实 I/O 内容；fs.mkdir 递归建父。
# 运行：toolbox-engage collect starlark/tests/ctx.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:ctx", "build_ctx", "validate_config", "KNOWN_CONFIG_KEYS")
load("@std:fs", "fs")
load("@std:sysdetect", "sysdetect")

STATE = {"manifest": [], "info": [], "error": []}

def _reset_state():
    STATE["manifest"] = []
    STATE["info"] = []
    STATE["error"] = []

# ── fixture：fake rep（dir 固定；log = manifest/info/error 记录；_validate_ctx 只查 log 为 struct）──
FAKE_REP = struct(
    dir = lambda: "build\\ctxsess",
    log = lambda: struct(
        manifest = lambda m: STATE["manifest"].append(m),
        info = lambda m: STATE["info"].append(m),
        error = lambda m: STATE["error"].append(m),
    ),
)

# ── installed ⇒ pack 子目录 + prog 取 install_path ──
def _installed():
    test({"zh": "installed ⇒ pack 子目录 + prog 取 install_path（is_installed 真）",
          "en": "installed -> pack subdir + prog from install_path"}, lambda: _inst_impl())

def _inst_impl():
    ctx = build_ctx(FAKE_REP, {"name": "x", "pack": "pkg", "install_path": "C:\\Program Files\\X"})
    expect(ctx.workdir()).toBe("build\\ctxsess")
    expect(ctx.pack()).toBe("build\\ctxsess\\pkg")
    expect(ctx.prog()).toBe("C:\\Program Files\\X")
    expect(ctx.kind()).toBe("installed")
    expect(ctx.is_installed()).toBe(True)
    expect(ctx.is_system()).toBe(False)
    expect(type(ctx.is_old())).toBe("bool")

# ── system ⇒ pack 缺省 workdir、prog 空串 ──
def _system():
    test({"zh": "system ⇒ pack 缺省 workdir、prog 空串（is_system 真）",
          "en": "system -> pack defaults to workdir, prog empty"}, lambda: _system_impl())

def _system_impl():
    ctx = build_ctx(FAKE_REP, {"name": "y", "kind": "system"})
    expect(ctx.workdir()).toBe("build\\ctxsess")
    expect(ctx.pack()).toBe("build\\ctxsess")   # pack 缺省 "." → workdir
    expect(ctx.prog()).toBe("")
    expect(ctx.kind()).toBe("system")
    expect(ctx.is_system()).toBe(True)
    expect(ctx.is_installed()).toBe(False)

# ── 判别助手 prog_or：installed 回退默认取 prog；system 回退取 default ──
def _prog_or():
    test({"zh": "prog_or：installed 取 prog、system 回退 default",
          "en": "prog_or: installed -> prog, system -> default"}, lambda: _prog_or_impl())

def _prog_or_impl():
    ci = build_ctx(FAKE_REP, {"name": "x", "pack": "pkg", "install_path": "C:\\Program Files\\X"})
    expect(ci.prog_or("DEFAULT")).toBe("C:\\Program Files\\X")
    cs = build_ctx(FAKE_REP, {"name": "y", "kind": "system"})
    expect(cs.prog_or("DEFAULT")).toBe("DEFAULT")

# ── 未知 config 键 warn 不破坏构造（KNOWN_CONFIG_KEYS 注册表——不再静默，也不 fail）──
def _unknown_key():
    test({"zh": "未知 config 键 warn 不破坏构造", "en": "unknown config key warns, construction survives"}, lambda: _unknown_impl())

def _unknown_impl():
 # 未知键经 validate_config warn（控制台），构造不受影响（#3 兼容语义：加键不破坏）
    ctx = build_ctx(FAKE_REP, {"name": "z", "pack": "pkg", "install_path": "C:\\X",
                               "bogus": "ignored", "future": 42})
    expect(ctx.prog()).toBe("C:\\X")
    expect(ctx.pack()).toBe("build\\ctxsess\\pkg")
    expect(ctx.kind()).toBe("installed")

# ── KNOWN_CONFIG_KEYS 封闭词表锁（新增键必须显式入表）──
def _known_keys():
    test({"zh": "KNOWN_CONFIG_KEYS 封闭 11 键词表", "en": "KNOWN_CONFIG_KEYS closed 11-key set"}, lambda: _known_keys_impl())

def _known_keys_impl():
    expect(KNOWN_CONFIG_KEYS == ["name", "kind", "pack", "install_path", "reg_base",
                                 "admin", "base", "remove_dir", "variables",
                                 "vss", "include_drivers"]).toBe(True)

# ── validate_config：公开预检（合法返回 / 非法 fail 结构化）──
def _validate():
    test({"zh": "validate_config 公开预检：合法不抛", "en": "validate_config public precheck: valid passes"}, lambda: _val_ok())
    test({"zh": "validate_config 缺 name → CONFIG_MISSING_KEY", "en": "validate_config missing name -> CONFIG_MISSING_KEY"}, lambda: _val_missing())
    test({"zh": "validate_config name 非字符串 → CONFIG_BAD_TYPE", "en": "validate_config non-string name -> CONFIG_BAD_TYPE"}, lambda: _val_bad_type())
    test({"zh": "validate_config 非法 vss → CONFIG_BAD_CHOICE", "en": "validate_config bad vss -> CONFIG_BAD_CHOICE"}, lambda: _val_bad_vss())

def _val_ok():
 # validate_config 是 void 预检（对齐原 run.star _validate 语义）：合法 → 不抛即通过
    ok, _res = attempt(lambda: validate_config({"name": "v", "pack": "pkg", "install_path": "C:\\X"}))
    expect(ok).toBe(True)

def _val_missing():
    ok, e = attempt(lambda: validate_config({"pack": "pkg", "install_path": "C:\\X"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["params"]).toEqual({"key": "name"})

def _val_bad_type():
    ok, e = attempt(lambda: validate_config({"name": 42, "pack": "pkg", "install_path": "C:\\X"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_BAD_TYPE")
    expect(e["params"]["key"]).toBe("name")

def _val_bad_vss():
    ok, e = attempt(lambda: validate_config({"name": "v", "pack": "pkg",
                                             "install_path": "C:\\X", "vss": "falback"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_BAD_CHOICE")
    expect(e["params"]["key"]).toBe("vss")

# ── 构造失败错误码（build_ctx 先 validate_config——失败不产孤儿目录）──
def _fail():
    test({"zh": "缺 name → CONFIG_MISSING_KEY", "en": "missing name -> CONFIG_MISSING_KEY"}, lambda: _f_name())
    test({"zh": "installed 缺 pack → CONFIG_MISSING_KEY", "en": "installed missing pack -> CONFIG_MISSING_KEY"}, lambda: _f_pack())
    test({"zh": "install_path + reg_base 双适配器 → CONFIG_XOR", "en": "both adapters -> CONFIG_XOR"}, lambda: _f_xor())
    test({"zh": "未知 kind → CONFIG_BAD_CHOICE", "en": "unknown kind -> CONFIG_BAD_CHOICE"}, lambda: _f_kind())
    test({"zh": "缺注册表键 → 友好提示 + REG_QUERY", "en": "missing registry key -> friendly hint + REG_QUERY"}, lambda: _f_reg_query_hint())

def _f_name():
    ok, e = attempt(lambda: build_ctx(FAKE_REP, {"pack": "pkg", "install_path": "C:\\X"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["params"]).toEqual({"key": "name"})

def _f_pack():
    ok, e = attempt(lambda: build_ctx(FAKE_REP, {"name": "x", "install_path": "C:\\X"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["params"]).toEqual({"key": "pack"})

def _f_xor():
    ok, e = attempt(lambda: build_ctx(FAKE_REP, {"name": "x", "pack": "pkg",
                                                 "install_path": "C:\\X", "reg_base": "HKLM\\X"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_XOR")
 # params 值经 Go fail 转字符串（列表 → "[...]"），只锁键名在列
    expect("install_path" in e["params"]["keys"]).toBe(True)

def _f_kind():
    ok, e = attempt(lambda: build_ctx(FAKE_REP, {"name": "x", "kind": "portable", "pack": "pkg"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_BAD_CHOICE")
    expect(e["params"]["key"]).toBe("kind")


def _f_reg_query_hint():
    _reset_state()
    ok, e = attempt(lambda: build_ctx(FAKE_REP, {"name": "ExampleAV", "pack": "pkg", "reg_base": "HKLM\\SOFTWARE\\ExampleAV\\ExampleAV"}))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("REG_QUERY")
    expect(e["params"]["key"]).toBe("HKLM\\SOFTWARE\\ExampleAV\\ExampleAV")
    expect(e["params"]["msg"]).toContain("installation information not found")
    expect(e["params"]["msg"]).toContain("HKLM\\SOFTWARE\\ExampleAV\\ExampleAV")
    expect(e["params"]["msg"]).toContain("build\\ctxsess\\error.log")
    expect(len(STATE["error"])).toBe(1)
    expect(STATE["error"][0]).toContain("ExampleAV install registry missing")
    expect(STATE["error"][0]).toContain("HKLM\\SOFTWARE\\ExampleAV\\ExampleAV")

# ── is_old 构造时物化一次（多次一致 + 与现值一致，非闭包重查）──
def _is_old():
    test({"zh": "is_old 构造时物化一次（多次一致 + 与现值一致）",
          "en": "is_old materialized once at construction"}, lambda: _is_old_impl())

def _is_old_impl():
    ctx = build_ctx(FAKE_REP, {"name": "o", "pack": "pkg", "install_path": "C:\\X"})
    v1 = ctx.is_old()
    v2 = ctx.is_old()
    expect(v1).toBe(v2)                    # 多次调用返回一致值（非闭包重查）
    expect(v1).toBe(sysdetect.is_old())    # 与现值一致（构造时物化一次）

# ── ctx.cache()：会话级缓存 dict 访问器契约（统一文件抽象，build_ctx 创建、生命周期=会话）──
# 完整行为（同引用/memo 命中/会话隔离）由 tests/cache.star fixture 覆盖，此处仅锁访问器存在 + 类型。
def _cache():
    test({"zh": "ctx.cache() 返回会话 dict（访问器契约）",
          "en": "ctx.cache() returns session dict (accessor contract)"}, lambda: _cache_impl())

def _cache_impl():
    ctx = build_ctx(FAKE_REP, {"name": "c", "pack": "pkg", "install_path": "C:\\X"})
    expect(type(ctx.cache())).toBe("dict")

# ── ctx.config()：扩展键逃生口（保留原 dict 访问）──
def _config():
    test({"zh": "ctx.config() 返回会话 config dict（扩展键逃生口）",
          "en": "ctx.config() returns session config dict"}, lambda: _config_impl())

def _config_impl():
    ctx = build_ctx(FAKE_REP, {"name": "cfg", "pack": "pkg", "install_path": "C:\\X", "vss": "always"})
    expect(type(ctx.config())).toBe("dict")
    expect(ctx.config().get("name")).toBe("cfg")
    expect(ctx.config().get("vss", "off")).toBe("always")
    expect(ctx.config().get("missing", "off")).toBe("off")

# ── ctx.vss(default)：会话级 vss 窄访问器（保留 config 逃生口）──
def _vss():
    test({"zh": "ctx.vss(default) 返回 config.vss，缺省回退 default",
          "en": "ctx.vss(default) returns config vss or default"}, lambda: _vss_impl())

def _vss_impl():
    always = build_ctx(FAKE_REP, {"name": "cfg", "pack": "pkg", "install_path": "C:\\X", "vss": "always"})
    missing = build_ctx(FAKE_REP, {"name": "cfg2", "pack": "pkg", "install_path": "C:\\Y"})
    expect(always.vss("off")).toBe("always")
    expect(missing.vss("off")).toBe("off")
    expect(type(always.config())).toBe("dict")

# ── ctx.include_drivers()：驱动清单开关窄访问器（inventory 消费）──
def _include_drivers():
    test({"zh": "ctx.include_drivers() 返回 config.include_drivers，缺省 False",
          "en": "ctx.include_drivers() returns config flag, default False"}, lambda: _include_drivers_impl())

def _include_drivers_impl():
    on = build_ctx(FAKE_REP, {"name": "d1", "pack": "pkg", "install_path": "C:\\X", "include_drivers": True})
    off = build_ctx(FAKE_REP, {"name": "d2", "pack": "pkg", "install_path": "C:\\Y"})
    expect(on.include_drivers()).toBe(True)
    expect(off.include_drivers()).toBe(False)

# ── ctx.log() facade：保留 manifest/info/error + 新增 warn_both/error_both ──
def _log_facade():
    test({"zh": "ctx.log() 保留 logfile 方法并扩展双写 helper",
          "en": "ctx.log() preserves logfile methods and adds dual-write helpers"}, lambda: _log_facade_impl())


def _log_facade_impl():
    _reset_state()
    ctx = build_ctx(FAKE_REP, {"name": "log", "pack": "pkg", "install_path": "C:\\X"})
    lf = ctx.log()
    lf.manifest("M")
    lf.info("I")
    lf.error("E")
    lf.warn_both({"zh": "终端 warn", "en": "terminal warn"}, "WARN_FILE")
    lf.error_both("terminal error", "ERROR_FILE")
    expect(STATE["manifest"]).toEqual(["M"])
    expect(STATE["info"]).toEqual(["I"])
    expect(STATE["error"]).toEqual(["E", "WARN_FILE", "ERROR_FILE"])


def _log_both_fallback():
    test({"zh": "warn_both/error_both 缺 file_msg 时回退 str(term_msg)",
          "en": "warn_both/error_both fall back to str(term_msg) when file_msg missing"}, lambda: _log_both_fallback_impl())


def _log_both_fallback_impl():
    _reset_state()
    ctx = build_ctx(FAKE_REP, {"name": "log2", "pack": "pkg", "install_path": "C:\\X"})
    lf = ctx.log()
    lf.warn_both("WARN_ONLY")
    lf.error_both("ERROR_ONLY")
    expect(STATE["error"]).toEqual(["WARN_ONLY", "ERROR_ONLY"])

describe("ctx installed", _installed)
describe("ctx system", _system)
describe("ctx prog_or", _prog_or)
describe("ctx unknown key", _unknown_key)
describe("ctx known keys", _known_keys)
describe("ctx validate_config", _validate)
describe("ctx fail codes", _fail)
describe("ctx is_old materialized", _is_old)
describe("ctx cache", _cache)
describe("ctx config", _config)
describe("ctx vss", _vss)
describe("ctx include_drivers", _include_drivers)
describe("ctx log facade", _log_facade)
describe("ctx log fallback", _log_both_fallback)

suite.run()

# 清理 build_ctx 建的目录（os.RemoveAll 对不存在幂等；前后各一次防残留）
fs.remove("build\\ctxsess")

loaded_ctx = True  # run_all 聚合导入锚点（官方库 ）
