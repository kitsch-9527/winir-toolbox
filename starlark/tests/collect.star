# starlark/tests/collect.star —— @lib:collect 采集动作 runner 测试（官方库 ）
# 覆盖：成功→desc / 失败→warn+[] / on_error=abort 原样重抛 / desc 的 module/label/render 装配 /
# output rel 计算 / 未知 module warn（report.source 契约）。
# 全确定性：action 用 lambda 返回固定值或 errors.fail，无真实 I/O。
# 运行：toolbox-engage collect starlark/tests/collect.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:collect", "collect", "collect_t")
load("@std:errors", "errors")

STATE = {"warn_both": []}


def _reset_state():
    STATE["warn_both"] = []

def _mk_workdir():
    return "C:\\sess"

# ── 成功 → desc（module/output rel/label）──
def _ok():
    test({"zh": "成功 → [desc] 带 module/output/label", "en": "success -> [desc] with module/output/label"}, lambda: _ok_impl())
    test({"zh": "成功 render 透传", "en": "success render passthrough"}, lambda: _ok_render())
    test({"zh": "成功 group 透传 / 缺省省略", "en": "success group passthrough / default omitted"}, lambda: _ok_group())
    test({"zh": "成功 files 透传 / 缺省省略", "en": "success files passthrough / default omitted"}, lambda: _ok_files())

def _ok_impl():
    d = collect("C:\\sess", "复制文件", "copy", "C:\\sess\\out\\a.txt", "复制",
                lambda: "ok")
    expect(len(d)).toBe(1)
    expect(d[0]["module"]).toBe("copy")
    expect(d[0]["output"]).toBe("out/a.txt")
    expect(d[0]["label"]).toBe("复制")
    expect(d[0]["render"]).toBe("text-view")
    expect("group" in d[0]).toBe(False)   # 缺省无 group（顶层单叶）

def _ok_render():
    d = collect("C:\\sess", "事件日志", "event-log", "C:\\sess\\evt.evtx", "事件",
                lambda: "ok", render = "evtx-view")
    expect(d[0]["render"]).toBe("evtx-view")
    expect(d[0]["output"]).toBe("evt.evtx")

def _ok_group():
 # group 透传给 report.source（显式非空 → 写入；None/空串省略由 report.source 测覆盖）
    d = collect("C:\\sess", "采集进程", "process-list", "C:\\sess\\ExampleAV\\proc\\a.exe\\data.json",
                "a.exe 进程", lambda: "ok", group = "ExampleAV/proc")
    expect(d[0]["group"]).toBe("ExampleAV/proc")
    d_none = collect("C:\\sess", "拷贝", "copy", "C:\\sess\\x.txt", "X", lambda: "ok", group = None)
    expect("group" in d_none[0]).toBe(False)

def _ok_files():
 # files 文件夹源成员清单纯透传给 report.source（非空 → 写入；空/None 省略），
 # 成员 render 由 report.source 统一派生（report-folder-source-design v1.1；v1.2 .db → sqlite-view）。
    files = [{"path": "ExampleAV/db/config.db", "size": 123}]
    d = collect("C:\\sess", "复制ExampleAV数据库", "copy", "C:\\sess\\ExampleAV\\db", "ExampleAV数据库",
                lambda: "ok", render = "copy-view", files = files)
    expect(d[0]["render"]).toBe("copy-view")
    expect(d[0]["files"]).toEqual([{"path": "ExampleAV/db/config.db", "size": 123, "render": "sqlite-view"}])

# ── 失败 → warn + []（现场契约：不中止）──
def _fail_warn():
    test({"zh": "失败 → warn + []（不中止）", "en": "failure -> warn + [] (no abort)"}, lambda: _fail_impl())
    test({"zh": "失败 + logger → warn_both + []", "en": "failure + logger -> warn_both + []"}, lambda: _fail_logger_impl())

def _fail_impl():
    d = collect("C:\\sess", "查询注册表", "registry-export", "C:\\sess\\r.reg", "导出",
                lambda: errors.fail("REG_QUERY", key = "HKLM\\X"))
    expect(d).toEqual([])


def _fail_logger_impl():
    _reset_state()
    logger = struct(
        warn_both = lambda term_msg, file_msg = None: STATE["warn_both"].append(
            {"term": term_msg, "file": file_msg if file_msg != None else str(term_msg)}),
    )
    d = collect("C:\\sess", "查询注册表", "registry-export", "C:\\sess\\r.reg", "导出",
                lambda: errors.fail("REG_QUERY", key = "HKLM\\X"), logger = logger)
    expect(d).toEqual([])
    expect(len(STATE["warn_both"])).toBe(1)
    expect(STATE["warn_both"][0]["file"]).toContain("REG_QUERY")

# ── on_error="abort" → 原样重抛结构化 dict ──
def _abort():
    test({"zh": "on_error=abort → 原样重抛结构化 dict", "en": "on_error=abort -> raw rethrow"}, lambda: _abort_impl())

def _abort_impl():
    ok, e = attempt(lambda: collect("C:\\sess", "关键段", "copy", "C:\\sess\\x", "X",
                                    lambda: errors.fail("REG_QUERY", key = "HKLM\\Y"),
                                    on_error = "abort"))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("REG_QUERY")
    expect(e["kind"]).toBe("runtime")
    expect(e["params"]).toEqual({"key": "HKLM\\Y"})

# ── output rel：workdir 前缀剥离 + 正斜杠 ──
def _rel():
    test({"zh": "output 相对 workdir（正斜杠）", "en": "output rel to workdir (forward slash)"}, lambda: _rel_impl())

def _rel_impl():
    d = collect("C:\\sess", "拷贝", "copy", "C:\\sess\\sub\\data.txt", "数据",
                lambda: "ok")
    expect(d[0]["output"]).toBe("sub/data.txt")

# ── 未知 module → report.source warn 但仍返回描述符 ──
def _unknown_module():
    test({"zh": "未知 module → warn 仍返回描述符", "en": "unknown module warns, still returns desc"}, lambda: _unk_impl())

def _unk_impl():
    d = collect("C:\\sess", "未知模块", "no-such-module", "C:\\sess\\x.txt", "X",
                lambda: "ok")
    expect(d[0]["module"]).toBe("no-such-module")
    expect(d[0]["output"]).toBe("x.txt")
    expect(d[0]["label"]).toBe("X")

# ── collect_t：采集点表项接口（collect-table-design v1.0）──
def _table():
    test({"zh": "collect_t 表项 module/render 装配 + name 缺省", "en": "collect_t assembles point module/render, name defaults"}, lambda: _table_impl())
    test({"zh": "collect_t 表项形状错 fail（缺 module/未知键/非 dict）", "en": "collect_t rejects bad point shapes"}, lambda: _table_bad_impl())

def _table_impl():
    PT = {"module": "copy", "render": "copy-view"}
    d = collect_t(PT, "C:\\sess", "C:\\sess\\out\\a.txt", "复制", lambda: "ok")
    expect(len(d)).toBe(1)
    expect(d[0]["module"]).toBe("copy")
    expect(d[0]["render"]).toBe("copy-view")
    expect(d[0]["label"]).toBe("复制")
    d2 = collect_t({"module": "text-output"}, "C:\\sess", "C:\\sess\\b.txt", "文本", lambda: "ok")
    expect(d2[0]["module"]).toBe("text-output")

def _table_bad_impl():
    ok1, e1 = attempt(lambda: collect_t({"render": "x"}, "C:\\s", "C:\\s\\a", "L", lambda: "ok"))
    expect(ok1).toBe(False)
    expect(e1["code"]).toBe("CONFIG_BAD_TYPE")
    ok2, e2 = attempt(lambda: collect_t({"module": "copy", "bogus": 1}, "C:\\s", "C:\\s\\a", "L", lambda: "ok"))
    expect(ok2).toBe(False)
    expect(e2["code"]).toBe("CONFIG_BAD_TYPE")
    ok3, e3 = attempt(lambda: collect_t("copy", "C:\\s", "C:\\s\\a", "L", lambda: "ok"))
    expect(ok3).toBe(False)
    expect(e3["code"]).toBe("CONFIG_BAD_TYPE")

describe("collect ok", _ok)
describe("collect fail warn", _fail_warn)
describe("collect abort", _abort)
describe("collect rel", _rel)
describe("collect unknown module", _unknown_module)
describe("collect_t table", _table)

suite.run()

loaded_collect = True  # run_all 聚合导入锚点（官方库 ）
