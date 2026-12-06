# samples/action/startup_items/product.star —— startup_items 复合行动产品模块
# 启动项采集（15 源：13 注册表 + 2 启动目录）。契约：product(ctx) -> list[描述符 dict]。
# 与 software_list 同构：入口（main.star，仅 CFG + run）+ 本产品模块。
#
# 输出（kind=system，pack=workdir，写会话根层）:
# reg/<13 个短名>.reg 注册表原始证据（reg_export，缺失键自动跳过）
# startup_items.csv 10 列英文表头（name,type,command_type,path,exists,
# version,company,description,sha1,source）
# startup_items.json @sha1 侧车（供 @lib:enrich → fileinfo_manifest.json）
# startup_links/User|Common/ 启动目录原件（.lnk/.exe/.bat，递归镜像）
# report.json run 自动组装
#
# cli 复用：本模块导出 startup_items(ctx)（返回 sources），cli 后续
# load("//action/startup_items/product.star", "startup_items") 直接调用。
#
# 方言约束：starlark-go fork 无列表推导/生成器表达式/any/模块级 for —— 一律函数内显式循环。

load("//lib/registry/reg_export.star", "reg_export")
load("@std:reg", "reg")
load("@std:fs", "fs")
load("@std:log", "log")
load("@std:step", "step")
load("@std:file", "file")
load("@std:path", "path")
load("@std:windows", "windows")
load("@std:util", "util")
load("//lib/file/copy.star", "copy")   # copy 单入口：vss/cache 穿线归 lib 单源（漏拷进 uncopied 审计）
load("@std:report", "report")
load("//lib/out/contract.star", "write_sidecar", "assert_csv_header", "assert_sidecar_rows")

# ── 源表（13 注册表源）────────────────────────────────────────────────────
# type = CSV「类型」列（来源类别）；key = 完整注册表键路径（CSV「来源」列）；
# file = .reg 证据文件名（短名防 MAX_PATH，与 CSV 类型/来源可对账）。
REG_SOURCES = [
    {"type": "HKLM_RunServicesOnce", "file": "HKLM_RunServicesOnce",
     "key": "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\RunServicesOnce"},
    {"type": "HKCU_RunServicesOnce", "file": "HKCU_RunServicesOnce",
     "key": "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\RunServicesOnce"},
    {"type": "HKLM_RunServices", "file": "HKLM_RunServices",
     "key": "HKLM\\Software\\Microsoft\\Windows\\CurrentVersion\\RunServices"},
    {"type": "HKCU_RunServices", "file": "HKCU_RunServices",
     "key": "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\RunServices"},
    {"type": "Winlogon_Userinit", "file": "Winlogon",
     "key": "HKLM\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\Winlogon"},
    {"type": "HKLM_RunOnce", "file": "HKLM_RunOnce",
     "key": "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\RunOnce"},
    {"type": "HKLM_RunOnce_32", "file": "HKLM_RunOnce_32",
     "key": "HKLM\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\RunOnce"},
    {"type": "HKLM_Run", "file": "HKLM_Run",
     "key": "HKLM\\Software\\Microsoft\\Windows\\CurrentVersion\\Run"},
    {"type": "HKLM_Run_32", "file": "HKLM_Run_32",
     "key": "HKLM\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Run"},
    {"type": "HKCU_Run", "file": "HKCU_Run",
     "key": "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run"},
    {"type": "HKCU_Run_32", "file": "HKCU_Run_32",
     "key": "HKCU\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Run"},
    {"type": "HKCU_RunOnce", "file": "HKCU_RunOnce",
     "key": "HKCU\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\RunOnce"},
    {"type": "HKCU_RunOnce_32", "file": "HKCU_RunOnce_32",
     "key": "HKCU\\SOFTWARE\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\RunOnce"},
]

# CSV 英文表头（10 列，顺序即列序；@sha1 仅 JSON 侧车不在此列）
CSV_HEADER = "name,type,command_type,path,exists,version,company,description,sha1,source"

# ── 命令类型分类（纯逻辑，tests/selftest.star 直测）────────────────────────
# classify_command_type(path, args) -> (command_type, effective_path, effective_args)
# 按扩展名分类；rundll32/regsvr32 + 参数含 .dll/.ocx 负载 → 类型 dll，路径替换为负载
# （采集真正被加载的持久化负载，而非加载器）。
def classify_command_type(path, args):
    if path == "":
        return ("unknown", "", args)
    seg = path.split("\\")[-1]
    base = seg.split(".", 1)[0].lower()
    ext = ""
    if "." in seg:
        ext = "." + seg.split(".", 1)[1].lower()
 # dll 负载检测：执行体是 rundll32/regsvr32 且参数里有 dll/ocx 路径
    if (base == "rundll32" or base == "regsvr32") and args != "":
        dll = _find_dll_in_args(args)
        if dll != "":
            return ("dll", dll, args)
    if ext == ".exe":
        return ("exe", path, args)
    if ext == ".dll" or ext == ".ocx":
        return ("dll", path, args)
    if ext == ".bat":
        return ("bat", path, args)
    if ext == ".cmd":
        return ("cmd", path, args)
    if ext == ".scr":
        return ("scr", path, args)
    if ext == ".url":
        return ("url", path, args)
    if ext == ".vbs" or ext == ".ps1" or ext == ".js":
        return ("script", path, args)
    return ("unknown", path, args)

def _find_dll_in_args(args):
 # 参数里取第一个以 \ 开头、逗号前缀以 .dll/.ocx 结尾的 token（rundll32 的
 # `C:\x.dll,Entry` / regsvr32 的 `/s C:\x.dll` 两种形态）。
    for tok in args.split():
        cand = tok.split(",", 1)[0]
        low = cand.lower()
        if low.endswith(".dll") or low.endswith(".ocx"):
            return cand
    return ""

# ── Userinit 拆分（纯逻辑）────────────────────────────────────────────────
# parse_userinit(value) -> list[命令段]：逗号 split、去空白、跳空段。
def parse_userinit(value):
    segs = []
    for s in value.split(","):
        s = s.strip()
        if s != "":
            segs.append(s)
    return segs

# ── 启动目录候选表（纯逻辑）───────────────────────────────────────────────
# startup_dir_candidates() -> list[(type, env_path)]：Vista+ 英文路径 + XP 中文「启动」/
# 英文 Startup 各一套。采集时逐个 env 展开 + fs.list 探测取存在的（XP 无 ProgramData →
# %ProgramData% 展开后原样、list 失败即跳过；Vista+ 下 XP 路径不存在自然跳过）。
def startup_dir_candidates():
    return [
        ("StartupFolder_User",
         "%APPDATA%\\Microsoft\\Windows\\Start Menu\\Programs\\Startup"),
        ("StartupFolder_User",
         "%USERPROFILE%\\Start Menu\\Programs\\Startup"),
        ("StartupFolder_User",
         "%USERPROFILE%\\「开始」菜单\\程序\\启动"),
        ("StartupFolder_Common",
         "%ProgramData%\\Microsoft\\Windows\\Start Menu\\Programs\\Startup"),
        ("StartupFolder_Common",
         "%ALLUSERSPROFILE%\\Start Menu\\Programs\\Startup"),
        ("StartupFolder_Common",
         "%ALLUSERSPROFILE%\\「开始」菜单\\程序\\启动"),
    ]

# ── 采集管线 ───────────────────────────────────────────────────────────────

# _file_row(path) -> (exists, version, company, description, sha1, @sha1)
# 文件缺失/错误 → (False, "", "", "", "", "")（行保留、详细四列留空，审计看得到登记）。
def _file_row(path):
    if path == "":
        return (False, "", "", "", "", "")
    info = file.info(path = path, sha1 = True).unwrap_or(None)
    if info == None or len(info) == 0:
        return (False, "", "", "", "", "")
    f = info[0]
    if not f.get("exists"):
        return (False, "", "", "", "", "")
    return (True, f.get("version", ""), f.get("company", ""),
            f.get("description", ""), f.get("sha1", ""), f.get("@sha1", ""))

# _make_row(stype, name, image, args, source) -> dict（CSV 10 字段 + @sha1 侧车键）
def _make_row(stype, name, image, args, source):
    exp = windows.expand(str = image).unwrap_or(image) if image != "" else ""
    ctype, eff, _ = classify_command_type(exp, args)
    exists, version, company, description, sha1, sha1short = _file_row(eff)
    return {
        "name": name,
        "type": stype,
        "command_type": ctype,
        "path": eff,
        "exists": exists,
        "version": version,
        "company": company,
        "description": description,
        "sha1": sha1,
        "@sha1": sha1short,
        "source": source,
    }

# _collect_registry(entry)：Run 族键，reg.query(wrap=True) → 一名一值逐条
def _collect_registry(entry):
    rows = []
    items = reg.query(key = entry["key"], wrap = True).unwrap_or([])
    for item in items:
        rows.append(_make_row(entry["type"], item.get("name", ""),
                              item.get("image_path", ""), item.get("arguments", ""),
                              entry["key"]))
    return rows

# _collect_userinit(entry)：Winlogon\Userinit 单值逗号拆段，每段一行
def _collect_userinit(entry):
    rows = []
    val = reg.query(key = entry["key"], value = "Userinit").unwrap_or("")
    segs = parse_userinit(val) if val != "" and val != "(empty)" else []
    for i in range(len(segs)):
        name = "Userinit" if i == 0 else "Userinit_" + str(i + 1)
        img, args = util.parse_launch(segs[i])
        rows.append(_make_row(entry["type"], name, img, args, entry["key"]))
    return rows

# _folder_row(stype, filepath)：启动目录单文件。.lnk → file.link_target 解析目标；
# 解析失败/非 .lnk → 文件本身。来源列 = 文件完整路径（可对账 startup_links/）。
def _folder_row(stype, p):
    name = p.split("\\")[-1]
    if name.lower().endswith(".lnk"):
        target = file.link_target(path = p).unwrap_or("")
        if target != "":
            return _make_row(stype, name, target, "", p)
        return _make_row(stype, name, p, "", p)   # 解析失败 → 保留 .lnk 本身
    return _make_row(stype, name, p, "", p)        # 直放 .exe/.bat → 本体即启动项

# _is_startup_noise(name)：文件夹元数据/缩略图缓存——Windows 不自动启动，非启动项，跳过
def _is_startup_noise(name):
    low = name.lower()
    return low == "desktop.ini" or low == "thumbs.db"

def _collect_folder_rows(stype, dirpath):
    rows = []
    files = fs.find(root = dirpath, pattern = "*").unwrap_or("")
    for line in files.split("\n"):
        p = line.strip()
        if p == "":
            continue
        if _is_startup_noise(p.split("\\")[-1]):
            continue
        rows.append(_folder_row(stype, p))
    return rows

# _resolve_startup_dirs() -> list[(stype, 展开后目录)]：env 展开 + fs.list 存在性探测，
# 取存在的候选；大小写不敏感去重（Vista+ 与 XP 路径在各自系统上互斥，去重是安全网）。
def _resolve_startup_dirs():
    dirs = []
    seen = {}
    for (stype, env_path) in startup_dir_candidates():
        p = windows.expand(str = env_path).unwrap_or(env_path)
        entries = fs.list(path = p).unwrap_or(None)
        if entries == None:
            continue
        key = p.lower()
        if key in seen:
            continue
        seen[key] = True
        dirs.append((stype, p))
    return dirs

# _copy_startup_links(ctx, dirs)：启动目录原件 → startup_links/User|Common/
# （//lib/file/copy 单入口：vss 会话默认 + 缓存穿线——此前裸 copy_dir 不穿 cache，
# 锁定 .lnk 漏拷不进 copy_uncopied.json 审计的盲区由此闭合）。
# 返回合并成员清单（[path, size] 相对 workdir），供 report.source(files=...) 登记文件夹源。
def _copy_startup_links(ctx, dirs):
    files = []
    if len(dirs) == 0:
        return files
    workdir = ctx.workdir()
    fs.mkdir(path.join(workdir, "startup_links"))
    for (stype, dirpath) in dirs:
        sub = "User" if stype == "StartupFolder_User" else "Common"
        files += copy(ctx, dirpath, path.join(workdir, "startup_links", sub))
    return files

# _assert_outputs(workdir, rows)：输出契约断言（留 product：运行时检查落盘，防静默回归）
# CSV 表头 / JSON 侧车行数收敛到 //lib/out/contract.star；启动目录元数据 + 稳定键
# .reg 是 startup_items 专属，留本产品。
def _assert_outputs(workdir, rows):
    assert_csv_header(workdir, "startup_items", CSV_HEADER)
    j = assert_sidecar_rows(workdir, "startup_items", rows)
 # 启动目录元数据（desktop.ini/thumbs.db）不应作为启动项
    for row in j:
        log.assert(not _is_startup_noise(row.get("name", "")),
            {"zh": "启动项不应含文件夹元数据文件", "en": "startup rows exclude folder metadata files"})
 # 稳定键的证据 .reg（HKLM_Run / Winlogon 任何 Windows 必有）
    for f in ("HKLM_Run.reg", "Winlogon.reg"):
        info = file.info(path = path.join(workdir, "reg", f)).unwrap_or([{}])[0]
        log.assert(info.get("exists"),
            {"zh": "证据 .reg 应已导出（缺: " + f + "）", "en": "evidence .reg exported: " + f})

# collect_rows() -> list[行 dict]：纯行采集（无 ctx、无文件写、无 @lib 依赖）。
# cli 复用入口（winir-toolbox startup list）：`load("//action/startup_items/product.star", "collect_rows")`。
# 只依赖 SetRun 能力原语（reg/fs/file/windows.expand/file.link_target）——stdout 渲染不落证据文件。
def collect_rows():
    rows = []
    for entry in REG_SOURCES:
        if entry["type"] == "Winlogon_Userinit":
            rows.extend(_collect_userinit(entry))
        else:
            rows.extend(_collect_registry(entry))
    for (stype, dirpath) in _resolve_startup_dirs():
        rows.extend(_collect_folder_rows(stype, dirpath))
    return rows

# startup_items(ctx) -> sources：全量采集（engage 侧证据文件；product 即此）
def startup_items(ctx):
    workdir = ctx.workdir()
    sources = []
    dirs = _resolve_startup_dirs()

 # 1. 注册表证据导出（13 键；缺失键 reg_export 预检 info 跳过）
    fs.mkdir(path.join(workdir, "reg"))
    for entry in REG_SOURCES:
        sources += reg_export(ctx, entry["key"], label = entry["type"] + "（注册表证据）",
                              output = path.join("reg", entry["file"] + ".reg"))

 # 2-3. 行采集（cli 同源 collect_rows）
    rows = collect_rows()

 # 4. 关键段：CSV + JSON 侧车（核心产出失败 → abort 中止，不产残缺报告）
    step.run("启动项采集（startup_items.csv）",
             lambda: write_sidecar(workdir, "startup_items", rows, CSV_HEADER),
             on_error = "abort")
    sources.append(report.source("startup-items", "startup_items.csv", "启动项列表"))
    sources.append(report.source("startup-items", "startup_items.json", "启动项清单（@sha1 侧车）"))

 # 5. 启动目录原件复制（证据）——文件夹源登记成员清单（copy-view），不按目录扩展名降级
    link_files = _copy_startup_links(ctx, dirs)
    if len(link_files) > 0:
        sources.append(report.source("startup-links", "startup_links", "启动目录原件",
                                     render = "copy-view", files = link_files))

 # 6. 输出契约断言
    _assert_outputs(workdir, rows)
    return sources

# product(ctx)：@lib:run 入口（main.star 仅 CFG + run(CFG, product)）
def product(ctx):
    return startup_items(ctx)

# ── 会话配置单源（CFG 同址）：单场入口 load 本表（无复合计划消费方，同址统一
# product.star 导出形状 = {CFG, product}）──
CFG = {"name": "startup_items", "kind": "system", "admin": False, "remove_dir": False}

# 写入面声明（会话写入面契约）：reg/ 证据 + startup_links/ 原件 + 根层 CSV/JSON
WRITES = [{"dir": "reg/", "mode": "exclusive"},
          {"dir": "startup_links/", "mode": "exclusive"},
          {"dir": "startup_items.csv", "mode": "exclusive"},
          {"dir": "startup_items.json", "mode": "exclusive"}]
