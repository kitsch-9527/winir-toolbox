# starlark/tools/util.star
# General utility functions module
#
# 直接暴露 Go predeclared 原语（去透传）。
# 错误直接抛，由调用点 err.safe / unwrap 决定处理。
#
# Usage:
# load("@std:util", "util")
# ts = util.time_format("20060102_150405")
# matched = util.re_match("^evil", name)

def _ts():
 # 可读时间戳预设（官方库 util.ts）：2006-01-02 15:04:05（对齐 product._ts）。
    return time_format("2006-01-02 15:04:05")

def _ts_compact():
 # compact 时间戳预设（官方库 util.ts_compact）：200601021504（对齐 variables datetime）。
    return time_format("200601021504")

# parse_launch(s) -> (image_path, args)：引号感知的命令行拆分（纯函数，决策）。
# 对齐 Go parseLaunchString 语义（internal/capabilities/registry/query.go）；services 与
# startup_items 原产品内逐字复制收敛于此（行为语义不变，仅换归属）。
def _parse_launch(s):
    s = s.strip()
    if s == "":
        return ("", "")
    if s[0] == "\"":
        end = s[1:].find("\"")
        if end >= 0:
            return (s[1:1 + end], s[1 + end + 1:].strip())
        return (s[1:], "")
    if " " in s:
        parts = s.split(" ", 1)
        return (parts[0], parts[1].strip())
    return (s, "")

util = struct(
    time_format = time_format,
    re_match    = re_match,
    ticks       = ticks,     # 单调毫秒计数（duration 计时基础）
    exe_dir     = exe_dir,
    version     = version,   # T-B1a：版本信息（toolbox-run util.star version handler）
    ts          = _ts,
    ts_compact  = _ts_compact,
    parse_launch = _parse_launch,
)
