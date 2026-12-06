# starlark/tests/report.star
# @std:report 声明式会话 v5 原生测试（确定性，无 live 系统）
# - 版本同步锁：KNOWN_RENDERERS + RENDERER_VERSION 正整数（RENDERERS 表已删，不在锁）
# - report.source 为唯一描述符装配入口；rep.add 仅注册
# - render 由 report.source 显式指定；未指定时按输出扩展名派生
# - 现场契约：render 非法 → badge=0 + error.log 警告；
# 输出序列化失败（collect 类型与输出扩展名不匹配）→ badge=1 + error + 继续（report.json 恒写）
# 运行：toolbox-engage collect starlark/tests/report.star（或经 go test TestStdlibSelfTest）

load("@std:report", "report")
load("@std:log", "log")
load("@std:json", "json")
load("@std:fs", "fs")
load("@std:errors", "errors")
load("@std:test", "test", "describe", "expect", "suite")

# ── 版本同步锁（与 downstream KNOWN_RENDERERS 对齐；RENDERERS 已删，不在锁）──
log.assert(report.KNOWN_RENDERERS ==
           ["csv-table", "json-table", "text-view", "hrlog-view", "reg-view", "evtx-view", "folder-view", "copy-view",
            "sqlite-view", "file-tree-view", "tree-view"],
    {"zh": "KNOWN_RENDERERS 应含 11 个渲染器（tree-view 为 process-tree 专用，系统快照启用）",
     "en": "KNOWN_RENDERERS should be 11 renderers (tree-view reserved for process-tree, enabled in system_scan batch)"})
log.assert(type(report.RENDERER_VERSION) == "int" and report.RENDERER_VERSION > 0,
    {"zh": "RENDERER_VERSION 应为正整数", "en": "RENDERER_VERSION should be positive int"})
log.assert(report.KNOWN_MODULES ==
           ["system-info", "text-output", "process-list", "net-ports", "driver-list",
            "services", "event-log", "registry-export", "software-list", "copy",
            "quick-fix", "registry-ubr", "file-version", "windows-log",
            "event-trace", "directory-tree", "startup-items", "startup-links",
            "process-detail", "pe-view", "window-list", "wmi-subscription", "system-extras",
            "scheduled-tasks", "process-tree", "shell-extension"],
    {"zh": "KNOWN_MODULES 应含 26 个模块（GUI 展示词汇；系统快照 +8）", "en": "KNOWN_MODULES should be 26 modules (system_scan batch +8)"})

ROWS = [{"name": "a", "pid": 1}, {"name": "b", "pid": 2}]

# report.session 现仅负责描述符累积与序列化；render 选择已收敛到 report.source。

# ── report.source：纯描述符装配入口（官方库 ， 手写样板收敛）──
def _source():
    test({"zh": "report.source 装配 module/output/label", "en": "report.source assembles module/output/label"}, lambda: _src_assembles())
    test({"zh": "report.source render 显式值优先", "en": "report.source explicit render wins"}, lambda: _src_render())
    test({"zh": "report.source 未指定 render 时按扩展名派生", "en": "report.source derives render from extension when omitted"}, lambda: _src_default_render())
    test({"zh": "report.source 未知 module → warn 仍返回描述符", "en": "report.source unknown module warns, still returns"}, lambda: _src_unknown())
    test({"zh": "report.source 显式 group 写入 / None/空串省略", "en": "report.source group present when explicit, omitted when None/empty"}, lambda: _src_group())
    test({"zh": "report.source files 成员清单写入 / 空省略", "en": "report.source files list present when given, omitted when empty"}, lambda: _src_files())
    test({"zh": "report.source files 成员 render 按后缀派生", "en": "report.source files member render derived from suffix"}, lambda: _src_files_render())
    test({"zh": "rep.add 缺必需键 fail 带定位（形状门禁）", "en": "rep.add fails loudly on missing required key"}, lambda: _add_missing_key())

def _add_missing_key():
    rep_min = _remember(report.session("shape", base = "build"))
    ok, err = attempt(lambda: rep_min.add({"module": "process-list"}))   # 缺 output/label
    expect(ok).toBe(False)
    expect(str(err).find("REPORT_BAD_DESCRIPTOR") >= 0 and str(err).find("output") >= 0).toBe(True)

def _src_assembles():
    d = report.source("process-list", "procList.csv", "进程列表")
    expect(d["module"]).toBe("process-list")
    expect(d["output"]).toBe("procList.csv")
    expect(d["label"]).toBe("进程列表")
    expect(d["render"]).toBe("csv-table")
    expect("group" in d).toBe(False)   # 缺省无 group（顶层单叶）

def _src_render():
    d = report.source("event-log", "evt.evtx", "事件", render = "evtx-view")
    expect(d["render"]).toBe("evtx-view")
 # 目录树（file-tree-view）：显式 render，后缀 .log/.txt 不参与（区别于进程树 tree-view）
    dt = report.source("directory-tree", "ExampleAV/fileTree.log", "文件树", render = "file-tree-view")
    expect(dt["render"]).toBe("file-tree-view")
    expect(dt["module"]).toBe("directory-tree")

def _src_default_render():
    d2 = report.source("text-output", "tree.json", "树")
    expect(d2["render"]).toBe("json-table")

def _src_unknown():
 # 未知 module → log.write warn（现场契约，不抛）；描述符照常返回。
    d = report.source("no-such-module", "x.txt", "X")
    expect(d["module"]).toBe("no-such-module")
    expect(d["output"]).toBe("x.txt")
    expect(d["label"]).toBe("X")

def _src_group():
 # group 显式非空 → 写入；None/空串 → 省略（设计 v1.1/无 group = 顶层单叶）
    d = report.source("process-list", "ExampleAV/proc/AgentDaemon.exe/data.json",
                      "AgentDaemon.exe 进程", group = "ExampleAV/proc")
    expect(d["group"]).toBe("ExampleAV/proc")
    d_none = report.source("process-list", "x.csv", "X", group = None)
    expect("group" in d_none).toBe(False)
    d_empty = report.source("process-list", "x.csv", "X", group = "")
    expect("group" in d_empty).toBe(False)

def _src_files():
 # files 文件夹源成员清单（report-folder-source v1.0）：非空 → 写入；空/None → 省略
    files = [{"path": "ExampleAV/db/config.db", "size": 123}, {"path": "ExampleAV/db/applog.db", "size": 456}]
    d = report.source("copy", "ExampleAV/db", "ExampleAV数据库", render = "copy-view", files = files)
    expect(d["render"]).toBe("copy-view")
    expect(d["files"]).toEqual([{"path": "ExampleAV/db/config.db", "size": 123, "render": "sqlite-view"},
                                {"path": "ExampleAV/db/applog.db", "size": 456, "render": "sqlite-view"}])
    d_empty = report.source("copy", "ExampleAV/db", "ExampleAV数据库", render = "copy-view", files = [])
    expect("files" in d_empty).toBe(False)
    d_none = report.source("copy", "ExampleAV/db", "ExampleAV数据库", render = "copy-view", files = None)
    expect("files" in d_none).toBe(False)

def _src_files_render():
 # files 成员 render 按后缀派生（report-folder-source v1.1）：已知后缀映射；未知默认 text-view；
 # 已带 render 的成员显式值保留。
 # 派生：.json→json-table、.reg→reg-view、.log→text-view、.txt→text-view、
 # .db→sqlite-view、.sqlite3→sqlite-view、无后缀→text-view
    files = [
        {"path": "a/data.json", "size": 1},
        {"path": "b/Software.reg", "size": 2},
        {"path": "c/x.log", "size": 3},
        {"path": "d/readme.txt", "size": 4},
        {"path": "e/bin.dat", "size": 5},
        {"path": "f/VERSION", "size": 6},
        {"path": "g/explicit.reg", "size": 7, "render": "text-view"},
        {"path": "h/data.sqlite", "size": 8},
    ]
    d = report.source("copy", "ExampleAV", "复制", render = "copy-view", files = files)
    renders = [m["render"] for m in d["files"]]
    expect(renders).toEqual(["json-table", "reg-view", "text-view", "text-view", "text-view", "text-view",
                             "text-view", "sqlite-view"])
 # 显式 render 保留（g 成员本应 reg-view，但显式给了 text-view）
    expect(d["files"][6]["render"]).toBe("text-view")
 # 大写后缀归一（.DB / .Sqlite3）
    upper = report.source("copy", "ExampleAV", "复制", render = "copy-view",
                          files = [{"path": "i/X.DB", "size": 9}, {"path": "j/Y.Sqlite3", "size": 10}])
    expect(upper["files"]).toEqual([{"path": "i/X.DB", "size": 9, "render": "sqlite-view"},
                                    {"path": "j/Y.Sqlite3", "size": 10, "render": "sqlite-view"}])
 # 原 list 未被原地修改（_enrich_files 返回新 list）
    expect("render" in files[0]).toBe(False)

describe("report.source", _source)

def _session_surface():
    test({"zh": "report.session surface 仅保留 add/write/finalize/dir/log", "en": "report.session surface keeps only add/write/finalize/dir/log"}, lambda: _session_surface_has_no_step())
    test({"zh": "report.session.add 仅注册 report.source 描述符", "en": "report.session.add registers report.source descriptor only"}, lambda: _session_add_registers_descriptor())

def _session_surface_has_no_step():
    rep_min = _remember(report.session("surface", base = "build"))
    names = sorted(dir(rep_min))
    expect(names).toEqual(["add", "dir", "finalize", "log", "write"])

def _session_add_registers_descriptor():
    rep_min = _remember(report.session("addonly", base = "build"))
    rep_min.add(report.source("registry-export", "reg/Software.reg", "导出注册表", render = "reg-view", group = "ExampleAV"))
    rep_min.add(report.source("event-log", "EventLogs/System.evtx", "事件日志(System)", render = "evtx-view"))
    rep_min.write("report.json")
    srcs = json.read(path = rep_min.dir() + "\\report.json", key = "sources").unwrap()
    expect(len(srcs)).toBe(2)
    expect(srcs[0]["module"]).toBe("registry-export")
    expect(srcs[0]["path"]).toBe("reg/Software.reg")
    expect(srcs[0]["label"]).toBe("导出注册表")
    expect(srcs[0]["render"]).toBe("reg-view")
    expect(srcs[0]["group"]).toBe("ExampleAV")        # 显式 group 经 _add_source 落盘
    expect("group" in srcs[1]).toBe(False)          # 无 group 的源不产生 group key（顶层单叶）

describe("report.session surface", _session_surface)

# ── 清理（对齐 logfile.star 的 defer 清理惯例）──
_REPS = []
def _remember(rep):
    _REPS.append(rep)
    return rep
def _cleanup():
    for r in _REPS:
        fs.remove(r.dir())
_cleanup()

suite.run()

log.write("info", {"zh": "report v5 selftest 通过", "en": "report v5 selftest passed"})

loaded_report = True  # run_all 聚合导入锚点（官方库 ）
