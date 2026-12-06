# samples/action/services/tests/selftest.star —— services 产品模块直测（非交付）
# 第一部分（纯逻辑，确定性）：type_label / start_type_label / parse_launch /
# svchost_detected / absolutize / CSV_HEADER。不触真实注册表与文件系统。
# 第二部分（集成，结构不变量）：collect_rows() + services(ctx) 产物断言
# （CSV 表头 / JSON 数组行数 / svchost 模块解析命中）。触真实注册表。
#
# 运行：toolbox-engage collect samples/action/services/tests/selftest.star --lang zh
# 说明：state/pid 依赖 svc.list（需提权）——非提权运行 state/pid 空属预期，
# 本测试只断言结构不变量，不断言 state/pid 非空。
load("//lib/service/inventory.star",
     "type_label", "start_type_label", "svchost_detected",
     "absolutize", "collect_rows", "CSV_HEADER")
load("//action/services/product.star", "services")
load("@std:log", "log")
load("@std:util", "util")
load("//lib/tests/test_util.star", "fake_ctx", "fresh_dir")

# ── 类型位格式 ─────────────────────────────────────────────────────────────────
def _assert_type(t, want, msg):
    log.assert(type_label(t) == want, msg)

_assert_type(0x30, "Own | Share",
    {"zh": "Type 0x30 → Own | Share（0x10+0x20 都置位）", "en": "0x30 → Own | Share"})
_assert_type(0x10, "Own",
    {"zh": "Type 0x10 → Own", "en": "0x10 → Own"})
_assert_type(0x20, "Share",
    {"zh": "Type 0x20 → Share", "en": "0x20 → Share"})
_assert_type(0x1, "Kernel",
    {"zh": "Type 0x1 → Kernel（驱动）", "en": "0x1 → Kernel driver"})
_assert_type(0x2, "FileSys",
    {"zh": "Type 0x2 → FileSys（文件系统驱动）", "en": "0x2 → FileSys driver"})
_assert_type(0x100, "Interactive",
    {"zh": "Type 0x100 → Interactive", "en": "0x100 → Interactive"})
_assert_type(0x110, "Own | Interactive",
    {"zh": "Type 0x110 → Own | Interactive", "en": "0x110 → Own | Interactive"})
_assert_type(0, "",
    {"zh": "Type 0 → 空串", "en": "Type 0 → empty"})

# ── 启动类型标签 ──────────────────────────────────────────────────────────────
def _assert_start(n, want, msg):
    log.assert(start_type_label(n) == want, msg)

_assert_start(0, "Boot", {"zh": "Start 0 → Boot", "en": "Start 0 → Boot"})
_assert_start(1, "System", {"zh": "Start 1 → System", "en": "Start 1 → System"})
_assert_start(2, "Auto", {"zh": "Start 2 → Auto", "en": "Start 2 → Auto"})
_assert_start(3, "Manual", {"zh": "Start 3 → Manual（不映射 Demand，保留 SCM 原值）",
                            "en": "Start 3 → Manual (SCM naming kept)"})
_assert_start(4, "Disabled", {"zh": "Start 4 → Disabled", "en": "Start 4 → Disabled"})
_assert_start(9, "Unknown(9)", {"zh": "Start 9 → Unknown(9)", "en": "Start 9 → Unknown(9)"})

# ── 命令行拆分（util.parse_launch，随函数收敛到 @std:util）────────────────────
def _assert_launch(s, want_img, want_args, msg):
    img, args = util.parse_launch(s)
    log.assert(img == want_img and args == want_args, msg)

_assert_launch("\"C:\\Program Files\\A\\b.exe\" -flag",
    "C:\\Program Files\\A\\b.exe", "-flag",
    {"zh": "引号路径 + 参数解析", "en": "quoted path + args parse"})
_assert_launch("C:\\Windows\\system32\\svchost.exe -k InvSvcGroup -p",
    "C:\\Windows\\system32\\svchost.exe", "-k InvSvcGroup -p",
    {"zh": "svchost 命令行（-k 组 + -p）拆分", "en": "svchost cmdline split"})
_assert_launch("C:\\plain\\run.exe", "C:\\plain\\run.exe", "",
    {"zh": "无引号无参路径解析", "en": "unquoted no-arg parse"})
_assert_launch("", "", "", {"zh": "空串 → (空,空)", "en": "empty → (empty,empty)"})

# ── svchost 检测 ──────────────────────────────────────────────────────────────
def _assert_svchost(exe, want, msg):
    log.assert(svchost_detected(exe) == want, msg)

_assert_svchost("C:\\Windows\\system32\\svchost.exe", True,
    {"zh": "svchost.exe → True", "en": "svchost.exe → True"})
_assert_svchost("C:\\Windows\\System32\\SVCHOST.EXE", True,
    {"zh": "大小写不敏感", "en": "case-insensitive"})
_assert_svchost("C:\\Temp\\svchost.exe", True,
    {"zh": "伪装 svchost（非系统路径）仍判 True（base 名即够）", "en": "disguised svchost base → True"})
_assert_svchost("C:\\Tools\\app.exe", False,
    {"zh": "普通 exe → False", "en": "plain exe → False"})

# ── 驱动相对路径归一 ──────────────────────────────────────────────────────────
def _assert_absolutize(p, want, msg):
    log.assert(absolutize(p) == want, msg)

_assert_absolutize("\\SystemRoot\\System32\\drivers\\ACPI.sys",
    "%SystemRoot%\\System32\\drivers\\ACPI.sys",
    {"zh": "\\SystemRoot\\ 前缀 → %SystemRoot%\\", "en": "\\SystemRoot\\ → %SystemRoot%\\"})
_assert_absolutize("system32\\drivers\\x.sys",
    "%SystemRoot%\\system32\\drivers\\x.sys",
    {"zh": "相对路径 → %SystemRoot%\\ 前缀", "en": "relative path → %SystemRoot%\\"})
_assert_absolutize("C:\\Windows\\System32\\foo.dll",
    "C:\\Windows\\System32\\foo.dll",
    {"zh": "完整盘符路径原样", "en": "full drive path unchanged"})
_assert_absolutize("%SystemRoot%\\System32\\AarSvc.dll",
    "%SystemRoot%\\System32\\AarSvc.dll",
    {"zh": "含 %VAR% 路径原样（REG_EXPAND_SZ 原值，避免 SystemRoot 前置翻倍）",
     "en": "%VAR% path unchanged (raw REG_EXPAND_SZ, no SystemRoot doubling)"})
_assert_absolutize("\\\\server\\share\\x.exe",
    "\\\\server\\share\\x.exe",
    {"zh": "UNC 路径原样", "en": "UNC path unchanged"})
_assert_absolutize("", "", {"zh": "空串 → 空", "en": "empty → empty"})

# ── CSV 表头 ──────────────────────────────────────────────────────────────────
def _test_header():
    cols = CSV_HEADER.split(",")
    log.assert(len(cols) == 14,
        {"zh": "CSV 表头应含 14 列", "en": "CSV header has 14 columns"})
    want = ["name", "display_name", "type", "state", "start_type", "pid", "path",
            "module", "company", "version", "description", "exists", "sha1", "@sha1"]
    log.assert(cols == want,
        {"zh": "CSV 表头列序应与字段契约一致", "en": "CSV header order matches field contract"})

_test_header()
log.write("info", {"zh": "services 纯逻辑直测通过",
                   "en": "services pure-logic test passed"})

# ── collect_rows（cli 复用接缝；无 ctx、无文件写，SetRun 能力）────────────
def _test_collect_rows():
    rows = collect_rows()
    log.assert(type(rows) == "list" and len(rows) > 0,
        {"zh": "collect_rows 应返回非空 list", "en": "collect_rows returns non-empty list"})
    hdr_cols = CSV_HEADER.split(",")
    for row in rows:
        for c in hdr_cols:
            log.assert(c in row,
                {"zh": "行应含 CSV 列键 " + c, "en": "row has CSV column " + c})
 # svchost 模块解析命中：至少一行 path 含 svchost.exe 且 module 为 .dll（真实系统必有）
    hit = False
    for row in rows:
        p = row.get("path", "")
        m = row.get("module", "")
        if "svchost.exe" in p and m != "" and m.lower().endswith(".dll"):
            hit = True
            break
    log.assert(hit,
        {"zh": "应存在 svchost 服务且 ServiceDll 解析成功", "en": "a svchost service resolves its DLL"})
 # 默认排除驱动：collect_rows() 无一行 type 含 Kernel/FileSys（Type 位判据）
    drv = False
    for row in rows:
        t = row.get("type", "")
        if "Kernel" in t or "FileSys" in t:
            drv = True
            break
    log.assert(not drv,
        {"zh": "默认 collect_rows 应排除 Kernel/FileSys 驱动服务", "en": "default collect_rows excludes drivers"})

_test_collect_rows()

# ── 集成（结构不变量；触真实注册表，断言跨机器稳定）────────
def _test_integration():
    d = fresh_dir("services")
    ctx = fake_ctx(workdir = d.dir, kind = "system")   # kind=system：pack 缺省 workdir
    sources = services(ctx)
    def _has(module):
        for s in sources:
            if s.get("module", "") == module:
                return True
        return False
    log.assert(_has("services"),
        {"zh": "services(ctx) 应返回 services module sources（CSV+JSON）",
         "en": "services(ctx) returns services module sources"})
    log.assert(len(sources) == 2,
        {"zh": "应恰有 2 个 services sources（csv + json）",
         "en": "exactly 2 services sources (csv + json)"})
 # 落盘结构由 product 内 _assert_outputs 查（CSV 表头 / JSON 数组行数），此处只查 sources
    log.write("info", {"zh": "services 集成直测通过（" + str(len(sources)) + " sources）",
                       "en": "services integration direct test passed"})
 # 清理临时目录（fresh_dir：clean 闭包即删，fs_remove 对不存在无害）
    d.clean()

_test_integration()
