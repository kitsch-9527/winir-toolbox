# starlark/tests/reg.star —— reg.filename 键→安全文件名测试（官方库 ）
# 覆盖：HKLM\ 根前缀保底 / 反斜杠转下划线 / 点转下划线 / 边界（无 HKLM\ 前缀）。
# 运行：toolbox-engage collect starlark/tests/reg.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@std:reg", "reg")

# ── 常规：HKLM\ 前缀 + 反斜杠/点变换 ──
def _filename():
    test({"zh": "HKLM\\SOFTWARE\\X → HKLM_SOFTWARE_X", "en": "HKLM\\SOFTWARE\\X -> HKLM_SOFTWARE_X"}, lambda: _fn_hklm())
    test({"zh": "反斜杠与点均转下划线", "en": "backslash and dot become underscore"}, lambda: _fn_dot())
    test({"zh": "无 HKLM\\ 前缀 → 边界仍变换（HKCU）", "en": "no HKLM prefix -> HKCU still transforms"}, lambda: _fn_hkcu())

def _fn_hklm():
    expect(reg.filename("HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Uninstall")).toBe(
        "HKLM_SOFTWARE_Microsoft_Windows_CurrentVersion_Uninstall")

def _fn_dot():
    expect(reg.filename("HKLM\\SOFTWARE\\Microsoft.Windows\\CurrentVersion")).toBe(
        "HKLM_SOFTWARE_Microsoft_Windows_CurrentVersion")

def _fn_hkcu():
    expect(reg.filename("HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall")).toBe(
        "HKCU_Software_Microsoft_Windows_CurrentVersion_Uninstall")

describe("reg.filename", _filename)

# ── key_exists（存在性预检原语：software_list/reg_export 收敛；触真实注册表）──
def _key_exists():
    test({"zh": "key_exists 存在的键 → True", "en": "key_exists existing key -> True"},
         lambda: _ke_true())
    test({"zh": "key_exists 缺失键 → False", "en": "key_exists missing key -> False"},
         lambda: _ke_false())

def _ke_true():
    expect(reg.key_exists("HKLM\\SOFTWARE\\Microsoft")).toBe(True)

def _ke_false():
    expect(reg.key_exists("HKLM\\SOFTWARE\\NoSuchKey_zzz_0x7f")).toBe(False)

describe("reg.key_exists", _key_exists)

suite.run()

loaded_reg = True  # run_all 聚合导入锚点（官方库 ）
