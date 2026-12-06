# starlark/lib/file.star
# File information + io 快捷 module
#
# io+copy 重设计 + io-shrink：
# - `read` 移除，语义并入 `read_text`（避免两义）。
# - 句柄层（`open`/`open_text`）随 io-shrink 退役——io 表面收敛为快捷。
# - 快捷 `read_text`/`read_bytes`/`write_text`/`write_bytes` 经 err.wrap 包 Result
# （`read_bytes`/`read_text` 缺省 max_size_mb=10，超限 FILE_TOO_LARGE）。
# - info/signature/hash/icon 原语经 err.wrap 声明为 Result。
#
# Usage:
# load("@std:file", "file")
# info = file.info(path = "C:\\Windows\\notepad.exe").unwrap()
# sig = file.signature(path = "C:\\Windows\\notepad.exe").unwrap()
# hash = file.hash(path = "C:\\Windows\\notepad.exe", algo = "sha1").unwrap()
# txt = file.read_text(path = "C:\\data.txt").unwrap()
# bin = file.read_bytes(path = "C:\\a.bin").unwrap()
# file.write_text(path = "C:\\out.txt", content = "hi").unwrap()
# ico = file.icon(path = "C:\\Windows\\notepad.exe").unwrap() # PE 图标 bytes（.ico 原始字节）
# pe = file.pe(path = "C:\\Windows\\notepad.exe").unwrap() # PE 全景（头/节/导入/导出；非 PE → err 字段非硬错误）

load("@std:err", "err")

file = struct(
    info        = err.wrap(file_info),
    signature   = err.wrap(file_signature),
    hash        = err.wrap(file_hash),
    icon        = err.wrap(file_icon),
    link_target = err.wrap(file_link_target),   # .lnk 快捷方式 → 目标路径（非 .lnk/无目标 → ""，降级用 .lnk 本身）
    pe          = err.wrap(file_pe),            # PE 全景 dict（machine/sections/imports/exports；非 PE 记 err 不抛）
    read_text   = err.wrap(file_read_text),
    read_bytes  = err.wrap(file_read_bytes),
    write_text  = err.wrap(file_write_text),
    write_bytes = err.wrap(file_write_bytes),
)
