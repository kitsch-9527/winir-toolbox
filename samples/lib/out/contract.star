# samples/lib/out/contract.star —— 输出契约助手（产品 CSV/JSON 侧车 + 落盘断言）
# 契约：lib 助手（非 fragment）——无 fragment(ctx,...) 签名，产品直接 load 调用。
# 收敛 services / startup_items / software_list 三产品的 CSV+JSON 侧车样板：
# 写：write_sidecar（CSV BOM + 英文表头 + JSON 侧车）→ services/startup_items；
# write_csv（仅 CSV，无 JSON 侧车）→ software_list（保持现有行为：无 .json 产出）。
# 断言：assert_csv_header（首行表头恒等）+ assert_sidecar_rows（JSON 数组可解析且行数一致）。
# 只依赖 @std（out/file/json/log/path）——能力层纯 builtin，无 @lib 反向依赖。
#
# 用法：
# load("//lib/out/contract.star", "write_sidecar", "assert_csv_header", "assert_sidecar_rows")
# write_sidecar(workdir, "services", rows, CSV_HEADER)
# assert_csv_header(workdir, "services", CSV_HEADER)
# j = assert_sidecar_rows(workdir, "services", rows) # j 供产品额外逐行断言

load("@std:out", "out")
load("@std:file", "file")
load("@std:json", "json")
load("@std:log", "log")
load("@std:path", "path")

def _csv_path(workdir, base_name):
    return path.join(workdir, base_name + ".csv")

def _json_path(workdir, base_name):
    return path.join(workdir, base_name + ".json")

# write_csv(workdir, base_name, rows, header)：CSV 落盘（BOM + 英文表头；无 JSON 侧车）
def write_csv(workdir, base_name, rows, header):
    out.csv(rows, path = _csv_path(workdir, base_name), bom = True,
            headers = {"zh": header, "en": header})

# write_sidecar(workdir, base_name, rows, header)：CSV + JSON 侧车（@sha1 供 @lib:enrich）
def write_sidecar(workdir, base_name, rows, header):
    write_csv(workdir, base_name, rows, header)
    out.json(rows, path = _json_path(workdir, base_name), indent = 2)

# assert_csv_header(workdir, base_name, header)：首行表头断言（防静默回归）
def assert_csv_header(workdir, base_name, header):
    csv_txt = file.read_text(path = _csv_path(workdir, base_name)).unwrap()
    log.assert(csv_txt.splitlines()[0].lstrip("﻿") == header,
        {"zh": base_name + ".csv 首行应恒为英文表头", "en": base_name + ".csv header is English columns"})

# assert_sidecar_rows(workdir, base_name, rows)：JSON 侧车可解析且行数与 rows 一致；
# 返回解析后的数组（产品如需逐行追加断言，直接消费返回值的 list）。
def assert_sidecar_rows(workdir, base_name, rows):
    jtxt = file.read_text(path = _json_path(workdir, base_name)).unwrap()
    j = json.query(jtxt, "@this").unwrap_or(None)
    log.assert(j != None and type(j) == "list" and len(j) == len(rows),
        {"zh": base_name + ".json 应为 JSON 数组且行数一致", "en": "sidecar JSON array matches rows"})
    return j
