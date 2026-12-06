# starlark/tests/copy.star —— @lib:copy star 编排三环测试（io+copy 重设计）
# 覆盖：
# copy_file 三态（copied/skipped/error）+ on_conflict 先于 VSS（skip/error dest 短路）
# copy_file 源缺失 / 源为目录（Go 原语 reason 映射，三态不抛）
# 环2 fallback：sharing_violation → VSS 快照 → 快照路径重拷；VSS 不可用降级保留环1错误
# 环3 always：直走快照（不先环1）；VSS 不可用显式 vss_unavailable
# @lib:cache 持快照：同卷 cache.memo 只 vss_create 一次；无 cache 逐调用
# copy_dir filter（v4 方言 pattern/exclude/depth）+ 引擎方言拒绝 + 逐文件结果收集 + 不产空目录
# disk_full 止损：连续 3 disk_full 同卷 → volume_full_abort
# finalize_vss 优雅删除（无 vss: 键 no-op）
# uncopied 无人审计：copy_file/copy_dir 失败记入会话 cache（成功/skip 不记）
# 确定性：真实 VSS 快照需管理员不可测——环 2/3 经 inj 注入 fake vss/map/copy；
# copy_file 基本路径用真实原语（vss=off）。全 build 目录，结束清理。
# 运行：toolbox-engage collect starlark/tests/copy.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:copy", "copy", "copy_one", "copy_dir_impl", "vss_id", "vol_of")
load("@std:file", "file")
load("@std:fs", "fs")

# copy_fileex 经 LongPath 加 \\?\ 前缀（跨 MAX_PATH）：相对路径 LongPath 先绝对化
# （internal/kernel/fs/longpath.go）——测试沿用本包惯例的相对 build 目录，双径（go test /
# collect / run_all.tbp 打包）一致。
ROOT = "build\\copytests"
SNAP = "\\\\?\\GLOBALROOT\\Device\\HarddiskVolumeShadowCopy1\\"

def _write(p, content):
    fs.mkdir(p[:p.rfind("\\")])
    file.write_text(path = p, content = content).unwrap()

def _read(p):
    return file.read_text(path = p).unwrap()

def _name(p):
    return p[p.rfind("\\") + 1:]

# 假 copyfn：非快照源（环1）→ sharing_violation；快照路径 → copied。calls 记录。
def _make_failing_copy(calls):
    def _c(src, dst, on_conflict = "overwrite", atomic = False):
        calls.append({"src": src, "dst": dst})
        if src.startswith(SNAP):
            return {"status": "copied", "reason": None, "warnings": []}
        return {"status": "error", "reason": "sharing_violation", "warnings": []}
    return _c

def _fake_map(sid, path):
    return SNAP + path[path.rfind("\\") + 1:]

# ── copy_file 未映射错误 → 三态不抛──
def _unmapped():
    test({"zh": "copy_file 未映射错误（非法目标名 ERROR_INVALID_NAME）→ 三态 error 不抛",
          "en": "copy_file unmapped error -> three-state error, no throw"}, lambda: _unmapped_impl())

def _unmapped_impl():
    d = ROOT + "\\unmapped"
    fs.remove(d)
    fs.mkdir(d)
    src = d + "\\a.txt"
    _write(src, "x")
    r = copy.copy_file(src, d + "\\bad*name.txt", {"vss": "off"})
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("copy_failed")

# ── copy_dir on_conflict=skip：skipped 不计入 failed（failed = 仅 error）──
def _skip_dir():
    test({"zh": "copy_dir skip：已存在文件 skipped 不计入 failed",
          "en": "copy_dir skip: existing files skipped, not failed"}, lambda: _skip_dir_impl())

def _skip_dir_impl():
    d = ROOT + "\\skipd"
    fs.remove(d)
    s = d + "\\src"
    dst = d + "\\dst"
    _write(s + "\\a.log", "a")
    _write(s + "\\b.log", "b")
    fs.mkdir(dst)
    _write(dst + "\\a.log", "old")
    r = copy.copy_dir(s, dst, {"vss": "off", "on_conflict": "skip",
                               "filter": {"pattern": "*.log", "depth": 1}})
    expect(r["total"]).toBe(2)
    expect(r["failed"]).toBe(0)              # skip 不算失败
    expect(_read(dst + "\\a.log")).toBe("old")   # a.log 保留旧内容
    expect(_read(dst + "\\b.log")).toBe("b")

# ── copy_dir 正斜杠 source：_rel 相对映射正确（不嵌套源目录）──
def _fwd():
    test({"zh": "copy_dir 正斜杠 source：相对路径正确映射（不嵌套源目录）",
          "en": "copy_dir forward-slash source: correct rel mapping"}, lambda: _fwd_impl())

def _fwd_impl():
    d = ROOT + "\\fwd"
    fs.remove(d)
    s = d + "\\src"
    dst = d + "\\dst"
    _write(s + "\\a.log", "a")
    r = copy.copy_dir(s.replace("\\", "/"), dst, {"vss": "off",
                                                  "filter": {"pattern": "*", "depth": 1}})
    expect(r["total"]).toBe(1)
    expect(r["failed"]).toBe(0)
    expect(_read(dst + "\\a.log")).toBe("a")  # 应落在 dst\\a.log，非 dst\\build\\copytests\\...
    expect(r["files"][0]["size"]).toBe(1)     # copy_dir 返回项附 size（report-folder-source v1.0）

# ── copy_file 正斜杠 source：归一返回（对齐 copy_dir；VSS vol_of 卷提取需反斜杠）──
def _fwd_file():
    test({"zh": "copy_file 正斜杠 source：src/dst 归一为反斜杠（VSS 卷提取可用）",
          "en": "copy_file forward-slash source: normalized src/dst"}, lambda: _fwd_file_impl())

def _fwd_file_impl():
    d = ROOT + "\\fwd"
    fs.remove(d)
    src = d + "\\a.txt"
    _write(src, "x")
    fwdsrc = src.replace("\\", "/")
    fwddst = (d + "\\out.txt").replace("\\", "/")
    r = copy.copy_file(fwdsrc, fwddst, {"vss": "off"})
    expect(r["status"]).toBe("copied")
    expect(r["src"]).toBe(src)                     # 归一为反斜杠（对齐 copy_dir）
    expect(r["dst"]).toBe(d + "\\out.txt")
    expect(_read(d + "\\out.txt")).toBe("x")

# ── copy_dir `.\` 前缀相对 source：_rel 归一（Go Walk clean 去 `.\`， CLI 暴露）──
def _dot_rel():
    test({"zh": "copy_dir 点反斜杠前缀相对 source：文件落 dest 根（不嵌套源目录）",
          "en": "copy_dir dot-backslash relative source: files land at dest root"}, lambda: _dot_rel_impl())

def _dot_rel_impl():
    d = ROOT + "\\dotrel"
    fs.remove(d)
    s = d + "\\src"
    dst = d + "\\dst"
    _write(s + "\\a.log", "a")
    r = copy.copy_dir(".\\" + s, ".\\" + dst, {"vss": "off",
                                               "filter": {"pattern": "*", "depth": 1}})
    expect(r["total"]).toBe(1)
    expect(r["failed"]).toBe(0)
    expect(_read(dst + "\\a.log")).toBe("a")   # 应落 dst\\a.log，非 dst\\build\\copytests\\...

# ── copy_file 基本（真实原语，vss=off）──
def _basic():
    test({"zh": "copy_file 基本复制（vss=off）→ copied + 内容对",
          "en": "copy_file basic copy (vss off) -> copied"}, lambda: _basic_impl())

def _basic_impl():
    d = ROOT + "\\base"
    fs.remove(d)
    src = d + "\\a.txt"
    dst = d + "\\out.txt"
    _write(src, "hello copy")
    r = copy.copy_file(src, dst, {"vss": "off"})
    expect(r["status"]).toBe("copied")
    expect(r["src"]).toBe(src)
    expect(r["dst"]).toBe(dst)
    expect(_read(dst)).toBe("hello copy")

# ── on_conflict 先于 VSS（dest 已存在短路，不建快照）──
def _conflict():
    test({"zh": "on_conflict=skip：dest 存在 → skipped dest_exists，dst 不变",
          "en": "on_conflict skip -> skipped dest_exists"}, lambda: _skip_impl())
    test({"zh": "on_conflict=error：dest 存在 → error dest_exists",
          "en": "on_conflict error -> error dest_exists"}, lambda: _error_impl())

def _skip_impl():
    d = ROOT + "\\conf"
    fs.remove(d)
    src = d + "\\a.txt"
    dst = d + "\\out.txt"
    _write(src, "new content")
    _write(dst, "old content")
    r = copy.copy_file(src, dst, {"on_conflict": "skip", "vss": "off"})
    expect(r["status"]).toBe("skipped")
    expect(r["reason"]).toBe("dest_exists")
    expect(_read(dst)).toBe("old content")   # dst 未被覆盖

def _error_impl():
    d = ROOT + "\\conf"
    src = d + "\\a.txt"
    dst = d + "\\err.txt"
    _write(src, "new content")
    _write(dst, "old content")
    r = copy.copy_file(src, dst, {"on_conflict": "error", "vss": "off"})
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("dest_exists")

# ── 源异常（三态不抛）──
def _src_bad():
    test({"zh": "copy_file 源不存在 → error src_not_found",
          "en": "copy_file missing source -> src_not_found"}, lambda: _missing_impl())
    test({"zh": "copy_file 源为目录 → error src_is_dir",
          "en": "copy_file dir source -> src_is_dir"}, lambda: _is_dir_impl())

def _missing_impl():
    d = ROOT + "\\miss"
    fs.remove(d)
    fs.mkdir(d)
    r = copy.copy_file(d + "\\nope.txt", d + "\\o.txt", {"vss": "off"})
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("src_not_found")

def _is_dir_impl():
    d = ROOT + "\\dirm"
    fs.remove(d)
    fs.mkdir(d)
    r = copy.copy_file(d, d + "\\o.txt", {"vss": "off"})
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("src_is_dir")

# ── 环2 fallback：sharing_violation → 快照重拷 ──
def _ring2():
    test({"zh": "环2 fallback：sharing_violation → 快照 → 重拷成功",
          "en": "ring2 fallback: sharing_violation -> snapshot retry"}, lambda: _ring2_impl())
    test({"zh": "环2 fallback VSS 不可用 → 降级保留环1 sharing_violation",
          "en": "ring2 fallback VSS unavailable keeps ring1 error"}, lambda: _ring2_unavail_impl())

def _ring2_impl():
    d = ROOT + "\\r2"
    fs.remove(d)
    src = d + "\\a.txt"
    _write(src, "locked content")
    calls = []
    vss_calls = []
    def _vss(vol):
        vss_calls.append(vol)
        return "snap-1"
    inj = {"copy": _make_failing_copy(calls), "vss": _vss, "map": _fake_map}
    opts = {"on_conflict": "overwrite", "vss": "fallback", "atomic": False, "cache": None}
    r = copy_one(src, d + "\\out.txt", opts, inj)
    expect(r["status"]).toBe("copied")
    expect(len(calls)).toBe(2)                        # 环1 + 快照重拷
    expect(calls[1]["src"].startswith(SNAP)).toBe(True)
    expect(len(vss_calls)).toBe(1)
    expect(vss_calls[0]).toBe(vol_of(src))            # 卷段（相对路径 → 首段）

def _ring2_unavail_impl():
    d = ROOT + "\\r2u"
    fs.remove(d)
    src = d + "\\a.txt"
    _write(src, "x")
    def _vss_bad(vol):
        fail("VSS_UNAVAILABLE", "runtime", vol = vol)
    inj = {"copy": _make_failing_copy([]), "vss": _vss_bad, "map": _fake_map}
    r = copy_one(src, d + "\\out.txt",
                  {"on_conflict": "overwrite", "vss": "fallback", "atomic": False, "cache": None},
                  inj)
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("sharing_violation")

# ── 环3 always：直走快照 ──
def _ring3():
    test({"zh": "环3 always：直走快照（不先环1）",
          "en": "ring3 always: straight to snapshot"}, lambda: _ring3_impl())
    test({"zh": "环3 always VSS 不可用 → 显式 vss_unavailable",
          "en": "ring3 always VSS unavailable -> vss_unavailable"}, lambda: _ring3_unavail_impl())

def _ring3_impl():
    d = ROOT + "\\r3"
    fs.remove(d)
    src = d + "\\a.txt"
    _write(src, "x")
    calls = []
    vss_calls = []
    def _vss(vol):
        vss_calls.append(vol)
        return "snap-1"
    inj = {"copy": _make_failing_copy(calls), "vss": _vss, "map": _fake_map}
    opts = {"on_conflict": "overwrite", "vss": "always", "atomic": False, "cache": None}
    r = copy_one(src, d + "\\out.txt", opts, inj)
    expect(r["status"]).toBe("copied")
    expect(len(calls)).toBe(1)                        # 只快照重拷（环1 未调）
    expect(calls[0]["src"].startswith(SNAP)).toBe(True)
    expect(len(vss_calls)).toBe(1)

def _ring3_unavail_impl():
    d = ROOT + "\\r3u"
    fs.remove(d)
    src = d + "\\a.txt"
    _write(src, "x")
    def _vss_bad(vol):
        fail("VSS_UNAVAILABLE", "runtime", vol = vol)
    inj = {"copy": _make_failing_copy([]), "vss": _vss_bad, "map": _fake_map}
    r = copy_one(src, d + "\\out.txt",
                  {"on_conflict": "overwrite", "vss": "always", "atomic": False, "cache": None},
                  inj)
    expect(r["status"]).toBe("error")
    expect(r["reason"]).toBe("vss_unavailable")

# ── @lib:cache 持快照 ──
def _cache():
    test({"zh": "@lib:cache 持快照：同卷 memo 只 vss_create 一次，独立卷各算",
          "en": "cache holds snapshot: same vol memo once"}, lambda: _cache_impl())
    test({"zh": "无 cache → 逐调用 vss_create", "en": "no cache -> per-call vss_create"}, lambda: _nocache_impl())

def _cache_impl():
    c = {}
    created = [0]
    def _vss(vol):
        created[0] += 1
        return "snap-" + vol
    expect(vss_id(c, "C:", _vss)).toBe("snap-C:")
    expect(vss_id(c, "C:", _vss)).toBe("snap-C:")   # 命中
    expect(vss_id(c, "D:", _vss)).toBe("snap-D:")   # 独立卷
    expect(created[0]).toBe(2)

def _nocache_impl():
    created = [0]
    def _vss(vol):
        created[0] += 1
        return "s2"
    vss_id(None, "C:", _vss)
    vss_id(None, "C:", _vss)
    expect(created[0]).toBe(2)

def _cache_reuse():
    test({"zh": "环2 同卷两文件复用同一快照（cache.memo 计数）",
          "en": "ring2 same-vol two files reuse snapshot"}, lambda: _cache_reuse_impl())

def _cache_reuse_impl():
    d = ROOT + "\\rcr"
    fs.remove(d)
    c = {}
    vss_calls = []
    def _vss(vol):
        vss_calls.append(vol)
        return "snap-1"
    inj = {"copy": _make_failing_copy([]), "vss": _vss, "map": _fake_map}
    opts = {"on_conflict": "overwrite", "vss": "fallback", "atomic": False, "cache": c}
    src1 = d + "\\a.txt"
    src2 = d + "\\b.txt"
    _write(src1, "1")
    _write(src2, "2")
    r1 = copy_one(src1, d + "\\o1.txt", opts, inj)
    r2 = copy_one(src2, d + "\\o2.txt", opts, inj)
    expect(r1["status"]).toBe("copied")
    expect(r2["status"]).toBe("copied")
    expect(len(vss_calls)).toBe(1)                    # 同卷复用
    expect(c["vss:" + vol_of(src1)]).toBe("snap-1")

# ── vol_of ──
def _vol():
    test({"zh": "vol_of 卷提取（C:\\ → C:；空 → 空）",
          "en": "vol_of volume extraction"}, lambda: _vol_impl())

def _vol_impl():
    expect(vol_of("C:\\a\\b.txt")).toBe("C:")
    expect(vol_of("D:\\x")).toBe("D:")
    expect(vol_of("")).toBe("")

# ── copy_dir：filter（v4 方言）+ 引擎方言拒绝 + 结果收集 + 非递归 ──
def _dir():
    test({"zh": "copy_dir filter：pattern=*.log exclude=*.tmp 递归 + 结果",
          "en": "copy_dir filter pattern/exclude recursive"}, lambda: _dir_filter_impl())
    test({"zh": "copy_dir 非递归只拷直接子文件（sub 不建空目录）",
          "en": "copy_dir non-recursive direct files only"}, lambda: _dir_nonrec_impl())
    test({"zh": "引擎方言 include/recursive 传 filter → fail 响亮（方言收口）",
          "en": "engine-shape filter keys fail loudly"}, lambda: _dir_legacy_reject_impl())

def _dir_legacy_reject_impl():
    d = ROOT + "\\dirleg"
    fs.remove(d)
    ok1, e1 = attempt(lambda: copy.copy_dir(d + "\\src", d + "\\dst",
                                            {"filter": {"include": ["*.log"]}}))
    expect(ok1).toBe(False)
    expect(e1["code"]).toBe("CONFIG_BAD_TYPE")
    ok2, e2 = attempt(lambda: copy.copy_dir(d + "\\src", d + "\\dst",
                                            {"filter": {"recursive": False}}))
    expect(ok2).toBe(False)
    expect(e2["code"]).toBe("CONFIG_BAD_TYPE")

def _dir_filter_impl():
    d = ROOT + "\\dirf"
    fs.remove(d)
    s = d + "\\src"
    dst = d + "\\dst"
    _write(s + "\\a.log", "log a")
    _write(s + "\\b.txt", "txt b")
    _write(s + "\\sub\\c.log", "nested log")
    _write(s + "\\sub\\d.tmp", "temp")
    r = copy.copy_dir(s, dst, {"vss": "off",
                               "filter": {"pattern": "*.log", "exclude": ["*.tmp"]}})
    expect(r["total"]).toBe(2)
    expect(r["failed"]).toBe(0)
    expect(r["volume_full_abort"]).toBe(False)
    names = []
    for f in r["files"]:
        names.append(_name(f["src"]))
    expect("a.log" in names).toBe(True)
    expect("c.log" in names).toBe(True)
    expect("b.txt" in names).toBe(False)
    expect("d.tmp" in names).toBe(False)
    expect(_read(dst + "\\a.log")).toBe("log a")
    expect(_read(dst + "\\sub\\c.log")).toBe("nested log")

def _dir_nonrec_impl():
    d = ROOT + "\\dirf"
    s = d + "\\src"
    dst = d + "\\dst2"
    r = copy.copy_dir(s, dst, {"vss": "off", "filter": {"pattern": "*", "depth": 1}})
    expect(r["total"]).toBe(2)                        # a.log + b.txt（sub 不递归）
    ok, _ = attempt(lambda: file.read_text(path = dst + "\\sub\\c.log").unwrap())
    expect(ok).toBe(False)                            # 无空目录 sub

# ── disk_full 止损（连续 3 disk_full 同卷 abort）──
def _disk():
    test({"zh": "连续 3 disk_full 同卷 → volume_full_abort（止损）",
          "en": "3 consecutive disk_full -> volume_full_abort"}, lambda: _ddf_impl())
    test({"zh": "disk_full 被成功复位 → 不 abort",
          "en": "disk_full interrupted by success -> no abort"}, lambda: _ddf_rec_impl())

def _ddf_impl():
    entries = [{"path": ROOT + "\\df\\a1", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\a2", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\a3", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\a4", "size": 1, "mtime": "x"}]
    def _full_copy(src, dst, on_conflict = "overwrite", atomic = False):
        return {"status": "error", "reason": "disk_full", "warnings": []}
    r = copy_dir_impl(ROOT + "\\df", ROOT + "\\df\\out", entries,
                       {"on_conflict": "overwrite", "vss": "off", "atomic": False, "cache": None},
                       {"copy": _full_copy})
    expect(r["volume_full_abort"]).toBe(True)
    expect(r["total"]).toBe(3)                        # 第 4 个不再拷
    expect(r["disk_full_count"]).toBe(3)
    expect(r["failed"]).toBe(3)

def _ddf_rec_impl():
    entries = [{"path": ROOT + "\\df\\b1", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\b2", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\b3", "size": 1, "mtime": "x"},
               {"path": ROOT + "\\df\\b4", "size": 1, "mtime": "x"}]
    seq = [{"status": "error", "reason": "disk_full", "warnings": []},
           {"status": "copied", "reason": None, "warnings": []},
           {"status": "error", "reason": "disk_full", "warnings": []},
           {"status": "error", "reason": "disk_full", "warnings": []}]
    idx = [0]
    def _seq_copy(src, dst, on_conflict = "overwrite", atomic = False):
        r = seq[idx[0]]
        idx[0] += 1
        return r
    r = copy_dir_impl(ROOT + "\\df", ROOT + "\\df\\out2", entries,
                       {"on_conflict": "overwrite", "vss": "off", "atomic": False, "cache": None},
                       {"copy": _seq_copy})
    expect(r["volume_full_abort"]).toBe(False)        # 第2成功复位 → 仅 2 连续
    expect(r["total"]).toBe(4)
    expect(r["disk_full_count"]).toBe(3)

# ── finalize_vss：优雅删除（无 vss: 键 no-op）──
def _finalize():
    test({"zh": "finalize_vss 无 vss: 键 no-op（不抛）",
          "en": "finalize_vss no-op without vss keys"}, lambda: _finalize_impl())

def _finalize_impl():
    copy.finalize_vss({})
    copy.finalize_vss({"other": 1, "file:info": 2})
    copy.finalize_vss(None)
    expect(True).toBe(True)

# ── uncopied：无人现场审计记录（2026-08-16 grill；@lib:run 写 copy_uncopied.json）──
def _uncopied():
    test({"zh": "copy.uncopied：无会话/无错误 → []",
          "en": "copy.uncopied empty without session/errors"}, lambda: _uncopied_empty_impl())
    test({"zh": "copy_file 失败记入 cache；成功与 skip 不记",
          "en": "copy_file error recorded; copied/skipped not"}, lambda: _uncopied_record_impl())
    test({"zh": "copy_dir 失败逐文件记入 cache",
          "en": "copy_dir errors recorded per file"}, lambda: _uncopied_dir_impl())

def _uncopied_empty_impl():
    expect(copy.uncopied(None)).toBe([])
    expect(copy.uncopied({})).toBe([])

def _uncopied_record_impl():
    d = ROOT + "\\unc"
    fs.remove(d)
    c = {}
 # 失败：源不存在 → status=error（三态不抛）→ 记入 cache
    r = copy.copy_file(d + "\\missing.txt", d + "\\out.txt",
                       {"on_conflict": "overwrite", "vss": "off", "atomic": False, "cache": c})
    expect(r["status"]).toBe("error")
    un = copy.uncopied(c)
    expect(len(un)).toBe(1)
    expect(un[0]["src"]).toBe(d + "\\missing.txt")
    expect(un[0]["dst"]).toBe(d + "\\out.txt")
    expect(un[0]["reason"] != None).toBe(True)
 # 成功：不记
    src = d + "\\ok.txt"
    _write(src, "x")
    r2 = copy.copy_file(src, d + "\\ok_out.txt",
                        {"on_conflict": "overwrite", "vss": "off", "atomic": False, "cache": c})
    expect(r2["status"]).toBe("copied")
    expect(len(copy.uncopied(c))).toBe(1)               # 仍只有失败那条
 # skip（on_conflict=skip 意图结果）：不记
    r3 = copy.copy_file(src, d + "\\ok_out.txt",
                        {"on_conflict": "skip", "vss": "off", "atomic": False, "cache": c})
    expect(r3["status"]).toBe("skipped")
    expect(len(copy.uncopied(c))).toBe(1)

def _uncopied_dir_impl():
    d = ROOT + "\\unc\\dir"
    s = d + "\\src"
    dst = d + "\\dst"
    c = {}
    _write(s + "\\a.txt", "a")
    entries = [{"path": s + "\\a.txt", "size": 1, "mtime": "x"},
               {"path": s + "\\locked.txt", "size": 1, "mtime": "x"}]
    def _mix_copy(src, dst, on_conflict = "overwrite", atomic = False):
        if "locked" in src:
            return {"status": "error", "reason": "sharing_violation", "warnings": []}
        return {"status": "copied", "reason": None, "warnings": []}
    r = copy_dir_impl(s, dst, entries,
                      {"on_conflict": "overwrite", "vss": "off", "atomic": False, "cache": c},
                      {"copy": _mix_copy})
    expect(r["total"]).toBe(2)
    expect(r["failed"]).toBe(1)
    un = copy.uncopied(c)
    expect(len(un)).toBe(1)
    expect(un[0]["src"]).toBe(s + "\\locked.txt")
    expect(un[0]["reason"]).toBe("sharing_violation")

describe("copy_file basic", _basic)
describe("copy_file unmapped", _unmapped)
describe("copy_file conflict", _conflict)
describe("copy_file forward slash", _fwd_file)
describe("copy_file src bad", _src_bad)
describe("copy_dir skip failed", _skip_dir)
describe("copy_dir forward slash", _fwd)
describe("copy_dir dot-rel", _dot_rel)
describe("ring2 fallback", _ring2)
describe("ring3 always", _ring3)
describe("cache snapshot", _cache)
describe("ring2 cache reuse", _cache_reuse)
describe("vol_of", _vol)
describe("copy_dir filter", _dir)
describe("copy_dir disk_full", _disk)
describe("finalize_vss", _finalize)
describe("copy uncopied", _uncopied)

suite.run()

# 清理 build 目录（fs_remove 对不存在路径幂等）
fs.remove(ROOT)

loaded_copy = True  # run_all 聚合导入锚点（官方库 ）
