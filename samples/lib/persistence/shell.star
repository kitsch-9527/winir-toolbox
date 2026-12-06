# samples/lib/persistence/shell.star —— 原子片段：Shell 扩展面（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# 经典持久化/劫持面三件（Autoruns 对位，纯用户态注册表）：
# approved Shell Extensions\Approved（HKLM/HKCU/WOW6432Node 三视图）
# context_menu ContextMenuHandlers（*/Directory/Directory\Background/Folder 四挂点）
# → CLSID → InprocServer32 DLL 解析
# overlays ShellIconOverlayIdentifiers（图标覆盖劫持经典位）
# 任一视图失败/缺键降级为空表不中止（现场形态多样）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:reg", "reg")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
SHELL_EXT = {"module": "shell-extension", "render": "json-table"}

APPROVED_KEYS = [
    "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Shell Extensions\\Approved",
    "HKLM\\SOFTWARE\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Shell Extensions\\Approved",
    "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Shell Extensions\\Approved",
]
CONTEXT_MENU_BASES = [
    "HKCR\\*\\shellex\\ContextMenuHandlers",
    "HKCR\\Directory\\shellex\\ContextMenuHandlers",
    "HKCR\\Directory\\Background\\shellex\\ContextMenuHandlers",
    "HKCR\\Folder\\shellex\\ContextMenuHandlers",
]
OVERLAY_KEY = "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Explorer\\ShellIconOverlayIdentifiers"

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源）
WRITES = [{"dir": "shell_ext/", "mode": "exclusive"}]

def shell_extensions(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "shell_ext")
    fs.mkdir(base)
    data_path = path.join(base, "shell_extensions.json")

    def _action():
        data = {
            "approved": _approved(),
            "context_menu": _context_menu(),
            "overlays": _overlays(),
        }
        out.json(data, path = data_path)
        return data
    return collect_t(SHELL_EXT, workdir, data_path, "Shell 扩展面", _action,
                     logger = ctx.log(), group = "shell_ext",
                     name = "采集 Shell 扩展（approved/菜单/覆盖）")

def _approved():
    rows = []
    for key in APPROVED_KEYS:
        items = reg.query(key = key, wrap = True).unwrap_or([])
        for it in items:
            rows.append({"clsid": it.get("name", ""), "description": it.get("data", ""),
                         "source": key})
    return rows

def _context_menu():
    rows = []
    for base in CONTEXT_MENU_BASES:
        keys = reg.list_keys(key = base, wrap = True).unwrap_or([])
        for k in keys:
            vals = reg.query(key = k.get("full_path", "")).unwrap_or({})
            clsid = vals.get("", "")
            rows.append({"name": k.get("name", ""), "key": base,
                         "clsid": clsid, "dll": _clsid_dll(clsid)})
    return rows

def _overlays():
    rows = []
    keys = reg.list_keys(key = OVERLAY_KEY, wrap = True).unwrap_or([])
    for k in keys:
        vals = reg.query(key = k.get("full_path", "")).unwrap_or({})
        clsid = vals.get("", "")
        rows.append({"name": k.get("name", ""), "clsid": clsid, "dll": _clsid_dll(clsid)})
    return rows

def _clsid_dll(clsid):
 # CLSID → 进程内服务器 DLL 路径（HKCR 合并视图；解析失败/缺失 → ""——
 # CLSID 本身已入证据，DLL 缺失（已卸载的幽灵扩展）本身就是结论）
    if clsid == "":
        return ""
    v = reg.query(key = "HKCR\\CLSID\\" + clsid + "\\InprocServer32").unwrap_or({})
    return v.get("", "")
