# samples/lib/system/extras.star —— 组合片段：系统杂项快照（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# hosts_snapshot(ctx) hosts 原件字节级拷贝（证据保真，read_bytes→write_bytes）
# env_snapshot(ctx) 机器级环境变量（Session Manager\Environment 注册表面）
# boot_snapshot(ctx) 启动面：SecureBoot 状态（Win8+ 键，缺键优雅跳过）
# extras(ctx) 三者全跑（组合片段=纯拼接）
# A 族（collect_t 管线）；XP 兼容：缺键/缺文件 warn 不中止。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:reg", "reg")
load("@std:windows", "windows")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
SYS_EXTRAS = {"module": "system-extras", "render": "text-view"}
ENV_EXTRAS = {"module": "system-extras", "render": "json-table"}

HOSTS_PATH = "%SystemRoot%\\System32\\drivers\\etc\\hosts"
MACHINE_ENV_KEY = "HKLM\\SYSTEM\\CurrentControlSet\\Control\\Session Manager\\Environment"
SECUREBOOT_KEY = "HKLM\\SYSTEM\\CurrentControlSet\\Control\\SecureBoot\\State"

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源）
WRITES = [{"dir": "extras/", "mode": "exclusive"}]

def extras(ctx):
    sources = []
    for s in hosts_snapshot(ctx):
        sources.append(s)
    for s in env_snapshot(ctx):
        sources.append(s)
    for s in boot_snapshot(ctx):
        sources.append(s)
    return sources

def hosts_snapshot(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "extras")
    fs.mkdir(base)
    hosts = windows.expand(str = HOSTS_PATH).unwrap_or(HOSTS_PATH)
    data_path = path.join(base, "hosts.txt")

    def _action():
 # 字节级原样拷贝（hosts 可能含非 UTF-8 注释；证据保真不做字符集处理）
        content = file.read_bytes(path = hosts).unwrap()
        file.write_bytes(path = data_path, content = content).unwrap()
        return content
    return collect_t(SYS_EXTRAS, workdir, data_path, "hosts 原件", _action,
                     logger = ctx.log(), group = "extras",
                     name = "采集 hosts（" + hosts + "）")

def env_snapshot(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "extras")
    fs.mkdir(base)
    data_path = path.join(base, "machine_env.json")

    def _action():
        rows = reg.query(key = MACHINE_ENV_KEY, wrap = True).unwrap_or([])
        out.json(rows, path = data_path)
        return rows
    return collect_t(ENV_EXTRAS, workdir, data_path, "机器级环境变量", _action,
                     logger = ctx.log(), group = "extras",
                     name = "采集机器环境变量")

def boot_snapshot(ctx):
    workdir = ctx.workdir()
    base = path.join(workdir, "extras")
    fs.mkdir(base)
    data_path = path.join(base, "boot.json")

    def _action():
        data = {"secureboot_key_present": False, "uefi_secureboot": None}
 # Win8+ 才有 SecureBoot\State 键；缺键=旧系统/legacy 启动，属正常现场形态
        if reg.key_exists(SECUREBOOT_KEY):
            data["secureboot_key_present"] = True
            rows = reg.query(key = SECUREBOOT_KEY, wrap = True).unwrap_or([])
            data["uefi_secureboot"] = rows
        out.json(data, path = data_path)
        return data
    return collect_t(ENV_EXTRAS, workdir, data_path, "启动面（SecureBoot）", _action,
                     logger = ctx.log(), group = "extras",
                     name = "采集启动面（SecureBoot 状态）")
