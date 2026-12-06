# samples/lib/service/inventory.star —— 原子片段：服务全量清单（注册表枚举行组装）
# 契约：fragment 家族的纯行组装层（自 action/services/product.star 下沉）：
# collect_rows(include_drivers = False) -> list[行 dict]——纯行采集（无 ctx、无文件写、
# 无 @lib 依赖），只依赖 @std 能力原语（reg/svc/file/windows.expand）。
# CSV_HEADER：14 列英文表头（行形状声明；@sha1 亦入 CSV，便于对照 fileinfo_manifest.json）。
# 与 service_status.star 对偶（正名）：inventory = 配置态全量清单（注册表 SCM 枚举，
# 含 Kernel/FileSys 驱动，非提权可读，Type/Start/ImagePath 是配置唯一权威源）；
# service_status = 运行态快照（svc.list，state/pid 注册表没有）。
# 行组装知识（决策 A）：注册表为主 + svc.list 补运行时 state/pid（失败 → warn + 全行
# 保留、state/pid 空，不中止整场——由消费方编排层决定落盘/断言；本模块只产行）。
#
# cli 复用（解耦）：cli/svc 直接 load 本模块，不再穿透 action/services 产品模块——
# 改产品 CSV 表头/编排不再震荡 CLI 输出。
#
# 方言约束：starlark-go fork 无列表推导/生成器表达式/any/模块级 for —— 一律函数内显式循环。
load("@std:svc", "svc")
load("@std:reg", "reg")
load("@std:log", "log")
load("@std:file", "file")
load("@std:windows", "windows")
load("@std:errors", "errors")
load("@std:util", "util")

# CSV 英文表头（14 列，顺序即列序；@sha1 亦入 CSV，便于对照 fileinfo_manifest.json）
CSV_HEADER = "name,display_name,type,state,start_type,pid,path,module,company,version,description,exists,sha1,@sha1"

# ── 类型位常量（SCM SERVICE_TYPE，纯函数可单测）────────────
TYPE_KERNEL      = 0x1    # SERVICE_KERNEL_DRIVER
TYPE_FILE_SYS    = 0x2    # SERVICE_FILE_SYSTEM_DRIVER
TYPE_OWN_PROC    = 0x10   # SERVICE_WIN32_OWN_PROCESS
TYPE_SHARE_PROC  = 0x20   # SERVICE_WIN32_SHARE_PROCESS
TYPE_INTERACTIVE = 0x100  # SERVICE_INTERACTIVE_PROCESS

def _svc_key(name):
 # 服务注册表键（服务名是子键名，安全拼接）
    return "HKLM\\SYSTEM\\CurrentControlSet\\Services\\" + name

def _base_name(p):
 # 路径最后一段（容忍正反斜杠与尾部反斜杠）
    segs = p.replace("/", "\\").rstrip("\\").split("\\")
    return segs[-1] if len(segs) > 0 else p

def svchost_detected(exe):
 # svchost 是唯一 SCM DLL 宿主：可执行体 base 忽略大小写 == svchost.exe。
 # 用于 svchost 服务 ServiceDll 解析失败时的如实暴露（不回退成 svchost.exe）。
    return _base_name(exe).lower() == "svchost.exe"

# absolutize(p) -> 绝对路径候选：驱动 ImagePath 常见的 `\SystemRoot\...` 相对形态
# 归一为 `%SystemRoot%\...`（windows.expand 再展开）；含 %VAR% 的路径（REG_EXPAND_SZ
# 原值，如 `%SystemRoot%\System32\a.dll`）原样（expand 会展开，避免再前置 SystemRoot 翻倍）；
# 盘符/UNC 原样。
def absolutize(p):
    if p == "":
        return ""
    if p.startswith("\\SystemRoot\\"):
        return "%SystemRoot%\\" + p[len("\\SystemRoot\\"):]
    if ":" not in p and "%" not in p and not p.startswith("\\\\"):
        return "%SystemRoot%\\" + p
    return p

# type_label(t) -> SCM Type DWORD → 位格式（样本 `Own | Share` 忠实复现）：
# 0x1→Kernel 0x2→FileSys 0x10→Own 0x20→Share 0x100→Interactive，非零位 " | " join。
def type_label(t):
    if t <= 0:
        return ""
    parts = []
    if t & TYPE_KERNEL != 0:
        parts.append("Kernel")
    if t & TYPE_FILE_SYS != 0:
        parts.append("FileSys")
    if t & TYPE_OWN_PROC != 0:
        parts.append("Own")
    if t & TYPE_SHARE_PROC != 0:
        parts.append("Share")
    if t & TYPE_INTERACTIVE != 0:
        parts.append("Interactive")
    return " | ".join(parts)

# start_type_label(n) -> Start DWORD → SCM 命名（对齐 svc.list 原值，不映射 "Demand"）。
def start_type_label(n):
    if n == 0:
        return "Boot"
    if n == 1:
        return "System"
    if n == 2:
        return "Auto"
    if n == 3:
        return "Manual"
    if n == 4:
        return "Disabled"
    return "Unknown(" + str(n) + ")"

# ── 注册表值读取助手（reg.query Result → 干净值）───────────────────────────────
def _reg_str(result):
 # 单值 string；"(empty)"（空 SZ 哨兵）→ ""
    v = result.unwrap_or("")
    if v == "(empty)":
        return ""
    return v

def _reg_num(result):
 # DWORD 十进制字符串 → int；非数值/空 → -1
    v = result.unwrap_or("")
    if v == "" or v == "(empty)":
        return -1
    if not v.isdigit():
        return -1
    return int(v)

def _resolve_display(v):
 # 间接字符串（`@path,-resID`，Windows 存服务显示名的常见形态）→ 本地化显示名
 # （windows.indirect_string，SHLoadIndirectString）。
 # 非 @ → 原样；解析失败（如 oemXX.inf 形态）且含 `;` fallback → 取 `;` 后文本；
 # 否则原样（证据不丢）。
    if v == "" or v[0] != "@":
        return v
    r = windows.indirect_string(value = v).unwrap_or(v)
    if r == v and ";" in v:
        fb = v.split(";", 1)[1].strip()
        if fb != "":
            return fb
    return r

# ── 运行时状态（svc.list 补 Win32 state/pid；失败 → warn + 空，不中止）─────────
def _state_map():
    m = {}
    r = svc.list()
    if not r.ok:
        errmsg = errors.msg(r)
        log.write("warn", {"zh": "svc.list 失败（非管理员？）→ 状态/进程 ID 为空: " + errmsg,
                           "en": "svc.list failed (non-admin?) → state/pid empty: " + errmsg})
        return m
    for s in r.val:
        m[s.get("serviceName", "")] = (s.get("state", ""), s.get("pid", 0))
    return m

# _file_row(module) -> (exists, version, company, description, sha1, @sha1)
# 文件缺失/错误 → (False, "", "", "", "", "")（行保留、详细四列留空，审计看得到登记）。
def _file_row(module):
    if module == "":
        return (False, "", "", "", "", "")
    info = file.info(path = module, sha1 = True).unwrap_or(None)
    if info == None or len(info) == 0:
        return (False, "", "", "", "", "")
    f = info[0]
    if not f.get("exists"):
        return (False, "", "", "", "", "")
    return (True, f.get("company", ""), f.get("version", ""),
            f.get("description", ""), f.get("sha1", ""), f.get("@sha1", ""))

def _pid_str(pid):
 # 停止服务/驱动 pid=0 → 空；运行中 → 十进制串
    if pid == 0 or pid == "" or pid == None:
        return ""
    return str(pid)

# _service_row(name, state_map, include_drivers) -> dict 或 None：注册表枚举单服务。
# Type 缺失/非数值（非服务容器键）→ None（跳过）。
# include_drivers=False（默认）→ Type 位含 Kernel/FileSys 的驱动服务排除。
def _service_row(name, state_map, include_drivers):
    key = _svc_key(name)
    tn = _reg_num(reg.query(key = key, value = "Type"))
    if tn < 0:
        return None
    if not include_drivers and (tn & (TYPE_KERNEL | TYPE_FILE_SYS)) != 0:
        return None   # 驱动（Kernel/FileSys）默认不输出（CFG include_drivers opt-in）
    img = _reg_str(reg.query(key = key, value = "ImagePath"))
    disp = _resolve_display(_reg_str(reg.query(key = key, value = "DisplayName")))
    if disp != "" and disp[0] == "@":
        disp = name   # 引用缺失/typo 的 DLL 无法解析 → 服务名（对齐参考工具）
    st = _reg_num(reg.query(key = key, value = "Start"))
    exp_img = windows.expand(str = img).unwrap_or(img) if img != "" else ""
    exe, _ = util.parse_launch(exp_img)

 # 模块解析：统一试读 Parameters\ServiceDll（svchost 宿主服务的真实 DLL；
 # `-k <group>`/`-s <svc>`/`-p` 形态都指向同一位置）。
    dll = _reg_str(reg.query(key = key + "\\Parameters", value = "ServiceDll"))
    if dll != "":
        module = dll
    elif svchost_detected(exe):
        module = ""      # svchost 无 ServiceDll（篡改/损坏信号）→ 如实空，不回退 svchost.exe
    else:
        module = exe     # 直接服务：可执行体即模块（驱动 .sys 相对路径经 absolutize 归一）
    if module != "":
        module = windows.expand(str = absolutize(module)).unwrap_or(module)

    exists, company, version, description, sha1, sha1short = _file_row(module)
    (state, pid) = state_map.get(name, ("", 0))
    return {
        "name": name,
        "display_name": disp,
        "type": type_label(tn),
        "state": state,
        "start_type": start_type_label(st),
        "pid": _pid_str(pid),
        "path": exp_img,
        "module": module,
        "company": company,
        "version": version,
        "description": description,
        "exists": exists,
        "sha1": sha1,
        "@sha1": sha1short,
    }

# collect_rows(include_drivers=False) -> list[行 dict]：纯行采集（无 ctx、无文件写、无 @lib 依赖）。
# 只依赖 @std 能力原语（reg/svc/file/windows.expand）——落盘/渲染归消费方（产品编排层 / CLI stdout）。
# include_drivers=False（默认）→ 排除 Kernel/FileSys 驱动服务（Type 位判据）；True → 全量。
def collect_rows(include_drivers = False):
    state_map = _state_map()
    rows = []
    names = reg.list_keys(key = "HKLM\\SYSTEM\\CurrentControlSet\\Services").unwrap_or([])
    for name in names:
        row = _service_row(name, state_map, include_drivers)
        if row != None:
            rows.append(row)
    return rows
