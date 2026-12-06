// Package json 提供 JSON 能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（json_read / json_query / json_has），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 json_query:/json_has:。
package json

import (
	"encoding/json"
	"fmt"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"github.com/tidwall/gjson"
	"go.starlark.net/starlark"
)

// jsonTextOf 把 starlark 值转成 JSON 文本：string 原样（视为 JSON 文本串），
// 其余经 FromStarlark → json.Marshal（与 out_json 同链，dict/list 可直查）。
func jsonTextOf(v starlark.Value) (string, error) {
	if s, ok := starlark.AsString(v); ok {
		return s, nil
	}
	goData := starlarkrt.FromStarlark(v)
	b, err := json.Marshal(goData)
	if err != nil {
		return "", fmt.Errorf("marshal data: %w", err)
	}
	return string(b), nil
}

// JsonQuery 是 json_query builtin：data（dict/list/字符串）+ path（gjson 路径）。
// 返回路径处的值（MarshalValue）；路径缺失报错（对齐 json_read 的 key 缺失语义）。
// 供 gjson 内存数据查询（example_av 的 j.get("path") 类需求、过滤/索引/嵌套提取）。
func JsonQuery(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Value
	var path string
	if err := starlark.UnpackArgs("json_query", args, kwargs,
		"data", &data,
		"path", &path); err != nil {
		return nil, err
	}

	text, err := jsonTextOf(data)
	if err != nil {
		return nil, fmt.Errorf("json_query: %w", err)
	}
	res := gjson.Get(text, path)
	if !res.Exists() {
		return nil, fmt.Errorf("json_query: path %q not found in data", path)
	}
	return starlarkrt.MarshalValue(res.Value()), nil
}

// JsonHas 是 json_has builtin：data + path（gjson 路径）→ bool 存在性谓词。
func JsonHas(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Value
	var path string
	if err := starlark.UnpackArgs("json_has", args, kwargs,
		"data", &data,
		"path", &path); err != nil {
		return nil, err
	}

	text, err := jsonTextOf(data)
	if err != nil {
		return nil, fmt.Errorf("json_has: %w", err)
	}
	return starlark.Bool(gjson.Get(text, path).Exists()), nil
}
