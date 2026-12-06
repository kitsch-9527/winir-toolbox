# starlark/tests/ps.star —— ps.filter 纯函数测试（固定 list，确定性；无 live 系统查询）
# 运行：toolbox-engage collect starlark/tests/ps.star
load("@std:log", "log")
load("@std:ps", "ps")

FIXED = [
    {"pid": 1, "name": "explorer.exe"},
    {"pid": 2, "name": "EXPLORER.EXE"},
    {"pid": 3, "name": "svchost.exe"},
    {"pid": 4, "name": ""},
]

r_nofilter = ps.filter(FIXED)
log.assert(len(r_nofilter) == 4, {"zh": "无过滤应原样返回", "en": "no filter -> as-is"})

r_pid2 = ps.filter(FIXED, pid = 2)
log.assert(len(r_pid2) == 1 and r_pid2[0]["pid"] == 2, {"zh": "pid 精确匹配", "en": "pid exact"})
r_pid999 = ps.filter(FIXED, pid = 999)
log.assert(len(r_pid999) == 0, {"zh": "pid 未命中空列表", "en": "pid miss -> empty"})

r_name_explorer = ps.filter(FIXED, name = "explorer")
log.assert(len(r_name_explorer) == 2, {"zh": "name 大小写不敏感子串命中", "en": "name case-insensitive substring"})
r_name_svc = ps.filter(FIXED, name = "svc")
log.assert(len(r_name_svc) == 1 and r_name_svc[0]["pid"] == 3, {"zh": "name 子串命中 svchost", "en": "name substring svchost"})
r_name_exe = ps.filter(FIXED, name = "exe")
log.assert(len(r_name_exe) == 3, {"zh": "name 子串 .exe 命中三项（空名行排除）", "en": "name substring .exe -> 3"})

r_and1 = ps.filter(FIXED, pid = 1, name = "explorer")
log.assert(len(r_and1) == 1 and r_and1[0]["pid"] == 1, {"zh": "pid+name 同时给 AND", "en": "pid+name AND"})
r_and2 = ps.filter(FIXED, pid = 2, name = "svc")
log.assert(len(r_and2) == 0, {"zh": "pid+name AND 无交集空", "en": "pid+name AND miss -> empty"})

loaded_ps = True  # run_all 聚合导入锚点（官方库 ）
