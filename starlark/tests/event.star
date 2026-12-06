# starlark/tests/event.star —— @std:event 直接测试
#
# 覆盖：event.read 的 Result/list 形状；
# event.export 历史默认 log_type=""（BackupEventLogW 空频道回退 Application）
# 与显式 log_type="System" 两条路径产出的 .evtx 文件。
# 不可用（非提权/日志服务）按 warn 留痕，不判死。
# 运行：toolbox-engage collect starlark/tests/event.star
load("@std:event", "event")
load("@std:file", "file")
load("@std:fs", "fs")
load("@std:log", "log")

OUT = "build\\event_selftest.evtx"
OUT_SYS = "build\\event_selftest_system.evtx"

def main():
    fs.remove(OUT)
    fs.remove(OUT_SYS)

    r = event.read(log = "System", days = 1)
    if not r.ok:
        log.write("warn", {"zh": "event.read 不可用: " + r.msg,
                           "en": "event.read unavailable: " + r.msg})
    else:
        log.assert(type(r.val) == "list",
            {"zh": "event.read 应返回 list", "en": "event.read returns a list"})
        if len(r.val) > 0:
            log.assert(type(r.val[0]) == "dict" and "event_id" in r.val[0],
                {"zh": "event.read 元素应含 event_id", "en": "event.read entries contain event_id"})
        log.write("info", {"zh": "event.read ok (" + str(len(r.val)) + " 条)",
                           "en": "event.read ok (" + str(len(r.val)) + " entries)"})

 # 历史接口默认：log_type="" → 经典 BackupEventLogW 空频道回退 Application。
    e = event.export(output = OUT, days = 1)
    if not e.ok:
        log.write("warn", {"zh": "event.export(默认) 不可用: " + e.msg,
                           "en": "event.export(default) unavailable: " + e.msg})
    else:
        info = file.info(path = OUT).unwrap_or([{}])[0]
        log.assert(info.get("exists", False) and info.get("size", 0) > 0,
            {"zh": "event.export 默认应产出非空 .evtx", "en": "event.export default writes non-empty .evtx"})
        fs.remove(OUT)

 # 显式 System 频道。
    e2 = event.export(output = OUT_SYS, log_type = "System", days = 1)
    if not e2.ok:
        log.write("warn", {"zh": "event.export(System) 不可用: " + e2.msg,
                           "en": "event.export(System) unavailable: " + e2.msg})
    else:
        info2 = file.info(path = OUT_SYS).unwrap_or([{}])[0]
        log.assert(info2.get("exists", False),
            {"zh": "event.export(System) 应产出 .evtx", "en": "event.export(System) writes .evtx"})
        fs.remove(OUT_SYS)

main()
loaded_event = True  # run_all 聚合导入锚点（官方库 ）
