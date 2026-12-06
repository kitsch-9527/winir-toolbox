# starlark/lib/zip.star
# ZIP compression module
#
# 去透传层：zip_pack 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# password 默认由 builtin 处理。调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:zip", "zip")
# zip.pack(source = "C:\\data", target = "C:\\data.zip").unwrap()

load("@std:err", "err")

zip = struct(
    pack = err.wrap(zip_pack),
)
