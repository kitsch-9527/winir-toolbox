# samples/_system.star
# 采集器验证夹具（下划线前缀 = 非交付，compile.ps1 不打包 .tbp）：system.info() + sysdetect.admin()
# 样板：step.run / err.safe / sysdetect / outdir / out.*
# 注意：system.info() 返回 dict 的 key 为 snake_case（如 computer_name），
# 非 camelCase（ComputerName）——1b.1 修正的预存 bug。
#
# Run:
# toolbox-engage collect --engine starlark samples/_system.star

load("@std:system", "system")
load("@std:log", "log")
load("@std:out", "out")
load("@std:step", "step")
load("@std:err", "err")
load("@std:sysdetect", "sysdetect")
load("@std:outdir", "outdir")
load("@std:path", "path")
load("@std:errors", "errors")

def main():
    log.write("info", {"zh": "开始采集器验证", "en": "Starting collector verification"})

 # ── system.info() ────────────────────────────────────
    ok, sysinfo = step.run("采集系统信息（system.info）", lambda: system.info().unwrap())
    if not ok:
 # demo playbook：不猜语义分类，KISS 用 OPAQUE_ERROR
        errors.fail("OPAQUE_ERROR", msg = "system.info 采集失败: " + str(sysinfo))

    hostname   = sysinfo.get("computer_name", "")
    os_name    = sysinfo.get("os_name", "")
    os_version = sysinfo.get("os_version", "")

    log.write("info", {"zh": "主机名: " + hostname, "en": "Hostname: " + hostname})
    log.write("info", {"zh": "操作系统: " + os_name, "en": "OS: " + os_name})
    log.write("info", {"zh": "版本: " + os_version, "en": "Version: " + os_version})

    log.assert(len(hostname) > 0, {"zh": "主机名不应为空", "en": "Hostname should not be empty"})
    log.assert(len(os_name) > 0, {"zh": "操作系统名不应为空", "en": "OS name should not be empty"})

 # 多格式输出（csv/json/text）保留，用 out.*；输出根走 outdir
    out_root = outdir.create("system")
    sys_rows = [{"computer_name": hostname,
                 "os_name": os_name,
                 "os_version": os_version}]

    out.csv(sys_rows, path = path.join(out_root, "test_system.csv"), bom = True,
        headers = {"zh": "computer_name,os_name,os_version", "en": "computer_name,os_name,os_version"})
    out.json(sys_rows, path = path.join(out_root, "test_system.json"), indent = 2)
    out.text(sys_rows, path = path.join(out_root, "test_system.txt"))

    log.write("info", {"zh": "system.info 采集完成", "en": "system.info collected"})

 # ── 权限检查（sysdetect.admin，收编 sec.elevation 手搓）──
    ok2, admin = step.run("权限检查（sysdetect.admin）", lambda: err.safe(sysdetect.admin).unwrap())
    if not ok2:
 # demo playbook：不猜语义分类，KISS 用 OPAQUE_ERROR
        errors.fail("OPAQUE_ERROR", msg = "权限检查失败: " + str(admin))
    log.write("info", {"zh": "管理员权限: " + str(admin), "en": "Admin elevation: " + str(admin)})
    log.assert(type(admin) == "bool", {"zh": "elevation 应返回 bool", "en": "elevation should return bool"})

 # ── 汇总输出 ────────────────────────────────────────
    full_data = [
        {"key": "computer_name", "value": hostname, "source": "system.info"},
        {"key": "os_name", "value": os_name, "source": "system.info"},
        {"key": "os_version", "value": os_version, "source": "system.info"},
        {"key": "admin_elevation", "value": str(admin), "source": "sysdetect.admin"},
    ]

    out.csv(full_data, path = path.join(out_root, "test_system_full.csv"), bom = True,
        headers = {"zh": "key,value,source", "en": "key,value,source"})
    out.json(full_data, path = path.join(out_root, "test_system_full.json"), indent = 2)
    out.text(full_data, path = path.join(out_root, "test_system_full.txt"))

    log.write("info", {"zh": "▸ _system.star 全部采集完成", "en": "▸ _system.star all collection done"})

main()
