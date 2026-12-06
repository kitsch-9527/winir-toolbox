# samples/action/cli/svc.star —— 服务域命令（复用 //action/services/product.star）
# 形态：winir-toolbox svc [--format table|csv|json]（默认动作=直接列出）/ svc list [--format ...]。
# 纯 stdout 渲染（SetRun：out.table/csv_stdout/json_stdout）——行采集与 engage 侧同源
# （collect_rows()：全量注册表枚举 + svchost 模块解析 + file.info 详细列），证据文件
# 采集走 `toolbox-engage collect services`（SetEngage）。
# REPL 友好：`winir-toolbox svc` 裸命令即有默认动作（列出），右键/交互无需敲 list。
# 注：state/pid 依赖 svc.list（需提权）——非提权运行时该两列空（collect_rows 优雅降级）。
#
# Run (dev):
# toolbox-run run samples/action/cli/main.star -- svc
# toolbox-run run samples/action/cli/main.star -- svc list --format csv

load("@std:cli", "cli")
load("@std:out", "out")
load("//lib/service/inventory.star", "collect_rows", "CSV_HEADER")

def _svc_list(ctx):
    rows = collect_rows(include_drivers = ctx.flag("drivers"))
    fmt = ctx.flag("format")
    if fmt == "csv":
        out.csv_stdout(rows, headers = {"zh": CSV_HEADER, "en": CSV_HEADER})
    elif fmt == "json":
        out.json_stdout(rows)
    else:
        out.table(rows)

def register(root):
    svc_cmd = cli.command("svc", short = "服务管理")
    cli.flag(svc_cmd, "format", type = "string", default = "table",
             desc = "输出格式 table/csv/json")
    cli.flag(svc_cmd, "drivers", type = "bool", default = False,
             desc = "含驱动服务（Kernel/FileSys）")
    cli.handler(svc_cmd, _svc_list)   # 默认动作：裸 `winir-toolbox svc` 直接列出
    cli.add_command(svc_cmd, "list", short = "列出全部服务（注册表枚举 + 模块文件信息；默认不含驱动）",
        flags = [{"name": "format", "default": "table", "desc": "输出格式 table/csv/json"},
                 {"name": "drivers", "type": "bool", "default": False, "desc": "含驱动服务（Kernel/FileSys）"}],
        handler = _svc_list)
    cli.add(root, svc_cmd)

svc_cmds = struct(register = register)
