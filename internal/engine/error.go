package engine

import (
	"fmt"
	"sort"
	"strings"

	"go.starlark.net/starlark"
)

// StructuredError 是 Starlark 侧错误的 Go 侧结构化表示（错误模型 {code, kind, params}）。
// 实现 error：Error() 返回 "FAIL[CODE] k=v ..."（单行无散文），Params 键排序，确定性渲染。
// fail builtin 冒泡为 *starlark.EvalError（自带 CallStack），顶层用 errors.As 恢复。
type StructuredError struct {
	Code   string
	Kind   string
	Params map[string]string
}

// Error 渲染 FAIL[CODE] k=v ...（Display 式派生，非存储）。
func (e *StructuredError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "FAIL[%s]", e.Code)
	keys := make([]string, 0, len(e.Params))
	for k := range e.Params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, " %s=%s", k, e.Params[k])
	}
	return b.String()
}

// NewStructuredError 构造结构化错误（fail / attempt / panic 兜底共用）。
func NewStructuredError(code, kind string, params map[string]string) *StructuredError {
	return &StructuredError{Code: code, Kind: kind, Params: params}
}

// structuredToDict 把结构化错误转为 starlark dict {code, kind, params}（params 为嵌套 dict），
// 供 attempt 失败返回值与 render 共用（Starlark 侧经 d["code"] / d["params"]["key"] 访问）。
func structuredToDict(se *StructuredError) *starlark.Dict {
	d := starlark.NewDict(3)
	_ = d.SetKey(starlark.String("code"), starlark.String(se.Code))
	_ = d.SetKey(starlark.String("kind"), starlark.String(se.Kind))
	params := starlark.NewDict(len(se.Params))
	for k, v := range se.Params {
		_ = params.SetKey(starlark.String(k), starlark.String(v))
	}
	_ = d.SetKey(starlark.String("params"), params)
	return d
}
