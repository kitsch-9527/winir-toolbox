# starlark/lib/path.star
# Windows 路径工具（Go path/filepath.Join/Rel 的 star 对应；Unix/KISS：一职一函数、显式无隐藏行为）。
#
# join(*parts) -> str
# 反斜杠 native 拼接——自动补 \，剥每段首尾 \/，空段跳过，全空 → ""。
# 调用方永不写 \ 与 +。不解析 ..，不重置绝对段（首段确立根）。
#
# rel(base, full) -> str
# 报告输出契约——full 相对 base + 正斜杠；full 不在 base 下（或为兄弟前缀）则原样返回。
#
# Usage:
# load("@std:path", "path")
# path.join(pack, "db", "db") # C:\workdir\example_av\db\db
# path.rel(workdir, path.join(pack, "fileTree.log")) # fileTree.log

def join(*parts):
    cleaned = [p.strip("\\/") for p in parts if p != ""]
    return "\\".join(cleaned)

def rel(base, full):
    if full == base:
        return ""
    if base.endswith("\\") or base.endswith("/"):
        prefix = base
    else:
        prefix = base + "\\"
    if full.startswith(prefix):
        return full[len(prefix):].strip("\\/").replace("\\", "/")
    return full

def norm(p):
 # 归一化路径：/ → \，剥 .\ 前缀，剥尾 \
    p = p.replace("/", "\\")
    if p.startswith(".\\"):
        p = p[2:]
    return p.rstrip("\\")

path = struct(
    join = join,
    rel = rel,
    norm = norm,
)
