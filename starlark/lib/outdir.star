# starlark/lib/outdir.star
# 输出根命名 + 目录骨架。收编逐 action 手搓的输出目录逻辑。
#
# 用法：
# load("@std:outdir", "outdir")
# root = outdir.create("example_av") # <exe_dir>\example_av_20260805_150405

load("@std:fs", "fs")
load("@std:path", "path")
load("@std:util", "util")

def _create(prefix, base = None):
    if base == None:
        base = util.exe_dir()
    ts = util.time_format("20060102_150405")
    root = path.join(base, prefix + "_" + ts)
    fs.mkdir(root)
    return root

outdir = struct(create = _create)
