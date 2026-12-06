# samples/action/cli/startup.star —— 启动项域命令（复用 //action/startup_items/product.star）
# 形态：winir-toolbox startup [--format table|csv|json]（默认动作=直接列出）/ startup list [--format ...]。
# 纯 stdout 渲染（SetRun：out.table/csv_stdout/json_stdout）——行采集与 engage 侧同源
# （collect_rows()），证据文件采集走 `toolbox-engage collect startup_items`（SetEngage）。
# REPL 友好：`winir-toolbox startup` 裸命令即有默认动作（列出），右键/交互无需敲 list。
#
# Run (dev):
# toolbox-run run samples/action/cli/main.star -- startup
# toolbox-run run samples/action/cli/main.star -- startup list --format csv

load("@std:cli", "cli")
load("@std:out", "out")
load("//action/startup_items/product.star", "collect_rows", "CSV_HEADER")

def _startup_list(ctx):
    rows = collect_rows()
    fmt = ctx.flag("format")
    if fmt == "csv":
        out.csv_stdout(rows, headers = {"zh": CSV_HEADER, "en": CSV_HEADER})
    elif fmt == "json":
        out.json_stdout(rows)
    else:
        out.table(rows)

def register(root):
    startup_cmd = cli.command("startup", short = "启动项管理")
    cli.flag(startup_cmd, "format", type = "string", default = "table",
             desc = "输出格式 table/csv/json")
    cli.handler(startup_cmd, _startup_list)   # 默认动作：裸 `winir-toolbox startup` 直接列出
    cli.add_command(startup_cmd, "list", short = "列出全部启动项",
        flags = [{"name": "format", "default": "table", "desc": "输出格式 table/csv/json"}],
        handler = _startup_list)
    cli.add(root, startup_cmd)

startup_cmds = struct(register = register)
