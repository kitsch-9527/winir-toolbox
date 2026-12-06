# starlark/official/ctx.star
# @lib:ctx —— 采集上下文
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），不 import
# samples 的 env struct。只依赖 @std + 语言原语。
#
# 从 samples/fragments/run.star 的 build_env 重构拆分：env → ctx（消与
# StarlarkEnv 撞名）；构造器 build_ctx 集中校验 + is_old 构造时物化一次（修复：
# 旧闭包每次重查 system.info）。
#
# 兼容五原则（方法即 API 加不减 / kind 正向判别 / config 只读已知键 / 构造器
# 集中校验 / YAGNI 可加性）——ctx 是 struct 闭包方法集，构造器捕获即私有字段，
# 消费方只经方法访问；新不变量只在 build_ctx/_validate_ctx 一处加。
#
# 用法：
# load("@lib:ctx", "build_ctx", "validate_config")
# ctx = build_ctx(rep, config)
# ctx.workdir() / ctx.pack() / ctx.prog() / ctx.log() / ctx.kind() / ctx.is_old()
# ctx.is_system() / ctx.is_installed() / ctx.prog_or(default) / ctx.cache()
# ctx.session() # 复合会话单例容器（会话单例契约）；单会话 run() 为 None → 叶子直写
#
# ctx.cache()：会话级缓存 dict。
# build_ctx 创建（Rust 会话属主，生命周期=会话），ctx 借出；片段经 cache.memo(
# ctx.cache(), key, compute) 显式穿线复用（如 file.info 重复调用补偿）。模块冻结
# 强制显式穿线——无隐藏全局状态。
#
# config 契约（对齐原 fragments/run.star）：
# {name, kind?, pack?, install_path|reg_base?, ..., vss?}
# vss: "off" | "fallback" | "always"，缺省 "off"（copy.DEFAULT_VSS；2026-08-16 改判——
# ExampleAV拦截 vssadmin create + 本机挂起 → 缺省 off 防用户环境告警；fallback/always 显式 opt-in）；
# ctx.vss(default) = 会话级 vss 窄访问器；ctx.config() 保留为其它扩展键逃生口。
# kind: "installed"（缺省；pack 必需 + install_path/reg_base 二选一）| "system"（# 系统级行动；pack 缺省 workdir、install_path/reg_base 均可缺省即 prog=""，
# 产品自探）；未知 kind fail。
# 未知 config 键静默忽略（config 只读已知键——未来加键不破坏）。
#
# validate_config 是公开预检（@lib:run 会话创建前调用），保「配置失败不产孤儿会话
# 目录」——因 report.session → outdir.create → fs.mkdir 立即建目录。build_ctx 内部
# 也调它（构造器集中校验 #4）。此为对设计「仅 build_ctx 一个导出」的小偏离，
# 理由：run 预检 + 构造校验双跑是幂等纯函数，且把「会话创建前预检」提为显式 API。
#
# ctx 不泄漏 rep（非目标）：「rep 在 star 层唯一出现点 = @lib:run」纪律保持——
# 片段仍只返回描述符、由 @lib:run 统一 rep.add/write/finalize。

load("@std:sysdetect", "sysdetect")
load("@std:reg", "reg")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:errors", "errors")
load("@std:contract", "contract")
load("@std:log", "log")
load("@lib:cache", "cache")

# ── CFG 契约校验（contract 函数式声明；check 折叠 + errors.fail）──────────
# config = 产品声明 {name, kind?, pack?, install_path|reg_base?, admin?, base?, remove_dir?, variables?, vss?, include_drivers?}
# kind: "installed"（缺省；pack 必需 + install_path/reg_base 二选一）| "system"（系统级行动；
# pack 缺省 workdir、install_path/reg_base 均可缺省即 prog=""，产品自探）；未知 kind fail。
# variables(ctx) -> dict 可选回调 = 产品 report 上下文（run 传给 rep.write）。
# KNOWN_CONFIG_KEYS：会话配置键封闭注册表（对齐 KNOWN_MODULES 的词汇锁纪律）——
# 未知键 warn 不 fail（#3 兼容语义不变：加键不破坏，但不再静默——防拼写错误静默失效）。
# routes 不入表（report-v5 渲染器路由退役后无生产者/消费者——死词汇由注册表抓出）。
KNOWN_CONFIG_KEYS = ["name", "kind", "pack", "install_path", "reg_base",
                     "admin", "base", "remove_dir", "variables",
                     "vss", "include_drivers"]

def validate_config(config):
    contract.check(config, [
        contract.required("name"),
        contract.choice("kind", ["installed", "system"]),
        contract.when(lambda c: c.get("kind", "installed") == "installed",
                      contract.required("pack")),
        contract.xor("install_path", "reg_base"),
        contract.when(lambda c: c.get("kind", "installed") == "installed",
                      contract.at_least_one("install_path", "reg_base")),
        contract.choice("vss", ["off", "fallback", "always"]),
    ])
 # required 只查“存在且非空”，不查类型：name/pack 必须是字符串（否则后续
 # name + "_" / pack.lower() 才炸，错误点远离现场）。
    if type(config.get("name")) != "string":
        errors.fail("CONFIG_BAD_TYPE", key = "name", expected = "string")
    if config.get("kind", "installed") == "installed" and type(config.get("pack")) != "string":
        errors.fail("CONFIG_BAD_TYPE", key = "pack", expected = "string")
    for k in config:
        if k not in KNOWN_CONFIG_KEYS:
            log.write("warn", {"zh": "config 未知键 '" + k + "'（不在 KNOWN_CONFIG_KEYS，疑拼写错误或未注册）",
                               "en": "config unknown key '" + k + "' (not in KNOWN_CONFIG_KEYS)"})

# ── ctx 契约校验（build_ctx 构造后集中校验；隐式契约 → 结构化 errors.fail）──
# ctx = struct 访问函数集（片段库唯一握手对象）：ctx.workdir() / ctx.pack() / ctx.prog()
# / ctx.log() / ctx.kind() / ctx.is_old()。workdir/pack 非空字符串；prog 字符串（system
# 可空串，产品自探）；log 为 logfile 句柄；kind ∈ {installed, system}；is_old 为 bool
# （构造时物化一次，fragment 不再各自重查）。
# 注：ctx 是访问函数集（struct 闭包）非 config dict——contract 规则形状不适用，
# 直接 errors.fail 结构化（KISS，勿为 ctx 造 dict 投影）。
def _validate_ctx(ctx):
    if type(ctx.workdir()) != "string" or ctx.workdir() == "":
        errors.fail("CONFIG_MISSING_KEY", key = "ctx.workdir")
    if type(ctx.pack()) != "string" or ctx.pack() == "":
        errors.fail("CONFIG_MISSING_KEY", key = "ctx.pack")
    if type(ctx.prog()) != "string":
        errors.fail("CONFIG_BAD_TYPE", key = "ctx.prog", expected = "string")
    kind = ctx.kind()
    if kind not in ["installed", "system"]:
        errors.fail("CONFIG_BAD_CHOICE", key = "ctx.kind", value = kind)
    if type(ctx.is_old()) != "bool":
        errors.fail("CONFIG_BAD_TYPE", key = "ctx.is_old", expected = "bool")
    if type(ctx.log()) != "struct":
        errors.fail("CONFIG_BAD_TYPE", key = "ctx.log", expected = "struct")

# ── build_ctx：ctx 构造器（方法即 API / kind 正向判别 / config 只读已知键）──
# session（会话单例契约，可选）：复合会话单例容器（@lib:session new() 产物）——run_plan
# 逐 plan 注入同一容器；单会话 run() 不传（None）→ singleton 叶子经 ctx.session()
# 判空走直写。容器属主 = 会话（对齐 cache：运行时创建、显式穿线、无隐藏全局）。
def build_ctx(rep, config, session = None):
    validate_config(config)
    kind = config.get("kind", "installed")
    raw_log = rep.log()
    log_facade = struct(
        manifest   = raw_log.manifest,
        info       = raw_log.info,
        error      = raw_log.error,
        warn_both  = lambda term_msg, file_msg = None: (
            log.write("warn", term_msg),
            raw_log.error(str(term_msg) if file_msg == None else file_msg),
        )[-1],
        error_both = lambda term_msg, file_msg = None: (
            log.write("error", term_msg),
            raw_log.error(str(term_msg) if file_msg == None else file_msg),
        )[-1],
    )
    prog = config.get("install_path", "")          # install_path 覆盖直取 prog（测试 fixture / 无注册表产品）
    if prog == "" and config.get("reg_base", "") != "":
        reg_base = config["reg_base"]              # 缺省：查注册表 installpath
        def _raise_reg_query(e):
            detail = errors.msg(e)
            product = config.get("name", "目标产品")
            error_log = path.join(rep.dir(), "error.log")
            term_msg = {
                "zh": "未检测到 " + product + " 安装信息，请确认目标机器已安装产品，且注册表键存在：" + reg_base + "。详细日志见：" + error_log,
                "en": product + " installation information not found. Confirm the product is installed and the registry key exists: " + reg_base + ". See error log: " + error_log,
            }
            file_msg = product + " install registry missing: " + reg_base + " | detail: " + detail
            log_facade.error_both(term_msg, file_msg)
            errors.fail("REG_QUERY", key = reg_base,
                        msg = product + " installation information not found. Confirm the product is installed and the registry key exists: " + reg_base + ". See error log: " + error_log + " | detail: " + detail)
        prog = reg.query(key = reg_base, value = "installpath").expect(_raise_reg_query)
 # system：pack 缺省 "."（→ workdir，产品写根层）；installed：pack 必需（子包目录）
 # workdir/log 投影 rep.dir()/rep.log()（单一来源：会话）；pack = workdir 或 workdir/子包
    pack = config.get("pack", ".") if kind == "system" else config["pack"]
    is_old = sysdetect.is_old()                    # 构造时物化一次（非闭包重查）
    _cache = cache.new()                           # 会话级缓存 dict（会话属主，生命周期=会话）
    ctx = struct(
        workdir      = lambda: rep.dir(),               # 投影 rep（会话根）
        pack         = lambda: rep.dir() if pack == "." else path.join(rep.dir(), pack),
        prog         = lambda: prog,
        log          = lambda: log_facade,              # 投影 rep（logfile facade）
        kind         = lambda: kind,
        is_old       = lambda: is_old,                  # 物化值（构造时查一次）
        is_system    = lambda: kind == "system",        # kind 正向判别（禁裸比 kind()）
        is_installed = lambda: kind == "installed",
        prog_or      = lambda default: prog if prog != "" else default,  # installed 取 prog / system 回退 default
        cache        = lambda: _cache,                  # 会话缓存（借出；dict 恒真，_validate_ctx 不校验）
        include_drivers = lambda: config.get("include_drivers", False),  # 服务清单是否含驱动
 # （inventory 消费；叶子禁读 raw config）
        config       = lambda: config,                  # 扩展键逃生口：保留原始 config dict——
 # **叶子片段禁读**（纪律：会话配置一律走窄访问器
 # vss()/include_drivers()；半开放契约例外须在
 # @lib:ctx 注册访问器）
        vss          = lambda default: config.get("vss", default),  # 会话级 vss 窄访问器（L3）：
 # copy 默认由产品 ctx.vss(copy.DEFAULT_VSS) 穿线）
        session      = lambda: session,                    # 复合会话单例容器（会话单例契约；
 # None = 单会话直写模式）
    )
    fs.mkdir(ctx.pack())   # 包目录由 run 拥有（三产品 playbook 原 main() 内 fs.mkdir(pack) 收敛于此）
    _validate_ctx(ctx)
    return ctx
