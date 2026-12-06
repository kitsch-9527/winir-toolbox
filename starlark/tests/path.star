# starlark/tests/path.star —— @std:path 纯函数 selftest（join / rel）
# 运行：toolbox-engage collect starlark/tests/path.star
load("@std:log", "log")
load("@std:path", "path")

# ── join：自动补 \，调用方永不写斜杠 ──────────────
pack = "C:\\workdir\\example_av"
log.assert(path.join(pack, "db") == "C:\\workdir\\example_av\\db",
    {"zh": "join 自动补反斜杠", "en": "join auto-inserts backslash"})
log.assert(path.join(pack, "db", "db") == "C:\\workdir\\example_av\\db\\db",
    {"zh": "join 多变参", "en": "join variadic"})
log.assert(path.join(pack, "logs&dmp") == "C:\\workdir\\example_av\\logs&dmp",
    {"zh": "join 无斜杠段（logs&dmp）", "en": "join bare segment"})

# ── join：边缘容错（剥首尾 \/，不出双斜杠）─────────
log.assert(path.join("a\\", "\\b") == "a\\b",
    {"zh": "join 剥首尾斜杠 → 无双斜杠", "en": "join strips edge slashes"})
log.assert(path.join("a", "/b") == "a\\b",
    {"zh": "join 剥前导正斜杠", "en": "join strips leading forward slash"})
log.assert(path.join("C:\\", "Windows") == "C:\\Windows",
    {"zh": "join 根目录段可接", "en": "join root dir segment"})

# ── join：空段跳过 / 全空 → "" ─────────────────────
log.assert(path.join("a", "", "b") == "a\\b",
    {"zh": "join 空段跳过", "en": "join skips empty parts"})
log.assert(path.join("") == "" and path.join() == "" and path.join("", "") == "",
    {"zh": "join 全空 → 空串", "en": "join all-empty -> empty string"})

# ── rel：报告输出契约（相对 base + 正斜杠）──────────
workdir = "C:\\workdir"
log.assert(path.rel(workdir, "C:\\workdir\\db\\f.log") == "db/f.log",
    {"zh": "rel 相对化 + 正斜杠", "en": "rel relativizes + forward slashes"})
log.assert(path.rel(workdir + "\\", "C:\\workdir\\db\\f.log") == "db/f.log",
    {"zh": "rel 容忍 base 尾随斜杠", "en": "rel tolerates trailing base slash"})
log.assert(path.rel(workdir, "C:\\workdir\\example_av\\fileTree.log") == "example_av/fileTree.log",
    {"zh": "rel 多级相对", "en": "rel multi-level relative"})
log.assert(path.rel(workdir, "db/f.log") == "db/f.log",
    {"zh": "rel 已在相对则原样", "en": "rel already-relative unchanged"})

# ── rel：不在 base 下 / 兄弟前缀守卫 ──────────────────
log.assert(path.rel("C:\\workdir", "C:\\workdir2\\f") == "C:\\workdir2\\f",
    {"zh": "rel 兄弟前缀不误截", "en": "rel sibling prefix not truncated"})
log.assert(path.rel("C:\\workdir", "D:\\other\\f") == "D:\\other\\f",
    {"zh": "rel 不在 base 下 → 原样返回", "en": "rel outside base -> unchanged"})
log.assert(path.rel("C:\\workdir", "C:\\workdir") == "",
    {"zh": "rel full==base → 空串", "en": "rel full==base -> empty"})

# ── norm：归一化路径（/ → \，剥 . 前缀，剥尾）──
log.assert(path.norm("a/b/c") == "a\\b\\c",
    {"zh": "norm 正斜杠→反斜杠", "en": "norm forward slash -> backslash"})
log.assert(path.norm(".\\a\\b") == "a\\b",
    {"zh": "norm 剥 .\\ 前缀", "en": "norm strips .\\ prefix"})
log.assert(path.norm("a\\b\\") == "a\\b",
    {"zh": "norm 剥尾随反斜杠", "en": "norm strips trailing backslash"})
log.assert(path.norm("a/b\\c") == "a\\b\\c",
    {"zh": "norm 混合斜杠→反斜杠", "en": "norm mixed slashes -> backslash"})
log.assert(path.norm("") == "",
    {"zh": "norm 空串→空串", "en": "norm empty -> empty"})

log.write("info", {"zh": "path 模块测试通过（join 自动拼接 + rel 输出契约 + norm 归一化）",
                   "en": "path module tests passed (join auto-join + rel contract + norm normalization)"})

loaded_path = True  # run_all 聚合导入锚点（官方库 ）
