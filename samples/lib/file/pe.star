# samples/lib/file/pe.star —— 原子片段：PE 全景扫描（系统快照，扫描器页对位）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# 单文件调用：file.pe 落盘 <subdir>/<name>.json（头/节/导入/导出/时间戳）。
# 非 PE → err 字段照常落盘（数据即结论：该文件不是 PE），不中断批量。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:fs", "fs")
load("@std:file", "file")
load("@std:out", "out")

# 采集点表（collect-table-design v1.0）
PE_VIEW = {"module": "pe-view", "render": "json-table"}

# 写入面声明（会话写入面契约）：目录单源（原 subdir 可调参数全仓无覆写，删逃生口归叶子单源；
# output_name 保留——批量 basename 撞名由调用方给名是文档化真实预留，不影响目录粒度声明）
WRITES = [{"dir": "pe/", "mode": "exclusive"}]

def pe_scan(ctx, pe_path, output_name = None):
 # output_name：输出文件名（缺省 = pe_path basename + ".pe.json"）；批量 basename
 # 撞名时由调用方显式给名（lib 不做去重策略）。
    workdir = ctx.workdir()
    base = path.join(workdir, "pe")
    fs.mkdir(base)
    if output_name == None:
        seg = pe_path.replace("/", "\\").split("\\")[-1]
        output_name = seg + ".pe.json"
    data_path = path.join(base, output_name)

    def _action():
        data = file.pe(path = pe_path).unwrap()
        out.json(data, path = data_path)
        return data
    return collect_t(PE_VIEW, workdir, data_path, "PE 全景 " + output_name, _action,
                     logger = ctx.log(), group = "pe",
                     name = "PE 扫描 " + pe_path)
