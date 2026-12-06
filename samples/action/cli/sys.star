# samples/action/cli/sys.star —— 系统合成域命令（sec/system/drv/event）
# 轻域合成按「文件不至于一命令一个文件」的 KISS 边界。域模块形态：
# 末尾导出 sys_cmds = struct(register = register)。
# event out 用 out.json_stdout（run set 无文件输出 builtin，机器可读 stdout 是唯一出口）。

load("@std:cli", "cli")
load("@std:sec", "sec")
load("@std:system", "system")
load("@std:driver", "driver")
load("@std:event", "event")
load("@std:out", "out")

def _elevation(ctx):
 # sec.elevation 纯计算不包 Result（与 util/sec/sysdetect 一致），直接值
    out.table(sec.elevation())

def _sys_info(ctx):
    out.table(system.info().unwrap_or({}))

def _sys_hardware(ctx):
    out.table(system.hardware().unwrap_or({}))

def _drv_list(ctx):
    out.table(driver.list().unwrap_or([]))

def _event_read(ctx):
    out.table(event.read(log = ctx.arg("log")).unwrap_or([]))

def _event_out(ctx):
    out.json_stdout(event.read(log = ctx.arg("log")).unwrap_or([]))

def register(root):
    sys_cmd = cli.command("sys", short = "系统合成操作（sec/system/drv/event）")

    sec_cmd = cli.command("sec", short = "权限检查")
    cli.add_command(sec_cmd, "elevation", short = "当前进程是否提升权限", handler = _elevation)
    cli.add(sys_cmd, sec_cmd)

    system_cmd = cli.command("system", short = "系统信息")
    cli.add_command(system_cmd, "info", short = "系统概览", handler = _sys_info)
    cli.add_command(system_cmd, "hardware", short = "硬件信息", handler = _sys_hardware)
    cli.add(sys_cmd, system_cmd)

    drv_cmd = cli.command("drv", short = "驱动操作")
    cli.add_command(drv_cmd, "list", short = "驱动列表", handler = _drv_list)
    cli.add(sys_cmd, drv_cmd)

    event_cmd = cli.command("event", short = "事件日志")
    cli.add_command(event_cmd, "read", short = "读取事件日志（表格）",
        args = [{"name": "log", "required": True, "desc": "日志名（如 System）"}], handler = _event_read)
    cli.add_command(event_cmd, "out", short = "事件日志（JSON 输出到 stdout）",
        args = [{"name": "log", "required": True, "desc": "日志名（如 System）"}], handler = _event_out)
    cli.add(sys_cmd, event_cmd)

    cli.add(root, sys_cmd)

sys_cmds = struct(register = register)
