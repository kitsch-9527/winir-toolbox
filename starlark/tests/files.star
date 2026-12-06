# starlark/tests/files.star
# @std 文件模块原生测试（只读 + @lib:copy.copy_dir 确定性 build 目录）
# io+copy 重设计：旧 fs.copy_filtered 退役，本段迁移到 @lib:copy.copy_dir
# （v4 filter {pattern,depth,max_size_mb,max_age}——copy_dir 的唯一公开方言）。
# 运行：toolbox-engage collect starlark/tests/files.star

load("@std:log", "log")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:outdir", "outdir")
load("@lib:copy", "copy")

# ── fs.list（Result：unwrap_or 消化错误径）────────────────
entries = fs.list(path = "C:\\Windows").unwrap_or([])
log.assert(type(entries) == "list" and len(entries) > 0,
    {"zh": "fs.list(C:\\Windows) 应返回非空列表", "en": "fs.list(C:\\Windows) should return non-empty list"})

# ── file.info（kernel32.dll 在所有 Windows 上存在；v3 模块返回 Result）──
fi = file.info(path = "C:\\Windows\\System32\\kernel32.dll").unwrap_or(None)
log.assert(fi != None,
    {"zh": "file.info(kernel32.dll) 不应为 None", "en": "file.info(kernel32.dll) should not be None"})

# ── file.icon（新增原语：shell32.dll 有图标 → 非空 bytes（.ico 原始字节））──
icon = file.icon(path = "C:\\Windows\\System32\\shell32.dll").unwrap_or(b"")
log.assert(type(icon) == "bytes" and len(icon) > 0,
    {"zh": "file.icon(shell32.dll) 应返回非空 bytes（.ico 原始字节）", "en": "file.icon(shell32.dll) returns non-empty bytes"})

# ── @lib:copy.copy_dir（旧 fs.copy_filtered 迁移；v4 filter 方言）──
# 确定性，outdir.create + 清理。copy_dir 的 max_size_mb 是 int MiB（旧 float 阈值 0.001
# 无法表达 → 用 3MB 文件 vs 1MiB 阈值等价验证跳过语义）。
ROOT = outdir.create("copy_dir_selftest", base = "build")
SRC = ROOT + "\\src"

def _names(dir):
    out = []
    for e in fs.list(path = dir).unwrap_or([]):
        out.append(e.get("name"))
    return out

def _setup():
    fs.mkdir(SRC)
    fs.mkdir(SRC + "\\sub")
    file.write_text(path = SRC + "\\a.log", content = "log a").unwrap()
    file.write_text(path = SRC + "\\b.txt", content = "txt b").unwrap()
    file.write_text(path = SRC + "\\sub\\c.log", content = "nested log").unwrap()

# 1. pattern + depth=1：只复制根层 *.log，不递归
_setup()
d1 = ROOT + "\\d1"
fs.mkdir(d1)
copy.copy_dir(SRC, d1, {"vss": "off", "filter": {"pattern": "*.log", "depth": 1}})
log.assert("a.log" in _names(d1),
    {"zh": "pattern 应复制 a.log", "en": "pattern copies a.log"})
log.assert("b.txt" not in _names(d1),
    {"zh": "pattern 应跳过 b.txt", "en": "pattern skips b.txt"})
log.assert("sub" not in _names(d1),
    {"zh": "depth=1 不递归子目录", "en": "depth=1 no recursion"})

# 2. 递归（depth 缺省）：子目录 c.log 也复制（相对路径保留）
d2 = ROOT + "\\d2"
fs.mkdir(d2)
copy.copy_dir(SRC, d2, {"vss": "off", "filter": {"pattern": "*.log"}})
log.assert("c.log" in _names(d2 + "\\sub"),
    {"zh": "递归复制子目录 c.log", "en": "recursive copies sub/c.log"})

# 3. max_size_mb（int MiB）：3MB 文件在 1MiB 阈值下跳过
file.write_text(path = SRC + "\\big.txt", content = "x" * (3 * 1024 * 1024)).unwrap()
d3 = ROOT + "\\d3"
fs.mkdir(d3)
copy.copy_dir(SRC, d3, {"vss": "off", "filter": {"pattern": "*.txt", "max_size_mb": 1}})
log.assert("big.txt" not in _names(d3),
    {"zh": "max_size_mb 应跳过超大文件", "en": "max_size_mb skips big file"})

# 4. max_age=0（禁用）→ 全复制；max_age=100 年 → 新建文件必过
d4 = ROOT + "\\d4"
fs.mkdir(d4)
copy.copy_dir(SRC, d4, {"vss": "off", "filter": {"pattern": "*.txt", "max_age": 0}})
log.assert("big.txt" in _names(d4),
    {"zh": "max_age=0 禁用过滤全复制", "en": "max_age=0 disables age filter"})
d5 = ROOT + "\\d5"
fs.mkdir(d5)
copy.copy_dir(SRC, d5, {"vss": "off", "filter": {"pattern": "*.txt", "max_age": 36500}})
log.assert("big.txt" in _names(d5),
    {"zh": "max_age 100 年新建文件必过", "en": "max_age 100y fresh file passes"})

# 5. filter 缺省 → 无过滤全复制
d6 = ROOT + "\\d6"
fs.mkdir(d6)
copy.copy_dir(SRC, d6, {"vss": "off"})
log.assert("a.log" in _names(d6) and "b.txt" in _names(d6),
    {"zh": "filter 缺省全复制", "en": "filter default copies all"})

# 6. 源路径不存在 → copy_dir 报错（walk_filtered 抛，attempt 捕获）
ok_c, _ = attempt(lambda: copy.copy_dir(ROOT + "\\missing", d1, {"vss": "off"}))
log.assert(not ok_c,
    {"zh": "源路径不存在 → copy_dir 报错", "en": "missing source -> copy_dir errors"})

# 清理（对齐 logfile/report.star 的 defer 清理惯例）
fs.remove(ROOT)

log.write("info", {"zh": "files 模块测试通过", "en": "files module tests passed"})

loaded_files = True  # run_all 聚合导入锚点（官方库 ）
