# starlark/lib/cli.star
# 薄 cobra 封装模块（@std:cli）：命令树/参数/渲染归 star，cobra 只管 flag 解析/帮助/分派。
# 6 builtin 直接暴露（去透传）；错误直接抛。
# v2（cli-render）：新增 add_command 星侧组合（command/arg/flag/handler/add 折叠成一次声明）
# 与 int_arg 助手——register() 脚手架 ~150 → ~35 行，Go builtin 零改动。
#
# Usage:
# load("@std:cli", "cli")
# root = cli.command("winir-toolbox", short = "winir-toolbox CLI")
# q = cli.command("query", short = "查询注册表键值")
# cli.arg(q, "key", required = True)
# cli.flag(q, "value", default = "")
# cli.handler(q, _query)
# cli.add(root, q)
# cli.execute(root, argv)
# # 声明式（cli-render）：
# cli.add_command(root, "query", short = "查询注册表键值",
# args = [{"name": "key", "required": True, "desc": "键路径"}],
# flags = [{"name": "value", "default": ""}],
# handler = _query)

def _add_command(parent, name, short = "", handler = None, args = None, flags = None):
 # 一次声明 = command + arg* + flag* + handler + add（cli-render register 折叠）。
    cmd = cli_command(name, short = short)
    if args != None:
        for a in args:
            cli_arg(cmd, a["name"], required = a.get("required", False), desc = a.get("desc", ""))
    if flags != None:
        for f in flags:
            kw = {"type": f.get("type", "string"), "desc": f.get("desc", "")}
            if "default" in f:
                kw["default"] = f["default"]
            if "required" in f:
                kw["required"] = f["required"]
            if "persistent" in f:
                kw["persistent"] = f["persistent"]
            cli_flag(cmd, f["name"], **kw)
    if handler != None:
        cli_handler(cmd, handler)
    cli_add(parent, cmd)
    return cmd

def _int_arg(ctx, name):
 # cli_arg 无 type 参数（ctx.arg 恒 string）→ int 助手（ps 等 pid 定位命令用）
    return int(ctx.arg(name))

cli = struct(
    command    = cli_command,
    flag       = cli_flag,
    arg        = cli_arg,
    add        = cli_add,
    handler    = cli_handler,
    execute    = cli_execute,
    env        = cli_env,   # T-B1a：从 argv 读取 flag 值（root 全局 flag 预解析）
    repl       = cli_repl,   # 交互式 REPL（右键自动运行：帮助 → 等待操作 → exit）
    add_command = _add_command,   # cli-render：声明式注册折叠
    int_arg     = _int_arg,       # cli-render：ctx.arg int 助手
)
