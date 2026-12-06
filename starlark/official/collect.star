# starlark/official/collect.star
# @lib:collect —— 采集动作 runner
#
# @lib 独立官方库：纯 star、受限 predeclared（语言原语 + load(@std:*)），不 import
# samples 的 env struct（收 workdir 字符串参数）。只依赖 @std + 语言原语。
#
# 用法：
# load("@lib:collect", "collect")
# collect(workdir, name, module, output, label, action,
# render=None, on_error="warn", logger=None, group=None, files=None) -> list[desc]
#
# 语义：
# - step.run(name, action) 执行采集动作（action 已含 .unwrap()，动作失败抛错 attempt 捕获）
# - 成功 → [report.source(module, path.rel(workdir, output), label, render, group, files)]（注册已落盘产物）
# - 失败 → 优先 logger.warn_both(term,file)；无 logger 时退回 log.write("warn", {zh,en}) + []
# （不中止整场，除非 abort）
# - output 收完整路径，内部 path.rel 计算——leaf 只需把 builtin 用的同一个路径传进来
# - on_error 透传 step.run 两态（缺省 warn；abort 关键段原样重抛）
# - logger 是可选窄日志接缝（推荐传 ctx.log()），避免 @lib:collect 反向耦合整个 ctx
# - group 为显示层级（report-group-hierarchy-design v1.1）：None/空串 → 省略（GUI 顶层单叶）；
# 传给 report.source，由片段自算/显式传
# - files 为文件夹源成员清单 [{path, size}]（report-folder-source-design v1.0）：空 → 省略；
# 成员 render 由 report.source 统一按后缀派生（v1.1）
# - 参数名避开 path/collect（防遮蔽 @std:path 模块、与旧 report.session 时代的 collect= 参数撞名）
#
# 双写正式入口仍是 ctx.log().warn_both/error_both；collect 只在拿到 logger 时借用该能力，
# 保持「动作 runner」角色不膨胀。与 report.source 协作：collect 只管执行+日志，描述符装配
# 交给 report.source（收敛）。

load("@std:step", "step")
load("@std:path", "path")
load("@std:report", "report")
load("@std:log", "log")
load("@std:errors", "errors")

def collect(workdir, name, module, output, label, action, render = None, on_error = "warn", logger = None, group = None, files = None):
    ok, res = step.run(name, action, on_error = on_error)
    if ok:
        return [report.source(module, path.rel(workdir, output), label, render = render, group = group, files = files)]
 # 失败：优先借用会话 logger 的双写能力（ctx.log().warn_both）；缺省退回全局 warn。
    term_msg = {"zh": name + " 失败: " + errors.msg(res),
                "en": name + " failed: " + errors.msg(res)}
    file_msg = name + " failed: " + errors.msg(res)
    if logger != None:
        logger.warn_both(term_msg, file_msg)
    else:
        log.write("warn", term_msg)
    return []

# ── 采集点声明表接口（collect-table-design v1.0；roadmap 决议 #2）──────────────
# 词汇配对（module×render）由叶子模块的采集点表单源声明，collect_t 消费表项——
# GUI 改渲染器名只触叶子表，不震荡调用点。group 不入表（v1.1/结构声明逐调用
# 显式）；未知键 fail（防方言再生）；collect(...) 行为冻结，collect_t 纯增量。
def collect_t(point, workdir, output, label, action, logger = None, group = None, on_error = "warn", name = None):
    if type(point) != "dict":
        errors.fail("CONFIG_BAD_TYPE", key = "point", msg = "采集点表项应为 dict {module, render?}，得 " + type(point))
    if "module" not in point or type(point["module"]) != "string":
        errors.fail("CONFIG_BAD_TYPE", key = "point.module", msg = "采集点表项缺 module（string）")
    if "render" in point and type(point["render"]) != "string":
        errors.fail("CONFIG_BAD_TYPE", key = "point.render", msg = "采集点表项 render 应为 string，得 " + type(point["render"]))
    for k in point:
        if k != "module" and k != "render":
            errors.fail("CONFIG_BAD_TYPE", key = "point." + k, msg = "采集点表项未知键 '" + k + "'（仅 module/render）")
    if name == None:
        name = point["module"]
    return collect(workdir, name, point["module"], output, label, action,
                   render = point.get("render"), on_error = on_error,
                   logger = logger, group = group)
