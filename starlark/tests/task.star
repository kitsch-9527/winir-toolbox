# starlark/tests/task.star —— @std:task 直接测试
#
# 覆盖：task.list() 的 Result 投影；可用时 list[dict] 形状；
# 不可用时按采集器「不可用 != 空」语义 warn 留痕，不判死。
# 运行：toolbox-engage collect starlark/tests/task.star
load("@std:task", "task")
load("@std:log", "log")

def main():
    r = task.list()
    if not r.ok:
        log.write("warn", {"zh": "task.list 不可用: " + r.msg,
                           "en": "task.list unavailable: " + r.msg})
        return
    log.assert(type(r.val) == "list",
        {"zh": "task.list 应返回 list", "en": "task.list returns a list"})
    if len(r.val) > 0:
        log.assert(type(r.val[0]) == "dict",
            {"zh": "task.list 元素应为 dict", "en": "task.list entries are dicts"})
    log.write("info", {"zh": "task.list ok (" + str(len(r.val)) + " 条)",
                       "en": "task.list ok (" + str(len(r.val)) + " entries)"})

main()
loaded_task = True  # run_all 聚合导入锚点（官方库 ）
