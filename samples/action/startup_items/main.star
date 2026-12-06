# samples/action/startup_items/main.star —— 启动项采集薄入口（复合行动）
# 产品逻辑与会话配置单源在 :product.star（CFG 同址：入口仅 load + run）。
#
# Output（kind=system，pack=workdir，写会话根层）:
# reg/<13 短名>.reg 注册表原始证据
# startup_items.csv 10 列英文表头（name,type,command_type,path,exists,
# version,company,description,sha1,source）
# startup_items.json @sha1 侧车（enrich → fileinfo_manifest.json/icons/change_log）
# startup_links/User|Common/ 启动目录原件
# report.json run 自动组装
#
# Run:
# toolbox-engage collect samples/action/startup_items/main.star --lang zh
# （或对 out/startup_items.tbp 走 toolbox-run run）

load(":product.star", "product", "CFG")
load("@lib:run", "run")

run(CFG, product)
