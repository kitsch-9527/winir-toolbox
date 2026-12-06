# starlark/official/session.star
# @lib:session —— 复合会话单例登记容器
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），不 import
# samples 任何模块。只依赖语言原语。
#
# 机制（登记-汇点，反转经闭包晚绑定）：singleton 叶子在复合会话中不直写——把请求
# 并入共享累加器（acc），并注册 flush 闭包；run_plan 在 plan 循环后执行全部 flusher，
# 闭包读累加器**终态**（晚绑定）以合并态执行一次。@lib 不认识具体叶子（禁 load
# samples）——累加器形状与合并语义由叶子自治（如 event_logs 的频道并集 + days 最宽）。
#
# 容器形状：dict，固定键 "flushers"（闭包列表）+ 动态键 "acc:<dir>"。dict 不迭代
# （方言禁 for-in-dict）——枚举只走固定键列表。容器由 run_plan 创建、经 build_ctx
# 第三参穿线进 ctx.session()；单会话（run）不创建，ctx.session() 为 None → 叶子直写。
#
# 用法（叶子侧）：
# load("@lib:session", "session")
# sess = ctx.session()
# if sess != None:
# acc = session.acc_get(sess, "EventLogs/")
# ...并请求入 acc（叶子自定形状与合并）...
# session.add_flusher(sess, "EventLogs/", lambda: _flush(ctx, sess))
# return []
# return _impl(ctx, ...) # 单会话直写
#
# 用法（run_plan 汇点）：
# for f in session.flushers(sess):
# for s in f():
# rep.add(s)

def new():
 # 全新会话单例容器（对齐 cache.new()：运行时创建、显式穿线、无隐藏全局）。
    return {"flushers": []}

def acc_get(sess, key):
 # 取或建请求累加器（list；元素形状由叶子自定，线性扫描合并——方言禁 dict 迭代）。
    k = "acc:" + key
    if k not in sess:
        sess[k] = []
    return sess[k]

def add_flusher(sess, key, fn):
 # 首个登记者注册 flush 闭包（同 key 去重；闭包晚绑定共享累加器终态）。
    k = "flush:" + key
    if k not in sess:
        sess[k] = fn
        sess["flushers"].append(fn)

def flushers(sess):
 # 全部 flush 闭包（保序 = 首次登记序）；run_plan 汇点逐个执行、sources 逐个注册。
    return sess["flushers"]

session = struct(
    new         = new,
    acc_get     = acc_get,
    add_flusher = add_flusher,
    flushers    = flushers,
)
