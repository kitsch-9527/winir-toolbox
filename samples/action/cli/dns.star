# samples/action/cli/dns.star —— DNS 域命令
# 域模块形态：末尾导出 dns_cmds = struct(register = register)。
# dns.cache 经 @std:dns 模块暴露（项目模块受限谓词不能裸调 dns_cache）。

load("@std:cli", "cli")
load("@std:dns", "dns")
load("@std:out", "out")

def _cache(ctx):
 # DNS 缓存读取失败必须显式报错（不能 unwrap_or([]) 静默空输出 + exit 0——
 # 与原 CLI「获取DNS缓存失败: ...」一致；显式优于隐式）。
    data = dns.cache().unwrap()
    out.table(data)

def register(root):
    dns_cmd = cli.command("dns", short = "DNS 操作")

    cli.add_command(dns_cmd, "cache", short = "DNS 缓存条目", handler = _cache)

    cli.add(root, dns_cmd)

dns_cmds = struct(register = register)
