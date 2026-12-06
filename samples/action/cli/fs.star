# samples/action/cli/fs.star —— 文件系统域命令
# 域模块形态：末尾导出 fs_cmds = struct(register = register)，
# main.star 以 load("//action/cli/fs.star", "fs_cmds") 绑定（starlark-go load() 不能改名）。
# handler 收 ctx.arg/ctx.flag，渲染走 out.table（stdout）。

load("@std:cli", "cli")
load("@lib:copy", "copy")
load("@std:fs", "fs")
load("@std:out", "out")
load("@std:path", "path")

def _list(ctx):
    data = fs.list(path = ctx.arg("path")).unwrap_or([])
    out.table(data)

def _tree(ctx):
    data = fs.tree(path = ctx.arg("path")).unwrap_or([])
    out.table(data)

def _find(ctx):
 # fs.find 返回换行分隔文本（Go filepath.Walk），原样打印。
 # pattern 是位置参数（文档契约 winir-toolbox fs find <root> <pattern>，
 # filesystem_find 的 root/pattern 双必填）——不能当 flag。
    text = fs.find(root = ctx.arg("path"), pattern = ctx.arg("pattern")).unwrap_or("")
    out.table(text)

def _copy(ctx):
 # fs.copy 退役→ @lib:copy：文件 → copy_file（dest 目录语义 → basename
 # 追加），目录 → copy_dir。CLI 无会话 ctx → vss="off"（对齐旧 plain copy，无 VSS 依赖）。
    source = ctx.arg("source")
    dest = ctx.arg("dest")
    if fs.list(path = source).ok:
        r = copy.copy_dir(source, dest, {"vss": "off"})
        out.table({"total": r["total"], "failed": r["failed"],
                   "volume_full_abort": r["volume_full_abort"]})
    else:
 # 文件 → copy_file（dest 目录语义：basename 追加）。源先归一（正斜杠 → 反斜杠）
 # 再取 basename——对齐 copy_dir 入口规整（正斜杠源直接 rfind("\\") 会取到整串）。
 # fs.mkdir(dest) 保留旧 fs.copy 的 EnsureDir 语义（dest 目录不存在时创建）。
        src = source.replace("/", "\\")
        fname = src[src.rfind("\\") + 1:]
        fs.mkdir(dest)
        r = copy.copy_file(src, path.join(dest, fname), {"vss": "off"})
        out.table({"status": r["status"], "reason": r.get("reason")})

def register(root):
    fs_cmd = cli.command("fs", short = "文件系统操作")

    cli.add_command(fs_cmd, "list", short = "列出目录内容",
        args = [{"name": "path", "required": True, "desc": "目录路径"}], handler = _list)
    cli.add_command(fs_cmd, "tree", short = "目录树",
        args = [{"name": "path", "required": True, "desc": "目录路径"}], handler = _tree)
    cli.add_command(fs_cmd, "find", short = "按模式递归查找文件",
        args = [{"name": "path", "required": True, "desc": "搜索根目录"},
                {"name": "pattern", "required": True, "desc": "glob 模式"}], handler = _find)
    cli.add_command(fs_cmd, "copy", short = "复制文件/目录",
        args = [{"name": "source", "required": True, "desc": "源路径"},
                {"name": "dest", "required": True, "desc": "目标路径"}], handler = _copy)

    cli.add(root, fs_cmd)

fs_cmds = struct(register = register)
