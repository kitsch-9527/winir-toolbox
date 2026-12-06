# starlark/tests/run_plan.star —— @lib:run 复合采集计划测试
# 覆盖：run_plan(base_config, plans) 端到端（双 plan sources 合并 / 各 pack 子目录 /
# variables 命名空间 ns.k / base variables 收 ctxs[0]）；pack 互异 fail；
# 空 plans fail；plan 配置失败不产孤儿会话目录。
# 全确定性：base="build"（自清理）；admin:False 免提权；remove_dir:False 保目录；fake product。
# 运行：toolbox-engage collect starlark/tests/run_plan.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:run", "run_plan")
load("@std:json", "json")
load("@std:fs", "fs")

def _prod_a(ctx):
 # 带 plan variables 回调（namespace 用 plan name）
    return [{"module": "text-output", "output": "a.txt", "label": "甲"}]

def _prod_b(ctx):
    return [{"module": "text-output", "output": "b/b.txt", "label": "乙"}]

def _prod_vars(ctx):
    return {"computer": "PC-X"}

BASE = {"name": "plan_mini", "admin": False, "remove_dir": False, "base": "build"}

# ── 端到端：双 plan sources 合并 + pack 子目录 + variables 命名空间 ──
def _e2e():
    test({"zh": "run_plan 端到端 → 双 plan sources 合并 + 各 pack 子目录 + variables 命名空间",
          "en": "run_plan e2e -> merged sources + pack dirs + variables namespacing"}, lambda: _e2e_impl())

def _e2e_impl():
    sess = run_plan(BASE, [
        {"config": {"name": "PlanA", "kind": "installed", "pack": "pa",
                    "install_path": "C:\\Program Files\\Toolbox", "variables": _prod_vars},
         "product": _prod_a},
        {"config": {"name": "PlanB", "kind": "system"}, "product": _prod_b},
    ])
    expect(type(sess)).toBe("string")
    expect(sess.startswith("build\\plan_mini_")).toBe(True)
    srcs = json.read(path = sess + "\\report.json", key = "sources").unwrap()
    expect(len(srcs)).toBe(2)
    expect(srcs[0]["path"]).toBe("a.txt")
    expect(srcs[1]["path"]).toBe("b/b.txt")
 # 各 plan pack 目录（installed 建 workdir\pa；system plan 的 product 未写盘，不断言其目录）
    ok, found = attempt(lambda: fs.list(path = sess + "\\pa").unwrap())
    expect(ok).toBe(True)
 # variables 命名空间：plan variables → ns.k；无 base variables
    vars = json.read(path = sess + "\\report.json", key = "variables").unwrap()
    expect(vars.get("PlanA.computer")).toBe("PC-X")
    expect(vars.get("output_dir")).toBe(sess)

# ── ：installed pack 互异（大小写不敏感）──
def _pack_clash():
    test({"zh": "run_plan pack 重复 → CONFIG_XOR（大小写不敏感）",
          "en": "run_plan duplicate pack -> CONFIG_XOR"}, lambda: _pack_clash_impl())

def _pack_clash_impl():
    ok, e = attempt(lambda: run_plan(BASE, [
        {"config": {"name": "P1", "kind": "installed", "pack": "same",
                    "install_path": "C:\\X"}, "product": _prod_a},
        {"config": {"name": "P2", "kind": "installed", "pack": "SAME",
                    "install_path": "C:\\Y"}, "product": _prod_b},
    ]))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_XOR")
    expect(str(e["params"]["msg"]).find("SAME") >= 0).toBe(True)

# ── ：空 plans ──
def _empty():
    test({"zh": "run_plan 空 plans → CONFIG_MISSING_KEY",
          "en": "run_plan empty plans -> CONFIG_MISSING_KEY"}, lambda: _empty_impl())

def _empty_impl():
    ok, e = attempt(lambda: run_plan(BASE, []))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")

# ── ：plan 配置失败不产孤儿会话目录 ──
def _no_orphan():
    test({"zh": "run_plan plan 配置失败不产孤儿会话目录",
          "en": "run_plan invalid plan config leaves no orphan session dir"}, lambda: _no_orphan_impl())

def _no_orphan_impl():
 # 先记录现存 plan_mini_* 目录（e2e 先行留下的按差集排除），再触发失败会话
    before = {}
    for en in fs.list(path = "build").unwrap_or([]):
        if en.get("name", "").startswith("plan_mini_"):
            before[en.get("name", "")] = True
 # base name 会浅合并进每个 plan——plan 缺的是 installed 必需的 install_path/reg_base
    ok, e = attempt(lambda: run_plan(BASE, [
        {"config": {"name": "P1", "kind": "installed", "pack": "ok",
                    "install_path": "C:\\X"}, "product": _prod_a},
        {"config": {"kind": "installed", "pack": "bad"}, "product": _prod_b},   # 无 install_path/reg_base
    ]))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_IF")
 # 无新增 plan_mini_* 会话目录（validate 前置于 report.session）
    entries = fs.list(path = "build").unwrap_or([])
    leaked = False
    for en in entries:
        n = en.get("name", "")
        if n.startswith("plan_mini_") and n not in before:
            leaked = True
    expect(leaked).toBe(False)

describe("run_plan e2e", _e2e)
describe("run_plan pack clash", _pack_clash)
describe("run_plan empty", _empty)
describe("run_plan no orphan", _no_orphan)

suite.run()

# 清理 build\plan_mini_*（session 目录带时间戳，按前缀删；os.RemoveAll 幂等）
def _clean():
    ok, entries = attempt(lambda: fs.list(path = "build").unwrap())
    if not ok:
        return
    for e in entries:
        if e.get("name", "").startswith("plan_mini_"):
            fs.remove(e["path"])
_clean()

loaded_run_plan = True  # run_all 聚合导入锚点（官方库 ）
