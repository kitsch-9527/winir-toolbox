# samples/action/cli/util.star —— 工具合成域命令（zip/json/windows/file/version）
# 轻域合成按「文件不至于一命令一个文件」的 KISS 边界。域模块形态：
# 末尾导出 util_cmds = struct(register = register)。
# 子命令形态（矩阵声明的调用）：util zip pack / util json read /
# util windows path / util file info|hash|signature / util version。

load("@std:cli", "cli")
load("@std:zip", "zip")
load("@std:json", "json")
load("@std:windows", "windows")
load("@std:file", "file")
load("@std:util", "util")
load("@std:out", "out")

def _zip_pack(ctx):
 # @std:zip 的 builtin 参数是 source/target；CLI 层 arg 名 dest 映射到 target
    r = zip.pack(source = ctx.arg("source"), target = ctx.arg("dest")).unwrap_or("")
    out.table(r)

def _json_read(ctx):
    out.table(json.read(path = ctx.arg("path")).unwrap_or({}))

def _windows_path(ctx):
    out.table(windows.path(ctx.arg("folder")).unwrap_or(""))

def _file_info(ctx):
    out.table(file.info(path = ctx.arg("path"), sha1 = True).unwrap_or([]))

def _file_signature(ctx):
    out.table(file.signature(path = ctx.arg("path")).unwrap_or([]))

def _file_hash(ctx):
    out.table(file.hash(path = ctx.arg("path"), algo = ctx.flag("algo")).unwrap_or([]))

def _file_pe(ctx):
 # 系统快照：PE 全景（头/节/导入/导出；非 PE → err 字段单行展示）
    out.table([file.pe(path = ctx.arg("path")).unwrap_or({})])

def _version(ctx):
    out.table(util.version())

def register(root):
    util_cmd = cli.command("util", short = "工具操作（zip/json/windows/file/version）")

    zip_cmd = cli.command("zip", short = "压缩操作")
    cli.add_command(zip_cmd, "pack", short = "打包 ZIP",
        args = [{"name": "source", "required": True, "desc": "源目录"},
                {"name": "dest", "required": True, "desc": "目标 ZIP 文件"}], handler = _zip_pack)
    cli.add(util_cmd, zip_cmd)

    json_cmd = cli.command("json", short = "JSON 操作")
    cli.add_command(json_cmd, "read", short = "读取 JSON 文件",
        args = [{"name": "path", "required": True, "desc": "JSON 文件路径"}], handler = _json_read)
    cli.add(util_cmd, json_cmd)

    windows_cmd = cli.command("windows", short = "Windows 特殊目录")
    cli.add_command(windows_cmd, "path", short = "特殊目录路径",
        args = [{"name": "folder", "required": True, "desc": "目录标识（如 Desktop）"}], handler = _windows_path)
    cli.add(util_cmd, windows_cmd)

    file_cmd = cli.command("file", short = "文件操作")
    cli.add_command(file_cmd, "info", short = "文件信息",
        args = [{"name": "path", "required": True, "desc": "文件路径"}], handler = _file_info)
    cli.add_command(file_cmd, "hash", short = "文件哈希",
        args = [{"name": "path", "required": True, "desc": "文件路径"}],
        flags = [{"name": "algo", "default": "sha1", "desc": "哈希算法"}], handler = _file_hash)
    cli.add_command(file_cmd, "signature", short = "文件签名",
        args = [{"name": "path", "required": True, "desc": "文件路径"}], handler = _file_signature)
    cli.add_command(file_cmd, "pe", short = "PE 全景：头/节/导入/导出（system_scan）",
        args = [{"name": "path", "required": True, "desc": "PE 文件路径"}], handler = _file_pe)
    cli.add(util_cmd, file_cmd)

    cli.add_command(util_cmd, "version", short = "显示版本信息", handler = _version)

    cli.add(root, util_cmd)

util_cmds = struct(register = register)
