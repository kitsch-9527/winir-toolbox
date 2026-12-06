# samples/action/cli/ps.star —— 进程域命令
# 域模块形态：末尾导出 ps_cmds = struct(register = register)。
# list 全量枚举；find 按 name/pid 过滤；connections/modules/fileinfo/signature/
# token 以 pid 定位单进程。handler 渲染走 out.table（stdout）。

load("@std:cli", "cli")
load("@std:ps", "ps")
load("@std:out", "out")
load("@std:errors", "errors")

def _list(ctx):
    data = ps.list().unwrap_or([])
    out.table(data)

def _find(ctx):
 # pid flag 命中 → ps.filter 精确 pid；否则按 name 子串模糊（文档契约"按名称模糊查找"）。
 # process_find 是精确匹配（EqualFold 全名），库层 ps.filter 补齐子串过滤语义。
 # pid 与 name 互斥：pid!=0 时 name 被忽略；两者皆缺显式报错（避免误当空串静默全量）。
    pid = ctx.flag("pid")
    if pid != 0:
        out.table(ps.filter(ps.list().unwrap_or([]), pid = pid))
        return
    name = ctx.arg("name")
    if name == None or name == "":
 # usage 级：CLI 用法错误（clap 惯例 exit 2）
        errors.fail("CONFIG_MISSING_IF", keys = ["name", "pid"])
    out.table(ps.filter(ps.list().unwrap_or([]), name = name))

def _connections(ctx):
    out.table(ps.connections(pid = cli.int_arg(ctx, "pid")).unwrap_or([]))

def _modules(ctx):
    out.table(ps.modules(pid = cli.int_arg(ctx, "pid")).unwrap_or([]))

def _fileinfo(ctx):
    out.table(ps.file_info(pid = cli.int_arg(ctx, "pid")).unwrap_or([]))

def _signature(ctx):
    out.table(ps.signature(pid = cli.int_arg(ctx, "pid")).unwrap_or([]))

def _token(ctx):
    out.table(ps.token(pid = cli.int_arg(ctx, "pid")).unwrap_or([]))

def _threads(ctx):
 # 系统快照：线程表（dict{pid, threads} → 摊平成行渲染）
    info = ps.threads(pid = cli.int_arg(ctx, "pid")).unwrap_or({})
    out.table(info.get("threads", []))

def _handles(ctx):
 # 系统快照：句柄表（非提权下 type_name 可能部分为空——现场契约）
    info = ps.handles(pid = cli.int_arg(ctx, "pid")).unwrap_or({})
    out.table(info.get("handles", []))

def _openfiles(ctx):
 # 系统快照：有名字的文件句柄（比 handles 更有取证价值）
    info = ps.openfiles(pid = cli.int_arg(ctx, "pid")).unwrap_or({})
    out.table(info.get("files", []))

def _env(ctx):
 # 系统快照：PEB 环境块（跨位宽读取）
    info = ps.env(pid = cli.int_arg(ctx, "pid")).unwrap_or({})
    out.table(info.get("vars", []))

def _protection(ctx):
 # 系统快照：PPL 保护级别（Win8.1+；旧系统 err=版本不支持）
    out.table([ps.protection(pid = cli.int_arg(ctx, "pid")).unwrap_or({})])

def _windows(ctx):
 # 系统快照：全局顶层窗口表（无 pid 参数=全量；桌面会话证据面）
    out.table(ps.windows().unwrap_or({}).get("windows", []))

def _memory(ctx):
 # 系统快照：内存区域表（free 不落表；--limit 防超大进程爆屏）
    info = ps.memory(pid = cli.int_arg(ctx, "pid"),
                     max_regions = ctx.flag("limit")).unwrap_or({})
    out.table(info.get("regions", []))

def register(root):
    ps_cmd = cli.command("ps", short = "进程操作")

    cli.add_command(ps_cmd, "list", short = "进程列表", handler = _list)
    cli.add_command(ps_cmd, "find", short = "按名称/PID 查找进程",
        args = [{"name": "name", "desc": "进程名（如 explorer.exe）"}],
        flags = [{"name": "pid", "type": "int", "default": 0, "desc": "按 PID 过滤"}],
        handler = _find)
    cli.add_command(ps_cmd, "connections", short = "进程 TCP/UDP 连接",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _connections)
    cli.add_command(ps_cmd, "modules", short = "进程加载模块",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _modules)
    cli.add_command(ps_cmd, "threads", short = "进程线程表（system_scan）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _threads)
    cli.add_command(ps_cmd, "handles", short = "进程句柄表（system_scan；非提权类型名可能缺失）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _handles)
    cli.add_command(ps_cmd, "openfiles", short = "进程打开的命名文件（system_scan）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _openfiles)
    cli.add_command(ps_cmd, "env", short = "进程环境变量 PEB（system_scan）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _env)
    cli.add_command(ps_cmd, "protection", short = "进程保护级别 PPL（system_scan；Win8.1+）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _protection)
    cli.add_command(ps_cmd, "windows", short = "全局顶层窗口表（system_scan）", handler = _windows)
    cli.add_command(ps_cmd, "memory", short = "进程内存区域表（system_scan；free 不落表）",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}],
        flags = [{"name": "limit", "type": "int", "default": 8192, "desc": "区域数上限"}], handler = _memory)
    cli.add_command(ps_cmd, "fileinfo", short = "进程可执行文件信息",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _fileinfo)
    cli.add_command(ps_cmd, "signature", short = "进程签名信息",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _signature)
    cli.add_command(ps_cmd, "token", short = "进程令牌信息",
        args = [{"name": "pid", "required": True, "desc": "进程 PID"}], handler = _token)

    cli.add(root, ps_cmd)

ps_cmds = struct(register = register)
