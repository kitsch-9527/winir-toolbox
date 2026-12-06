# 最小 Starlark 脚本 —— 只依赖 @std:log，不采集系统
#
# 详细说明（逐行解释 / 输出格式 / 排错）：examples/hello/README.md
#
# 运行（SetRun 引擎）：
# build\toolbox-run.exe run examples\hello\main.star --lang zh
#
# 预期 stderr（两行，均带引擎前缀）：
# [print] hello from winir-toolbox Starlark
# [info] 你好，winir-toolbox。下一步：examples/system_info/main.star
#
# 这是「从零开始」的第一个例子：不需要配置、不需要管理员、不写证据。
# 它证明二进制、Starlark 引擎、@std 标准库三者已经可用。
# 注意：用户脚本不能裸调 builtin（如 log_impl）；必须 load("@std:log", "log")。
load("@std:log", "log")

print("hello from winir-toolbox Starlark")
log.write("info", {
    "zh": "你好，winir-toolbox。下一步：examples/system_info/main.star",
    "en": "hello from winir-toolbox. Next: examples/system_info/main.star",
})
