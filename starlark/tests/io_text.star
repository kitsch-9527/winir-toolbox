# starlark/tests/io_text.star
# @std:file 快捷原语测试（io-shrink 后：句柄层/io.copy 退役，@std:io 模块删除）
# 覆盖：file.write_text/read_text/read_bytes 快捷 Result；append 追加；自动 MkdirAll。
# 运行：toolbox-engage collect starlark/tests/io_text.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@std:file", "file")
load("@std:fs", "fs")

T = "build\\io_text_selftest"

def _setup():
    fs.remove(T)
    fs.mkdir(T)

# ── 快捷（Result：err.wrap 包）──
def _shortcuts():
    test({"zh": "file.write_text → read_text 往返（UTF-8）",
          "en": "write_text -> read_text roundtrip"}, lambda: _shortcuts_impl())
    test({"zh": "file.write_bytes/read_bytes 原样字节",
          "en": "write_bytes/read_bytes raw bytes"}, lambda: _bytes_impl())
    test({"zh": "file.write_text append 追加",
          "en": "write_text append appends"}, lambda: _append_impl())

def _shortcuts_impl():
    p = T + "\\s.txt"
    r = file.write_text(path = p, content = "你好 io")
    expect(r.ok).toBe(True)
    got = file.read_text(path = p).unwrap()
    expect(got).toBe("你好 io")

def _bytes_impl():
    p = T + "\\b.bin"
    file.write_bytes(path = p, content = b"\x00\x01\xfe").unwrap()
    got = file.read_bytes(path = p).unwrap()
    expect(got).toBe(b"\x00\x01\xfe")

def _append_impl():
    p = T + "\\app.txt"
    file.write_text(path = p, content = "line1\n").unwrap()
    file.write_text(path = p, content = "line2\n", append = True).unwrap()
    expect(file.read_text(path = p).unwrap()).toBe("line1\nline2\n")

_setup()
describe("shortcuts", _shortcuts)
suite.run()

fs.remove(T)
loaded_io_text = True  # run_all 聚合导入锚点
