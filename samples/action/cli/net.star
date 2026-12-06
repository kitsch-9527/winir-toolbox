# samples/action/cli/net.star —— 网络域命令
# 域模块形态：末尾导出 net_cmds = struct(register = register)。
# ports 带 all/tcp/udp 过滤 flag；adapter-detail 可选 name。handler 渲染走 out.table。

load("@std:cli", "cli")
load("@std:net", "net")
load("@std:out", "out")

def _ports(ctx):
    data = net.ports(all = ctx.flag("all"), tcp = ctx.flag("tcp"), udp = ctx.flag("udp")).unwrap_or([])
    out.table(data)

def _wfp(ctx):
    out.table(net.wfp().unwrap_or([]))

def _if(ctx):
    out.table(net.interface().unwrap_or([]))

def _route(ctx):
    out.table(net.route().unwrap_or([]))

def _adapter_detail(ctx):
 # name 可选：缺省不带 name（builtin name 空 → 全部网卡）；不能传 None
 # （UnpackArgs 拒绝 NoneType → err.safe 吞成静默空输出）。
    name = ctx.arg("name")
    if name == None:
        out.table(net.adapter_detail().unwrap_or([]))
    else:
        out.table(net.adapter_detail(name = name).unwrap_or([]))

def register(root):
    net_cmd = cli.command("net", short = "网络操作")

    cli.add_command(net_cmd, "ports", short = "端口占用",
        flags = [{"name": "all", "type": "bool", "default": False, "desc": "全部连接"},
                 {"name": "tcp", "default": "", "desc": "仅 TCP（all/tcp/udp 为空时全部）"},
                 {"name": "udp", "default": "", "desc": "仅 UDP（all/tcp/udp 为空时全部）"}],
        handler = _ports)
    cli.add_command(net_cmd, "wfp", short = "Windows 筛选平台规则", handler = _wfp)
    cli.add_command(net_cmd, "if", short = "网络接口列表", handler = _if)
    cli.add_command(net_cmd, "route", short = "路由表", handler = _route)
    cli.add_command(net_cmd, "adapter-detail", short = "网卡适配器详情",
        args = [{"name": "name", "desc": "适配器名称"}], handler = _adapter_detail)

    cli.add(root, net_cmd)

net_cmds = struct(register = register)
