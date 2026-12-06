# starlark/tests/cli.star —— @std:cli selftest（纯计算命令试点）
# 覆盖：command/arg/flag/handler/execute 全链 + ctx.arg/ctx.flag + 返回值。
# 每个 execute 后句柄表清空，故用两个独立命令树分别测默认值与 flag 覆盖。
# 运行：toolbox-engage collect starlark/tests/cli.star
load("@std:cli", "cli")
load("@std:log", "log")

def _greet(ctx):
    return "hello " + ctx.arg("name") + ctx.flag("punct")

# ── 树 1：默认 flag 值 ──────────────────────────────────────
g1 = cli.command("greet", short = "greet command")
cli.arg(g1, "name", required = True)
cli.flag(g1, "punct", default = "!")
cli.handler(g1, _greet)
got1 = cli.execute(g1, ["world"])
log.assert(got1 == "hello world!",
    {"zh": "cli.execute 返回 handler 结果 + flag 默认值", "en": "cli.execute returns handler result + flag default"})

# ── 树 2：flag 覆盖 + 帮助描述 ──────────────────────────────
g2 = cli.command("greet2", short = "greet 2")
cli.arg(g2, "name", required = True)
cli.flag(g2, "punct", default = "!", desc = "punctuation")
cli.handler(g2, _greet)
got2 = cli.execute(g2, ["moon", "--punct", "?"])
log.assert(got2 == "hello moon?",
    {"zh": "cli.flag --punct 覆盖默认值", "en": "cli.flag --punct overrides default"})

# ── 树 3：两级嵌套（父命令 + 子命令分派）──────────────────
app = cli.command("app", short = "app root")
sub = cli.command("hello", short = "hello sub")
cli.arg(sub, "name", required = True)
cli.flag(sub, "punct", default = "!")
cli.handler(sub, _greet)
cli.add(app, sub)
got3 = cli.execute(app, ["hello", "nested"])
log.assert(got3 == "hello nested!",
    {"zh": "两级嵌套命令分派（app hello）", "en": "two-level command dispatch (app hello)"})

# ── 树 4：cli.env 读取 flag 值（默认回退 / 命中 / -- 尾参段跳过）───────────
# 模拟 main.star 透传全 argv：cli.execute(root, argv, encoding=..., debug=...)
# 之前用 cli.env 从 argv 提取全局 flag（encoding/debug 是 root persistent flag）。
e4 = cli.command("envtool", short = "env tool")
cli.flag(e4, "encoding", default = "utf8", persistent = True)
cli.flag(e4, "debug", type = "bool", default = False)
log.assert(cli.env(e4, "encoding", ["fs", "list"]) == "utf8",
    {"zh": "cli.env 未命中返回默认值", "en": "cli.env returns default when flag absent"})
log.assert(cli.env(e4, "encoding", ["fs", "--encoding=gbk"]) == "gbk",
    {"zh": "cli.env 命中 --name=value 形式", "en": "cli.env matches --name=value"})
log.assert(cli.env(e4, "encoding", ["fs", "--", "--encoding", "gbk"]) == "utf8",
    {"zh": "cli.env 在 -- 尾参段跳过", "en": "cli.env skips tail args after --"})
log.assert(cli.env(e4, "debug", ["fs", "--debug"]) == True,
    {"zh": "cli.env bool 裸 --name → True", "en": "cli.env bool bare --name → True"})

log.write("info", {"zh": "cli selftest 通过（command/arg/flag/handler/execute + 嵌套分派 + cli.env）",
                   "en": "cli selftest passed (command/arg/flag/handler/execute + nested dispatch + cli.env)"})

loaded_cli = True  # run_all 聚合导入锚点（官方库 ）
