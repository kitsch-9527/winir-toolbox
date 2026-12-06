# starlark/lib/json.star
# JSON operations module
#
# v4（json-deepen）：新增 gjson 查询封装 json.query/json.has（决策，复用
# tidwall/gjson）。json.read 契约不变（key 缺省返回整个文件原始串）。
# 去透传层：read 经 err.wrap 声明为 Result；query/has 保留显式 def（位置签名
# (data, path)，err.wrap kwargs-only 塌缩不了）。
# query/has 的 data 支持 dict/list（自动 marshal 成 JSON）或 JSON 文本串。
# 调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# Usage:
# load("@std:json", "json")
# data = json.read(path = "C:\\data.json").unwrap_or({})
# name = json.query(data, "rows.#(pid==123).name").unwrap_or("")
# has = json.has(data, "rows.0.name").unwrap()

load("@std:err", "err")

def _json_query(data, path):
    return err.safe(json_query, data = data, path = path)

def _json_has(data, path):
    return err.safe(json_has, data = data, path = path)

json = struct(
    read  = err.wrap(json_read),
    query = _json_query,
    has   = _json_has,
)
