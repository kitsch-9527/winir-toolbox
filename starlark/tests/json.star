# starlark/tests/json.star
# @std:json gjson 查询原生测试（确定性，无 I/O）
# json.query(data, path)：dict/list（自动 marshal）或 JSON 文本串 → gjson 路径查值
# json.has(data, path)：gjson 路径存在性谓词
# 运行：toolbox-engage collect starlark/tests/json.star（或经 go test TestStdlibSelfTest）

load("@std:log", "log")
load("@std:json", "json")

ROWS = {"rows": [{"pid": 1, "name": "explorer.exe"}, {"pid": 2, "name": "svchost.exe"}]}

# ── json.query：dict 数据 + gjson 路径 ────────────────────
r = json.query(ROWS, "rows.#(pid==2).name").unwrap()
log.assert(r == "svchost.exe",
    {"zh": "gjson 过滤应命中 svchost", "en": "gjson filter -> svchost"})

r2 = json.query(ROWS, "rows.0.pid").unwrap()
log.assert(int(r2) == 1,
    {"zh": "gjson 索引应取 pid=1", "en": "gjson index -> pid=1"})

# ── json.query：JSON 文本串（原样 gjson）─────────────────
r3 = json.query('{"a":{"b":[1,2]}}', "a.b.1").unwrap()
log.assert(int(r3) == 2,
    {"zh": "JSON 文本 gjson 路径应取 2", "en": "json text gjson path -> 2"})

# ── json.query：路径缺失 → Result Err（与 json.read key 缺失同语义）──
ok, _ = attempt(lambda: json.query(ROWS, "missing.key").unwrap())
log.assert((not ok),
    {"zh": "缺失路径 unwrap 应失败", "en": "missing path unwrap fails"})

# ── json.has：存在性谓词 ──────────────────────────────────
log.assert(json.has(ROWS, "rows.0.name").unwrap(),
    {"zh": "has 存在路径应 True", "en": "has existing path -> True"})
log.assert((not json.has(ROWS, "rows.0.missing").unwrap()),
    {"zh": "has 缺失路径应 False", "en": "has missing path -> False"})

log.write("info", {"zh": "json gjson 查询 selftest 通过", "en": "json gjson query selftest passed"})

loaded_json = True  # run_all 聚合导入锚点（官方库 ）
