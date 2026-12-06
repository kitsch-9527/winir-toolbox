# starlark/official/copy.star
# @lib:copy —— copy 三环编排
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)）。Go 六原语
# （copy_fileex/walk_filtered/vss_create/vss_delete/vss_map/disk_free）经 @std:fs
# 包装消费（@lib 不能直接引用 predeclared builtin——受限 predeclared 只含语言原语）。
#
# 编排/策略/目标上 star：三环选择、VSS 兜底（cache.memo 持快照 id）、disk_full
# 止损、结果收集全在此；Go 只留原生原子性。无 while（逐文件 for 遍历 Go 已物化的
# walk_filtered list）。VSS 快照 id 由 @lib:cache 持有（会话级 dict，run finalize 经
# finalize_vss 优雅删除，。
#
# 测试缝：copy_one/copy_dir_impl/vss_id/vol_of 是模块级 def（无
# 下划线，可 load），inj 注入 fake copy/vss/map 覆盖原语（starlark/tests/copy.star）。
#
# 用法：
# load("@lib:copy", "copy")
# copy.copy_file(src, dst, {"on_conflict": "overwrite", "vss": "off"})
# copy.copy_dir(src, dst, {"filter": {"pattern": "*.log", "depth": 1}}) # v4 方言
# copy.finalize_vss(ctx.cache()) # @lib:run 在 rep.finalize 前调用
# copy.uncopied(ctx.cache()) # 会话未拷文件列表 → @lib:run 写 copy_uncopied.json

load("@lib:cache", "cache")
load("@std:errors", "errors")
load("@std:fs", "fs")
load("@std:log", "log")
load("@std:path", "path")

# ── VSS 会话缺省（2026-08-16 改判）──
# ExampleAV「系统加固·创建操作系统数据库镜像」AV/EDR 规则拦截 vssadmin create shadow（实测时阻止
# 时允许）+ 本机 create 挂起 30s → 缺省 off，防用户环境告警。fallback/always 保留为显式
# opt-in，现场代价见 。单一常量：@lib:copy 自身缺省 +
# 样本 ctx.vss(copy.DEFAULT_VSS) 穿线同源，防字面量漂移。
DEFAULT_VSS = "off"

# ── options 缺省（cache = 内部穿线键，会话缓存 dict，缺省 None=逐调用兜底）──
# 止损阈值（参数化）：low_disk_warn_mb 缺省 64MB；max_consecutive_disk_full 缺省 3。
def _opts(options, keys):
    defaults = {"on_conflict": "overwrite", "vss": DEFAULT_VSS, "atomic": False,
                "low_disk_warn_mb": 64, "max_consecutive_disk_full": 3}
    if options == None:
        options = {}
    out = {}
    for k in keys:
        out[k] = options.get(k, defaults.get(k))
    return out

def vol_of(p):
 # 卷提取：全路径首段（"C:\\a\\b" → "C:"）；无分隔符原样返回（UNC/空串）。
    if type(p) != "string" or p == "":
        return ""
    i = p.find("\\")
    if i <= 0:
        return p
    return p[:i]

def _inj(inj, key, default):
 # 测试注入缝：inj 提供 copy/vss/map 覆写；生产 inj=None 用 @std:fs 原语。
    if inj != None and key in inj:
        return inj[key]
    return default

def vss_id(c, vol, vssfn):
 # 快照按卷缓存（@lib:cache memo）：同卷复用同一快照时间基准 = 卷级
 # 首个复制时刻——懒建快照，后续同卷文件读到的是该冻结态）。
    if c != None:
        return cache.memo(c, "vss:" + vol, lambda: vssfn(vol))
    return vssfn(vol)

def _vss_unavail(opts, r1):
 # always 显式失败（vss_unavailable）；fallback 降级保留环1错误。
    if opts["vss"] == "always":
        return {"status": "error", "reason": "vss_unavailable", "warnings": []}
    return r1

def vss_copy(src, dst, opts, inj, r1):
 # 建快照（按卷缓存）→ 快照路径映射 → 从快照复制。vss_create/map 失败走 _vss_unavail
 # （无人监督：失败不中断，不抛）。环 2/3 需管理员——非 admin 时 vss_create 抛
 # VSS_UNAVAILABLE 降级/显式失败。
    vol = vol_of(src)
    vssfn  = _inj(inj, "vss", fs.vss_create)
    mapfn  = _inj(inj, "map", fs.vss_map)
    copyfn = _inj(inj, "copy", fs.copy_fileex)
    ok, sid = attempt(lambda: vss_id(opts.get("cache"), vol, vssfn))
    if not ok:
        return _vss_unavail(opts, r1)
    ok2, sp = attempt(lambda: mapfn(sid, src))
    if not ok2:
        return _vss_unavail(opts, r1)
    return copyfn(sp, dst, on_conflict = opts["on_conflict"], atomic = opts["atomic"])

def copy_one(src, dst, opts, inj = None):
 # 单文件三环编排：
 # vss="off" → copy_fileex 直拷（环1）
 # vss="fallback" → 环1 失败(共享冲突) → 建快照重拷（环2）；VSS 不可用降级保留
 # 环1 错误
 # vss="always" → 直走快照（环3，懒建卷级复用；不先环1）
 # vss 缺省 copy.DEFAULT_VSS（"off"）——仅显式 opt-in 才触 VSS（防用户环境 AV 告警）。
 # on_conflict 先于 VSS：dest 独占判定在 copy_fileex 内（skip/error 原子独占
 # rename，TOCTOU 安全），只有 sharing_violation 才建快照——天然「先裁决不建快照」。
 # 注：io-shrink 删除 stat_src/torn_check/eval_info——re-stat 源产生的
 # torn_copy_possible/source_changed_since_eval warning 无消费者，每文件 1–2 次
 # 源 stat 纯成本；撕裂检测由 VSS 快照冻结态天然免疫。
    copyfn = _inj(inj, "copy", fs.copy_fileex)
    ring = opts["vss"]
    if ring == "always":
        r = vss_copy(src, dst, opts, inj, None)
    else:
        r = copyfn(src, dst, on_conflict = opts["on_conflict"], atomic = opts["atomic"])
        if ring == "fallback" and r.get("status") == "error" and r.get("reason") == "sharing_violation":
            r = vss_copy(src, dst, opts, inj, r)
    return r

def _record_uncopied(c, src, dst, r):
 # 无人现场审计通道（grill 2026-08-16）：非 copied 文件记入会话 cache（copy_uncopied
 # list），@lib:run finalize 落 copy_uncopied.json 进 zip——操作员事后看 zip 即知哪些
 # 文件没拷到、为什么（vss=off 下锁文件 → sharing_violation 是关键漏采）。skipped 不记
 # （on_conflict=skip 是意图结果，非失败）；cache=None（CLI 直用无会话）不记。保持
 # SetRun 兼容：只记数据不编 JSON（out.json 是 EngageOnly，@lib:copy 不可依赖）。
    if c == None or r.get("status") != "error":
        return
    if type(c.get("copy_uncopied")) != "list":
        c["copy_uncopied"] = []
    c["copy_uncopied"].append({"src": src, "dst": dst, "reason": r.get("reason", "")})

def copy_file(source, dest, options = None):
 # 单文件复制 → {src, dst, status, reason}（三态不抛，；warnings 随 torn 删除恒空，无消费者）。
 # attempt 兜底：copy_fileex 未映射错误（access_denied / invalid_name 等）→
 # {error, copy_failed} 而非抛——单文件失败不中断整场（copy_dir 同款兜底）。
 # 分隔符归一（对齐 copy_dir 入口规整）：vol_of 卷提取按反斜杠前缀匹配——正斜杠
 # source 使 vss 环 vol_of 返回全路径（坏卷 → vss_create 失败），归一后环2/3 可用。
    source = path.norm(source)
    dest = path.norm(dest)
    opts = _opts(options, ["on_conflict", "vss", "atomic", "cache"])
    ok, r = attempt(lambda: copy_one(source, dest, opts))
    if not ok:
        r = {"status": "error", "reason": "copy_failed", "warnings": []}
    r["src"] = source
    r["dst"] = dest
    _record_uncopied(opts.get("cache"), source, dest, r)
    return r

def _rel(base, full):
 # 相对路径（保留反斜杠，native）：entry 相对 source（含 source 尾反斜杠情形）。
    if full == base:
        return ""
    prefix = base if base.endswith("\\") else base + "\\"
    if full.startswith(prefix):
        return full[len(prefix):]
    return full

def _parent(p):
    i = p.rfind("\\")
    if i <= 0:
        return p
    return p[:i]

def copy_dir_impl(source, dest, entries, opts, inj):
 # 逐文件循环（for 物化 list，star 无 while）。disk_free 轻量预检（<64MB warn）；
 # 连续 3 disk_full 同卷 → volume_full_abort（止损）。单文件失败不中断
 # （attempt 兜底 → 结果 status=error reason=copy_failed）。
    vol = vol_of(dest)
    okf, fv = attempt(lambda: fs.disk_free(vol))
    low_mb = opts.get("low_disk_warn_mb", 64)
    if okf and low_mb > 0 and fv < low_mb * 1024 * 1024:
        log.write("warn", {"zh": "copy_dir: 目标卷可用空间不足 " + str(low_mb) + "MB（" + vol + "）",
                           "en": "copy_dir: low disk space <" + str(low_mb) + "MB on " + vol})
    files = []
    total = 0
    failed = 0
    disk_full_count = 0
    consecutive = 0
    volume_full_abort = False
    for e in entries:
        if volume_full_abort:
            break
        dst = path.join(dest, _rel(source, e["path"]))
        fs.mkdir(_parent(dst))
        ok, r = attempt(lambda: copy_one(e["path"], dst, opts, inj))
        if not ok:
            r = {"status": "error", "reason": "copy_failed", "warnings": []}
        r["src"] = e["path"]
        r["dst"] = dst
        r["size"] = e["size"]    # 源文件 size（walk_filtered 已带 Size，零额外 IO）——
 # 文件夹源 files 成员清单免重 stat（report-folder-source-design v1.0）
        _record_uncopied(opts.get("cache"), e["path"], dst, r)
        files.append(r)
        total += 1
        if r["status"] == "error":
            failed += 1                      # skipped ≠ failed（on_conflict=skip 是意图结果，非失败）
        if r.get("reason") == "disk_full":
            disk_full_count += 1
            consecutive += 1
            max_df = opts.get("max_consecutive_disk_full", 3)
            if max_df > 0 and consecutive >= max_df:
                volume_full_abort = True
        else:
            consecutive = 0
    return {"files": files, "total": total, "failed": failed,
            "disk_full_count": disk_full_count, "volume_full_abort": volume_full_abort}

# ── v4 filter 方言（唯一公开形状——原 samples/lib 垫片翻译下沉至此）────────
# v4（作者意图形状）：{pattern, depth, max_size_mb, max_age, exclude?}
# pattern 缺省 → 全拷（["*"]）；depth=1 → 仅根层（recursive=False），缺省/其它 → 递归；
# exclude 最高优先透传。引擎形状 {include, recursive} 退回 Go 边界（fs.walk_filtered）
# 不再外泄——传引擎键 fail 响亮（作者错误：方言已收口，静默忽略会酿成「过滤器失效全量拷」事故）。
def _v4_filter(f):
    if f == None:
        f = {}
    for legacy in ("include", "recursive"):
        if legacy in f:
            errors.fail("CONFIG_BAD_TYPE", key = "filter." + legacy,
                        msg = "copy_dir filter 已收口 v4 方言 {pattern, depth, max_size_mb, max_age, exclude}——'" + legacy + "' 是引擎内部形状，请改用 pattern/depth")
    include = [f["pattern"]] if f.get("pattern") else ["*"]
    return {"include": include,
            "exclude": f.get("exclude", []),
            "max_size_mb": f.get("max_size_mb", 0),
            "max_age": f.get("max_age", 0),
            "recursive": f.get("depth", 0) != 1}

def copy_dir(source, dest, options = None):
 # 目录复制：walk_filtered（Go 侧 glob 过滤；include=[] → FILTER_EMPTY 抛）
 # → 逐文件。filter 为 v4 方言（_v4_filter：pattern 缺省全拷；depth=1 仅根层）；
 # exclude 最高优先（目录命中剪枝）；被剪枝目录不产空目录。
 # 分隔符归一：walk_filtered 条目是反斜杠路径（filepath.Join），_rel 按反斜杠前缀
 # 匹配——正斜杠 source 会导致相对路径映射失败（文件嵌套到 dest\源目录 下）。对齐
 # 旧 copy_filtered 的 src 规整（fs.star）。
 # 剥 `.\` 前缀：Go filepath.Walk 会 clean 相对根（去 `.\`）而 source 保留原样——不剥
 # 则 _rel 前缀匹配失败，文件嵌套到 dest\源目录 下（相对路径 CLI 场景暴露）。
 # 单次 if 足够（./foo → .\foo → foo；star 禁 while）。
    source = path.norm(source)
    dest = path.norm(dest)
    opts = _opts(options, ["on_conflict", "vss", "atomic", "filter", "cache",
                           "low_disk_warn_mb", "max_consecutive_disk_full"])
    entries = fs.walk_filtered(source, _v4_filter(opts.get("filter")))
    return copy_dir_impl(source, dest, entries, opts, None)

def finalize_vss(c):
 # 优雅删除会话快照：遍历缓存 "vss:<vol>" id → vss_delete。失败吞掉
 # （崩溃残留枚举 v1 裁剪为文档化限制——硬崩溃后手动 `vssadmin delete shadows` 可清）。
    if c == None:
        return
    for k in c:
        if k.startswith("vss:"):
            attempt(lambda: fs.vss_delete(c[k]))

def uncopied(c):
 # 会话未拷贝文件列表（无人现场审计；@lib:run finalize 判空后写 copy_uncopied.json）。
 # 无会话（None）→ []；未记录任何错误 → []。返回 list，调用方判 len 发射。
    if c == None:
        return []
    return c.get("copy_uncopied", [])

copy = struct(
    copy_file    = copy_file,
    copy_dir     = copy_dir,
    finalize_vss = finalize_vss,
    uncopied     = uncopied,
    DEFAULT_VSS  = DEFAULT_VSS,
)
