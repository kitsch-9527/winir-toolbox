# starlark/lib/sysdetect.star
# 系统检测：is_old（XP/老系统）、admin（权限）、require_admin（非管理员 warn+fail）。
# 收编三处手搓的 XP 检测 + admin 检查。
#
# 用法：
# load("@std:sysdetect", "sysdetect")
# if not sysdetect.admin(): fail(...)
# if sysdetect.is_old(): ... # 无参：内部取 system.info()
# if sysdetect.is_old(info): ... # 可传预取 dict（固定值/确定性）
# sysdetect.require_admin(zh = "...", en = "...") # 非管理员 → log.warn + fail(zh)；管理员 → 返回

load("@std:system", "system")
load("@std:sec", "sec")
load("@std:log", "log")

def _is_old(info = None):
    if info == None:
        info = system.info().unwrap_or({})
    return re_match("^5\\.", info.get("os_version", ""))

def _admin():
    return sec.elevation()

# require_admin 收编为 log.ensure bool 分支：
# admin() 假 → ensure 内 log.warn(双语) + errors.fail(ADMIN_REQUIRED, msg=zh)——行为零变化。
def _require_admin(zh = None, en = None):
    if zh == None:
        zh = "需要管理员权限。"
    if en == None:
        en = "Administrator privileges required."
    log.ensure(_admin, zh = zh, en = en, code = "ADMIN_REQUIRED")

sysdetect = struct(
    is_old = _is_old,
    admin = _admin,
    require_admin = _require_admin,
)
