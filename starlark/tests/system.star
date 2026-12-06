# starlark/tests/system.star
# @std 系统/权限/路径模块原生测试（只读）
# 运行：toolbox-engage collect starlark/tests/system.star

load("@std:log", "log")
load("@std:system", "system")
load("@std:sec", "sec")
load("@std:windows", "windows")

# ── system.info / system.hardware ────────────────────────
info = system.info().unwrap_or(None)
log.assert(info != None,
    {"zh": "system.info 不应为 None", "en": "system.info should not be None"})

hw = system.hardware().unwrap_or(None)
log.assert(hw != None,
    {"zh": "system.hardware 不应为 None", "en": "system.hardware should not be None"})

# ── sec.elevation ────────────────────────────────────────
elev = sec.elevation()
log.assert(type(elev) == "bool",
    {"zh": "sec.elevation 应为 bool", "en": "sec.elevation should be bool"})

# ── windows.path（v3 模块返回 Result）──────────────────
wp = windows.path("Desktop").unwrap_or("")
log.assert(type(wp) == "string" and len(wp) > 0,
    {"zh": "windows.path(Desktop) 应返回非空路径", "en": "windows.path(Desktop) should return non-empty path"})

log.write("info", {"zh": "system 模块测试通过", "en": "system module tests passed"})

loaded_system = True  # run_all 聚合导入锚点（官方库 ）
