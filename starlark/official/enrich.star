# starlark/official/enrich.star
# @lib:enrich —— 扫描式文件富化
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），不 import samples。
# 公开面只保留：dedup/resolve/change_log/enrich。scan/write_* 为 enrich(ctx) 内部细节。
# enrich(ctx) 薄编排：
# _scan(workdir) 读：fs.find 扫 *.json + file.read_text + json 解析提取 @sha1 引用
# dedup(refs) 逻辑：sha1 → {path 首见, source_files 合并}
# resolve(unique, c) 逻辑：cache.memo(c, file.info) → sha1 → FileInfo dict
# _write_manifest(w, m) 写：fileinfo_manifest.json（wrapper schema）
# _write_icons(w, m, c) 写：file.icon bytes → 落盘 icons/icon_<sha1[:12]>.ico
# change_log(w, unique) 写：同 path 映射到不同 sha1 → change_log.json
# enrich(ctx) 薄编排：_scan → dedup → resolve(会话 cache) → 三写
#
# 扫描式（自描述数据）：任何带 @sha1 的输出都被富化，无需片段登记；坏 JSON / 无 @sha1
# 行跳过（对齐 Go scanJSON skip-on-error）。解耦轴：读 vs 写分离、逻辑 vs I/O 分离、
# 格式适配器（现只 JSON，CSV 未来加分支）、显式数据流（refs/manifest/change_entries
# 阶段间传递）。不自我反馈：manifest 键是 sha1（无 @ 前缀），扫描不命中它。
#
# SetEngage 依赖：enrich 用 out.json（EngageOnly 编排 builtin，SetRun 不注册）→ 仅
# toolbox-engage 可加载。与 @lib:run 一致（run 本已 SetEngage-only，复合行动走 engage）。
#
# 用法：
# load("@lib:enrich", "enrich")
# enrich(ctx) # @lib:run 在 rep.write 后、rep.finalize 前调用

load("@lib:cache", "cache")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:json", "json")
load("@std:path", "path")
load("@std:out", "out")
load("@std:util", "util")

def _ts():
 # RFC3339 时间戳（对齐 cmd/enrich 的 time.Now().Format(time.RFC3339)）
    return util.time_format("2006-01-02T15:04:05Z07:00")

def _scan(workdir):
 # 扫描 workdir 下所有 *.json，提取带 @sha1 的行 → refs：[{sha1, path, source}]。
 # 支持 bare 数组 [..] 与 wrapped {"data":[..]} 两形态；path 回退 image_path；
 # source = 文件相对 workdir（path.rel，正斜杠）。
    refs = []
    files = fs.find(root = workdir, pattern = "*.json").unwrap_or("")
    for line in files.split("\n"):
        p = line.strip()
        if p == "":
            continue
        text = file.read_text(path = p).unwrap_or("")
        data = json.query(text, "@this").unwrap_or(None)
        if data == None:
            continue
        rows = []
        if type(data) == "list":
            rows = data
        elif type(data) == "dict":
            inner = data.get("data")   # 缺省 None（勿用默认 []，type([])==list 会误入）
            if type(inner) == "list":
                rows = inner
        for row in rows:
            if type(row) != "dict":
                continue
            sha1 = row.get("@sha1", "")
            if sha1 == "":
                continue
            fpath = row.get("path", "") or row.get("image_path", "")
            refs.append({"sha1": sha1, "path": fpath, "source": path.rel(workdir, p)})
    return refs

def dedup(refs):
 # refs → unique dict：sha1 → {path: 首见非空, source_files: [...]}。
 # starlark dict 保插入序 = 扫描确定性（Go 对齐；change_log 依赖此序）。
    unique = {}
    for r in refs:
        sha1 = r["sha1"]
        if sha1 not in unique:
            unique[sha1] = {"path": "", "source_files": []}
        e = unique[sha1]
        if e["path"] == "" and r["path"] != "":
            e["path"] = r["path"]
        e["source_files"].append(r["source"])
    return unique

def resolve(unique, c):
 # unique → manifest dict：sha1 → FileInfo dict。经 cache.memo(c, path, compute) 复用
 # （命中 / 失败值也缓存， 语义）；r.val[0] 取行并 pop @sha1——manifest 键无 @ 前缀，
 # 不自我反馈。compute 零参闭包捕获 p（= path），缓存值原样含 Result。
 # 形参名 c 避免遮蔽 @lib:cache 模块（load 绑定 cache）。
    manifest = {}
    for sha1 in unique:
        p = unique[sha1]["path"]
        if p == "":
            continue
        r = cache.memo(c, p, lambda: file.info(path = p, sha1 = True, signature = True))
        if r.ok and len(r.val) > 0:
            info = dict(r.val[0])
            info.pop("@sha1", None)
            if not info.get("exists"):
 # 缺失文件 → 不满足 manifest 不变量（值域=真实文件，Rust HashMap<Sha1,FileInfo>
 # 无 None 值），跳过——等价 filter_map。缺失信号隐式：输出 @sha1 引用 + manifest
 # 缺席即「文件缺失」（既定行为）。
                continue
            manifest[sha1] = info
    return manifest

def _write_manifest(workdir, manifest):
 # wrapper：{$schema_version:1, collected_at, total_files, files:{sha1:info}}
 # （对齐 cmd/enrich/enricher.go writeManifest）。
    out.json({"$schema_version": 1, "collected_at": _ts(),
              "total_files": len(manifest), "files": manifest},
             path = path.join(workdir, "fileinfo_manifest.json"), indent = 2)

def _write_icons(workdir, manifest, c):
 # 逐 info（sha1 非空 + path 非空）→ file.icon(path) 得 bytes → fs.mkdir icons →
 # file.write_bytes 直写；文件名 icon_<sha1[:12]>.ico（对齐 fileinfo.go:261）。
 # 同 path 跨 sha1 复用经 cache.memo（"icon:" 前缀与 resolve 的 path 键隔离；
 # 形参名 c 避免遮蔽 @lib:cache 模块）。icon 返 bytes，无 hex 中转。
    icons_dir = path.join(workdir, "icons")
    for sha1 in manifest:
        info = manifest[sha1]
        p = info.get("path", "")
        full_sha1 = info.get("sha1", "")
        if p == "" or full_sha1 == "":
            continue
        icon_bytes = cache.memo(c, "icon:" + p, lambda: file.icon(path = p).unwrap_or(b""))
        if len(icon_bytes) == 0:
            continue
        fs.mkdir(icons_dir)
        file.write_bytes(path = path.join(icons_dir, "icon_" + full_sha1[:12] + ".ico"), content = icon_bytes).unwrap()

def change_log(workdir, unique):
 # 遍历 unique（插入序 = 扫描确定性），同 path 映射到不同 sha1 → change 条目
 # {path, old_sha1, new_sha1, detected_by:"enrich", detected_at}（对齐 Go trackPathChange
 # 语义：tracker.m[path] 首见后不更新——old_sha1 恒为首见基准，多 sha1 变更不链式）；
 # 非空才写 change_log.json。
    seen = {}
    changes = []
    for sha1 in unique:
        p = unique[sha1]["path"]
        if p == "":
            continue
        if p in seen:
            if seen[p] != sha1:
                changes.append({"path": p, "old_sha1": seen[p], "new_sha1": sha1,
                                "detected_by": "enrich", "detected_at": _ts()})
        else:
            seen[p] = sha1   # 首见入表；此后不更新（锚定基准）
    if len(changes) > 0:
        out.json({"$schema_version": 1, "collected_at": _ts(), "changes": changes},
                 path = path.join(workdir, "change_log.json"), indent = 2)

def enrich(ctx):
 # 薄编排：workdir=ctx.workdir(); refs=scan; unique=dedup; manifest=resolve(会话 cache);
 # write_manifest → write_icons → change_log。无 @sha1 引用 → no-op（对齐 Go enrichAll
 # len(sha1Map)==0 直接返回）。manifest 键无 @ 前缀，enrich 自扫描不自我反馈。
    workdir = ctx.workdir()
    refs = _scan(workdir)
    unique = dedup(refs)
    if len(unique) == 0:
        return
    c = ctx.cache()
    manifest = resolve(unique, c)
    _write_manifest(workdir, manifest)
    _write_icons(workdir, manifest, c)
    change_log(workdir, unique)
