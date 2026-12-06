# samples/_hello.star
# 引擎特性自测夹具（下划线前缀 = 非交付，compile.ps1 不打包 .tbp）：无真实采集器调用。
# 演示：time_format / assert / comprehension / sorted+lambda /
# out.csv|json|text / re_match / i18n log /
# err.safe / step.run / outdir.create
#
# Run:
# toolbox-engage collect --engine starlark samples/_hello.star

load("@std:log", "log")
load("@std:out", "out")
load("@std:util", "util")
load("@std:err", "err")
load("@std:step", "step")
load("@std:outdir", "outdir")
load("@std:path", "path")
load("@std:errors", "errors")

# ── 输出根（v2：outdir.create 收编 CWD 相对输出）────────
out_root = outdir.create("hello")

# ── i18n log ─────────────────────────────────────────────
log.write("info", {"zh": "开始引擎功能测试", "en": "Starting engine feature test"})

# ── time_format ──────────────────────────────────────────
ts = util.time_format("2006-01-02T15:04:05")
log.write("info", {"zh": "时间戳: " + ts, "en": "Timestamp: " + ts})
log.assert(len(ts) > 0, {"zh": "时间戳不应为空", "en": "Timestamp should not be empty"})

year = util.time_format("2006")
log.assert(year >= "2026", {"zh": "年份应为 2026 或更新", "en": "Year should be 2026 or later"})

# ── err.safe（v3：返回 Result struct(ok, err, val)）────────
def safe_add(a, b):
    return a + b

def wil_fail():
    errors.fail("OPAQUE_ERROR", msg = "expected error for err test")

r = err.safe(safe_add, 10, 20)
log.assert(r.ok and r.val == 30, {"zh": "err.safe 成功返回 30", "en": "err.safe success -> 30"})
log.write("info", {"zh": "err.safe 加法成功: " + str(r.val), "en": "err.safe add OK: " + str(r.val)})

r2 = err.safe(wil_fail)
log.assert((not r2.ok) and r2.code == "OPAQUE_ERROR" and r2.kind == "runtime" and
           r2.params["msg"] == "expected error for err test",
    {"zh": "err.safe 失败捕获结构化错误（code/params）", "en": "err.safe failure captures structured error"})
log.write("info", {"zh": "err.safe 错误捕获成功", "en": "err.safe error caught OK"})

ok, val = step.run("err.safe().unwrap() 演示（safe_add）", lambda: err.safe(safe_add, 3, 4).unwrap())
log.assert(ok and val == 7, {"zh": "step.run + err.safe().unwrap() 成功返回 7", "en": "step.run + err.safe().unwrap() -> 7"})
log.write("info", {"zh": "step.run 成功: " + str(val), "en": "step.run OK: " + str(val)})

ok2, err2 = step.run("必败步骤（wil_fail）", wil_fail)
log.assert(not ok2, {"zh": "step.run 应捕获失败", "en": "step.run should capture failure"})

# ── assert ────────────────────────────────────────────────
log.assert(True, {"zh": "True 应通过", "en": "True should pass"})
log.assert(1 == 1, {"zh": "1 == 1", "en": "1 == 1"})
log.assert("hello" != "world", {"zh": "字符串不等", "en": "Strings not equal"})
log.assert(42, {"zh": "非零值为真", "en": "Non-zero is truthy"})
log.assert([1, 2, 3], {"zh": "非空列表为真", "en": "Non-empty list is truthy"})

log.write("info", {"zh": "assert 全部通过", "en": "All assertions passed"})

# ── list comprehension ────────────────────────────────────
numbers = [x * 2 for x in range(10)]
log.assert(len(numbers) == 10, {"zh": "列表应有 10 个元素", "en": "List should have 10 elements"})
log.assert(numbers[0] == 0, {"zh": "首个元素应为 0", "en": "First element should be 0"})
log.assert(numbers[5] == 10, {"zh": "第 6 个元素应为 10", "en": "6th element should be 10"})

evens = [x for x in range(20) if x % 2 == 0]
log.assert(len(evens) == 10, {"zh": "偶数应有 10 个", "en": "Should have 10 evens"})
log.assert(evens[0] == 0, {"zh": "首个偶数应为 0", "en": "First even should be 0"})
log.assert(evens[5] == 10, {"zh": "第 6 个偶数应为 10", "en": "6th even should be 10"})

squares = {x: x * x for x in range(5)}
log.assert(len(squares) == 5, {"zh": "字典应有 5 项", "en": "Dict should have 5 entries"})
log.assert(squares[3] == 9, {"zh": "3 的平方应为 9", "en": "Square of 3 should be 9"})

log.write("info", {"zh": "列表/字典推导式通过", "en": "List/dict comprehensions OK"})

# ── sorted with lambda (key function) ─────────────────────
data = [
    {"name": "Charlie", "age": 30},
    {"name": "Alice", "age": 25},
    {"name": "Bob", "age": 35},
    {"name": "Eve", "age": 28},
]

# Sort by name ascending
by_name = sorted(data, key = lambda r: r["name"])
log.assert(by_name[0]["name"] == "Alice", {"zh": "按名排序首项应为 Alice", "en": "Sort by name: first is Alice"})
log.assert(by_name[3]["name"] == "Eve", {"zh": "按名排序末项应为 Eve", "en": "Sort by name: last is Eve"})

# Sort by age ascending
by_age = sorted(data, key = lambda r: r["age"])
log.assert(by_age[0]["age"] == 25, {"zh": "按龄排序最年幼应为 25", "en": "Sort by age: youngest is 25"})
log.assert(by_age[3]["age"] == 35, {"zh": "按龄排序最年长应为 35", "en": "Sort by age: oldest is 35"})

# Sort by name length (using len builtin as key)
by_name_len = sorted(data, key = lambda r: len(r["name"]))
log.assert(by_name_len[0]["name"] == "Bob", {"zh": "按名长排序最短应为 Bob", "en": "Sort by name length: shortest is Bob"})
log.assert(by_name_len[3]["name"] == "Charlie", {"zh": "按名长排序最长应为 Charlie", "en": "Sort by name length: longest is Charlie"})

log.write("info", {"zh": "sorted + lambda 通过", "en": "sorted + lambda OK"})

# ── Flat data for output functions ────────────────────────
people = [
    {"name": "Alice", "role": "Engineer", "level": 3},
    {"name": "Bob", "role": "Designer", "level": 2},
    {"name": "Charlie", "role": "Manager", "level": 4},
]

# Note: out.csv headers define both column ORDER and data-key lookup.
# To test i18n, headers values must match data dict keys.
out.csv(people, path = path.join(out_root, "test_hello.csv"), bom = True,
    headers = {"zh": "name,role,level", "en": "name,role,level"})
log.write("info", {"zh": "CSV 输出完成", "en": "CSV output done"})

# ── out.json ─────────────────────────────────────────────
out.json(people, path = path.join(out_root, "test_hello.json"), indent = 2)
log.write("info", {"zh": "JSON 输出完成", "en": "JSON output done"})

# ── out.text ─────────────────────────────────────────────
out.text(people, path = path.join(out_root, "test_hello.txt"))
log.write("info", {"zh": "TXT 输出完成", "en": "TXT output done"})

# ── re_match ──────────────────────────────────────────────
log.assert(util.re_match("^A.*", "Alice"), {"zh": "Alice 匹配 ^A.*", "en": "Alice matches ^A.*"})
log.assert(not util.re_match("^B.*", "Alice"), {"zh": "Alice 不匹配 ^B.*", "en": "Alice does not match ^B.*"})
log.assert(util.re_match("[0-9]+", "abc123def"), {"zh": "abc123def 包含数字", "en": "abc123def contains digits"})
log.assert(not util.re_match("[0-9]+", "abcdef"), {"zh": "abcdef 不含数字", "en": "abcdef has no digits"})

# ── print ─────────────────────────────────────────────────
print("_hello.star: print builtin works")
log.write("info", {"zh": "re_match 通过", "en": "re_match OK"})

# ── Final output ─────────────────────────────────────────
log.write("info", {"zh": "▸ _hello.star 全部测试通过", "en": "▸ _hello.star all tests passed"})
