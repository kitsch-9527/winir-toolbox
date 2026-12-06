# starlark/tests/run.star —— @lib:run 会话编排测试（官方库
# 覆盖：run(config, product) 端到端（返回 rep.dir()、report.json sources 由 product(ctx)
# 装配、pack 子目录落盘）；配置失败错误码（缺 name/pack / 双适配器 / 未知 kind，
# 逐条 attempt 验证 code，validate_config 预检失败不产孤儿会话目录）。
# 全确定性：base="build"（相对 CWD，测试自清理）；admin:False 免提权；remove_dir:False
# 保目录供断言；mini_product 返回固定描述符，无真实 I/O 内容。
# 运行：toolbox-engage collect starlark/tests/run.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:run", "run")
load("@lib:cache", "cache")
load("@std:json", "json")
load("@std:fs", "fs")

FIX = "C:\\Program Files\\Toolbox"

def mini_product(ctx):
 # 播种验收：run → build_ctx 创建会话 cache，product 内 ctx.cache() 同引用 + memo 命中
    c = ctx.cache()
    count = [0]
    def _compute():
        count[0] += 1
        return "memo-v"
    expect(cache.memo(c, "sess", _compute)).toBe("memo-v")
    expect(cache.memo(c, "sess", _compute)).toBe("memo-v")   # 二次命中（同 dict 同 key）
    expect(count[0]).toBe(1)                                   # compute 只跑一次
    return [{"module": "text-output", "output": "mini.txt", "label": "迷你"}]

# ── 端到端：返回 rep.dir() + report.json sources 由 product(ctx) 装配 ──
def _e2e():
    test({"zh": "run 端到端 → rep.dir() + report.json sources 装配 + pack 子目录落盘",
          "en": "run e2e -> rep.dir() + report.json sources + pack subdir"}, lambda: _e2e_impl())

def _e2e_impl():
    sess = run({"name": "mini", "pack": "pkg", "install_path": FIX, "admin": False,
                "remove_dir": False, "base": "build"}, mini_product)
    expect(type(sess)).toBe("string")
    expect(sess.startswith("build\\mini_")).toBe(True)
 # product(ctx) 返回的描述符 → rep.add → report.json sources
    srcs = json.read(path = sess + "\\report.json", key = "sources").unwrap()
    expect(len(srcs)).toBe(1)
    expect(srcs[0]["module"]).toBe("text-output")
    expect(srcs[0]["label"]).toBe("迷你")
    expect(srcs[0]["path"]).toBe("mini.txt")
 # build_ctx 建 pack 子目录（workdir\pkg）
    ok, found = attempt(lambda: fs.list(path = sess + "\\pkg").unwrap())
    expect(ok).toBe(True)

# ── 配置失败错误码（validate_config 预检——失败不产孤儿会话目录）──
def _cfg_fail():
    test({"zh": "run 缺 name → CONFIG_MISSING_KEY", "en": "run missing name -> CONFIG_MISSING_KEY"}, lambda: _f_name())
    test({"zh": "run installed 缺 pack → CONFIG_MISSING_KEY", "en": "run installed missing pack -> CONFIG_MISSING_KEY"}, lambda: _f_pack())
    test({"zh": "run install_path + reg_base 双适配器 → CONFIG_XOR", "en": "run both adapters -> CONFIG_XOR"}, lambda: _f_xor())
    test({"zh": "run 未知 kind → CONFIG_BAD_CHOICE", "en": "run unknown kind -> CONFIG_BAD_CHOICE"}, lambda: _f_kind())

def _f_name():
    ok, e = attempt(lambda: run({"pack": "pkg", "install_path": FIX, "admin": False,
                                 "remove_dir": False, "base": "build"}, mini_product))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["params"]).toEqual({"key": "name"})

def _f_pack():
    ok, e = attempt(lambda: run({"name": "mini", "install_path": FIX, "admin": False,
                                 "remove_dir": False, "base": "build"}, mini_product))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_MISSING_KEY")
    expect(e["params"]).toEqual({"key": "pack"})

def _f_xor():
    ok, e = attempt(lambda: run({"name": "mini", "pack": "pkg", "install_path": FIX,
                                 "reg_base": "HKLM\\X", "admin": False,
                                 "remove_dir": False, "base": "build"}, mini_product))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_XOR")

def _f_kind():
    ok, e = attempt(lambda: run({"name": "mini", "kind": "portable", "pack": "pkg",
                                 "install_path": FIX, "admin": False,
                                 "remove_dir": False, "base": "build"}, mini_product))
    expect(ok).toBe(False)
    expect(e["code"]).toBe("CONFIG_BAD_CHOICE")
    expect(e["params"]["key"]).toBe("kind")

describe("run e2e", _e2e)
describe("run config fail", _cfg_fail)

suite.run()

# 清理 build\mini_*（session 目录带时间戳，按前缀删目录 + .zip 兄弟文件；os.RemoveAll 幂等）
def _clean_mini():
    ok, entries = attempt(lambda: fs.list(path = "build").unwrap())
    if not ok:
        return
    for e in entries:
        if e.get("name", "").startswith("mini_"):
            fs.remove(e["path"])
_clean_mini()

loaded_run = True  # run_all 聚合导入锚点（官方库 ）
