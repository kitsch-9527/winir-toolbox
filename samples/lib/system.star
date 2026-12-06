# samples/lib/system.star
# 公共采集片段：系统环境采集（供产品/playbook load 组合；纯片段，不可独立执行）
#
# 契约（片段契约：fragment(ctx, ...params) -> list[描述符 dict]）：
# system(ctx) -> list
# ctx: @lib:ctx build_ctx 构造的方法集 struct（workdir()/pack()/prog()/log()/kind()/is_old()，鸭子类型消费）
# 在其下创建 system/，写入:
# <workdir>\system\sysinfo.log systeminfo 全文
# <workdir>\system\sysinfo.txt system.info+hardware 结构化字段（含硬件信息）
# <workdir>\system\procList.csv 进程列表（UTF-8 BOM）
# <workdir>\system\netports.csv 端口占用
# <workdir>\system\drvlist.csv 驱动列表
# 返回成功产物的 sources 描述符列表（module/output/label；调用方 rep.add(s) 注册）。
# ctx.is_old() 由 run 注入；事件日志不再内建——调用方显式组合 event_logs 叶子，避免双导出冲突。
# is_old(info) -> bool
# info 为 system.info() 返回值；按 os_version 是否 ^5. 判定 XP/2003。
#
# 只依赖 @std；禁止 load 任何产品层模块（公共片段库规则）。
# 会话单例：复合会话
# （ctx.session() 非空）→ 登记 + flush 闭包，执行推迟到 run_plan 汇点（无参合并 = 一次执行）；
# 单会话（run/直测）→ 原路径直写。singleton 语义单源于本叶子（WRITES 声明）。
# 内部基建收敛：进度日志/错误处理/XP 检测分别走 @std 的 step.run / Result 四选一 / sysdetect.is_old。
load("@lib:session", "session")
load("@std:log", "log")
load("@std:file", "file")
load("@std:fs", "fs")
load("@std:ps", "ps")
load("@std:net", "net")
load("@std:driver", "driver")
load("@std:command", "command")
load("@std:system", sysmod = "system")   # 这里 load 的是 @std:system（Go system_* 原语的 Result 包装）；
 # 本文件下方导出的是 samples/lib 的 system(ctx) 采集片段，职责不同。
load("@std:out", "out")
load("@std:step", "step")
load("@std:sysdetect", "sysdetect")
load("@std:path", "path")
load("@std:errors", "errors")
load("@std:report", "report")

# ── 采集点表（collect-table-design v1.0；B 族经 report.source 直接装配）─────────
SYS_INFO = {"module": "system-info"}
PROC_CSV = {"module": "process-list"}
NET_CSV  = {"module": "net-ports"}
DRV_CSV  = {"module": "driver-list"}

PROC_HEADERS = "name,pid,ppid,session_id,create_time,cpu_percent,working_set_kb,private_bytes_kb,path,command_line,user_name"
NET_HEADERS  = "Protocol,Local,Remote,ReadableState,Pid,ProcPath"
DRV_HEADERS  = "name,service_name,display_name,state,start_type,base,size_kb,path,company,version"

# 写入面声明（会话写入面契约）：会话根相对前缀；singleton = 复合会话登记-汇点一次执行
WRITES = [{"dir": "system/", "mode": "singleton"}]

def is_old(info):
 # 未知/缺失的 os_version 视为「非旧」（偏向现代，忠于旧行为）；sysdetect.is_old 对空串不匹配。
    return sysdetect.is_old(info)

def _csv_step(ctx, name, path, headers, collect):
 # 片段内 CSV 采集样板（Unix 单职）：step.run 进度 + out.csv + 失败 log.warn。
 # collect 返回已 unwrap 的数据（失败抛错，step.run 经 attempt 捕获）。成功返回 True。
    ok, val = step.run(name, collect)
    if ok:
        out.csv(val, path = path, bom = True, headers = headers)
        return True
 # step.run 失败值 = attempt dict {code, kind, params}；取 params.msg（对齐 leaf 迁移）
    errmsg = str(val.get("params", {}).get("msg", str(val)))
    ctx.log().warn_both({"zh": name + " 失败: " + errmsg, "en": name + " failed: " + errmsg},
                        name + " failed: " + errmsg)
    return False

def system(ctx):
 # 会话单例分支：复合会话登记不直写（无参合并 = 一次执行）；单会话直走 impl
    sess = ctx.session()
    if sess != None:
        session.add_flusher(sess, "system/", lambda: _system_impl(ctx))
        return []
    return _system_impl(ctx)

def _system_impl(ctx):
    dest = ctx.workdir()
    sys_dir = path.join(dest, "system")
    fs.mkdir(sys_dir)
    sources = []

 # systeminfo 全文（zh 上 cmd 输出 GBK 字节）——command.run 返回 Bytes，file.write_bytes
 # 逐字节原样落盘，不做字符集处理（证据保真；查看端按 auto/GBK 读）。取文本可走 command.text。
 # 注意：局部变量不可命名 out —— 会遮蔽上方 load 的 @std:out 模块，导致后续 out.csv 失效。
    ok, si = step.run("采集系统信息（systeminfo）", lambda: command.run(cmd = "systeminfo").unwrap())
    if ok:
        file.write_bytes(path = path.join(sys_dir, "sysinfo.log"), content = si).unwrap()
        sources.append(report.source(SYS_INFO["module"], path.rel(ctx.workdir(), path.join(sys_dir, "sysinfo.log")),
                                     "系统信息", group = "system"))
    else:
        errmsg = str(si.get("params", {}).get("msg", str(si)))
        ctx.log().warn_both(
            {"zh": "systeminfo 失败: " + errmsg, "en": "systeminfo failed: " + errmsg},
            "systeminfo failed: " + errmsg)

 # systeminfo 结构化字段（system.info + hardware）→ system/sysinfo.txt
    info_r = sysmod.info()
    hw_r = sysmod.hardware()
    if info_r.ok:
        info = info_r.val
        lines = []
        lines.append("主机名: " + str(info.get("computer_name", "")))
        lines.append("OS 名称: " + str(info.get("os_name", "")))
        lines.append("OS 版本: " + str(info.get("os_version", "")))
        lines.append("OS 构建: " + str(info.get("os_build", "")))
        lines.append("OS 架构: " + str(info.get("os_architecture", "")))
        lines.append("处理器数: " + str(info.get("processor_count", "")))
        lines.append("物理内存(MB): " + str(info.get("total_physical_mem_mb", "")))
        lines.append("可用内存(MB): " + str(info.get("available_physical_mem_mb", "")))
        lines.append("域: " + str(info.get("domain", "")))
        lines.append("系统启动时间: " + str(info.get("system_boot_time", "")))
        lines.append("系统区域: " + str(info.get("system_locale", "")))
        lines.append("时区: " + str(info.get("time_zone", "")))
        lines.append("注册用户: " + str(info.get("registered_user", "")))
        lines.append("注册组织: " + str(info.get("registered_org", "")))
        if hw_r.ok:
            lines.append("硬件信息: " + str(hw_r.val))
        file.write_text(path = path.join(sys_dir, "sysinfo.txt"), content = "\n".join(lines)).unwrap()
        sources.append(report.source(SYS_INFO["module"], path.rel(ctx.workdir(), path.join(sys_dir, "sysinfo.txt")),
                                     "系统信息(结构化)", group = "system"))
    else:
        errmsg = errors.msg(info_r)
        ctx.log().warn_both(
            {"zh": "systeminfo 结构化采集失败: " + errmsg,
             "en": "system info failed: " + errmsg},
            "system info failed: " + errmsg)

 # CSV 采集（_csv_step 收敛 3× 重复块；只列成功产物）
    if _csv_step(ctx, "进程列表（procList.csv）", path.join(sys_dir, "procList.csv"),
                 {"zh": PROC_HEADERS, "en": PROC_HEADERS}, lambda: ps.list().unwrap()):
        sources.append(report.source(PROC_CSV["module"], path.rel(ctx.workdir(), path.join(sys_dir, "procList.csv")),
                                     "进程列表", group = "system"))
    if _csv_step(ctx, "端口占用（netports.csv）", path.join(sys_dir, "netports.csv"),
                 {"zh": NET_HEADERS, "en": NET_HEADERS}, lambda: net.ports().unwrap()):
        sources.append(report.source(NET_CSV["module"], path.rel(ctx.workdir(), path.join(sys_dir, "netports.csv")),
                                     "端口占用", group = "system"))
    if _csv_step(ctx, "驱动加载（drvlist.csv）", path.join(sys_dir, "drvlist.csv"),
                 {"zh": DRV_HEADERS, "en": DRV_HEADERS}, lambda: driver.list().unwrap()):
        sources.append(report.source(DRV_CSV["module"], path.rel(ctx.workdir(), path.join(sys_dir, "drvlist.csv")),
                                     "驱动列表", group = "system"))

 # 事件日志不再内建（拆纯）——调用方显式组合 event_logs 叶子（频道/天数归产品常量），
 # 双导出冲突结构性消失（EventLogs/ 单写者）。
 # 日志纪律：片段只返回 sources，不做整场摘要 dict dump——进度走 step.run，失败走 log.write。
    return sources
