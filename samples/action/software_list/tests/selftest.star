# samples/action/software_list/tests/selftest.star —— software_list 产品模块直测（非交付）
# 测试护栏：直测 product(ctx)，不 load 入口、不找最新会话目录。fixture env
# （kind=system）+ 真实注册表 Uninstall 键 → product 返回 sources + 内部 _assert_outputs
# 查落盘（4 .reg + CSV 首行）。report.json 由 run 组装，属 run 接缝集成测试
# （_fragments/_selftest mini + _integration），此处不重复。
# 运行：toolbox-engage collect samples/action/software_list/tests/selftest.star --lang zh
load("//action/software_list/product.star", "product")
load("@std:log", "log")
load("//lib/tests/test_util.star", "fake_ctx", "fresh_dir")

d = fresh_dir("slist")
ctx = fake_ctx(workdir = d.dir, kind = "system")   # kind=system：pack 缺省 workdir

sources = product(ctx)
def _has(module):
    for s in sources:
        if s.get("module", "") == module:
            return True
    return False
log.assert(_has("software-list") and _has("registry-export"),
    {"zh": "product 应返回 software-list 与 registry-export sources（落盘由 product 内断言）",
     "en": "product returns software-list + registry-export sources"})

log.write("info", {"zh": "software-list product 直测通过（" + str(len(sources)) + " sources）",
                   "en": "software-list product direct test passed"})

# 清理临时目录（fresh_dir：clean 闭包即删，fs_remove 对不存在无害）
d.clean()
