# samples/lib/tests/system_selftest.star — system 片段纯逻辑自测
# 由 internal/engine/info_selftest_test.go 经 RunScript 驱动；也可手动运行：
# build\toolbox-engage.exe collect samples\lib\tests\system_selftest.star --lang en
load("//lib/system.star", "is_old")
load("@std:log", "log")

log.assert(is_old({"os_version": "5.1.2600"}), "XP 5.1 应判为 old")
log.assert(is_old({"os_version": "5.2.3790"}), "Server2003 5.2 应判为 old")
log.assert(not is_old({"os_version": "10.0.22621"}), "Win11 不应判为 old")
log.assert(not is_old({"os_version": ""}), "空版本不应判为 old")
