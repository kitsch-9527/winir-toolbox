# starlark/lib/os.star
# Operating system information module
#
# 去透传层：os_info/os_memory 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:os", "os")
# info = os.info().unwrap_or({})
# mem = os.memory().unwrap_or({})

load("@std:err", "err")

os = struct(
    info   = err.wrap(os_info),
    memory = err.wrap(os_memory),
)
