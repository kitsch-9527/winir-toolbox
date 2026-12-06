# 最小采集产品 —— @lib:run + @std:system + @std:out
#
# 详细说明（前置条件 / 逐行解释 / 产物 / 打包 / 排错）：
# examples/system_info/README.md
#
# 运行（SetEngage 引擎，产物落 CWD/build/SystemInfoExample_<ts>/）：
# build\toolbox-engage.exe collect examples\system_info\main.star --lang zh
#
# 注意：out_json（@std:out）与 finalize_manifest（@lib:run 内部）是 engage-only 能力，
# toolbox-run（SetRun）不能跑本示例。
#
# 打包成自包含 .tbp 再运行：
# build\compile-star.exe --pack -i examples\system_info\main.star `
# -o build\SystemInfoExample.tbp --stdlib-root starlark
# build\toolbox-engage.exe collect build\SystemInfoExample.tbp --lang zh
#
# 产品形状（与 template/ 一致）：
# CFG —— 会话配置单源：name/kind/pack/base/admin/remove_dir
# product —— def product(ctx) -> list[descriptor]（描述符必需 module/output/label）
# WRITES —— 写入面声明；单场 run 不消费，run_plan 复合会话做冲突预检
#
# 用户脚本纪律：采集器与动作不暴露为全局，必须经 load("@std:...") / load("@lib:...")
# 访问；裸 builtin 调用是编译错误。
load("@lib:run", "run")
load("@std:system", "system")
load("@std:out", "out")
load("@std:path", "path")

CFG = {
    "name": "SystemInfoExample",
    "kind": "system",              # 系统级行动：不要求 pack/install_path/reg_base
    "base": "build",               # 相对 CWD；省略则写 exe 同目录（util.exe_dir）
    "admin": False,                # 本示例不查提权；现场采集按需改为 True
    "remove_dir": False,           # 保留会话目录便于检查；缺省 True（只留 zip）
}

# 写入面声明：run 不消费；run_plan 多 plan 冲突预检使用（会话契约）。
# 目录前缀以 / 结尾；根层文件写确切文件名；singleton = 会话单例汇点合并执行一次。
# 本示例写根层 system_info.json，因此声明确切文件名。
WRITES = [{"dir": "system_info.json", "mode": "exclusive"}]

def product(ctx):
 # system.info() 返回 Result：成功 .unwrap() 得 dict，失败抛结构化 {code,kind,params}
    info = system.info().unwrap()
 # 路径统一经 path.join，禁止手写 ctx.workdir() + "\\..."
    out.json(info, path = path.join(ctx.workdir(), "system_info.json"))
 # 描述符必需 module/output/label；render 缺省按 .json 派生 json-table
    return [{
        "module": "system-info",
        "output": "system_info.json",
        "label": "system info",
    }]

# run = 会话接缝：validate → admin → session → ctx → product → report → zip；返回会话目录
sess = run(CFG, product)
print("session:", sess)
