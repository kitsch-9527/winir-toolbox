# starlark/tools/test.star
# bun 风格测试框架（@std:test）：test/describe + 逐 test 隔离运行器 + fail-at-end。
# collector 模型：test()/describe() 只注册不执行；suite.run() 统一执行，每个 test 体
# 用 attempt 包裹——一个用例失败不中断其余，跑完汇总，失败 fail-at-end（assert 冒泡）。
# starlark struct 不可调用：test 是函数，describe 是函数，suite 是 struct（skip/only/hooks/mock/run）。
#
# 用法：
# load("@std:test", "test", "describe", "suite")
# def _g():
# test("unwrap ok", lambda: expect(Ok(1).unwrap()).toBe(1))
# describe("err", _g)
# suite.run() # 文件尾必调
#
# 自测接口（高级）：suite.collect(fn) 建独立合成套件，suite.execute(suite) 返回汇总不抛，
# suite.finalize(summary) 双语汇总 + fail-at-end（run = execute(自身) + finalize）。
#
# ── 双方言边界──
# @std:test = 开发期测试框架，仅用于标准库自测（starlark/tests/）；新开发测试默认走这里。
# 产品/片段的运行时自检用 log.assert（POST 产物检查，现场 collect 也跑）——是生产自检，
# 不是开发测试方言；现有 log.assert 测试保持原样，不迁到 @std:test。
# 原因：本模块是唯一豁免引擎冻结+开递归的 stdlib 模块；产品测试用它会把该特殊处理拖进产品层。

load("@std:file", "file")
load("@std:log", "log")
load("@std:path", "path")
load("@std:util", "util")

# ── 套件树：node = {name, tests, children, hooks..., parent} ──
def _new_node(name, parent):
    return {"name": name, "tests": [], "children": [],
            "beforeAll": [], "afterAll": [], "beforeEach": [], "afterEach": [], "parent": parent}

_ROOT = _new_node(None, None)
_CUR = [_ROOT]       # 当前注册节点（list 包可变，闭包捕获）
_ONLY_SEEN = [False] # 出现过 suite.only
_CUR_TEST = [None]   # 当前执行 test 的完整路径（snapshot key）

def _node():
    return _CUR[0]

def _name_str(n):
    if type(n) == "string":
        return n
    return n.get("en", n.get("zh", "?"))

# ── 注册（collector：只注册不执行）──
def _add_case(name, fn, skip, only):
    if only:
        _ONLY_SEEN[0] = True
    _node()["tests"].append({"name": _name_str(name), "fn": fn, "skip": skip, "only": only})

def test(name, fn):
    _add_case(name, fn, False, False)

# hooks：注册到当前节点（describe 作用域）。执行语义在 _run_node/_run_test：
# 嵌套 describe 时外层 beforeEach 先跑、内层 afterEach 先跑；afterEach 失败后仍跑。
def _hook(kind):
    return lambda fn: _node()[kind].append(fn)

def describe(name, fn):
    node = _new_node(_name_str(name), _node())
    _node()["children"].append(node)
    _CUR[0] = node
    fn()
    _CUR[0] = node["parent"]

# ── 执行（逐 test 隔离）──
def _err_msg(e):
 # e 是 attempt 失败 dict {code, kind, params}；纯 assert 错误 → OPAQUE_ERROR + params.msg
    if e.get("code") == "OPAQUE_ERROR":
        return e.get("params", {}).get("msg", "unknown error")
    parts = ["FAIL[" + e["code"] + "]"]
    p = e.get("params", {})
    for k in p:
        parts.append(k + "=" + str(p[k]))
    return " ".join(parts)

def _run_test(t, path, b4e, a4e, only_seen):
    rec = {"path": path + t["name"], "status": "skip", "msg": None}
    if t["skip"] or (only_seen and not t["only"]):
        return rec
    def _body():
        for f in b4e:
            f()
        return t["fn"]()
    _CUR_TEST[0] = rec["path"]   # body 内的 toMatchSnapshot 才能读到当前 test 路径作 key
    ok, err = attempt(lambda: _body())
    if not ok:
        rec["status"] = "fail"
        rec["msg"] = _err_msg(err)
    else:
        rec["status"] = "pass"
 # afterEach 无论成败都跑（starlark 无 try/finally，用二次 attempt）
    for f in a4e:
        aok, aerr = attempt(f)
        if not aok and rec["status"] == "pass":
            rec["status"] = "fail"
            rec["msg"] = "afterEach failed: " + _err_msg(aerr)
    return rec

def _fail_all(node, path, msg, out):
    for t in node["tests"]:
        out.append({"path": path + t["name"], "status": "fail", "msg": msg})
    for c in node["children"]:
        _fail_all(c, path + c["name"] + " › ", msg, out)

def _run_node(node, path, b4e, a4e, only_seen, out):
    ba_ok = True
    for f in node["beforeAll"]:
        ok, err = attempt(f)
        if not ok:
            ba_ok = False
            _fail_all(node, path, "beforeAll failed: " + _err_msg(err), out)
            break
    if not ba_ok:
        for f in node["afterAll"]:
            attempt(f)
        return
    nb4 = b4e + node["beforeEach"]
    na4 = node["afterEach"] + a4e
    for t in node["tests"]:
        out.append(_run_test(t, path, nb4, na4, only_seen))
    for c in node["children"]:
        _run_node(c, path + c["name"] + " › ", nb4, na4, only_seen, out)
    for f in node["afterAll"]:
        attempt(f)

# ── snapshot（确定性序列化 + __snapshots__/ 存储，删 .snap 即更新）──

def _ser(v):
    t = type(v)
    if t == "list":
        return "[" + ", ".join([_ser(x) for x in v]) + "]"
    if t == "dict":
        keys = sorted(v.keys())
        return "{" + ", ".join([_ser_key(k) + ": " + _ser(v[k]) for k in keys]) + "}"
    if t == "string":
        return repr(v)
    return str(v)

def _ser_key(k):
    return repr(k) if type(k) == "string" else str(k)

def _snap_path():
    ok, tf = attempt(lambda: __test_file__)
    if not ok:
        assert(False, "toMatchSnapshot requires __test_file__ injection (run via collect / go test)")
    label = path.norm(tf.file)
    slash = label.rfind("\\")
    if slash < 0:
        d = ""
        base = label
    else:
        d = label[:slash]
        base = label[slash + 1:]
    if base.endswith(".star"):
        base = base[:-5]
    return path.join(tf.root, d, "__snapshots__", base + ".snap")

def _load_snap():
    key = _CUR_TEST[0]
    snap_path = _snap_path()
    txt = file.read_text(path = snap_path).unwrap_or(None)
    if txt == None:
        return snap_path, None
    marker = "## snapshot: " + key + "\n"
    pos = txt.find(marker)
    if pos < 0:
        return snap_path, None
    rest = txt[pos + len(marker):]
    nl = rest.find("\n")
    return snap_path, (rest if nl < 0 else rest[:nl])

def _save_snap(update):
    key = _CUR_TEST[0]
    snap_path = _snap_path()
    txt = file.read_text(path = snap_path).unwrap_or("")
    marker = "## snapshot: " + key + "\n"
    pos = txt.find(marker)
    if pos >= 0:
        rest = txt[pos + len(marker):]
        nl = rest.find("\n")
        end = len(txt) if nl < 0 else pos + len(marker) + nl + 1
        txt = txt[:pos] + marker + update + "\n" + txt[end:]
    else:
        txt = txt + marker + update + "\n"
    file.write_text(path = snap_path, content = txt).unwrap()

# ── expect matchers（matcher 失败抛 assert(False, msg)，英文自动消息）──

def _eq(actual, expected, kind):
    assert(actual == expected, kind + " failed: expected " + str(expected) + ", got " + str(actual))

def expect(actual):
    def _toContain(item):
        assert(item in actual, "toContain failed: " + str(actual) + " does not contain " + str(item))
    def _toHaveLength(n):
        assert(len(actual) == n, "toHaveLength failed: expected " + str(n) + ", got " + str(len(actual)))
    def _toMatch(pattern):
        assert(util.re_match(pattern, str(actual)), "toMatch failed: " + str(actual) + " does not match " + str(pattern))
    def _toThrow(code = None):
 # 本引擎无 callable builtin（Universe 无、engine 不注册），用 type 串等价判定
        _t = type(actual)
        assert(_t == "function" or _t == "builtin_function_or_method",
               "toThrow: argument must be callable, got " + _t)
        ok, err = attempt(actual)
        if ok:
            assert(False, "toThrow failed: expected throw, but returned " + str(err))
        if code != None and err["code"] != code:
            assert(False, "toThrow failed: expected code " + str(code) + ", got " + err["code"])
    def _toHaveBeenCalledTimes(n):
        assert(len(actual.calls) == n, "toHaveBeenCalledTimes failed: expected " + str(n) + ", got " + str(len(actual.calls)))
    def _toHaveBeenCalledWith(*args):
        assert(list(args) in actual.calls, "toHaveBeenCalledWith failed: " + str(list(args)) + " not in " + str(actual.calls))
    def _toHaveBeenLastCalledWith(*args):
        assert(len(actual.calls) > 0 and actual.calls[-1] == list(args), "toHaveBeenLastCalledWith failed: last call mismatch")
    def _toMatchSnapshot():
        key = _CUR_TEST[0]
        _, stored = _load_snap()
        text = _ser(actual)
        if stored == None:
            _save_snap(text)
            return
        assert(stored == text, "snapshot mismatch at '" + key + "'")
    return struct(
        toBe = lambda expected: _eq(actual, expected, "toBe"),
        toEqual = lambda expected: _eq(actual, expected, "toEqual"),
        toContain = _toContain,
        toHaveLength = _toHaveLength,
        toMatch = _toMatch,
        toThrow = _toThrow,
        toHaveBeenCalledTimes = _toHaveBeenCalledTimes,
        toHaveBeenCalledWith = _toHaveBeenCalledWith,
        toHaveBeenLastCalledWith = _toHaveBeenLastCalledWith,
        toMatchSnapshot = _toMatchSnapshot,
    )

# ── 汇总 ──
def execute(root):
 # only 门控按套件捕获（collect 已把 only_seen 存进 node；_ROOT 由 run 捕获）
    only_seen = root.get("only_seen", _ONLY_SEEN[0])
    out = []
    _run_node(root, "", [], [], only_seen, out)
    passed = len([r for r in out if r["status"] == "pass"])
    failed = [r for r in out if r["status"] == "fail"]
    skipped = len([r for r in out if r["status"] == "skip"])
    return {"passed": passed, "failed": len(failed), "skipped": skipped, "failures": failed, "results": out}

def collect(fn):
    saved_cur = _CUR[0]
    saved_only = _ONLY_SEEN[0]
    node = _new_node("synthetic", None)
    _CUR[0] = node
    _ONLY_SEEN[0] = False
    fn()
    node["only_seen"] = _ONLY_SEEN[0]
    _CUR[0] = saved_cur
    _ONLY_SEEN[0] = saved_only
    return node

# ── mock（starlark struct 不可调用 → .fn 是调用句柄，.calls 是记录）──
def mock(impl):
    calls = []
    def _fn(*args, **kwargs):
        calls.append(list(args))
        return impl(*args, **kwargs)
    return struct(fn = _fn, calls = calls)

def finalize(summary):
    log.write("info", {"zh": "测试汇总：" + str(summary["passed"]) + " 通过，" + str(summary["failed"]) + " 失败，" + str(summary["skipped"]) + " 跳过",
                       "en": "test summary: " + str(summary["passed"]) + " passed, " + str(summary["failed"]) + " failed, " + str(summary["skipped"]) + " skipped"})
    for f in summary["failures"]:
        log.write("error", "FAIL " + f["path"] + (": " + f["msg"] if f["msg"] else ""))
    if summary["failed"] > 0:
        assert(False, "test suite failed: " + str(summary["failed"]) + " failed, " + str(summary["passed"]) + " passed, " + str(summary["skipped"]) + " skipped")

def _reset():
 # 跑完重置注册树（官方库 路径 A）：清 _ROOT children + _CUR + only_seen + hooks，
 # 使一个执行里 load 多个测试模块各自独立跑（包级聚合测试 .tbp 的前提）。
 # 现有单文件模式（collect starlark/tests/<name>.star）只 load 一个模块，重置无影响。
 # Starlark 无 global/rebind——_ROOT 用原地清空重建（dict.clear + update，保引用）。
    _ROOT.clear()
    _ROOT.update(_new_node(None, None))
    _CUR[0] = _ROOT
    _ONLY_SEEN[0] = False

def run():
    _ROOT["only_seen"] = _ONLY_SEEN[0]
    finalize(execute(_ROOT))
    _reset()

suite = struct(
    skip = lambda name, fn: _add_case(name, fn, True, False),
    only = lambda name, fn: _add_case(name, fn, False, True),
    beforeAll = _hook("beforeAll"),
    afterAll = _hook("afterAll"),
    beforeEach = _hook("beforeEach"),
    afterEach = _hook("afterEach"),
    mock = mock,
    run = run,
    collect = collect,
    execute = execute,
    finalize = finalize,
)
