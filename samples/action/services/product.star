# samples/action/services/product.star —— services 复合行动产品模块（编排层）
# 服务全量采集交付（CSV + JSON 侧车 + 输出契约断言）。契约：product(ctx) -> list[描述符 dict]。
# 与 startup_items 同构：入口（main.star，仅 CFG + run）+ 本产品模块。
#
# S1 拆层：行组装知识（SCM 枚举/类型位/模块解析/间接字符串——原 ~190 行）下沉
# //lib/service/inventory.star（collect_rows + CSV_HEADER，纯行采集只依赖 @std）；
# 本模块只剩编排：collect_rows → write_sidecar 落盘 → 描述符 → 输出契约断言。
# cli 复用同步解耦：cli/svc 改 load inventory（不再穿透本产品模块）。
#
# 输出（kind=system，pack=workdir，写会话根层）:
# services.csv 14 列英文表头（name,display_name,type,state,start_type,pid,
# path,module,company,version,description,exists,sha1,@sha1）
# services.json @sha1 侧车（enrich → fileinfo_manifest.json/icons/change_log）
# report.json run 自动组装
#
# 方言约束：starlark-go fork 无列表推导/生成器表达式/any/模块级 for —— 一律函数内显式循环。

load("@std:step", "step")
load("@std:report", "report")
load("//lib/service/inventory.star", "collect_rows", "CSV_HEADER")
load("//lib/out/contract.star", "write_sidecar", "assert_csv_header", "assert_sidecar_rows")

# services(ctx) -> sources：全量采集（engage 侧；product 即此）
# include_drivers 从会话 config 读取（ctx.include_drivers() 窄访问器，缺省 False 排除驱动；
# CFG 可显式 True）。
# CSV/JSON 侧车写 + 输出契约断言收敛到 //lib/out/contract.star（本产品只声明表头/行形状）。
def services(ctx):
    workdir = ctx.workdir()
 # include_drivers 升 ctx 正式访问器（叶子禁读 raw config，hasattr 防御删除）
    include_drivers = ctx.include_drivers()
    rows = collect_rows(include_drivers)

 # 核心段：CSV + JSON 侧车（核心产出失败 → abort 中止，不产残缺报告）
    step.run("服务采集（services.csv）", lambda: write_sidecar(workdir, "services", rows, CSV_HEADER),
             on_error = "abort")
    sources = [
        report.source("services", "services.csv", "服务列表"),
        report.source("services", "services.json", "服务清单（@sha1 侧车）"),
    ]

 # 输出契约断言（防静默回归）
    assert_csv_header(workdir, "services", CSV_HEADER)
    assert_sidecar_rows(workdir, "services", rows)
    return sources

# product(ctx)：@lib:run 入口（main.star 仅 CFG + run(CFG, product)）
def product(ctx):
    return services(ctx)

# ── 会话配置单源（CFG 同址）：单场入口 load 本表（include_drivers=False 缺省排除
# 驱动服务，CFG 显式 True → 全量含驱动）──
CFG = {"name": "services", "kind": "system", "admin": True, "remove_dir": False,
       "include_drivers": False}

# 写入面声明（会话写入面契约）：根层 CSV/JSON 侧车（文件名粒度）
WRITES = [{"dir": "services.csv", "mode": "exclusive"},
          {"dir": "services.json", "mode": "exclusive"}]
