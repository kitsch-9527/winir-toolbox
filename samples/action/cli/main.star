# samples/action/cli/main.star —— winir-toolbox 命令树总装
# root + 全局 persistent flag（encoding/debug）+ 9 域 register 组装 + _entry() 分支：
# argv 非空 → cli.execute（显式 CLI；encoding/debug 从 argv 预解析后透传）
# argv 空 → cli.repl（右键自动运行：帮助 → 交互 → exit）
#
# Run (dev):
# toolbox-run run samples/action/cli/main.star -- fs list C:\
# toolbox-run run samples/action/cli/main.star -- dns cache
# toolbox-run run samples/action/cli/main.star -- os info
# 打包：samples/scripts/compile.ps1（cli 目录工程按入口目录名自动只产 out/cli/cli.tbp）

load("@std:cli", "cli")
load("@std:out", "out")
load("@std:util", "util")
load("//action/cli/fs.star", "fs_cmds")
load("//action/cli/ps.star", "ps_cmds")
load("//action/cli/net.star", "net_cmds")
load("//action/cli/svc.star", "svc_cmds")
load("//action/cli/dns.star", "dns_cmds")
load("//action/cli/os.star", "os_cmds")
load("//action/cli/sys.star", "sys_cmds")
load("//action/cli/util.star", "util_cmds")
load("//action/cli/startup.star", "startup_cmds")

root = cli.command("winir-toolbox", short = "winir-toolbox 执行器")
cli.flag(root, "encoding", type = "string", default = "utf8", desc = "输出字符集", persistent = True)
cli.flag(root, "debug", type = "bool", default = False, desc = "权限升级", persistent = True)

def _version(ctx):
 # root 级 version（REPL 空 argv 喂 version 的交互入口；对齐原命令树 root version）
    out.table(util.version())

cli.add_command(root, "version", short = "显示版本信息", handler = _version)

fs_cmds.register(root)
ps_cmds.register(root)
net_cmds.register(root)
svc_cmds.register(root)
dns_cmds.register(root)
os_cmds.register(root)
sys_cmds.register(root)
util_cmds.register(root)
startup_cmds.register(root)

def _entry():
    if len(argv) > 0:
        cli.execute(root, argv,
                    encoding = cli.env(root, "encoding", argv),
                    debug     = cli.env(root, "debug", argv))
    else:
        cli.repl(root)

_entry()
