# starlark/lib/wmi.star
# WMI query module
#
# 去透传层：wmi_query 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:wmi", "wmi")
# result = wmi.query(query = "SELECT * FROM Win32_ComputerSystem").unwrap_or({})

load("@std:err", "err")

wmi = struct(
    query = err.wrap(wmi_query),
)
