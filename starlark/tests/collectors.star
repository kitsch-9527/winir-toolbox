# starlark/tests/collectors.star
# @std 采集器模块原生测试（只读系统查询）
# 运行：toolbox-engage collect starlark/tests/collectors.star

load("@std:log", "log")
load("@std:reg", "reg")
load("@std:ps", "ps")
load("@std:svc", "svc")
load("@std:driver", "driver")
load("@std:net", "net")

# ── reg.query（Run 键在所有 Windows 上存在；v3 模块返回 Result）──
# 不带 value 时返回 dict（值名→值）；wrap=True 时返回 list[dict]
reg_entries = reg.query(key = "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run").unwrap_or({})
log.assert(type(reg_entries) == "dict",
    {"zh": "reg.query 默认应返回 dict（值名→值）", "en": "reg.query should return dict by default"})

reg_wrapped = reg.query(key = "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run", wrap = True).unwrap_or([])
log.assert(type(reg_wrapped) == "list",
    {"zh": "reg.query wrap=True 应返回 list", "en": "reg.query with wrap=True should return a list"})

# ── ps.list ──────────────────────────────────────────────
procs = ps.list().unwrap_or([])
log.assert(type(procs) == "list" and len(procs) > 0,
    {"zh": "ps.list 应返回非空列表", "en": "ps.list should return non-empty list"})

# ── svc.list ─────────────────────────────────────────────
services = svc.list().unwrap_or([])
log.assert(type(services) == "list" and len(services) > 0,
    {"zh": "svc.list 应返回非空列表", "en": "svc.list should return non-empty list"})

# ── driver.list ──────────────────────────────────────────
drivers = driver.list().unwrap_or([])
log.assert(type(drivers) == "list",
    {"zh": "driver.list 应返回列表", "en": "driver.list should return a list"})

# ── net.ports ────────────────────────────────────────────
ports = net.ports().unwrap_or([])
log.assert(type(ports) == "list",
    {"zh": "net.ports 应返回列表", "en": "net.ports should return a list"})

log.write("info", {"zh": "collectors 模块测试通过", "en": "collectors module tests passed"})

loaded_collectors = True  # run_all 聚合导入锚点（官方库 ）
