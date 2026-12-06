# starlark/lib/driver.star
# Driver operations module
#
# 去透传层：driver_list 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:driver", "driver")
# drivers = driver.list().unwrap_or([])

load("@std:err", "err")

driver = struct(
    list = err.wrap(driver_list),
)
