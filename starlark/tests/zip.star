# starlark/tests/zip.star —— @std:zip 直接测试
#
# 覆盖：zip.pack 的 Result 投影 / 成功产出非空 .zip / 坏 source 返回 Err。
# 全确定性：fixture 目录在 build/ 下，测试尾部清理。
# 运行：toolbox-engage collect starlark/tests/zip.star
load("@std:zip", "zip")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:log", "log")

SRC = "build\\zip_selftest_src"
DST = "build\\zip_selftest.zip"
BAD = "build\\zip_selftest_bad.zip"
fs.remove(SRC)
fs.remove(DST)
fs.remove(BAD)
fs.mkdir(SRC)
file.write_text(path = SRC + "\\a.txt", content = "hello").unwrap()

r = zip.pack(source = SRC, target = DST)
log.assert(r.ok, {"zh": "zip.pack 应成功: " + r.msg, "en": "zip.pack should succeed: " + r.msg})
log.assert(r.val == DST,
    {"zh": "zip.pack 应返回目标路径", "en": "zip.pack returns the target path"})
info = file.info(path = DST).unwrap_or([{}])[0]
log.assert(info.get("exists", False) and info.get("size", 0) > 0,
    {"zh": "zip.pack 应产出非空 .zip", "en": "zip.pack writes a non-empty zip"})

bad = zip.pack(source = "build\\zip_selftest_missing", target = BAD)
log.assert(not bad.ok,
    {"zh": "不存在的 source 应返回 Err", "en": "missing source returns Err"})

fs.remove(SRC)
fs.remove(DST)
fs.remove(BAD)
log.write("info", {"zh": "zip 模块测试通过", "en": "zip module tests passed"})

loaded_zip = True  # run_all 聚合导入锚点（官方库 ）
