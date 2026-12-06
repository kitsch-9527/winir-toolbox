# starlark/tools/report.star
# Report generation and manifest finalization module
#
# v5（report-v5）：模块→渲染表出库。删 RENDERERS 路由表与 route()，render 由
# report.source 显式指定或按输出扩展名纯派生。
# 现场契约：render 非法（∉ KNOWN_RENDERERS）→ badge=0 + error.log 警告。
# 版本（RENDERER_VERSION）在标准库，与 downstream GUI 的 KNOWN_RENDERERS 版本同步（star 原生 selftest 锁定）。
# report-v6（报表 Go 死路径退役）：旧 report.write/manifest/finalize wrapper 与 Go 侧
# write_report/manifest builtin 一并删除——report.json 唯一 schema 是本模块 session（单一 schema）。
#
# 用法：
# load("@std:report", "report")
# rep = report.session("采集") # 输出目录 + logfile + 累积声明
# rep.add(report.source("process-list", "procList.csv", "进程列表", render = "json-table"))
# rep.add(report.source("registry-export", "reg/Software.reg", "registry导出"))
# rep.write("report.json") # 顶层 = GUI struct + renderer_version
# rep.finalize() # 打包（zip + manifest；enrich 迁 @lib:run 在 finalize 前跑）

load("@std:out", "out")
load("@std:log", "log")
load("@std:errors", "errors")
load("@std:logfile", "logfile")
load("@std:outdir", "outdir")
load("@std:util", "util")
load("@std:file", "file")
load("@std:path", "path")

# ── 渲染器契约（与 downstream KNOWN_RENDERERS 同步，selftest 锁定）──
# copy-view：module=copy 文件夹源（批量复制证据文件）专用渲染器，GUI 展示「文件复制证据源」+成员。
# folder-view：通用目录遍历源渲染器（保留兼容历史 report.json；新 copy 源走 copy-view）。
# sqlite-view：SQLite 数据库渲染器（成员后缀推导 .db/.sqlite/.sqlite3/.db3 → sqlite-view）。
# file-tree-view：目录树渲染器（fs.tree 文本产物，显式 render；区别于 report-json-design 既有的
# tree-view——后者保留给 module=process-tree 进程树专用组件，勿混用）。
KNOWN_RENDERERS = ["csv-table", "json-table", "text-view", "hrlog-view", "reg-view", "evtx-view",
                   "folder-view", "copy-view", "sqlite-view", "file-tree-view", "tree-view"]
RENDERER_VERSION = 3

# ── module 词汇契约（与 GUI 展示同步，selftest 锁定；GUI 消费 module 仅展示）──
# module 值由片段/产品产生、GUI 按它分组/展示。集中声明 + 运行时未知 → warn（badge 保持 0，
# 对齐未知 render 现场契约：单源问题不中止整场）。新增 module 必须入此枚举（selftest 锁）。
KNOWN_MODULES = ["system-info", "text-output", "process-list", "net-ports", "driver-list",
                 "services", "event-log", "registry-export", "software-list", "copy",
                 "quick-fix", "registry-ubr", "file-version", "windows-log",
                 "event-trace", "directory-tree", "startup-items", "startup-links",
                 "process-detail", "pe-view", "window-list", "wmi-subscription", "system-extras",
                 "scheduled-tasks", "process-tree", "shell-extension"]

# 格式 → render 派生（无显式 render 时按输出扩展名推断）
_FORMAT_RENDER = {"csv": "csv-table", "json": "json-table", "text": "text-view",
                  "reg": "reg-view", "evtx": "evtx-view"}

# files 成员后缀 → render 派生（report-folder-source-design v1.1：每个复制文件带渲染器字段）。
# 只映射到 GUI KNOWN_RENDERERS 已存在的值；未知后缀（dmp/dat/cab/dll/exe/无后缀...）→ text-view 默认。
# 2026-08-21：.db/.sqlite/.sqlite3/.db3 → sqlite-view（GUI sqlite-view 渲染器已就绪，解锁旧遗留项）。
_FILE_FORMAT_RENDER = {"csv": "csv-table", "json": "json-table", "reg": "reg-view",
                       "evtx": "evtx-view", "hrlog": "hrlog-view",
                       "txt": "text-view", "log": "text-view",
                       "db": "sqlite-view", "sqlite": "sqlite-view",
                       "sqlite3": "sqlite-view", "db3": "sqlite-view"}

def _file_render(path):
    ext = _ext_of(path).lower()
    return _FILE_FORMAT_RENDER.get(ext, "text-view")

def _enrich_files(files):
 # 给文件夹源成员清单每项补 render（缺则按成员路径后缀推理），返回新 list。
 # 显式优先：成员已自带 render 保留；缺 path/size 原样透传不抛（对齐 report.source 不抛的现场契约）。
 # 必须返回新 list：copy.star 返回的 files 会被调用方 += 合并复用，不得原地改共享 list。
    out = []
    for f in files:
        m = dict(f)
        if "render" not in m:
            m["render"] = _file_render(m.get("path", ""))
        out.append(m)
    return out

def _warn_unknown_render(state, module, info):
    rv = info.get("render", "")
    if rv != "" and rv not in KNOWN_RENDERERS:
        msg = ("module '" + module + "' 的 render '" + rv +
               "' 不在 KNOWN_RENDERERS，GUI 将降级为文件信息面板")
        state["log"].error(msg)
        log.write("warn", {"zh": msg, "en": msg})

def _warn_unknown_module(state, module):
 # 未知 module → badge=0 + warn（对齐未知 render 现场契约）；GUI 按通用文件处理。
    if module not in KNOWN_MODULES:
        msg = ("module '" + module + "' 不在 KNOWN_MODULES，GUI 将按通用文件处理（新增 module 需入枚举）")
        state["log"].error(msg)
        log.write("warn", {"zh": msg, "en": msg})

def _ext_of(output):
    idx = output.rfind(".")
    if idx < 0:
        return ""
    return output[idx + 1:]

def _source(module, output, label, render = None, group = None, files = None):
 # 纯描述符装配（官方库 report.source， ~15 处手写样板收敛）：
 # output 走 @std:path.rel 规范化到会话根相对路径；校验 module ∈ KNOWN_MODULES，
 # 未知 → warn（现场契约，不抛）；render = None 时按输出扩展名派生。
 # group = None/空串 → 省略（GUI 顶层单叶）；显式非空值则写入。分组由采集端段落显式传，
 # 本函数不替片段从 output 路径推导结构（设计 v1.1）。
 # files = 文件夹源成员清单 [{path, size}]（report-folder-source-design v1.0）；空 → 省略。
 # 成员 render 由本函数统一派生（缺则按成员路径后缀推理，未知 → text-view，v1.1）——调用方不带。
    if module not in KNOWN_MODULES:
        msg = ("module '" + module + "' 不在 KNOWN_MODULES，GUI 将按通用文件处理（新增 module 需入枚举）")
        log.write("warn", {"zh": msg, "en": msg})
    d = {"module": module, "output": path.rel("", output), "label": label,
         "render": render or _FORMAT_RENDER.get(_ext_of(output), "text-view")}
    if group != None and group != "":
        d["group"] = group
    if files != None and len(files) > 0:
        d["files"] = _enrich_files(files)
    return d

def _write_output(dir, output, data, headers):
 # 按输出扩展名序列化（csv 默认 bom=True：证据文件 UTF-8 BOM 惯例）
 # text：list[dict] 走 out.text（key: val 块）；标量（str/dict）原样写文本
 # （Go out_text 只收 list[dict]，selftest 的 text-output 用字符串 collect 验证现场契约）。
    full = path.join(dir, output)
    if _ext_of(output) == "csv":
        out.csv(data, path = full, bom = True, headers = headers)
        return "csv", full
    if _ext_of(output) == "json":
        out.json(data, path = full, indent = 2)
        return "json", full
    if type(data) == "list":
        out.text(data, path = full)
    else:
        file.write_text(path = full, content = str(data)).unwrap()
    return "text", full

def _add_source(state, source, summary = "", badge = 0, duration = 0, error = ""):
 # 描述符形状门禁：裸 dict 双轨消除后的机器检查——必需键缺失/非字符串 fail 响亮
 # （作者错误，非现场单源问题——后者走 _warn_unknown_* 的 warn 契约）
    for k in ("module", "output", "label"):
        if k not in source:
            errors.fail("REPORT_BAD_DESCRIPTOR", key = k, msg = "描述符缺必需键 '" + k + "'（module/output/label 必填）")
        if type(source[k]) != "string":
            errors.fail("REPORT_BAD_DESCRIPTOR", key = k, msg = "描述符键 '" + k + "' 应为 string，得 " + type(source[k]))
    idx = str(state["n"])
    state["n"] += 1
    module = source["module"]
    info = {"label": source["label"]}
    if "render" in source:
        info["render"] = source["render"]
    _warn_unknown_render(state, module, info)
    _warn_unknown_module(state, module)
    entry = {
        "path": source["output"],
        "module": module,
        "label": source["label"],
        "render": source.get("render", ""),
        "badge": badge,
        "duration": duration,
        "summary": summary,
        "error": error,
    }
    if "group" in source:
        entry["group"] = source["group"]   # 采集端显式 group（空串已由 _source 过滤）
    if "files" in source:
        entry["files"] = source["files"]   # 文件夹源成员清单 [{path, size}]
    state["sources"][idx] = entry
    return None

def session(name, base = None):
 # 输出目录（outdir.create）+ 文件日志（logfile）+ 声明累积（dict；star list 不可变）
    out_dir = outdir.create(name, base = base)
    lf = logfile.open(out_dir)
    state = {
        "dir": out_dir,
        "log": lf,
        "name": name,
        "sources": {},   # str(idx) -> source dict（声明顺序）
        "n": 0,
        "t0": util.ticks(),
    }

    def _add(source, summary = "", badge = 0, duration = 0, error = ""):
 # 唯一入口：注册 report.source 描述符（session 只序列化 report.json）。
        return _add_source(state, source, summary = summary, badge = badge, duration = duration, error = error)

    def _warn(msg):
 # 非步骤错误通道：logfile.error + 控制台 warn（收敛旧 playbook 手搓 _err）
        state["log"].error(msg)
        log.write("warn", {"zh": msg, "en": msg})
        return None

    def _write(output = "report.json", variables = None):
        t1 = util.ticks()
        total = (t1 - state["t0"]) / 1000.0
        n = state["n"]
        passed, failed, skipped = 0, 0, 0
        src_list = []
        for i in range(n):
            s = state["sources"][str(i)]
            src_list.append(s)
            if s["badge"] == 0:
                passed += 1
            elif s["badge"] == 1:
                failed += 1
            else:
                skipped += 1
        vars = {"output_dir": state["dir"]}
        if variables != None:
            for k, v in variables.items():
                vars[k] = v
        report_dict = {
            "config_name":  state["name"],
            "time":         util.time_format("2006-01-02T15:04:05"),
            "total_seconds": total,
            "summary":      {"total": n, "passed": passed, "failed": failed, "skipped": skipped},
            "sources":      src_list,
            "variables":    vars,
            "renderer_version": RENDERER_VERSION,
        }
        out.json(report_dict, path = path.join(state["dir"], output), indent = 2)
        return None

    def _finalize(remove_dir = False):
 # 打包单一 seam（manifest.json + zip，包 finalize_manifest；remove_dir 时打包后删除输出目录）。
 # enrich 已迁 star（@lib:run 在 rep.write 后、finalize 前调 enrich(ctx)——，cmd/enrich 退役）。
        finalize_manifest(output_dir = state["dir"], remove_dir = remove_dir)
        return None

    def _dir():
        return state["dir"]

    def _log():
 # 暴露内部 logfile 句柄（产品层 prepare 共享同一日志文件）
        return state["log"]

    return struct(
        add  = _add,
        write = _write,
        finalize = _finalize,
        dir  = _dir,
        log  = _log,
    )

# 报表 Go 死路径已退役（report-v6）：write_report/manifest builtin 与 legacy wrapper
# 一并删除——report.json 唯一 schema 是本模块 session 组装的 report_dict（单一 schema）。
report = struct(
    session = session,
    source = _source,
    KNOWN_RENDERERS = KNOWN_RENDERERS,
    RENDERER_VERSION = RENDERER_VERSION,
    KNOWN_MODULES = KNOWN_MODULES,
)
