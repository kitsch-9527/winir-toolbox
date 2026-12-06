# starlark/lib/task.star
# Scheduled tasks module
#
# 去透传层：task_list 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# 持久化场景预留（capability-layer ：计划任务采集是持久化场景）。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:task", "task")
# tasks = task.list().unwrap_or([])

load("@std:err", "err")

task = struct(
    list = err.wrap(task_list),
)
