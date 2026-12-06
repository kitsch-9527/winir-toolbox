# samples/lib/service/service_status.star —— 原子片段：服务运行态快照（svc.list 过滤）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]
# service_status(ctx, names) -> list
# ctx: @lib:ctx build_ctx 构造的方法集 struct（ctx.workdir()/log() 等，鸭子类型消费）
# names: 关注服务名列表（大小写不敏感匹配）
# 落盘 <workdir>/Services/sc_status.txt / sc_config.txt；返回 2 个 text-output 描述符。
# svc.list 失败 → warn 记录返回 []（现场契约：不中止整场）。
# 正名：原 services.star——与全量清单采集（lib/service/inventory.star / action/services）
# 同词两概念，正名 service_status（运行态快照）与 inventory（配置态全量）对偶。
# 减薄（Unix 拆过滤器）：Go svc_list 只返回纯 SCM 字段（fileInfo/@sha1/description 富化
# 已砍）；过滤/格式化拆为纯函数（filter_svc/fmt_status/fmt_config）——fixture 可单测，
# service_status() = 管道组合（枚举 → 过滤 → 格式化 → 落盘 → 描述符）。
# B 族（star 落盘）→ errors.msg + report.source 原语（官方库 ）：保留变换逻辑，
# 失败日志用 errors.msg 取人话、描述符用 report.source 装配（方言收敛）。

# 写入面声明（会话写入面契约）：目录叶子单源（Services/ 硬编码在本叶子，声明随事实走）
WRITES = [{"dir": "Services/", "mode": "exclusive"}]
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:svc", "svc")
load("@std:file", "file")
load("@std:log", "log")
load("@std:report", "report")
load("@std:errors", "errors")

def filter_svc(entries, names):
    lower = []
    for n in names:
        lower.append(n.lower())
    out = []
    for s in entries:
        if s.get("serviceName", "").lower() in lower:
            out.append(s)
    return out

def fmt_status(rows):
    lines = []
    for s in rows:
        name = s.get("serviceName", "")
        lines.append(name + "    " + s.get("state", "") + "    " + str(s.get("pid", "")))
    return "\n".join(lines)

def fmt_config(rows):
    lines = []
    for s in rows:
        name = s.get("serviceName", "")
        lines.append(name + "    " + s.get("startType", "") + "    " +
                     s.get("imagePath", "") + "    " + s.get("userName", ""))
    return "\n".join(lines)

def service_status(ctx, names):
    workdir = ctx.workdir()
    svcs_r = svc.list()
    if not svcs_r.ok:
 # Err.val = 结构化错误 dict；errors.msg 取人话（收敛）
        errmsg = errors.msg(svcs_r)
        ctx.log().warn_both(
            {"zh": "服务状态采集失败: " + errmsg,
             "en": "service list failed: " + errmsg},
            "service list failed: " + errmsg)
        return []
    rows = filter_svc(svcs_r.val, names)
    dest = path.join(workdir, "Services")
    fs.mkdir(dest)
    file.write_text(path = path.join(dest, "sc_status.txt"), content = fmt_status(rows)).unwrap()
    file.write_text(path = path.join(dest, "sc_config.txt"), content = fmt_config(rows)).unwrap()
    return [
        report.source("text-output", path.rel(workdir, path.join(dest, "sc_status.txt")), "更新服务状态", group = "Services"),
        report.source("text-output", path.rel(workdir, path.join(dest, "sc_config.txt")), "更新服务配置", group = "Services"),
    ]
