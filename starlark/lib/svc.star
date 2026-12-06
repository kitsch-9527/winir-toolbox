# starlark/lib/svc.star
# Service operations module
#
# 去透传层：svc_list 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:svc", "svc")
# services = svc.list().unwrap_or([])

load("@std:err", "err")

svc = struct(
    list = err.wrap(svc_list),
)
