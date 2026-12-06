# starlark/tests/run_all.star —— 标准库包级聚合测试入口（官方库 路径 A）
#
# 顺序 load 该包全部测试模块：每个模块 load 时注册 → suite.run() 跑 → 重置注册树
# （test.star _reset）→ 下一个。一个 .tbp 测整个 stdlib。
# 经 compile-star --pack 编成自包含 .tbp（内嵌 @std + @lib）→ 目标机 collect 验证。
# 运行：compile-star -i starlark/tests/run_all.star -o build/collect_tests.tbp --pack
# toolbox-engage collect build/collect_tests.tbp
#
# load 必须导入 ≥1 符号（Starlark 语法）；各测试模块顶层 `loaded_<name> = True` 是导入
# 锚点（执行副作用在 load 时发生——注册 + suite.run + _reset）。
# 工程根 = repo 根（含 .collectroot），故测试文件在 //starlark/tests/。
#
# 例外（由 Go 套件覆盖，不进打包聚合）：
# - test.star snapshot 需要 __test_file__ 注入，生产 CLI/TBP 不提供；
# - logfile.star 写 ./_logfile_selftest，污染 CWD（TestLogfileSelfTest 负责清理）。
# 其余全部模块都进本聚合，保证 .tbp 打包路径与逐文件 collect 覆盖同一集合。
load("//starlark/tests/collect.star", "loaded_collect")
load("//starlark/tests/errors.star", "loaded_errors")
load("//starlark/tests/reg.star", "loaded_reg")
load("//starlark/tests/util.star", "loaded_util")
load("//starlark/tests/windows.star", "loaded_windows")
load("//starlark/tests/report.star", "loaded_report")
load("//starlark/tests/ctx.star", "loaded_ctx")
load("//starlark/tests/cache.star", "loaded_cache")
load("//starlark/tests/enrich.star", "loaded_enrich")
load("//starlark/tests/copy.star", "loaded_copy")
load("//starlark/tests/run.star", "loaded_run")
load("//starlark/tests/run_plan.star", "loaded_run_plan")
load("//starlark/tests/cli.star", "loaded_cli")
load("//starlark/tests/collectors.star", "loaded_collectors")
load("//starlark/tests/contract.star", "loaded_contract")
load("//starlark/tests/encoding.star", "loaded_encoding")
load("//starlark/tests/ensure.star", "loaded_ensure")
load("//starlark/tests/files.star", "loaded_files")
load("//starlark/tests/infra.star", "loaded_infra")
load("//starlark/tests/io.star", "loaded_io")
load("//starlark/tests/io_text.star", "loaded_io_text")
load("//starlark/tests/json.star", "loaded_json")
load("//starlark/tests/path.star", "loaded_path")
load("//starlark/tests/ps.star", "loaded_ps")
load("//starlark/tests/result.star", "loaded_result")
load("//starlark/tests/step.star", "loaded_step")
load("//starlark/tests/sysdetect.star", "loaded_sysdetect")
load("//starlark/tests/system.star", "loaded_system")
load("//starlark/tests/tools.star", "loaded_tools")
load("//starlark/tests/session.star", "loaded_session")
load("//starlark/tests/event.star", "loaded_event")
load("//starlark/tests/task.star", "loaded_task")
load("//starlark/tests/wmi.star", "loaded_wmi")
load("//starlark/tests/zip.star", "loaded_zip")
load("//starlark/tests/dns.star", "loaded_dns")
load("//starlark/tests/os.star", "loaded_os")
