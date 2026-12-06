# starlark/tools/out.star
# Data export module — CSV / JSON / text file output
#
# csv 保留包装（headers=None 分支：None 时不把 headers 传给 Go builtin，
# 避免 starlark-go UnpackArgs 把 None 拒绝为 *Dict）；json/text 直接调 builtin。
# S6 去透传：错误直接抛，由调用点 err.safe / unwrap 决定处理。
#
# Usage:
# load("@std:out", "out")
# out.csv(data, path = "result.csv", bom = True)
# out.json(data, path = "result.json", indent = 2)

def _out_csv(data, path, headers = None, bom = False, sep = ","):
    if headers == None:
        return out_csv(data = data, path = path, bom = bom, sep = sep)
    return out_csv(data = data, path = path, headers = headers, bom = bom, sep = sep)

def _out_json(data, path, indent = 2):
    return out_json(data = data, path = path, indent = indent)

def _out_text(data, path):
    return out_text(data = data, path = path)

out = struct(
    csv         = _out_csv,
    json        = _out_json,
    text        = _out_text,
    table       = out_table,        # stdout 对齐表格（CLI 行动渲染）
    csv_stdout  = out_csv_stdout,   # T-B1a：stdout CSV（run 现场查看/管道，非证据文件）
    json_stdout = out_json_stdout,  # T-B1a：stdout JSON（run 现场查看/管道，非证据文件）
)
