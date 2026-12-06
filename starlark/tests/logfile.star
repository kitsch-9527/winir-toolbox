# starlark/tests/logfile.star — @std:logfile 自测
# 写三个日志文件到 CWD/_logfile_selftest/，内容由 internal/engine/logfile_test.go 断言。
load("@std:logfile", "logfile")
load("@std:fs", "fs")

TEST_DIR = "./_logfile_selftest"
fs.remove(TEST_DIR)
lf = logfile.open(TEST_DIR)
lf.manifest("HR_MANIFEST_LINE")
lf.info("HR_INFO_LINE")
lf.error("HR_ERROR_LINE")
