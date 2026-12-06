# starlark/tests/wmi.star —— @std:wmi 直接测试
#
# 覆盖：wmi.query 的 Result 投影 / {Columns, Rows} 形状 / 非法 WQL 返回 Err。
# 运行：toolbox-engage collect starlark/tests/wmi.star
load("@std:wmi", "wmi")
load("@std:log", "log")

def main():
    r = wmi.query(query = "SELECT Caption FROM Win32_OperatingSystem")
    if not r.ok:
        log.write("warn", {"zh": "wmi.query 不可用: " + r.msg,
                           "en": "wmi.query unavailable: " + r.msg})
    else:
        log.assert(type(r.val) == "dict",
            {"zh": "wmi.query 应返回 dict", "en": "wmi.query returns a dict"})
        log.assert("Rows" in r.val and type(r.val["Rows"]) == "list",
            {"zh": "wmi.query 应含 Rows list", "en": "wmi.query has Rows list"})
        log.assert("Columns" in r.val and type(r.val["Columns"]) == "list",
            {"zh": "wmi.query 应含 Columns list", "en": "wmi.query has Columns list"})
        if len(r.val["Rows"]) > 0:
            log.assert(type(r.val["Rows"][0]) == "dict",
                {"zh": "wmi.query Rows 元素应为 dict", "en": "wmi.query Rows entries are dicts"})
        log.write("info", {"zh": "wmi.query ok (" + str(len(r.val["Rows"])) + " 行)",
                           "en": "wmi.query ok (" + str(len(r.val["Rows"])) + " rows)"})

    bad = wmi.query()
    log.assert(not bad.ok,
        {"zh": "缺少 query 参数应返回 Err", "en": "missing query returns Err"})

main()
loaded_wmi = True  # run_all 聚合导入锚点（官方库 ）
