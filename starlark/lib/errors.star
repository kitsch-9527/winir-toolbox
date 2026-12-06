# starlark/lib/errors.star
# 封闭作者码词表 + 唯一错误构造器。
#
# ── 定位 ──
# fail 是语言级诊断输出（编译器式），零文案、无业务 i18n。
# code 名即语义；kind 是构造时显式设置的一等字段（对齐 io::ErrorKind），
# 从注册表解析（非 code 前缀解析）。params = 诊断参数（动态细节），
# msg 由 Display 式渲染派生（FAIL[CODE] k=v），非存储。
#
# ── 契约 ──
# errors.make(code, **params) → {code, kind, params}（唯一构造器）
# errors.fail(code, **params) → _raise(make(...))（脚本作者入口）
# _raise(e) 直调低层 Go fail builtin：fail(code, kind, **params)。
# unwrap 原样重抛必须走 _raise（不经 make），保 builtin 派生码不降级。
#
# 依赖方向：本模块不 load 其它 star 模块（无环）；err.star ← errors.star。
#
# 用法：
# load("@std:errors", "errors")
# errors.fail("CONFIG_MISSING_KEY", key = "name") # FAIL[CONFIG_MISSING_KEY] key=name
# e = errors.make("ADMIN_REQUIRED") # {"code": "ADMIN_REQUIRED", "kind": "perm", "params": {}}

# ── 封闭注册表（code → kind）──
CODES = {
    "CONFIG_MISSING_KEY":    "usage",
    "CONFIG_BAD_TYPE":       "usage",
    "CONFIG_BAD_CHOICE":     "usage",
    "CONFIG_EMPTY":          "usage",
    "CONFIG_XOR":            "usage",
    "CONFIG_MISSING_IF":     "usage",
    "CONFIG_WRITE_COLLISION": "usage",   # 复合会话写入面重叠（写入面契约：run_plan 会话前置预检）
    "REPORT_BAD_DESCRIPTOR": "usage",     # report.source 描述符缺必需键/类型错（形状门禁）
    "ADMIN_REQUIRED":        "perm",
    "RESULT_EXPECT_ON_ERR":  "runtime",
    "COPY_FAILED":           "runtime",   # @lib:copy 三态 error 转结构化（version 片段 collect 失败路径）
    "REG_QUERY":             "runtime",
    "PRECONDITION_FAILED":   "runtime",   # log.ensure bool 分支兜底（采集编写库）
    "OPAQUE_ERROR":          "runtime",
    "UNKNOWN_ERROR_CODE":    "runtime",
 # io+copy 重 # 兼作 copy 结果 reason，同时注册进 CODES 供 attempt/errors 结构化；
 # CURSOR_MIXED/IO_COPY_* 随句柄层退役删除——io-shrink）。
    "FILE_TOO_LARGE":        "usage",     # read_text / read_bytes 超 max_size_mb
    "FILTER_EMPTY":          "usage",     # walk_filtered include=[]
    "SRC_IS_DIR":            "usage",     # copy_file 收到目录
    "SRC_IS_FILE":           "usage",     # copy_dir 收到文件
    "SRC_NOT_FOUND":         "runtime",   # 源不存在
    "DEST_IS_DIR":           "usage",     # dest 类型错配
    "DEST_IS_FILE":          "usage",     # dest 类型错配
    "DEST_EXISTS":           "usage",     # 预留码（现无生产者）
    "DISK_FULL":             "runtime",   # CopyFileExW 空间不足
    "SHARING_VIOLATION":     "runtime",   # copy_fileex 共享冲突（星据此触发环 2）
    "VSS_UNAVAILABLE":       "runtime",   # VSS 快照创建失败（XP/服务禁用/满卷）
}

def make(code, **params):
 # 唯一错误构造器（对齐 Rust 类型化错误构造）：解析 kind，未知 code = 编程错误。
    if code not in CODES:
        return {"code": "UNKNOWN_ERROR_CODE", "kind": "runtime", "params": {"code": code}}
    return {"code": code, "kind": CODES[code], "params": params}

def _raise(e):
 # 直调低层 Go fail builtin（builtin 派生码原样重抛不降级）。
 # 注意：本模块不 def fail（避免遮蔽 predeclared fail builtin），
 # 导出面用 _fail 包一层、struct.fail 对外暴露。
 # kind 对调用者不可见（make 已解析）；params 经 Go 侧转字符串。
    fail(e["code"], e["kind"], **e["params"])

def _fail(code, **params):
    _raise(make(code, **params))

def _msg(e):
 # errors.msg —— 统一取人话（官方库 方言收敛）：
 # 输入 = attempt 失败 dict {code, kind, params} / Result Err struct（.val=错误 dict）/
 # 普通错误 dict。优先 params.msg；否则 Display 派生 FAIL[CODE] k=v（对齐 err._render，
 # 内联实现——本模块不 load 其它 star 保无环）；再无则 str(e)。
 # step._err_text 与 leaf 的 res.get("params",{}).get("msg",...) / .val.params.msg 改用它。
    if type(e) == "struct":
        if getattr(e, "ok", None) == False and type(getattr(e, "val", None)) == "dict":
            e = e.val
        else:
            return str(e)
    if type(e) == "dict" and "params" in e and type(e["params"]) == "dict":
        p = e["params"]
        if "msg" in p:
            return str(p["msg"])
        parts = []
        for k in sorted(p):
            parts.append(k + "=" + str(p[k]))
        m = "FAIL[" + str(e.get("code", "OPAQUE_ERROR")) + "]"
        if parts:
            m += " " + " ".join(parts)
        return m
    return str(e)

errors = struct(
    CODES = CODES,
    make  = make,
    fail  = _fail,
    msg   = _msg,
)
