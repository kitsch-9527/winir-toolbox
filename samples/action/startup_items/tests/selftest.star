# samples/action/startup_items/tests/selftest.star —— startup_items 产品模块直测（非交付）
# 第一部分（纯逻辑，确定性）：源表 / classify_command_type（含 rundll32/regsvr32 dll 检测）
# / parse_userinit / parse_launch / 启动目录候选表。不触真实注册表与文件系统。
# 第二部分（集成，结构不变量）：startup_items(ctx) 产物断言（CSV/JSON/reg），见 Slice 5。
#
# 运行：toolbox-engage collect samples/action/startup_items/tests/selftest.star --lang zh
load("//action/startup_items/product.star",
     "classify_command_type", "parse_userinit",
     "REG_SOURCES", "startup_dir_candidates", "startup_items", "collect_rows", "CSV_HEADER")
load("@std:log", "log")
load("@std:util", "util")
load("//lib/tests/test_util.star", "fake_ctx", "fresh_dir")

# ── 命令类型分类（辅助函数避免顶层重赋值）────────────────────────────────
def _assert_classify(path, args, want_type, want_path, msg):
    ct, eff, _ = classify_command_type(path, args)
    log.assert(ct == want_type and eff == want_path, msg)

_assert_classify("C:\\Tools\\app.exe", "", "exe", "C:\\Tools\\app.exe",
    {"zh": "普通 exe → 命令类型 exe，路径不变", "en": "plain exe → type exe, path unchanged"})
_assert_classify("C:\\Sys\\rundll32.exe", "C:\\payload\\evil.dll,RunEntry arg",
    "dll", "C:\\payload\\evil.dll",
    {"zh": "rundll32 + dll 负载 → 类型 dll，路径替换为负载", "en": "rundll32+dll → type dll, path=payload"})
_assert_classify("C:\\Sys\\regsvr32.exe", "/s C:\\payload\\evil.ocx",
    "dll", "C:\\payload\\evil.ocx",
    {"zh": "regsvr32 + ocx 负载 → 类型 dll，路径替换为负载", "en": "regsvr32+ocx → type dll, path=payload"})
_assert_classify("C:\\Sys\\rundll32.exe", "-x C:\\a.dll",
    "dll", "C:\\a.dll",
    {"zh": "rundll32 带开关参数也能定位 dll", "en": "rundll32 with flags still finds dll"})
_assert_classify("C:\\x\\run.bat", "", "bat", "C:\\x\\run.bat",
    {"zh": ".bat → 类型 bat", "en": ".bat → type bat"})
_assert_classify("C:\\x\\page.url", "", "url", "C:\\x\\page.url",
    {"zh": ".url → 类型 url", "en": ".url → type url"})
_assert_classify("C:\\x\\run.vbs", "", "script", "C:\\x\\run.vbs",
    {"zh": ".vbs → 类型 script", "en": ".vbs → type script"})
_assert_classify("C:\\x\\noext", "", "unknown", "C:\\x\\noext",
    {"zh": "无扩展名 → 类型 unknown", "en": "no extension → type unknown"})

# ── Userinit 拆分 ────────────────────────────────────────────────────────────
def _assert_userinit(value, want, msg):
    log.assert(parse_userinit(value) == want, msg)

_assert_userinit("C:\\Windows\\system32\\userinit.exe,,",
    ["C:\\Windows\\system32\\userinit.exe"],
    {"zh": "Userinit 尾部空段应跳过", "en": "Userinit trailing empty segments dropped"})
_assert_userinit("C:\\a.exe, C:\\b.exe",
    ["C:\\a.exe", "C:\\b.exe"],
    {"zh": "Userinit 多段按逗号拆分", "en": "Userinit multi segments split on comma"})

# ── 命令段拆分（util.parse_launch，随函数收敛到 @std:util）────────────────────
def _assert_launch(s, want_img, want_args, msg):
    img, args = util.parse_launch(s)
    log.assert(img == want_img and args == want_args, msg)

_assert_launch("\"C:\\Program Files\\A\\b.exe\" -flag",
    "C:\\Program Files\\A\\b.exe", "-flag",
    {"zh": "引号路径 + 参数解析", "en": "quoted path + args parse"})
_assert_launch("C:\\plain\\run.exe", "C:\\plain\\run.exe", "",
    {"zh": "无引号路径解析", "en": "unquoted path parse"})

# ── 源表 ─────────────────────────────────────────────────────────────────────
def _test_source_table():
    log.assert(len(REG_SOURCES) == 13,
        {"zh": "源表应含 13 个注册表源", "en": "source table has 13 registry sources"})
    winlogon_ok = False
    has_32_views = False
    for s in REG_SOURCES:
        if s["type"] == "Winlogon_Userinit":
            winlogon_ok = (s["file"] == "Winlogon")
        if s["type"] == "HKLM_Run_32" or s["type"] == "HKCU_RunOnce_32":
            has_32_views = True
    log.assert(winlogon_ok,
        {"zh": "Winlogon 源 .reg 文件名应为 Winlogon", "en": "Winlogon source file name is Winlogon"})
    log.assert(has_32_views,
        {"zh": "源表应含 32 位视图变体（WOW6432Node）", "en": "source table includes 32-bit view variants"})

# ── 启动目录候选表 ──────────────────────────────────────────────────────────
def _test_candidates():
    cands = startup_dir_candidates()
    log.assert(len(cands) == 6,
        {"zh": "启动目录候选应含 6 条（Vista+ ×2 + XP 中英 ×4）", "en": "6 startup dir candidates"})
    user_has_vista = False
    user_has_xp_zh = False
    common_has_progdata = False
    for c in cands:
        p = c[1]
        if c[0] == "StartupFolder_User":
            if p == "%APPDATA%\\Microsoft\\Windows\\Start Menu\\Programs\\Startup":
                user_has_vista = True
            if "「开始」菜单" in p:
                user_has_xp_zh = True
        if c[0] == "StartupFolder_Common" and "%ProgramData%" in p:
            common_has_progdata = True
    log.assert(user_has_vista,
        {"zh": "用户级候选含 Vista+ 路径", "en": "user candidates include Vista+ path"})
    log.assert(user_has_xp_zh,
        {"zh": "用户级候选含 XP 中文启动目录", "en": "user candidates include XP zh dir"})
    log.assert(common_has_progdata,
        {"zh": "公共级候选含 Vista+ ProgramData 路径", "en": "common candidates include ProgramData path"})

_test_source_table()
_test_candidates()
log.write("info", {"zh": "startup_items 纯逻辑直测通过",
                   "en": "startup_items pure-logic test passed"})

# ── collect_rows（cli 复用接缝；无 ctx、无文件写，SetRun 能力）────────────
def _test_collect_rows():
    rows = collect_rows()
    log.assert(type(rows) == "list",
        {"zh": "collect_rows 应返回 list", "en": "collect_rows returns list"})
    hdr_cols = CSV_HEADER.split(",")
    for row in rows:
        for c in hdr_cols:
            log.assert(c in row,
                {"zh": "行应含 CSV 列键 " + c, "en": "row has CSV column " + c})

_test_collect_rows()

# ── 集成（结构不变量；触真实注册表 + 真实启动目录，断言跨机器稳定）────────
def _test_integration():
    d = fresh_dir("startup")
    ctx = fake_ctx(workdir = d.dir, kind = "system")   # kind=system：pack 缺省 workdir
    sources = startup_items(ctx)
    def _has(module):
        for s in sources:
            if s.get("module", "") == module:
                return True
        return False
    log.assert(_has("startup-items") and _has("registry-export"),
        {"zh": "startup_items 应返回 startup-items 与 registry-export sources",
         "en": "startup_items returns startup-items + registry-export sources"})
 # startup_links 若存在（启动目录可解析）：必须是带成员清单的文件夹源，不能是空目录描述符
    for s in sources:
        if s.get("module", "") == "startup-links":
            log.assert(s.get("render", "") == "copy-view" and len(s.get("files", [])) > 0,
                {"zh": "startup-links 应登记 copy-view + files 成员",
                 "en": "startup-links registers copy-view with files"})
 # 落盘结构由 product 内 _assert_outputs 查（CSV 表头/JSON 数组/证据 .reg），此处只查 sources
    log.write("info", {"zh": "startup_items 集成直测通过（" + str(len(sources)) + " sources）",
                       "en": "startup_items integration direct test passed"})
 # 清理临时目录（fresh_dir：clean 闭包即删，fs_remove 对不存在无害）
    d.clean()

_test_integration()
