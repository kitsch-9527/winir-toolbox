# starlark/lib/err.star
# 错误语义原语（标准库层）。Result<T,E> 函数式。
#
# ── Result<T,E> ──
# Ok(v)：载荷 v。Err(e)：e = 结构化错误 dict {code, kind, params}（Rust 的 E），
# 便捷投影 .code/.kind/.params/.msg（.msg 统一委托 errors.msg；params.msg 优先，否则
# Display 式派生 FAIL[CODE] k=v；非存储）。
# 方法面 4：unwrap / expect / unwrap_or / inspect_err。and_then/or_else/match
# 已删——Starlark 无 do 语法，三组合子零生产调用 YAGNI；不加 map。
# unwrap 语义升级：Err 上**原样重抛** {code, kind, params}（_raise 直调 Go fail
# builtin，保 builtin 派生码不降级）。expect 无 handler → errors.fail(
# RESULT_EXPECT_ON_ERR, msg=...)。
#
# 命名注记：计划/文档写作 err.try，但 starlark-go 打补丁 fork 把 try 保留为
# 关键字（vendor/go.starlark.net/syntax/scan.go keywordToken），任何位置
# 都不能作标识符/字段名。故实现用 safe（best-effort 语义），语义不变。
#
# 依赖方向：err.star ← errors.star（注册表 + make/fail）。errors.star 不 load
# err.star（无环）。
#
# 用法：
# load("@std:err", "err")
# r = err.safe(lambda: errors.fail("OPAQUE_ERROR", msg = "boom")) # 包抛错函数 → Result（fs.* 已包成 Result，勿再包）
# files = fs.list(path = "C:\\Windows").unwrap() # 必选步（Err 时原样重抛留痕）
# data = reg.query(key = X).unwrap_or({}) # 模块已包成 Result

load("@std:errors", "errors")

def _raise(e):
 # 原样重抛：直调 Go fail builtin——builtin 派生码（filesystem_list 等）
 # 经 attempt 进 Err 后 unwrap 仍原码重抛，不降级为 UNKNOWN_ERROR_CODE。
    fail(e["code"], e["kind"], **e["params"])

def _expect(handler, e):
    if handler == None:
        errors.fail("RESULT_EXPECT_ON_ERR", msg = errors.msg(e))
    return handler(e)

def _inspect(handler, e):
    if handler != None:
        handler(e)
    return Err(e)

# ── Result<T,E> ────────────────────────────────────────────────

def Err(e):
 # e = 结构化错误 dict {code, kind, params}（Rust 的 E）。
 # 勿在 struct 字面量内用 self（Starlark 无隐式 self）：同态方法返回新 Err(e)/Ok(v)。
    return struct(
        ok          = False,
        err         = True,
        val         = e,
        code        = e["code"],
        kind        = e["kind"],
        params      = e["params"],
        msg         = errors.msg(e),
        unwrap      = lambda: _raise(e),        # 原样重抛
        expect      = lambda handler = None: _expect(handler, e),
        unwrap_or   = lambda d: d,
        inspect_err = lambda handler: _inspect(handler, e),
    )

def Ok(v):
    return struct(
        ok          = True,
        err         = False,
        val         = v,
        code        = None,
        kind        = None,
        params      = {},
        msg         = "",
        unwrap      = lambda: v,
        expect      = lambda handler = None: v,
        unwrap_or   = lambda d: v,
        inspect_err = lambda handler: Ok(v),
    )

# ── safe / wrap（形状不变：attempt 已返 {code, kind, params} dict）──

def _safe(fn, *args, **kwargs):
    ok, v = attempt(fn, *args, **kwargs)
    return Ok(v) if ok else Err(v)

def _wrap(fn):
 # 去透传层：把「抛错 builtin/函数」提升为「返回 Result 的函数」（声明表 helper）。
 # kwargs-only 转发，与旧 `def _x(**kw): return err.safe(builtin, **kw)` 逐字节等价。
 # 撞名注记：registry builtin 的 wrap= 是「值形状」bool 参数（list_keys/query：
 # False→list[string]/dict，True→list[dict]），与本 helper（函数→Result 函数）无关，
 # 不破旧调用方（software-list.star / collectors.star 在用）故不改名。
 #
 # 限制：go-starlark 的递归检测基于 funcode 身份。err.wrap 返回的函数共享同一
 # funcode，嵌套调两个 err.wrap 包裹的函数会触发递归误报。组合层（如 command.star
 # 的 _text）必须调裸内部 builtin，不能调 err.wrap 后的模块方法。
    return lambda **kw: _safe(fn, **kw)

err = struct(
    safe = _safe,
    wrap = _wrap,
    Ok   = Ok,
    Err  = Err,
)
