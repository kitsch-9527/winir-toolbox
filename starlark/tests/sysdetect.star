# starlark/tests/sysdetect.star —— require_admin 收编行为契约锁
# 环境相关（admin 取决于进程提权状态），锁两种结果的契约而非具体分支：
# 管理员 → 返回（ok True）；非管理员 → 结构化 ADMIN_REQUIRED/perm（而非其它错误码）。
# 防止收编为 log.ensure 时丢 code 参数（错 fallback 到 PRECONDITION_FAILED）或改行为。
# 运行：toolbox-engage collect starlark/tests/sysdetect.star
load("@std:test", "test", "describe", "expect", "suite")
load("@std:sysdetect", "sysdetect")

def _require_admin_contract():
    test({"zh": "require_admin 行为契约：返回 或 ADMIN_REQUIRED/perm", "en": "require_admin contract: pass or ADMIN_REQUIRED/perm"},
         lambda: _contract())

def _contract():
    ok, e = attempt(lambda: sysdetect.require_admin(zh = "x", en = "x"))
    if not ok:
        expect(e["code"]).toBe("ADMIN_REQUIRED")
        expect(e["kind"]).toBe("perm")

describe("require_admin contract", _require_admin_contract)

suite.run()

loaded_sysdetect = True  # run_all 聚合导入锚点（官方库 ）
