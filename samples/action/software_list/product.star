# samples/action/software_list/product.star —— software-list 复合行动产品模块
# 契约：fragment(ctx) -> list[描述符 dict]。kind=system，pack=workdir，产品写会话根层。
# 对齐复合行动形态：入口（software-list.star，仅 CFG + run）+ 本产品模块。
# 4 reg 导出走 reg_export 预检 + CSV write_csv（//lib/out/contract.star）；输出契约断言
# （存在的键 .reg 落盘 + CSV 首行）留 product（运行时检查落盘）；report.json sources 断言
# 在 _software_list_selftest（report.json 在 product 返回后才由 run 写入，product 内不可读）。
# 断言从「4 键恒在」改为「存在的键都应导出」——32 位现场（XP+）无 WOW6432Node 视图，
# HKLM_WOW_Uninstall / HKCU_WOW_Uninstall 键缺失是正常现象，不应因此 abort。

load("//lib/registry/reg_export.star", "reg_export_many")
load("@std:reg", "reg")
load("@std:fs", "fs")
load("@std:log", "log")
load("@std:step", "step")
load("@std:file", "file")
load("@std:path", "path")
load("@std:report", "report")
load("//lib/out/contract.star", "write_csv", "assert_csv_header")

UNINSTALL_KEYS = [
    {"key": "HKLM\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
     "file": "HKLM_Uninstall"},
    {"key": "HKLM\\SOFTWARE\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
     "file": "HKLM_WOW_Uninstall"},
    {"key": "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
     "file": "HKCU_Uninstall"},
    {"key": "HKCU\\SOFTWARE\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
     "file": "HKCU_WOW_Uninstall"},
]

CSV_COLUMNS = "DisplayName,DisplayVersion,InstallDate,Publisher,UninstallString,full_path"

# ── CSV 采集 ─────────────────────────────────────────────────
def _query_rows():
    rows = []
    for entry in UNINSTALL_KEYS:
 # 存在性预检（@std:reg.key_exists，原逐字复制收敛）：键缺失是正常现象
 # （WOW6432Node/HKCU 常无），跳过而非让 registry_list_keys 硬错误 → on_error=abort 中止整场。
        if not reg.key_exists(entry["key"]):
            continue
        subkeys = reg.list_keys(key = entry["key"], wrap = True).unwrap()
        for subkey in subkeys:
            full_path = subkey["full_path"]
            reg_data = reg.query(key = full_path).inspect_err(log.write).unwrap_or({})
            display_name = reg_data.get("DisplayName", "")
            if display_name == "":
                continue
            rows.append({
                "DisplayName":     display_name,
                "DisplayVersion":  reg_data.get("DisplayVersion", ""),
                "InstallDate":     reg_data.get("InstallDate", ""),
                "Publisher":       reg_data.get("Publisher", ""),
                "UninstallString": reg_data.get("UninstallString", ""),
                "full_path":       full_path,
            })
    return sorted(rows, key = lambda r: r["DisplayName"])

def _write_csv(workdir):
    rows = _query_rows()
    write_csv(workdir, "software_list", rows, CSV_COLUMNS)
    return rows

# ── 输出契约断言（留 product：运行时检查落盘，防静默回归）──
# 期望集 = 存在性预检为真的键（键存在 → 必须导出 .reg；键缺失 → 不产生，跳过）。
# 用与 _query_rows 同一 precheck（reg.key_exists）构造期望集，保证两处语义一致。
def _assert_outputs(workdir):
    def _missing_reg():
        for entry in UNINSTALL_KEYS:
            if not reg.key_exists(entry["key"]):
                continue    # 键不存在 → 无 .reg 产出（32 位现场 WOW6432Node/HKCU 视图常缺）
            f = file.info(path = path.join(workdir, "reg", entry["file"] + ".reg")).unwrap()[0]
            if not f["exists"]:
                return entry["file"]
        return ""
    miss = _missing_reg()
    log.assert(miss == "",
        {"zh": "存在的 Uninstall 键都应导出 .reg 证据（缺: " + str(miss) + "）",
         "en": "existing Uninstall keys exported .reg evidence"})
    assert_csv_header(workdir, "software_list", CSV_COLUMNS)

# ── 产品 ──
def product(ctx):
    workdir = ctx.workdir()
    sources = []
    fs.mkdir(path.join(workdir, "reg"))
 # 1. 导出 4 个 .reg 证据（reg_export_many：label 缺省 = file 短名；键缺失 info 跳过）
    sources += reg_export_many(ctx, UNINSTALL_KEYS, "reg")
 # 2. 枚举 Uninstall 子键 + 查询每个子键字段 → CSV（关键段：核心产出失败 → abort 中止，
 # 不再 warn 继续产出无 CSV 的残缺报告；on_error=abort 采集编写库）
    step.run("已安装软件列表（software_list.csv）", lambda: _write_csv(workdir), on_error = "abort")
    sources.append(report.source("software-list", "software_list.csv", "已安装软件列表"))
 # 3. 输出契约断言（防静默回归）
    _assert_outputs(workdir)
    return sources

# ── 会话配置单源（CFG 同址）：单场入口与复合计划（triage）都 load 本表 ──
CFG = {"name": "software_list", "kind": "system", "admin": False, "remove_dir": False}

# 写入面声明（会话写入面契约）：reg/ 证据目录 + 根层 CSV（文件名粒度）
WRITES = [{"dir": "reg/", "mode": "exclusive"},
          {"dir": "software_list.csv", "mode": "exclusive"}]
