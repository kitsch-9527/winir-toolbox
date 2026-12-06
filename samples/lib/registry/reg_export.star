# samples/lib/registry/reg_export.star —— 原子片段：注册表导出
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。key 由产品传（通用片段，
# 示例产品传 "HKLM\\SOFTWARE\\ExampleAV"）。
# reg_export(ctx, key, label = None, output = None)：
# 存在性预检（reg.query）——键缺失是正常现象，记 info 跳过返回 []（现场契约，行为
# 顺带变优雅：产品未安装时跳过而非误报「导出失败」）；存在则导出 + 描述符。
# label 缺省「ExampleAV注册表」；output 相对 pack 的文件名（缺省 Software.reg）；
# 多键采集由调用方算好 output 传入（文件名变换留调用方）。
# reg_export_many(ctx, entries, subdir) -> list：多键批量（多个产品同构循环收敛）。
# entries = list[{"key", "file"?, "label"?}]——file 缺省 = 键名变换（HKLM\A\B.C →
# HKLM_A_B_C），label 缺省 = file（无 file 则 key）；output = subdir/<file>.reg；
# 逐键 reg_export（键缺失 info 跳过的现场契约继承）。
# A 族（builtin 落盘）→ @lib:collect（官方库 ）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:reg", "reg")
load("@std:log", "log")

# 采集点表（collect-table-design v1.0）
REG_EXPORT = {"module": "registry-export", "render": "reg-view"}

def reg_export(ctx, key, label = None, output = None):
    workdir = ctx.workdir(); pack = ctx.pack()
 # 存在性预检（@std:reg.key_exists，原逐字复制收敛）：键缺失是正常现象，
 # 记 info 跳过而非误报「导出失败」
    if not reg.key_exists(key):
        log.write("info", {"zh": "注册表键不存在，跳过 " + key,
                           "en": "registry key not found, skip " + key})
        return []
    dest = path.join(pack, output) if output != None else path.join(pack, "Software.reg")
 # group 默认 = pack 根（默认 output 落 pack 根；installed 态为包名，system 态 rel="" 省略→平铺）。
 # 带子目录 output 的调用方如需分组应显式传 group。
    return collect_t(REG_EXPORT, workdir, dest,
                     label if label != None else "ExampleAV注册表",
                     lambda: reg.export(key = key, output = dest).unwrap(),
                     logger = ctx.log(), group = path.rel(workdir, pack),
                     name = "导出注册表（" + key + "）")

def reg_export_many(ctx, entries, subdir):
 # 多键批量导出（rule of three：键名变换链 / 短名表两处同构收敛）。
 # file/label 双缺省的形状即原多键语义（label=键全路径、文件名=键名变换）。
    sources = []
    for e in entries:
        key = e["key"]
        f = e.get("file", "")
        if f == "":
            f = key.replace("HKLM\\", "HKLM_").replace("\\", "_").replace(".", "_")
        label = e.get("label", "")
        if label == "":
            label = f
        for s in reg_export(ctx, key, label = label, output = path.join(subdir, f + ".reg")):
            sources.append(s)
    return sources
