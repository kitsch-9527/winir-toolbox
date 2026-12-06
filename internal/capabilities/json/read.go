// Package json 提供 JSON 能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（json_read），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 json_read:。
// 移植自 legacy collectors/json（丢弃 collector.Context/Extract/OutputSchema）。
package json

import (
	"fmt"
	"os"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"github.com/tidwall/gjson"
	"go.starlark.net/starlark"
)

// JsonRead 是 json_read builtin：path 必填（JSON 文件路径）；key 可选
// （gjson 路径，如 name.items.0；缺省返回整个文件）。返回文件全文
// （key 缺省）或按路径取到的值。错误统一前缀 json_read:。
func JsonRead(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	var key string
	if err := starlark.UnpackArgs("json_read", args, kwargs,
		"path", &path,
		"key?", &key); err != nil {
		return nil, err
	}

	jsonBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("json_read: %w", err)
	}
	jsonStr := string(jsonBytes)
	if !gjson.Valid(jsonStr) {
		return nil, fmt.Errorf("json_read: 无效JSON文件: %s", path)
	}

	if key == "" {
		return starlark.String(jsonStr), nil
	}
	result := gjson.Get(jsonStr, key)
	if !result.Exists() {
		return nil, fmt.Errorf("json_read: key %q not found in JSON", key)
	}
	// result.Value() 是 Go any（string/float64/bool/map[string]any/[]any），
	// 与旧 Collect 的 Data 类型一致，经 MarshalValue 序列化（字典/列表/标量）。
	return starlarkrt.MarshalValue(result.Value()), nil
}
