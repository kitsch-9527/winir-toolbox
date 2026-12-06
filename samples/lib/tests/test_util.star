# samples/lib/tests/test_util.star —— 共享测试 fixture（假 ctx 收敛 + fresh_dir 收敛）
#
# 4 个手搓假 ctx（lib selftest / software_list / services / startup_items）收敛到
# fake_ctx：方法面 = @lib:ctx.build_ctx 全量（本文件末尾门禁 dir() 比较保证不漂移）。
# fresh_dir() 收敛 的 fs.remove("build\\...") 清理样板：唯一临时目录 + clean 闭包。
#
# 用法：
# load("//lib/tests/test_util.star", "fake_ctx", "fresh_dir")
# d = fresh_dir("slist") # build\slist_<微秒时间戳>
# ctx = fake_ctx(workdir = d.dir, kind = "system")
# ... product(ctx) / fragment(ctx) ...
# d.clean() # 删临时目录（fs_remove 对不存在无害）
#
# 注：starlark-go 执行后冻结模块 globals（ExecFile 深层冻结），故 fresh_dir 不做模块级
# 注册——clean 闭包捕获路径、调用即删（无前缀扫描样板）。测试文件同理不可在顶层持有
# 可变 list 状态，一律经闭包/返回值穿线。

load("@std:fs", "fs")
load("@std:util", "util")
load("@std:log", "log")
load("@std:sysdetect", "sysdetect")
load("@std:report", "report")
load("@lib:cache", "cache")
load("@lib:ctx", "build_ctx")

# ── fake_ctx：fixture 假 ctx（方法面 = 真实 build_ctx，门禁防漂移）──────────────
# 值语义：
# workdir/pack/prog/log 由调用方给定（缺省：pack=workdir；log=哑 struct，片段不消费）；
# kind 缺省 "installed"（产品最常见）；config() 缺省 {}（fixture 假值）；
# cache() 每次返回全新 dict（对齐 cache.new() 会话属主语义）。
def fake_ctx(workdir, pack = None, prog = "", kind = "installed", log = None, config = None):
    if pack == None:
        pack = workdir
    if config == None:
        config = {}
    is_old = sysdetect.is_old()
    _cache = cache.new()
    return struct(
        workdir      = lambda: workdir,
        pack         = lambda: pack,
        prog         = lambda: prog,
        log          = lambda: log if log != None else struct(dummy = True),
        kind         = lambda: kind,
        is_old       = lambda: is_old,
        is_system    = lambda: kind == "system",
        is_installed = lambda: kind == "installed",
        prog_or      = lambda default: prog if prog != "" else default,
        config       = lambda: config,
        cache        = lambda: _cache,
        include_drivers = lambda: config.get("include_drivers", False),
        vss          = lambda default: config.get("vss", default),
        session      = lambda: None,   # 会话单例契约：fixture 无复合会话 → 单例叶子直写模式
    )

# ── fresh_dir： 唯一临时目录（build\ 下）＋ clean 闭包 ─────────────────────
def fresh_dir(prefix = "fixture"):
 # 微秒时间戳防同一测试内多次调用碰撞（fs.star 方言禁 while，无法循环探测）。
    d = "build\\" + prefix + "_" + util.time_format("20060102_150405.000000")
    fs.mkdir(d)
    return struct(
        dir   = d,
        clean = lambda: fs.remove(d),
    )

# ── 一致性门禁：fake_ctx 方法面 == 真实 build_ctx 方法面（候选 6 承重件）──────
# 真实 build_ctx 用最小合法 system 配置构造（pack 缺省 "."=workdir，无 install_path/
# reg_base——validate_config 对 system 放行 xor/at_least_one）。dir() 对 struct 返回
# 排序字段名（starlarkstruct.AttrNames），两 struct 同为该类型 → 方法集可直接比较。
def assert_ctx_gate():
    rep = report.session("ctxgate", base = "build")
    real = build_ctx(rep, {"name": "ctxgate", "kind": "system"})
    fake = fake_ctx(workdir = rep.dir(), kind = "system")
    real_names = sorted(dir(real))
    fake_names = sorted(dir(fake))
    rep_names = sorted(dir(rep))
    fs.remove(rep.dir())
 # 失败走 log.assert（语言级断言，双语 msg）→ 与 selftest 惯例一致，go test 直读
    log.assert(fake_names == real_names,
        {"zh": "fake_ctx 方法面漂移: fake=" + str(fake_names) + " real=" + str(real_names),
         "en": "fake_ctx method-set drift: fake=" + str(fake_names) + " real=" + str(real_names)})
    log.assert(rep_names == ["add", "dir", "finalize", "log", "write"],
        {"zh": "report.session surface 漂移: " + str(rep_names),
         "en": "report.session surface drift: " + str(rep_names)})

# 门禁随模块加载执行：任何 selftest 消费本 fixture 即校验（go test 双驱动均覆盖）。
assert_ctx_gate()
