# starlark/official/run.star
# @lib:run —— 采集会话编排
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），不 import
# samples 任何模块。只依赖 @std + @lib:ctx + 语言原语。
#
# 从 samples/fragments/run.star 迁移（run 接缝迁入 @lib）：行为逐字，仅
# env → ctx（build_ctx 构造）+ 消费 @lib:ctx 的 validate_config 预检。ctx 不泄漏
# rep——「rep 在 star 层唯一出现点 = @lib:run」纪律保持，片段仍只返回描述符。
#
# 用法：
# load("@lib:run", "run", "run_plan", "check_admin")
# sess = run(config, product) # 返回会话目录 rep.dir()（remove_dir 时目录已删但路径仍返回）
# sess = run_plan(base_cfg, [{"config": {...}, "product": fn}, ...]) # 复合采集计划
# check_admin() # 非管理员 → warn + fail（sysdetect.require_admin）
#
# config 契约（对齐 @lib:ctx）：{name, kind?, pack?, install_path|reg_base?, admin?,
# base?, remove_dir?, variables?}
# variables(ctx) -> dict 可选回调 = 产品 report 上下文（run 传给 rep.write）。
# 运行序：validate_config 预检（失败不产孤儿会话目录）→ check_admin（admin 缺省 True）
# → report.session → build_ctx → lf.manifest 三行 → product(ctx) 逐描述符 rep.add
# → variables → rep.write("report.json") → enrich(ctx)（统一文件抽象 ：扫描 @sha1
# refs 产 fileinfo_manifest.json/icons/change_log）→ finalize_vss + copy_uncopied.json
# （无人现场审计：未拷文件落 zip）→ rep.finalize → log.write info → rep.dir()。

load("@lib:ctx", "build_ctx", "validate_config")
load("@lib:enrich", "enrich")
load("@lib:session", session_lib = "session")
load("@lib:copy", "copy")
load("@std:errors", "errors")
load("@std:report", "report")
load("@std:util", "util")
load("@std:log", "log")
load("@std:out", "out")
load("@std:sysdetect", "sysdetect")

def check_admin():
    sysdetect.require_admin(
        zh = "需要管理员权限才能完整采集事件日志。请以管理员身份运行本采集。",
        en = "Admin required for full event log collection. Run elevated.")

def run(config, product):
    validate_config(config)   # 会话创建前预检：配置失败不产孤儿会话目录（report.session→fs.mkdir 立即建目录）
    if config.get("admin", True):
        check_admin()
    rep = report.session(config["name"], base = config.get("base"))
    ctx = build_ctx(rep, config)
    lf = ctx.log()
    lf.manifest("Working directory: " + ctx.workdir())
    lf.manifest("Base path: " + util.exe_dir())
    lf.manifest("Deployment path: " + ctx.prog())   # 三产品 playbook 原 main() 内 lf.manifest 收敛于此
    for s in product(ctx):
        rep.add(s)
    variables = None
    vf = config.get("variables")
    if vf != None:
        variables = vf(ctx)                          # config.variables(ctx)：产品 report 上下文
    rep.write("report.json", variables = variables)
    enrich(ctx)   # enrich 在 rep.write 后、rep.finalize 前（接线点；扫描 @sha1 refs）
    copy.finalize_vss(ctx.cache())   # io+copy：优雅删除会话 VSS 快照
    un = copy.uncopied(ctx.cache())   # 无人现场审计（2026-08-16）：非 copied 文件落 zip——操作员
 # 事后看 zip 即知哪些文件没拷到、为什么（vss=off 下锁文件漏采）
    if len(un) > 0:
        out.json({"$schema_version": 1, "total": len(un), "files": un},
                 path = ctx.workdir() + "\\copy_uncopied.json", indent = 2)
    rep.finalize(remove_dir = config.get("remove_dir", True))
    log.write("info", {"zh": "采集完成: " + ctx.workdir() + ".zip",
                       "en": "Collection done: " + ctx.workdir() + ".zip"})
    return rep.dir()   # 会话目录（selftest 确定性句柄；remove_dir 时目录已删但路径仍返回）

# ── 复合采集计划──────────
# 一场会话多产品：plans 非空，元素 = {"config": dict?, "product": fn(ctx)->list[sources],
# "writes"?: [{"dir": 前缀, "mode": "exclusive"|"singleton"}]}（写入面声明，会话契约）；
# merged = 浅合并(base_config, plan.config)；逐 plan validate_config 前置——失败不产
# 孤儿会话目录；installed pack 互异（system 缺省 "." 共享会话根为合法 triage 形态）；
# admin 并集一次前置；rep/session 单点保持；plan variables 命名空间 ns.k；
# enrich 走 ctxs[0]（workdir 级会话级一次），逐 plan finalize_vss+uncopied 合并（各 plan
# cache 独立，逐个收敛才不漏快照）。run(config, product) 行为冻结，run_plan 纯增量。
# 写入面预检（会话契约）：建会话前两两前缀重叠检查，singleton 同目录放行、其余
# CONFIG_WRITE_COLLISION 硬 fail（失败不产孤儿会话目录）；未声明 writes 宽容 warn 跳过。
# / 会话单例（会话契约）：singleton 叶子（system/event_logs）登记请求不直写，
# plan 循环后汇点逐键执行一次（合并态：频道并集 + days 最宽），sources 补注册。
def _merge_cfg(base, override):
    m = dict(base)
    for k in override:
        m[k] = override[k]
    return m

# ── 写入面声明预检（会话契约）────────────────────────────────────────────
def _plan_writes(p):
 # 提取 plan 条目 writes（缺省 warn 跳过预检——宽容对齐 KNOWN_CONFIG_KEYS 语义）；
 # 结构校验：dir 必需 string、mode ∈ {exclusive, singleton} 缺省 exclusive。
    ws = p.get("writes")
    if ws == None:
        name = p.get("config", {}).get("name", "?")
        log.write("warn", {"zh": "plan '" + name + "' 未声明写入面（writes）——复合会话跳过其碰撞预检",
                           "en": "plan '" + name + "' has no writes declaration — write-set precheck skipped"})
        return []
    for w in ws:
        if type(w) != "dict" or "dir" not in w or type(w["dir"]) != "string":
            errors.fail("CONFIG_BAD_TYPE", key = "writes.dir",
                        msg = "writes 表项应为 {'dir': 会话根相对前缀, 'mode'?: exclusive|singleton}，得 " + type(w))
        mode = w.get("mode", "exclusive")
        if mode != "exclusive" and mode != "singleton":
            errors.fail("CONFIG_BAD_CHOICE", key = "writes.mode", value = mode,
                        msg = "writes.mode 应为 exclusive 或 singleton，得 '" + mode + "'")
    return ws

def _write_overlap(a, b):
 # 前缀重叠：相等或一方是另一方前缀（目录带 / 结尾、根层文件用确切名—— 粒度）。
    return a == b or a.startswith(b) or b.startswith(a)

def _check_write_collision(merged, writes):
 # 两两 plan 写入面重叠检查：singleton 同目录放行（合并接管），其余硬 fail
 # （CONFIG_WRITE_COLLISION）——会话创建前预检，失败不产孤儿会话目录。
    for i in range(len(writes)):
        for j in range(i + 1, len(writes)):
            for w1 in writes[i]:
                for w2 in writes[j]:
                    if not _write_overlap(w1["dir"], w2["dir"]):
                        continue
                    if w1.get("mode", "exclusive") == "singleton" and \
                       w2.get("mode", "exclusive") == "singleton":
                        continue
                    errors.fail("CONFIG_WRITE_COLLISION", dirs = [w1["dir"], w2["dir"]],
                                plans = [merged[i].get("name", "?"), merged[j].get("name", "?")],
                                msg = "复合会话写入面重叠: plan '" + merged[i].get("name", "?") +
                                      "' 与 '" + merged[j].get("name", "?") + "' 都写 '" +
                                      w1["dir"] + "' / '" + w2["dir"] +
                                      "'（singleton 叶子由会话单例合并接管；其余重叠属计划配置错误）")

def run_plan(base_config, plans):
    if len(plans) == 0:
        errors.fail("CONFIG_MISSING_KEY", key = "plans", msg = "run_plan plans 必须非空（至少一个 {'config': ..., 'product': fn}）")
    merged = []
    writes = []
    for p in plans:
        mc = _merge_cfg(base_config, p["config"] if p.get("config") != None else {})
        validate_config(mc)   # 会话创建前逐 plan 预检——失败不产孤儿会话目录
        merged.append(mc)
        writes.append(_plan_writes(p))   # W1：写入面声明提取（缺省 warn 跳过预检）
 # installed pack 互异（大小写不敏感）；system 缺省 "." 允许共享会话根
    seen = {}
    for mc in merged:
        pk = mc.get("pack", ".") if mc.get("kind", "installed") == "system" else mc.get("pack", "")
        if pk != ".":
            key = pk.lower()
            if key in seen:
                errors.fail("CONFIG_XOR", keys = [seen[key], pk],
                            msg = "复合采集计划 pack 重复: '" + seen[key] + "' 与 '" + pk + "'（包轴必须互异）")
            seen[key] = pk
    _check_write_collision(merged, writes)   # W1：写入面重叠预检——会话创建前，失败不产孤儿目录
 # admin 并集一次前置：base 与所有 plan 的 admin 取并（任一 True → 需要提权）
    need_admin = False
    for mc in [base_config] + merged:
        if mc.get("admin", True):
            need_admin = True
    if need_admin:
        check_admin()
    rep = report.session(base_config["name"], base = base_config.get("base"))
    sess = session_lib.new()   # 会话单例容器（登记-汇点；经 ctx.session() 穿线）
    ctxs = []
    all_vars = {}
    for i in range(len(plans)):
        ctx = build_ctx(rep, merged[i], sess)   # 容器逐 plan 注入（同一容器）
        ctxs.append(ctx)
        for s in plans[i]["product"](ctx):
            rep.add(s)
        vf = merged[i].get("variables")
        if vf != None:
            ns = merged[i].get("name", merged[i].get("pack", "plan" + str(i)))   # 命名空间
            pv = vf(ctx)
            for k in pv:
                all_vars[ns + "." + k] = pv[k]
 # 汇点：会话单例逐键执行一次（合并态；闭包晚绑定读累加器终态），sources 补注册
    for f in session_lib.flushers(sess):
        for s in f():
            rep.add(s)
    bv = base_config.get("variables")
    if bv != None:
        vars0 = bv(ctxs[0])   # base variables 收 ctxs[0]（单 plan 时与 run 一致）
        for k in vars0:
            all_vars[k] = vars0[k]
    rep.write("report.json", variables = all_vars)
    enrich(ctxs[0])   # workdir 级扫描（会话级一次）
    un = []
    for ctx in ctxs:
        copy.finalize_vss(ctx.cache())   # 各 plan cache 独立——逐个收敛快照
        for f in copy.uncopied(ctx.cache()):
            un.append(f)
    if len(un) > 0:
        out.json({"$schema_version": 1, "total": len(un), "files": un},
                 path = ctxs[0].workdir() + "\\copy_uncopied.json", indent = 2)
    rep.finalize(remove_dir = base_config.get("remove_dir", True))
    log.write("info", {"zh": "采集完成: " + ctxs[0].workdir() + ".zip（" + str(len(plans)) + " 个计划）",
                       "en": "Collection done: " + ctxs[0].workdir() + ".zip (" + str(len(plans)) + " plans)"})
    return rep.dir()
