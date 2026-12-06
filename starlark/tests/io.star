# starlark/tests/io.star
# @std 文件 I/O 原语原生测试（file.write_text / fs.move / fs.remove / util.exe_dir / windows.trace）
# 运行：toolbox-engage collect starlark/tests/io.star
#
# 注意：file.info 走进程内缓存（同一路径二次查询返回旧结果），故本测试
# 只用「首次查询」做存在性断言，内容正确性由 Go 单测锁定。

load("@std:log", "log")
load("@std:file", "file")
load("@std:fs", "fs")
load("@std:util", "util")
load("@std:windows", "windows")

# ── 清理可能残留的测试目录 ──────────────────────────────
fs.remove("./test_io_selftest")

# ── util.exe_dir ──────────────────────────────────────────
d = util.exe_dir()
log.assert(type(d) == "string" and len(d) > 0,
    {"zh": "util.exe_dir 应返回非空目录", "en": "util.exe_dir should return non-empty dir"})

# ── file.write_text 创建（父目录自动创建）→ fs.move ────
# fs.move 成功本身即证明 file.write_text 已创建源文件。
file.write_text(path = "./test_io_selftest/nested/a.txt", content = "hello\n").unwrap()
fs.move("./test_io_selftest/nested/a.txt", "./test_io_selftest/b.txt")

# file.info 对缺失文件返回 exists=false，故直接断言（均为首次查询，缓存新鲜）
src_info = file.info(path = "./test_io_selftest/nested/a.txt").unwrap()
dst_info = file.info(path = "./test_io_selftest/b.txt").unwrap()
log.assert(src_info[0]["exists"] == False and dst_info[0]["exists"] == True,
    {"zh": "fs.move 后源消失、目标存在", "en": "fs.move: source gone, dest exists"})

# ── file.write_text append（不报错即通过）───────────────
file.write_text(path = "./test_io_selftest/b.txt", content = "world\n", append = True).unwrap()

# ── fs.remove 目录树 ─────────────────────────────────────
fs.remove("./test_io_selftest")
gone_info = file.info(path = "./test_io_selftest").unwrap()
log.assert(gone_info[0]["exists"] == False,
    {"zh": "fs.remove 应删除目录树", "en": "fs.remove should delete tree"})

# ── windows.trace 空 output 优雅报错（v3 模块返回 Result，不抛）──
trace_r = windows.trace(output = "")
log.assert(not trace_r.ok,
    {"zh": "windows.trace 空 output 应报错", "en": "windows.trace empty output should fail"})

log.write("info", {"zh": "io 模块测试通过", "en": "io module tests passed"})

loaded_io = True  # run_all 聚合导入锚点（官方库 ）
