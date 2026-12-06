# samples/lib/persistence/wmi.star —— 原子片段：WMI 事件订阅持久化（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# root\subscription 三表联合：__EventFilter × __EventConsumer × __FilterToConsumerBinding
# ——无文件落地的持久化后门经典藏身处（Autoruns/WMI Backdoor 对位；纯用户态 WQL）。
# XP 起 root\subscription 即存在；三表任一失败降级为空表不中止（键感=现场常缺）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:wmi", "wmi")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
WMI_SUB = {"module": "wmi-subscription", "render": "json-table"}

SUB_SCOPE = "root\\subscription"

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源）
WRITES = [{"dir": "wmi_sub/", "mode": "exclusive"}]

def wmi_subscriptions(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "wmi_sub")
    fs.mkdir(base)
    data_path = path.join(base, "wmi_subscriptions.json")

    def _action():
        data = {
            "scope": SUB_SCOPE,
            "filters": _query("__EventFilter"),
            "consumers": _query("__EventConsumer"),
            "bindings": _query("__FilterToConsumerBinding"),
        }
        out.json(data, path = data_path)
        return data
    return collect_t(WMI_SUB, workdir, data_path, "WMI 事件订阅持久化", _action,
                     logger = ctx.log(), group = "wmi_sub",
                     name = "采集 WMI 订阅（三表联合）")

def _query(table):
 # 单表 WQL；失败 → 空表（现场权限/提供程序缺失是常态，warn 由 collect_t 收敛）。
    r = wmi.query(query = "SELECT * FROM " + table, scope = SUB_SCOPE)
    if not r.ok:
        return []
    return r.val.get("Rows", [])
