# starlark/tests/dns.star —— @std:dns 直接测试
#
# 覆盖：dns.cache() 的 Result/list 形状；XP/Vista 前置或缓存不可用按 warn。
# 运行：toolbox-engage collect starlark/tests/dns.star
load("@std:dns", "dns")
load("@std:log", "log")

def main():
    r = dns.cache()
    if not r.ok:
        log.write("warn", {"zh": "dns.cache 不可用: " + r.msg,
                           "en": "dns.cache unavailable: " + r.msg})
        return
    log.assert(type(r.val) == "list",
        {"zh": "dns.cache 应返回 list", "en": "dns.cache returns a list"})
    if len(r.val) > 0:
        log.assert(type(r.val[0]) == "dict",
            {"zh": "dns.cache 元素应为 dict", "en": "dns.cache entries are dicts"})
    log.write("info", {"zh": "dns.cache ok (" + str(len(r.val)) + " 条)",
                       "en": "dns.cache ok (" + str(len(r.val)) + " entries)"})

main()
loaded_dns = True  # run_all 聚合导入锚点（官方库 ）
