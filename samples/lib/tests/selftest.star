# samples/lib/tests/selftest.star（片段库 selftest：@lib:run 端到端；官方库 归位）
load("@lib:run", "run", "run_plan")                        # build_env 直测段随迁移移除（@lib:ctx 测试覆盖）
load("@std:log", "log")
load("@std:json", "json")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:out", "out")
load("@std:windows", "windows")
# 共享测试 fixture：fake_ctx 方法面 = 真实 build_ctx（门禁在 test_util 加载时断言）
load("//lib/tests/test_util.star", "fake_ctx", "fresh_dir")
# 叶子片段：file_tree/version/copy 对 fixture 断言；reg_export/procs/event_logs/services
# 命中真实系统（注册表/进程/事件日志/服务），仅加载验证 load 图（@std:path 依赖解析），不调用
load("//lib/file/file_tree.star", "file_tree")
load("//lib/file/version.star", "version")
load("//lib/file/copy.star", "copy")
load("//lib/registry/reg_export.star", "reg_export")
load("//lib/process/procs.star", "procs", "rehash")
load("//lib/event/event_logs.star", "event_logs", ev_writes = "WRITES")
load("//lib/system.star", "system", sys_writes = "WRITES")   # 写入面声明（写入面契约）；复合单例测试见尾部
load("//lib/service/service_status.star", "service_status", "filter_svc", "fmt_status", "fmt_config")
# 系统快照新片段：窗口表/WMI 订阅/进程详情命中真实系统（桌面/SCM/WMI）——按叶子惯例
# 仅验证 load 图不调用；pe_scan/hosts_snapshot 环境确定性（notepad/hosts 全系统存在），
# 尾部做行为断言
load("//lib/process/detail.star", "proc_detail")
load("//lib/process/ptree.star", "render_tree", "ptree")
load("//lib/file/pe.star", "pe_scan")
load("//lib/windows/windows.star", "window_list")
load("//lib/persistence/wmi.star", "wmi_subscriptions")
load("//lib/system/extras.star", "extras", "hosts_snapshot")
# 产品组合片段由 samples/action 下的通用样例覆盖；本文件只测试 lib/ 片段契约。

FIX = "build\\frag_fix"                          # 假安装树（fs.mkdir）
def _fixture():
    fs.mkdir(FIX + "\\logs")
    file.write_text(path = FIX + "\\VERSION", content = "1.0.0").unwrap()
    file.write_text(path = FIX + "\\logs\\x.log", content = "log-line").unwrap()

# build_ctx 直测段随迁移移除（@lib:ctx 测试覆盖）；此处仅创建 fixture 供叶子/run 测试
_fixture()

# run 端到端（迷你产品；admin=False 跳过 check_admin；remove_dir=False 保留目录以断言 report.json）
# run() 返回 rep.dir()——selftest 确定性句柄，不再靠 _find 前缀匹配找最新会话目录。
def mini_product(ctx):
 # 集成：product 写 data.json（带 @sha1 引用 FIX 安装树）→ run 后 enrich(ctx)
 # 扫描该 @sha1 → 会话目录产 fileinfo_manifest.json（不注册为 source，report.json 不受影响）
    fi = file.info(path = FIX + "\\VERSION", sha1 = True).unwrap()[0]
    out.json([{"@sha1": fi.get("@sha1", ""), "path": FIX + "\\VERSION"}],
             path = ctx.workdir() + "\\data.json")
    return [{"module": "text-output", "output": "x.txt", "label": "x"}]
mini_dir = run({"name": "mini", "pack": "mini", "install_path": FIX,
     "admin": False, "remove_dir": False, "base": "build"}, mini_product)
mini_src = json.read(path = mini_dir + "\\report.json", key = "sources").unwrap()
log.assert(len(mini_src) == 1 and mini_src[0]["module"] == "text-output",
    {"zh": "run 端到端应注册迷你产品产物", "en": "run e2e"})
# 集成验收：@lib:run → enrich(ctx) 真实闭环——会话目录出现 fileinfo_manifest.json
mini_files = json.read(path = mini_dir + "\\fileinfo_manifest.json", key = "files").unwrap()
log.assert(type(mini_files) == "dict" and len(mini_files) == 1,
    {"zh": "run 后 enrich 应产 fileinfo_manifest.json（files 1 条）",
     "en": "run -> enrich e2e produces fileinfo_manifest.json"})

# ── CFG 契约校验（contract.check 结构化 errors.fail；attempt 捕获 dict code/kind）──
ok_n, e_n = attempt(lambda: run({"install_path": FIX, "admin": False}, mini_product))
log.assert(not ok_n and e_n["code"] == "CONFIG_MISSING_KEY" and e_n["params"]["key"] == "name",
    {"zh": "缺 name 应校验失败 CONFIG_MISSING_KEY(name)", "en": "missing name -> CONFIG_MISSING_KEY"})
ok_p, e_p = attempt(lambda: run({"name": "x", "install_path": FIX, "admin": False}, mini_product))
log.assert(not ok_p and e_p["code"] == "CONFIG_MISSING_KEY" and e_p["params"]["key"] == "pack",
    {"zh": "缺 pack 应校验失败 CONFIG_MISSING_KEY(pack)", "en": "missing pack -> CONFIG_MISSING_KEY"})
ok_s, e_s = attempt(lambda: run({"name": "x", "pack": "p", "admin": False}, mini_product))
log.assert(not ok_s and e_s["code"] == "CONFIG_MISSING_IF" and
           e_s["params"]["keys"] == '["install_path", "reg_base"]',
    {"zh": "缺 install_path/reg_base 应校验失败 CONFIG_MISSING_IF", "en": "missing both adapters -> CONFIG_MISSING_IF"})
ok_b, e_b = attempt(lambda: run({"name": "x", "pack": "p", "install_path": FIX,
                                 "reg_base": "HKLM\\X", "admin": False}, mini_product))
log.assert(not ok_b and e_b["code"] == "CONFIG_XOR" and
           e_b["params"]["keys"] == '["install_path", "reg_base"]',
    {"zh": "install_path+reg_base 并存应校验失败 CONFIG_XOR", "en": "both adapters present -> CONFIG_XOR"})

# ── config v2：kind 分派（installed 缺省严格 / system 宽松）──
ok_k, e_k = attempt(lambda: run({"name": "x", "pack": "p", "kind": "weird", "admin": False}, mini_product))
log.assert(not ok_k and e_k["code"] == "CONFIG_BAD_CHOICE" and e_k["params"]["value"] == "weird",
    {"zh": "未知 kind 应校验失败 CONFIG_BAD_CHOICE", "en": "unknown kind -> CONFIG_BAD_CHOICE"})
ok_sys, e_sys = attempt(lambda: run({"name": "sysok", "kind": "system", "admin": False,
                                     "base": "build", "remove_dir": False}, mini_product))
log.assert(ok_sys,
    {"zh": "system 无 pack/install_path 应通过", "en": "system without prog/pack passes"})
ok_bi, e_bi = attempt(lambda: run({"name": "x", "pack": "p", "kind": "system",
                                   "install_path": FIX, "reg_base": "HKLM\\X", "admin": False}, mini_product))
log.assert(not ok_bi and e_bi["code"] == "CONFIG_XOR",
    {"zh": "system 双路径并存仍应失败 CONFIG_XOR", "en": "both paths present fails regardless kind"})

# 默认 remove_dir=True：会话目录被清理、留 zip（交付契约）；zip 名 = 会话目录 + ".zip"
zip_dir = run({"name": "zipck", "pack": "z", "install_path": FIX, "admin": False,
     "base": "build"}, mini_product)
log.assert(file.info(path = zip_dir + ".zip").unwrap()[0]["exists"],
    {"zh": "默认 finalize 应产 zip", "en": "finalize zip"})

# ── 叶子片段（file_tree / version / copy 对 fixture 假安装树）──
# 共享 fixture fake_ctx（方法面 = 真实 @lib:ctx.build_ctx，test_util 加载时门禁断言
# 不漂移）：workdir=build、pack 自定目录、prog=FIX、kind=installed（config/cache 由
# fixture 假值兜底——@lib:copy 穿线 vss 会话默认 + 会话缓存，build_ctx 恒有）。
ctx = fake_ctx(workdir = "build", pack = "build\\leafpack", prog = FIX, kind = "installed")

tree_src = file_tree(ctx)
log.assert(len(tree_src) == 2 and
           tree_src[0]["module"] == "directory-tree" and tree_src[1]["module"] == "text-output" and
           tree_src[0]["label"] == "文件树" and tree_src[1]["label"] == "文件列表" and
           tree_src[0]["output"] == "leafpack/fileTree.log" and
           tree_src[1]["output"] == "leafpack/fileList.log" and
           tree_src[0]["group"] == "leafpack" and tree_src[1]["group"] == "leafpack" and
           tree_src[0]["render"] == "file-tree-view" and tree_src[1]["render"] == "text-view",
    {"zh": "file_tree 应返回 2 源（文件树=directory-tree/file-tree-view，文件列表=text-output/text-view）",
     "en": "file_tree 2 sources (tree=directory-tree/file-tree-view, list=text-output/text-view)"})

ver_src = version(ctx)
log.assert(len(ver_src) == 1 and ver_src[0]["module"] == "text-output" and
           ver_src[0]["label"] == "VERSION" and ver_src[0]["output"] == "leafpack/VERSION" and
           ver_src[0]["group"] == "leafpack",
    {"zh": "version 应返回 VERSION 源（output/group 相对 workdir）", "en": "version VERSION source"})

copied = copy(ctx, FIX + "\\logs", "build\\leafpack\\copied", {"depth": 1, "pattern": "*.log"})
log.assert(len(copied) == 1 and copied[0]["path"] == "leafpack/copied/x.log",
    {"zh": "copy 应返回成员 files 清单（x.log，path 相对 workdir）",
     "en": "copy returns files list (x.log, workdir-relative path)"})
def _copied_log():
    for e in fs.list(path = "build\\leafpack\\copied").unwrap_or([]):
        if e.get("name", "") == "x.log":
            return True
    return False
log.assert(_copied_log(), {"zh": "copy 应落盘 copied/x.log", "en": "copy lands copied/x.log"})

# ── 服务片段纯函数（fixture 假数据，不碰真实 SCM）──
# 减薄契约：过滤/格式化从 services() 拆出为纯函数，可对 fixture 单测。
SVC_FIX = [
    {"serviceName": "ExampleAVService", "state": "Running", "pid": 1234,
     "startType": "Auto",
     "imagePath": '"C:\\Program Files\\ExampleAV\\agent.exe" -k',
     "userName": "LocalSystem"},
    {"serviceName": "wscsvc", "state": "Stopped", "pid": 0,
     "startType": "Manual",
     "imagePath": "C:\\Windows\\System32\\svchost.exe -k LocalService",
     "userName": "LocalService"},
    {"serviceName": "Spooler", "state": "Running", "pid": 9876,
     "startType": "Auto",
     "imagePath": "C:\\Windows\\System32\\spoolsv.exe",
     "userName": "LocalSystem"},
]
r1 = filter_svc(SVC_FIX, ["exampleavservice"])
log.assert(len(r1) == 1 and r1[0]["serviceName"] == "ExampleAVService",
    {"zh": "filter_svc 应大小写不敏感命中 ExampleAVService", "en": "filter_svc case-insensitive hit"})
r2 = filter_svc(SVC_FIX, ["SPOOLER", "wscsvc"])
log.assert(len(r2) == 2,
    {"zh": "filter_svc 多名字应命中 2 个", "en": "filter_svc multi-name hit 2"})
log.assert(len(filter_svc(SVC_FIX, [])) == 0 and len(filter_svc(SVC_FIX, ["nosuch"])) == 0,
    {"zh": "filter_svc 空/未命中名单应返回空", "en": "filter_svc empty/no-match -> []"})
log.assert(fmt_status(r1) == "ExampleAVService    Running    1234",
    {"zh": "fmt_status 应输出精确文本行（4 空格分隔）", "en": "fmt_status exact status line"})
log.assert(fmt_status(r2) == "wscsvc    Stopped    0\nSpooler    Running    9876",
    {"zh": "fmt_status 多行 + pid=0 应输出 0", "en": "fmt_status multi-row + pid 0"})
log.assert(fmt_config(r1) ==
    'ExampleAVService    Auto    "C:\\Program Files\\ExampleAV\\agent.exe" -k    LocalSystem',
    {"zh": "fmt_config 应保留原始 imagePath（带引号参数）", "en": "fmt_config keeps raw imagePath"})
log.assert(fmt_config(filter_svc(SVC_FIX, ["spooler"])) ==
    "Spooler    Auto    C:\\Windows\\System32\\spoolsv.exe    LocalSystem",
    {"zh": "fmt_config 无引号 imagePath 应原样保留", "en": "fmt_config keeps unquoted imagePath"})

# ── procs.star rehash 重组合 @sha1（减薄后 process_find 不内建哈希；
# enrich 管线经 data.json 的 @sha1 引用做 fileinfo_manifest）──
SH_EXPECT = file.info(path = FIX + "\\VERSION", sha1 = True).unwrap()[0].get("@sha1", "")
log.assert(len(SH_EXPECT) == 12,
    {"zh": "fixture 文件应算出 12 位 @sha1", "en": "fixture yields 12-char @sha1"})
sh_row = rehash([{"path": FIX + "\\VERSION", "pid": 1}])
log.assert(sh_row[0]["@sha1"] == SH_EXPECT,
    {"zh": "rehash 应为有路径行填 @sha1", "en": "rehash fills @sha1 for path row"})
sh_keep = rehash([{"path": FIX + "\\VERSION", "@sha1": "keep12chars"}])
log.assert(sh_keep[0]["@sha1"] == "keep12chars",
    {"zh": "rehash 应保留已有 @sha1 不重算", "en": "rehash keeps existing @sha1"})
sh_nopath = rehash([{"pid": 2}])
log.assert(sh_nopath[0].get("@sha1", "") == "",
    {"zh": "rehash 无路径行不应填 @sha1", "en": "rehash skips no-path row"})

# ── 系统快照：新片段行为断言（环境确定性子集；窗口/WMI/进程详情仅 load 图）────
def _system_scan_frag():
 # 进程树纯函数：根/父子缩进/孤儿兜底（确定性，不触系统）
    tree = render_tree([
        {"pid": 1, "ppid": 0, "name": "System"},
        {"pid": 2, "ppid": 1, "name": "explorer.exe"},
        {"pid": 3, "ppid": 2, "name": "notepad.exe"},
        {"pid": 9, "ppid": 8, "name": "orphan.exe"},
    ])
    log.assert(len(tree) == 4 and tree[0].startswith("[1]") and tree[0].find("System") > 0,
        {"zh": "树根应为 pid=1 System", "en": "tree root is pid 1"})
    log.assert(tree[1].startswith("  [2]") and tree[2].startswith("    [3]"),
        {"zh": "父子缩进应逐层两空格", "en": "child indent two spaces per level"})
    log.assert(tree[3].startswith("[9]") and tree[3].find("orphan") > 0,
        {"zh": "孤儿（父不在清单）应挂顶层", "en": "orphan lands at root"})
 # 环防御：A(4)↔B(5) 互为父 → visited 守卫终止且都输出（不丢进程）
    cyc = render_tree([
        {"pid": 4, "ppid": 5, "name": "a.exe"},
        {"pid": 5, "ppid": 4, "name": "b.exe"},
    ])
    log.assert(len(cyc) == 2,
        {"zh": "孤儿环应全部输出且不死循环", "en": "cycle yields all rows and terminates"})

    d = fresh_dir("system_scan")
    ctx = fake_ctx(workdir = d.dir, kind = "system")
 # hosts 快照：hosts 全系统存在，字节级拷贝确定性
    hs = hosts_snapshot(ctx)
    log.assert(len(hs) == 1 and hs[0]["module"] == "system-extras",
        {"zh": "hosts 快照应产出 system-extras 描述符", "en": "hosts snapshot yields system-extras source"})
    ht = file.read_text(path = d.dir + "\\extras\\hosts.txt").unwrap_or("")
    log.assert(ht != "",
        {"zh": "hosts.txt 应有内容（字节级拷贝）", "en": "hosts.txt copied non-empty"})
 # PE 扫描：notepad.exe 全系统存在（Server Core 裁剪等极端场景优雅跳过）
    np = windows.sysroot() + "\\System32\\notepad.exe"
    if file.info(path = np).unwrap_or([{}])[0].get("exists"):
        ps_ = pe_scan(ctx, np)
        log.assert(len(ps_) == 1 and ps_[0]["module"] == "pe-view",
            {"zh": "PE 扫描应产出 pe-view 描述符", "en": "pe scan yields pe-view source"})
        pj = json.read(path = d.dir + "\\pe\\notepad.exe.pe.json", key = "machine").unwrap_or("")
        log.assert(pj != "",
            {"zh": "pe json 应含 machine 字段", "en": "pe json has machine field"})
    d.clean()

_system_scan_frag()

# ── 复合会话单例 + 写入面预检（会话契约）────────────────────────
# 双 plan 同叶子（system + event_logs）→ 登记合并（频道并集 + days 最宽）+ 汇点一次执行。
# 断言全部环境无关（非提权下 event.export 可能按频道失败 → warn 跳过，属现场契约）：
# ①system-info 只执行一次（2 sources：全文+结构化，无重复注册）
# ②event-log 频道无重复注册（≤4 且逐标签唯一）
# ③exclusive 写入面重叠 → CONFIG_WRITE_COLLISION 会话前置硬失败
def _sess_a(ctx):
    return system(ctx) + event_logs(ctx, ["System", "Application"], 1)

def _sess_b(ctx):
    return system(ctx) + event_logs(ctx, ["Application", "Security", "ForwardedEvents"], 0)

def _sess_compound():
    return run_plan({"name": "sesscmp", "admin": False, "base": "build", "remove_dir": False}, [
        {"config": {"name": "A", "kind": "system"}, "product": _sess_a, "writes": sys_writes + ev_writes},
        {"config": {"name": "B", "kind": "system"}, "product": _sess_b, "writes": sys_writes + ev_writes},
    ])

def _sess_assert(d):
    r = json.read(path = d + "\\report.json", key = "sources").unwrap()
    evs = []
    sysinfo = 0
    for s in r:
        m = s.get("module", "")
        if m == "event-log":
            evs.append(s.get("label", ""))
        if m == "system-info":
            sysinfo += 1
    log.assert(sysinfo == 2,
        {"zh": "system 应单例执行一次（2 sources 非 4）", "en": "system runs once (2 sources not 4)"})
    log.assert(len(evs) <= 4,
        {"zh": "event-log 应为频道并集（≤4 非重复导出）", "en": "event-log merged to channel union"})
    for lab in evs:
        n = 0
        for lab2 in evs:
            if lab2 == lab:
                n += 1
        log.assert(n == 1,
            {"zh": "event-log 每频道至多注册一次（无双写）", "en": "event-log channels registered once"})
    log.assert(file.info(path = d + "\\system\\sysinfo.log").unwrap()[0]["exists"],
        {"zh": "system 产物应在汇点落盘", "en": "system outputs flushed"})
    log.assert(file.info(path = d + ".zip").unwrap()[0]["exists"],
        {"zh": "复合会话应产出 zip", "en": "compound session zipped"})

def _sess_collide():
 # exclusive 重叠（reg/ 双 claim）→ 会话创建前 CONFIG_WRITE_COLLISION 硬失败
    run_plan({"name": "sesscollide", "admin": False, "base": "build"}, [
        {"config": {"name": "X", "kind": "system"}, "product": _sess_a,
         "writes": [{"dir": "reg/", "mode": "exclusive"}]},
        {"config": {"name": "Y", "kind": "system"}, "product": _sess_b,
         "writes": [{"dir": "reg/", "mode": "exclusive"}]},
    ])

def _compound_sess():
    d = _sess_compound()
    _sess_assert(d)
    ok, res = attempt(_sess_collide)
    log.assert(not ok and res.get("code") == "CONFIG_WRITE_COLLISION",
        {"zh": "写入面 exclusive 重叠应硬失败（CONFIG_WRITE_COLLISION）",
         "en": "exclusive write overlap fails with CONFIG_WRITE_COLLISION"})
    fs.remove(d)          # remove_dir=False → 精确清理会话目录与 zip
    fs.remove(d + ".zip")

_compound_sess()

# 清理（对齐 report.star selftest 惯例）
def _cleanup():
    for e in fs.list(path = "build").unwrap_or([]):
        n = e.get("name", "")
        if n.startswith("frag_fix") or n.startswith("envtest_") or \
           n.startswith("mini_") or n.startswith("zipck_") or n.startswith("leafenv_") or \
           n.startswith("sysok_") or n.startswith("ctrbk_") or n.startswith("system_scan_") or \
           n.startswith("sesscmp_") or n.startswith("sesscollide_"):
            fs.remove("build\\" + n)
    fs.remove("build\\leafpack")   # 叶子 fixture 产物目录（固定名，fs_remove 对不存在路径无害）
_cleanup()
