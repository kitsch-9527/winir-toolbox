# starlark/tests/windows.star —— @std:windows program_data / sysroot selftest
# 运行：toolbox-engage collect starlark/tests/windows.star
load("@std:log", "log")
load("@std:windows", "windows")
load("@std:test", "test", "describe", "expect", "suite")

# program_data：KnownFolder 成功取真值，失败回退 XP 路径；恒返回非空 string
# 方言禁顶层 if（TopLevelControl 未开），期望值收进函数计算。
def _expected():
    r = windows.path("ProgramData")
    if r.ok:
        return r.val
    return "C:\\Documents and Settings\\All Users\\Application Data"

exp = _expected()
log.assert(windows.program_data() == exp and type(windows.program_data()) == "string",
    {"zh": "program_data 应返回 KnownFolder 值或 XP 回退", "en": "program_data returns KnownFolder or XP fallback"})
log.assert(len(windows.program_data()) > 0,
    {"zh": "program_data 应非空", "en": "program_data non-empty"})

# ── windows.sysroot：SystemRoot（官方库 ，对齐 product._sysroot）──
# 确定性：期望值 = KnownFolder "Windows" 成功值或 XP 回退 C:\Windows（镜像 program_data 模式）。
def _sysroot():
    test({"zh": "sysroot 返回 KnownFolder 值或 XP 回退（非空）", "en": "sysroot returns KnownFolder or XP fallback (non-empty)"},
         lambda: _sysroot_check())

def _sysroot_expected():
    r = windows.path("Windows")
    if r.ok:
        return r.val
    return "C:\\Windows"

def _sysroot_check():
    exp2 = _sysroot_expected()
    expect(windows.sysroot() == exp2).toBe(True)
    expect(type(windows.sysroot())).toBe("string")
    expect(len(windows.sysroot()) > 0).toBe(True)

describe("windows.sysroot", _sysroot)

suite.run()

log.write("info", {"zh": "windows 模块测试通过（program_data + sysroot）", "en": "windows module test passed (program_data + sysroot)"})

loaded_windows = True  # run_all 聚合导入锚点（官方库 ）
