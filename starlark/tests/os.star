# starlark/tests/os.star —— @std:os 直接测试
#
# 覆盖：os.info()/os.memory() 的 Result 投影与结构化字段形状。
# 运行：toolbox-engage collect starlark/tests/os.star
load("@std:os", "os")
load("@std:log", "log")

def main():
    info = os.info()
    log.assert(info.ok, {"zh": "os.info 应成功: " + info.msg, "en": "os.info should succeed: " + info.msg})
    log.assert(type(info.val) == "dict",
        {"zh": "os.info 应返回 dict", "en": "os.info returns a dict"})
    for k in ["version", "release", "cpu_count", "host_name", "user_name", "tick_count", "startup_time"]:
        log.assert(k in info.val,
            {"zh": "os.info 缺少字段 " + k, "en": "os.info missing field " + k})

    mem = os.memory()
    log.assert(mem.ok, {"zh": "os.memory 应成功: " + mem.msg, "en": "os.memory should succeed: " + mem.msg})
    log.assert(type(mem.val) == "dict",
        {"zh": "os.memory 应返回 dict", "en": "os.memory returns a dict"})
    for k in ["total_physical", "available_physical", "used_physical",
              "total_virtual", "available_virtual", "used_virtual", "memory_load"]:
        log.assert(k in mem.val,
            {"zh": "os.memory 缺少字段 " + k, "en": "os.memory missing field " + k})

    log.write("info", {"zh": "os 模块测试通过", "en": "os module tests passed"})

main()
loaded_os = True  # run_all 聚合导入锚点（官方库 ）
