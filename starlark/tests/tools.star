# starlark/tests/tools.star
# @std 工具模块原生测试（纯逻辑，无系统交互）
# 运行：toolbox-engage collect starlark/tests/tools.star（或经 go test 的 TestStdlibSelfTest）

load("@std:log", "log")
load("@std:util", "util")

# ── util.time_format ─────────────────────────────────────
year = util.time_format("2006")
log.assert(type(year) == "string" and len(year) == 4,
    {"zh": "time_format 年份应为 4 位数字", "en": "time_format year should be 4 digits"})

full = util.time_format("2006-01-02T15:04:05")
log.assert(type(full) == "string" and len(full) == 19,
    {"zh": "完整时间戳应为 19 字符", "en": "full timestamp should be 19 chars"})

# ── util.re_match ────────────────────────────────────────
log.assert(util.re_match("^A.*", "Alice"),
    {"zh": "re_match ^A.* 应匹配 Alice", "en": "re_match ^A.* should match Alice"})
log.assert(not util.re_match("^B.*", "Alice"),
    {"zh": "re_match ^B.* 不应匹配 Alice", "en": "re_match ^B.* should not match Alice"})
log.assert(util.re_match("[0-9]+", "abc123def"),
    {"zh": "re_match [0-9]+ 应匹配数字", "en": "re_match [0-9]+ should match digits"})

# ── util.ticks（单调毫秒，duration 计时基础）─────────────
t1 = util.ticks()
t2 = util.ticks()
log.assert(type(t1) == "int" and type(t2) == "int",
    {"zh": "ticks 应返回整数", "en": "ticks should return int"})
log.assert(t2 >= t1,
    {"zh": "ticks 应单调不降", "en": "ticks should be monotonic"})

# ── log.write / log.assert（本脚本自身即验证）───────────
log.write("info", {"zh": "tools 模块测试通过", "en": "tools module tests passed"})

loaded_tools = True  # run_all 聚合导入锚点（官方库 ）
