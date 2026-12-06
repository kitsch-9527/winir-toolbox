# starlark/lib/sec.star
# Security / privilege check module
#
# 直接暴露 Go predeclared 原语 sec_elevation（去透传）。
# 纯计算模块：不包 Result（与 util/sec/sysdetect/outdir 一致），返回普通值。
# 错误直接抛，由调用点 err.safe / unwrap 决定处理。
#
# Usage:
# load("@std:sec", "sec")
# is_admin = sec.elevation()

sec = struct(
    elevation = sec_elevation,
)
