# starlark/tests/util.star —— util.ts / util.ts_compact 时间戳预设测试（官方库 ）
# 覆盖：HR 格式 2006-01-02 15:04:05 / compact 格式 200601021504（格式串校验，确定性）。
# 运行：toolbox-engage collect starlark/tests/util.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@std:util", "util")

# ── 格式串校验（正则锁格式，不锁具体时间值）──
def _ts():
    test({"zh": "util.ts → 2006-01-02 15:04:05 格式", "en": "util.ts -> HR timestamp format"}, lambda: _ts_hr())
    test({"zh": "util.ts_compact → 200601021504 格式", "en": "util.ts_compact -> compact format"}, lambda: _ts_cmp())

def _ts_hr():
    expect(util.ts()).toMatch("^[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}$")

def _ts_cmp():
    expect(util.ts_compact()).toMatch("^[0-9]{12}$")

describe("util.ts presets", _ts)

# ── parse_launch（决策 收敛于 @std:util；纯字符串逻辑，与 Go parseLaunchString 对齐）──
def _parse_launch():
    test({"zh": "parse_launch 引号路径 + 参数拆分", "en": "parse_launch quoted path + args"},
         lambda: _pl_quoted())
    test({"zh": "parse_launch 无引号无参路径", "en": "parse_launch unquoted path"},
         lambda: _pl_plain())
    test({"zh": "parse_launch 空串 → (空,空)", "en": "parse_launch empty -> (empty,empty)"},
         lambda: _pl_empty())

def _pl_quoted():
    img, args = util.parse_launch("\"C:\\Program Files\\A\\b.exe\" -flag")
    expect(img).toBe("C:\\Program Files\\A\\b.exe")
    expect(args).toBe("-flag")

def _pl_plain():
    img, args = util.parse_launch("C:\\plain\\run.exe")
    expect(img).toBe("C:\\plain\\run.exe")
    expect(args).toBe("")

def _pl_empty():
    img, args = util.parse_launch("")
    expect(img).toBe("")
    expect(args).toBe("")

describe("util.parse_launch", _parse_launch)

suite.run()

loaded_util = True  # run_all 聚合导入锚点（官方库 ）
