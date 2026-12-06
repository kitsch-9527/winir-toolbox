# starlark/lib/net.star
# Network operations module
#
# 去透传层：network_* 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:net", "net")
# ports = net.ports().unwrap_or([])
# interfaces = net.interface().unwrap_or([])

load("@std:err", "err")

net = struct(
    ports          = err.wrap(network_ports),
    wfp            = err.wrap(network_wfp),
    interface      = err.wrap(network_if),
    route          = err.wrap(network_route),
    adapter_detail = err.wrap(network_adapter_detail),
)
