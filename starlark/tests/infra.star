# starlark/tests/infra.star —— 标准库层基建模块 selftest（阶段 1 逐 Task 追加）
# 运行：toolbox-engage collect starlark/tests/infra.star
load("@std:log", "log")
load("@std:fs", "fs")
load("@std:err", "err")
load("@std:step", "step")
load("@std:sysdetect", "sysdetect")
load("@std:outdir", "outdir")
load("@std:errors", "errors")

# ── err.safe（v3：返回 Result struct(ok, err=<bool>, val)，5 方法；计划名 err.try，
# try 为 starlark-go fork 保留关键字，故用 safe）──
# fs.* 已包成 Result（不抛错），err.safe 的抛错目标改用本地 fail 函数。
def _err_ok_fn():
    return 42

def _err_boom():
    errors.fail("CONFIG_MISSING_KEY", key = "x")

r = err.safe(_err_ok_fn)
log.assert(r.ok and r.val == 42,
    {"zh": "err.safe 成功应返回 ok=True+val", "en": "err.safe success -> ok=True+val"})

r2 = err.safe(_err_boom)
log.assert((not r2.ok) and r2.err and r2.code == "CONFIG_MISSING_KEY" and r2.kind == "usage",
    {"zh": "err.safe 失败应返回 ok=False+err(bool)+code/kind 投影", "en": "err.safe failure -> ok=False+err(bool)+code/kind"})

# ── err.safe(...).unwrap()（v2 err.req 折叠）────────────
v = err.safe(_err_ok_fn).unwrap()
log.assert(v == 42,
    {"zh": "err.safe().unwrap() 成功返回值", "en": "err.safe().unwrap() success returns value"})

ok, u_err = attempt(lambda: err.safe(_err_boom).unwrap())
log.assert((not ok) and u_err["code"] == "CONFIG_MISSING_KEY" and u_err["kind"] == "usage",
    {"zh": "err.safe().unwrap() 失败应 fail 且原样重抛保 code/kind", "en": "err.safe().unwrap() failure -> fail, code/kind preserved"})

# ── step.run ─────────────────────────────────────────────
def _ok_fn():
    return 42

ok1, result = step.run("ok-step", _ok_fn)
log.assert(ok1 and result == 42,
    {"zh": "step 成功返回 (True, result)", "en": "step success -> (True, result)"})

def _boom_fn():
    errors.fail("CONFIG_MISSING_KEY", key = "x")

ok2, _err = step.run("fail-step", _boom_fn)
log.assert((not ok2),
    {"zh": "step 失败返回 (False, err)", "en": "step failure -> (False, err)"})

# ── sysdetect ────────────────────────────────────────────
log.assert(type(sysdetect.admin()) == "bool",
    {"zh": "sysdetect.admin 返回 bool", "en": "sysdetect.admin -> bool"})
log.assert(type(sysdetect.is_old()) == "bool",
    {"zh": "sysdetect.is_old 返回 bool", "en": "sysdetect.is_old -> bool"})
# is_old(info) 传预取 dict（固定 dict，确定性；不依赖 live system.info）
log.assert(sysdetect.is_old({"os_version": "5.1.2600"}),
    {"zh": "is_old(info) 5.1 判 old", "en": "is_old(info) 5.1 -> old"})
log.assert(sysdetect.is_old({"os_version": "5.2.3790"}),
    {"zh": "is_old(info) 5.2 判 old", "en": "is_old(info) 5.2 -> old"})
log.assert(not sysdetect.is_old({"os_version": "10.0.22621"}),
    {"zh": "is_old(info) 10 不判 old", "en": "is_old(info) 10 -> not old"})
log.assert(not sysdetect.is_old({"os_version": ""}),
    {"zh": "is_old(info) 空版本不判 old", "en": "is_old(info) empty -> not old"})
log.assert(not sysdetect.is_old({}),
    {"zh": "is_old(info) 缺 os_version 不判 old", "en": "is_old(info) missing key -> not old"})
# require_admin 不加行为断言（权限相关：fail 路径依赖权限，go test 环境不保证非管理员；
# 管理员下 no-op、非管理员下 fail——行为断言环境不定。正确性由编译门 + 调用方迁移代码审查覆盖。）

# ── outdir ───────────────────────────────────────────────
root = outdir.create("selftest", base = "build")
log.assert(type(root) == "string" and len(root) > 0,
    {"zh": "outdir.create 返回路径", "en": "outdir.create -> path"})
log.assert(fs.list(path = root).ok,
    {"zh": "outdir 目录存在（fs.list ok）", "en": "outdir dir exists (fs.list ok)"})
fs.remove(root)   # 清理测试产物，避免 build/selftest_* 累积

log.write("info", {"zh": "infra selftest 通过（err + step + sysdetect + outdir）", "en": "infra selftest passed (err + step + sysdetect + outdir)"})

loaded_infra = True  # run_all 聚合导入锚点（官方库 ）
