# samples/action/services/main.star —— 服务采集薄入口（复合行动）
# 产品逻辑与会话配置单源在 :product.star（CFG 同址：入口仅 load + run）。
#
# Output（kind=system，pack=workdir，写会话根层）:
# services.csv 14 列英文表头（name,display_name,type,state,start_type,pid,
# path,module,company,version,description,exists,sha1,@sha1）
# services.json @sha1 侧车（enrich → fileinfo_manifest.json/icons/change_log）
# report.json run 自动组装
#
# admin=True：svc.list（运行时 state/pid）需提权（SC_MANAGER_ALL_ACCESS）——非提权
# engage 经 check_admin 明确失败，不产"状态全空"的残缺报告；CLI 路径 collect_rows()
# 则优雅降级（svc.list 失败 → warn + state/pid 空，config/module/fileinfo 仍采）。
#
# Run:
# toolbox-engage collect samples/action/services/main.star --lang zh
# （或对 out/services.tbp 走 toolbox-run run）

load(":product.star", "product", "CFG")
load("@lib:run", "run")

run(CFG, product)
