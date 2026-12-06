# starlark/lib/system.star
# System information module
#
# 注意：这里的 @std:system 是标准库 Result 包装模块；samples/lib/system.star 另有同名
# system(ctx) 采集片段，消费方按 load 路径区分，勿混为同一层。
# 去透传层：system_* 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:system", "system")
# info = system.info().unwrap_or({})
# hw = system.hardware().unwrap_or(None)

load("@std:err", "err")

system = struct(
    info     = err.wrap(system_info),
    hardware = err.wrap(system_hardware),
)
