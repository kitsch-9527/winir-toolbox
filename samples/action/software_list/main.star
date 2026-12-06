# samples/action/software_list/main.star —— 安装软件列表采集薄入口（复合行动）
# 产品逻辑与会话配置单源在 //action/software_list/product.star（CFG 同址：入口仅 load + run）。
#
# Output（kind=system，pack=workdir，写会话根层）:
# reg/HKLM_Uninstall.reg, HKLM_WOW_Uninstall.reg
# reg/HKCU_Uninstall.reg, HKCU_WOW_Uninstall.reg
# software_list.csv (6 列, BOM UTF-8)
# report.json （顶层含 renderer_version + variables；sources 由 product 返回注册）
#
# Run:
# toolbox-engage collect samples/action/software_list/main.star --lang zh

load(":product.star", "product", "CFG")
load("@lib:run", "run")

run(CFG, product)
