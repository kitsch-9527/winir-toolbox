# starlark/official/cache.star
# @lib:cache —— 会话级缓存原语
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），无 Go。
# Rust HashMap::entry().or_insert_with 直译：entry-or-insert 语义。
#
# 模块级无状态（关键）：缓存 dict 由运行时创建（cache.new / @lib:ctx build_ctx），
# 经函数参数穿线——starlark 模块冻结强制显式穿线，无隐藏全局状态。
# memo 仅读写传入的 dict，不触碰模块全局。
#
# 用法：
# load("@lib:cache", "cache")
# c = cache.new()
# p = "C:\\Windows\\notepad.exe"
# v = cache.memo(c, p, lambda: file.info(path = p)) # 二次同 key 命中，compute 不再执行
#
# 缓存值原样含失败：compute 返回 Result ok=False（Err）也入表（会话短可接受，
# 与 Go 旧全局缓存行为一致）。

def new():
 # Rust HashMap::new()：全新独立 dict（互不共享）。
    return {}

def memo(c, key, compute):
 # Rust entry().or_insert_with(|| compute())：key 在表则返回缓存值，否则
 # compute() 求值入表并返回。compute 零参（Rust or_insert_with 闭包语义）——
 # 与 key 解耦，key 经闭包捕获（lambda: ...）。compute 结果原样缓存
 # （含失败值，Err 也入表）。
    if key in c:
        return c[key]
    val = compute()
    c[key] = val
    return val

cache = struct(
    new  = new,
    memo = memo,
)
