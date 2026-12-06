# starlark/lib/dns.star
# DNS cache module
#
# 去透传层：dns_cache 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:dns", "dns")
# entries = dns.cache().unwrap_or([])

load("@std:err", "err")

dns = struct(
    cache = err.wrap(dns_cache),
)
