# starlark/tests/enrich.star —— @lib:enrich 行为测试（统一文件抽象 ，
# ）
# 覆盖：公开纯逻辑（dedup/resolve/change_log）；私有扫描/写盘经 enrich(ctx) 端到端覆盖；
# 无 @sha1 时 no-op；manifest/change_log/icons 结构与字节契约。
# 纯逻辑（dedup/resolve/change_log）用假数据；e2e 用 build 目录真文件最小用例。
# 运行：toolbox-engage collect starlark/tests/enrich.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:enrich", "dedup", "resolve", "change_log", "enrich")
load("@lib:cache", "cache")
load("@lib:ctx", "build_ctx")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:json", "json")
load("@std:out", "out")

RES  = "build\\enrich_res"
E2E  = "build\\enrich_e2e"
FIX_EXE = "C:\\Windows\\System32\\kernel32.dll"

# ── dedup：sha1 → {path 首见, source_files 合并} ──
def _dedup():
    test({"zh": "dedup 同 sha1 多 source 合并 + 取首见 path",
          "en": "dedup merges sources, first non-empty path"}, lambda: _dedup_impl())

def _dedup_impl():
    refs = [
        {"sha1": "aaa", "path": "C:\\a.exe", "source": "p1/data.json"},
        {"sha1": "aaa", "path": "", "source": "p2/data.json"},
        {"sha1": "aaa", "path": "C:\\a.exe", "source": "p3/data.json"},
        {"sha1": "bbb", "path": "C:\\b.exe", "source": "p1/data.json"},
    ]
    u = dedup(refs)
    expect(len(u)).toBe(2)
    expect(u["aaa"]["path"]).toBe("C:\\a.exe")
    expect(u["aaa"]["source_files"]).toEqual(["p1/data.json", "p2/data.json", "p3/data.json"])
    expect(u["bbb"]["path"]).toBe("C:\\b.exe")

# ── resolve：cache.memo(file.info) + @sha1 弹出（manifest 键无 @ 前缀）──
def _resolve():
    test({"zh": "resolve 完整 FileInfo + 同 cache 命中不重算",
          "en": "resolve full info + shared-cache hit"}, lambda: _resolve_impl())

def _resolve_impl():
    d = RES + "\\resolve"
    fs.remove(d)
    fs.mkdir(d + "\\bin")
    exe = d + "\\bin\\test.exe"
    file.write_text(path = exe, content = "hello world").unwrap()
    sha1 = file.info(path = exe, sha1 = True).unwrap()[0].get("@sha1", "")
    unique = dedup([{"sha1": sha1, "path": exe, "source": "data.json"}])
    c = cache.new()
    m1 = resolve(unique, c)
    expect(len(m1)).toBe(1)
    info = m1[sha1]
    expect(info["exists"]).toBe(True)
    expect(info["size"]).toBe(11)
    expect(len(info["sha1"])).toBe(40)
    expect(type(info["file_times"])).toBe("dict")
    expect(type(info["signature"])).toBe("dict")
    expect("@sha1" in info).toBe(False)
    file.write_text(path = exe, content = "hello world bigger").unwrap()
    m2 = resolve(unique, c)
    expect(m2[sha1]["size"]).toBe(11)
    m3 = resolve(unique, cache.new())
    expect(m3[sha1]["size"] != 11).toBe(True)

def _resolve_missing():
    test({"zh": "resolve 过滤 exists=false 行（缺失文件不满足 manifest 不变量——值域=真实文件）",
          "en": "resolve filters missing-file rows"}, lambda: _resolve_missing_impl())

def _resolve_missing_impl():
    d = RES + "\\resmiss"
    fs.remove(d)
    fs.mkdir(d)
    missing = d + "\\nofile.exe"
    sha1_ref = "ffeeddccbbaa"
    unique = dedup([{"sha1": sha1_ref, "path": missing, "source": "data.json"}])
    m = resolve(unique, cache.new())
    expect(sha1_ref in m).toBe(False)

# ── change_log：同 path 映射到不同 sha1 → 条目；无冲突不写 ──
def _change_log():
    test({"zh": "change_log 同 path 两 sha1 产条目 + 写文件",
          "en": "change_log conflict writes entry"}, lambda: _change_log_impl())
    test({"zh": "change_log 无冲突不写文件", "en": "change_log no conflict"}, lambda: _change_log_none_impl())
    test({"zh": "change_log 三 sha1 同 path：old_sha1 锚定首见（对齐 Go trackPathChange 不更新首见）",
          "en": "change_log 3 sha1 same path anchors old_sha1 to first"}, lambda: _change_log_anchor_impl())

def _change_log_impl():
    d = RES + "\\chg1"
    fs.remove(d)
    fs.mkdir(d)
    unique = dedup([
        {"sha1": "aaa", "path": "C:\\x.exe", "source": "a.json"},
        {"sha1": "bbb", "path": "C:\\x.exe", "source": "b.json"},
    ])
    change_log(d, unique)
    data = json.query(json.read(path = d + "\\change_log.json").unwrap(), "@this").unwrap()
    expect(data["$schema_version"]).toBe(1)
    changes = data["changes"]
    expect(len(changes)).toBe(1)
    expect(changes[0]["path"]).toBe("C:\\x.exe")
    expect(changes[0]["old_sha1"]).toBe("aaa")
    expect(changes[0]["new_sha1"]).toBe("bbb")
    expect(changes[0]["detected_by"]).toBe("enrich")

def _change_log_none_impl():
    d = RES + "\\chg2"
    fs.remove(d)
    fs.mkdir(d)
    unique = dedup([{"sha1": "aaa", "path": "C:\\x.exe", "source": "a.json"}])
    change_log(d, unique)
    ok, _ = attempt(lambda: json.read(path = d + "\\change_log.json").unwrap())
    expect(ok).toBe(False)

def _change_log_anchor_impl():
    d = RES + "\\chg3"
    fs.remove(d)
    fs.mkdir(d)
    unique = dedup([
        {"sha1": "aaa", "path": "C:\\x.exe", "source": "a.json"},
        {"sha1": "bbb", "path": "C:\\x.exe", "source": "b.json"},
        {"sha1": "ccc", "path": "C:\\x.exe", "source": "c.json"},
    ])
    change_log(d, unique)
    data = json.query(json.read(path = d + "\\change_log.json").unwrap(), "@this").unwrap()
    changes = data["changes"]
    expect(len(changes)).toBe(2)
    expect(changes[0]["old_sha1"]).toBe("aaa")
    expect(changes[0]["new_sha1"]).toBe("bbb")
    expect(changes[1]["old_sha1"]).toBe("aaa")
    expect(changes[1]["new_sha1"]).toBe("ccc")

# ── enrich(ctx) 端到端：公开面锁行为，覆盖私有 scan/write_* 路径 ──
def _e2e():
    test({"zh": "enrich(ctx) 端到端产 fileinfo_manifest.json",
          "en": "enrich(ctx) e2e -> fileinfo_manifest.json"}, lambda: _e2e_bare_scan_impl())
    test({"zh": "enrich(ctx) 扫 wrapped data 数组且 path 回退 image_path",
          "en": "enrich(ctx) scans wrapped rows and falls back to image_path"}, lambda: _e2e_wrapped_scan_impl())
    test({"zh": "enrich(ctx) 产 manifest schema 与 collected_at",
          "en": "enrich(ctx) writes manifest schema"}, lambda: _e2e_manifest_schema_impl())
    test({"zh": "enrich(ctx) 无 @sha1 时 no-op（不写 manifest/change_log/icons）",
          "en": "enrich(ctx) no-op without @sha1"}, lambda: _e2e_no_sha1_impl())

def _rep(dir):
    return struct(
        dir = lambda: dir,
        log = lambda: struct(manifest = lambda m: None, info = lambda m: None, error = lambda m: None),
    )

def _ctx(dir, name):
    return build_ctx(_rep(dir), {"name": name, "pack": "pkg", "install_path": "C:\\X"})

def _e2e_bare_scan_impl():
    fs.remove(E2E)
    fs.mkdir(E2E + "\\bin")
    exe = E2E + "\\bin\\test.bin"
    file.write_text(path = exe, content = "e2e content").unwrap()
    sha1 = file.info(path = exe, sha1 = True).unwrap()[0].get("@sha1", "")
    out.json([{"@sha1": sha1, "path": exe}], path = E2E + "\\data.json")
    enrich(_ctx(E2E, "e2e"))
    data = json.query(json.read(path = E2E + "\\fileinfo_manifest.json").unwrap(), "@this").unwrap()
    expect(data["$schema_version"]).toBe(1)
    expect(data["total_files"]).toBe(1)
    files = data["files"]
    expect(len(files)).toBe(1)
    expect(files[sha1]["exists"]).toBe(True)
    expect("@sha1" in files[sha1]).toBe(False)

def _e2e_wrapped_scan_impl():
    fs.remove(E2E)
    fs.mkdir(E2E + "\\bin")
    exe = E2E + "\\bin\\wrap.bin"
    file.write_text(path = exe, content = "wrapped content").unwrap()
    sha1 = file.info(path = exe, sha1 = True).unwrap()[0].get("@sha1", "")
    out.json({"data": [{"@sha1": sha1, "image_path": exe}]}, path = E2E + "\\wrapped.json")
    enrich(_ctx(E2E, "e2e-wrap"))
    data = json.query(json.read(path = E2E + "\\fileinfo_manifest.json").unwrap(), "@this").unwrap()
    expect(data["files"][sha1]["path"]).toBe(exe)

def _e2e_manifest_schema_impl():
    fs.remove(E2E)
    fs.mkdir(E2E + "\\bin")
    exe = E2E + "\\bin\\schema.bin"
    file.write_text(path = exe, content = "schema content").unwrap()
    sha1 = file.info(path = exe, sha1 = True).unwrap()[0].get("@sha1", "")
    out.json([{"@sha1": sha1, "path": exe}], path = E2E + "\\data.json")
    enrich(_ctx(E2E, "e2e-schema"))
    data = json.query(json.read(path = E2E + "\\fileinfo_manifest.json").unwrap(), "@this").unwrap()
    expect(data["$schema_version"]).toBe(1)
    expect(data["total_files"]).toBe(1)
    expect(type(data["collected_at"])).toBe("string")

def _e2e_no_sha1_impl():
    fs.remove(E2E)
    fs.mkdir(E2E)
    out.json([{"path": FIX_EXE}], path = E2E + "\\data.json")
    enrich(_ctx(E2E, "e2e-empty"))
    ok_manifest, _ = attempt(lambda: json.read(path = E2E + "\\fileinfo_manifest.json").unwrap())
    ok_change, _ = attempt(lambda: json.read(path = E2E + "\\change_log.json").unwrap())
    ok_icons, _ = attempt(lambda: file.read_text(path = E2E + "\\icons\\icon_any.ico").unwrap())
    expect(ok_manifest).toBe(False)
    expect(ok_change).toBe(False)
    expect(ok_icons).toBe(False)

describe("dedup", _dedup)
describe("resolve", _resolve)
describe("resolve", _resolve_missing)
describe("change_log", _change_log)
describe("enrich e2e", _e2e)

suite.run()

fs.remove(RES)
fs.remove(E2E)

loaded_enrich = True
