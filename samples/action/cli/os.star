# samples/action/cli/os.star —— 系统信息域命令
# 域模块形态：末尾导出 os_cmds = struct(register = register)。
# os.info/os.memory 经 @std:os 模块暴露；dict → out.table 两列（键/值）。

load("@std:cli", "cli")
load("@std:os", "os")
load("@std:out", "out")

def _info(ctx):
    data = os.info().unwrap_or({})
    out.table(data)

def _memory(ctx):
    data = os.memory().unwrap_or({})
    out.table(data)

def register(root):
    os_cmd = cli.command("os", short = "系统信息操作")

    cli.add_command(os_cmd, "info", short = "系统概览", handler = _info)
    cli.add_command(os_cmd, "memory", short = "内存信息", handler = _memory)

    cli.add(root, os_cmd)

os_cmds = struct(register = register)
