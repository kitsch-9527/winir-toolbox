# starlark/lib/event.star
# Event log operations module
#
# 去透传层：eventlog_read 经 err.wrap 声明为 Result（契约单点 @std:err）。
# export 保留显式 def：历史接口默认 log_type=""（BackupEventLogW 经典 API 对空频道
# 回退导出 Application 日志），而 builtin 缺省（未传 log_type）→ System。直接暴露
# 会让裸 event.export(output=...) 从 Application 变 System，故保留包装；builtin
# 内部区分：log_type 缺省 → System，显式 "" 保持空。调用点四选一
# （unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:event", "event")
# events = event.read(log = "System", days = 7).unwrap()
# event.export(output = "C:\\out.evtx", log_type = "System", days = 7).unwrap()

load("@std:err", "err")

def _event_export(output, log = 0, log_type = "", days = 7):
    return err.safe(event_export, output = output, log = log, log_type = log_type, days = days)

event = struct(
    read   = err.wrap(eventlog_read),
    export = _event_export,
)
