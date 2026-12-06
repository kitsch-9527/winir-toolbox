# starlark/lib/reg.star
# Registry operations module
#
# 去透传层：query/export/list_keys 经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# list_keys builtin 默认已对齐 wrap=false（旧 CommandSpec legacy 已删）。wrap= 是「值
# 形状」参数（False→list[string]，True→list[dict]），与 err.wrap helper 撞名注记见
# err.star。调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:reg", "reg")
# data = reg.query(key = "HKLM\\SOFTWARE\\Microsoft").unwrap_or({})

load("@std:err", "err")

def _reg_filename(key):
 # 注册表键 → 安全文件名（官方库 reg.filename）：
 # HKLM\SOFTWARE\X → HKLM_SOFTWARE_X（对齐 product:222 替换链：根前缀保底 + 反斜杠/点转下划线）。
    return key.replace("HKLM\\", "HKLM_").replace("\\", "_").replace(".", "_")

def _key_exists(key):
 # 存在性预检（原 software_list/product.star:36 与 reg_export.star:18 逐字复制收敛）：
 # 键缺失是正常现象（WOW6432Node / HKCU 视图常缺），query 失败 → unwrap_or(None) → False；
 # 存在 → True。调用点用它跳过/记 info，而非让 registry_query 硬错误中止整场。
    return reg.query(key = key).unwrap_or(None) != None

reg = struct(
    query     = err.wrap(registry_query),
    export    = err.wrap(registry_export),
    list_keys = err.wrap(registry_list_keys),
    filename  = _reg_filename,
    key_exists = _key_exists,
)
