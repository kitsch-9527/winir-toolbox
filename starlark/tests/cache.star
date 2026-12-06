# starlark/tests/cache.star —— @lib:cache 会话级缓存测试（统一文件抽象 ，
# ）
# 覆盖：cache.new 独立 dict；cache.memo Rust entry-or-insert 语义（compute 零参 /
# 命中只算一次 / 独立 key 各算 / 失败值原样缓存）；ctx.cache() 会话 dict
# （同引用 + memo 穿线）与会话隔离（两 build_ctx 互不共享）。
# 全确定性：纯内存 dict，无真实 I/O。
# 运行：toolbox-engage collect starlark/tests/cache.star（或经 go test TestStdlibSelfTest）
load("@std:test", "test", "describe", "expect", "suite")
load("@lib:cache", "cache")
load("@lib:ctx", "build_ctx")
load("@std:err", "err")
load("@std:fs", "fs")

# ── fixture：fake rep（dir 固定；log = 三空函数；_validate_ctx 只查 log 为 struct）──
FAKE_REP = struct(
    dir = lambda: "build\\cachesess",
    log = lambda: struct(manifest = lambda m: None, info = lambda m: None, error = lambda m: None),
)

# ── cache.new：返回独立 dict（互不影响）──
def _new():
    test({"zh": "cache.new 返回独立 dict（互不影响）",
          "en": "cache.new returns independent dicts"}, lambda: _new_impl())

def _new_impl():
    c1 = cache.new()
    c2 = cache.new()
    cache.memo(c1, "k", lambda: "from-c1")
    expect(cache.memo(c2, "k", lambda: "from-c2")).toBe("from-c2")  # c2 未受 c1 影响：仍计算
    expect(len(c1)).toBe(1)
    expect(len(c2)).toBe(1)

# ── cache.memo 命中只算一次（compute 闭包计数）──
def _memo_hit():
    test({"zh": "cache.memo 命中只算一次（compute 计数）",
          "en": "cache.memo hit computes once"}, lambda: _memo_hit_impl())

def _memo_hit_impl():
    count = [0]
    def _compute():
        count[0] += 1
        return "a_v"          # 零参 compute：值固定（key 由闭包外固定为 "a"）
    c = cache.new()
    expect(cache.memo(c, "a", _compute)).toBe("a_v")
    expect(cache.memo(c, "a", _compute)).toBe("a_v")   # 二次命中同值
    expect(count[0]).toBe(1)                            # compute 只跑一次

# ── cache.memo 失败值原样缓存（compute 返回 ok=False 的 Result 也入表）──
def _memo_fail():
    test({"zh": "cache.memo 缓存失败值原样（Err ok=False 二次命中）",
          "en": "cache.memo caches failure value as-is"}, lambda: _memo_fail_impl())

def _memo_fail_impl():
    def _compute():
        return err.safe(lambda: fail("CACHE_BOOM", "runtime", msg = "bad"))
    c = cache.new()
    r1 = cache.memo(c, "bad", _compute)
    r2 = cache.memo(c, "bad", _compute)
    expect(r1.ok).toBe(False)
    expect(r2.ok).toBe(False)          # 二次命中仍 ok=False（失败值原样缓存）
    expect(r2.code).toBe("CACHE_BOOM")
    expect(r2).toBe(r1)                # 同一 Result（未重算）

# ── cache.memo 独立 key 各算 ──
def _memo_keys():
    test({"zh": "cache.memo 独立 key 各算", "en": "cache.memo independent keys computed separately"}, lambda: _memo_keys_impl())

def _memo_keys_impl():
 # 零参 compute 不与 key 解耦后无法观测传入 key，改为观测「独立 key 各算一次」
 # 且各自缓存：compute 每次求值产生新值，命中返回缓存旧值即证未重算。
    count = [0]
    def _compute():
        count[0] += 1
        return "v" + str(count[0])
    c = cache.new()
    cache.memo(c, "a", _compute)   # a 首次 → "v1"
    cache.memo(c, "b", _compute)   # b 独立 → "v2"
    cache.memo(c, "a", _compute)   # 命中：不重算
    expect(count[0]).toBe(2)
    expect(cache.memo(c, "a", _compute)).toBe("v1")
    expect(cache.memo(c, "b", _compute)).toBe("v2")

# ── ctx.cache()：build_ctx 创建会话 dict（同引用 + memo 穿线命中）──
def _ctx_cache():
    test({"zh": "ctx.cache() 返回会话 dict（同引用 + memo 命中）",
          "en": "ctx.cache() session dict (same ref + memo hit)"}, lambda: _ctx_cache_impl())

def _ctx_cache_impl():
    ctx = build_ctx(FAKE_REP, {"name": "x", "pack": "pkg", "install_path": "C:\\X"})
    c1 = ctx.cache()
    c2 = ctx.cache()
    expect(type(c1)).toBe("dict")
    expect(c1).toBe(c2)              # 同引用（同一会话 dict）
    count = [0]
    def _compute():
        count[0] += 1
        return "v"
    expect(cache.memo(c1, "k", _compute)).toBe("v")
    expect(cache.memo(c2, "k", _compute)).toBe("v")   # 经另一引用仍命中
    expect(count[0]).toBe(1)

# ── ctx.cache() 会话隔离：两个 build_ctx 实例的 cache 互不共享 ──
def _ctx_iso():
    test({"zh": "ctx.cache() 会话隔离（两 build_ctx 互不共享）",
          "en": "ctx.cache() session isolation"}, lambda: _ctx_iso_impl())

def _ctx_iso_impl():
    ca = build_ctx(FAKE_REP, {"name": "a", "pack": "pkg", "install_path": "C:\\A"}).cache()
    cb = build_ctx(FAKE_REP, {"name": "b", "pack": "pkg", "install_path": "C:\\B"}).cache()
    cache.memo(ca, "k", lambda: "A-val")
    expect(cache.memo(cb, "k", lambda: "B-val")).toBe("B-val")  # cb 独立：仍计算
    expect(len(ca)).toBe(1)
    expect(len(cb)).toBe(1)

describe("cache.new", _new)
describe("cache.memo hit once", _memo_hit)
describe("cache.memo caches failure", _memo_fail)
describe("cache.memo independent keys", _memo_keys)
describe("ctx.cache session dict", _ctx_cache)
describe("ctx.cache session isolation", _ctx_iso)

suite.run()

# 清理 build_ctx 建的目录（os.RemoveAll 对不存在幂等）
fs.remove("build\\cachesess")

loaded_cache = True  # run_all 聚合导入锚点（官方库 ）
