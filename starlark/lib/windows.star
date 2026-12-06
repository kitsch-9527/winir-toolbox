# starlark/lib/windows.star
# Windows path utilities module
#
# 去透传层：windows_trace 经 err.wrap 声明为 Result（契约单点 @std:err）。path 保留
# 显式 def——folder 位置/关键字参数均支持（_windows_path(folder, **kw)，path_test 守护），
# err.wrap kwargs-only 塌缩不了位置签名。调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:windows", "windows")
# normalized = windows.path("Desktop").unwrap()
# etl = windows.trace(output = "C:\\trace.etl", seconds = 10)

load("@std:err", "err")

def _windows_path(folder, **kw):
    return err.safe(windows_path, folder = folder, **kw)

def _program_data():
 # ProgramData 根（KnownFolder）；XP 无 KnownFolder API → 回退 Documents and Settings。
    r = _windows_path("ProgramData")
    if r.ok:
        return r.val
    return "C:\\Documents and Settings\\All Users\\Application Data"

def _sysroot():
 # SystemRoot（官方库 windows.sysroot）：KnownFolder "Windows"；XP 无 KnownFolder API →
 # 回退 C:\Windows（对齐 product._sysroot 替换）。
    r = _windows_path("Windows")
    if r.ok:
        return r.val
    return "C:\\Windows"

windows = struct(
    path  = _windows_path,
    trace = err.wrap(windows_trace),
    program_data = _program_data,
    sysroot = _sysroot,
    expand = err.wrap(env_expand),   # %VAR% 环境变量展开（未定义原样保留）
    indirect_string = err.wrap(windows_indirect_string),  # 间接串 `@path,-resID` → 本地化串（失败原样）
)
