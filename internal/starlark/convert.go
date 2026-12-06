// Package starlark provides shared utilities for the Starlark-based collection engine.
//
// This package lives in internal/ to be importable by both internal/engage/ (runtime)
// and cmd/compile-star/ (compile-time) without creating circular dependencies.
package starlark

import (
	"fmt"
	"reflect"
	"strings"

	"go.starlark.net/starlark"
)

// ── Go → Starlark ─────────────────────────────────────────────────────────────

// MarshalValue converts a Go value to a starlark.Value.
func MarshalValue(v any) starlark.Value {
	switch val := v.(type) {
	case nil:
		return starlark.None
	case string:
		return starlark.String(val)
	case int:
		return starlark.MakeInt64(int64(val))
	case int64:
		return starlark.MakeInt64(val)
	case int32:
		return starlark.MakeInt64(int64(val))
	case int16:
		return starlark.MakeInt64(int64(val))
	case int8:
		return starlark.MakeInt64(int64(val))
	case uint:
		return starlark.MakeInt64(int64(val))
	case uint64:
		return starlark.MakeInt64(int64(val))
	case uint32:
		return starlark.MakeInt64(int64(val))
	case uint16:
		return starlark.MakeInt64(int64(val))
	case uint8:
		return starlark.MakeInt64(int64(val))
	case float32:
		return starlark.Float(float64(val))
	case float64:
		return starlark.Float(val)
	case bool:
		return starlark.Bool(val)
	case map[string]string:
		d := starlark.NewDict(len(val))
		for k, v := range val {
			d.SetKey(starlark.String(k), MarshalValue(v))
		}
		return d
	case map[string]any:
		return MarshalMap(val)
	case []map[string]any:
		elems := make([]starlark.Value, len(val))
		for i, row := range val {
			elems[i] = MarshalMap(row)
		}
		return starlark.NewList(elems)
	case []any:
		elems := make([]starlark.Value, len(val))
		for i, item := range val {
			elems[i] = MarshalValue(item)
		}
		return starlark.NewList(elems)
	default:
		// Use reflection for structs, pointers, slices, arrays
		rv := reflect.ValueOf(val)
		switch rv.Kind() {
		case reflect.Struct:
			return structToDict(rv)
		case reflect.Ptr:
			if rv.IsNil() {
				return starlark.None
			}
			return MarshalValue(rv.Elem().Interface())
		case reflect.Slice, reflect.Array:
			return sliceToStarlark(rv)
		default:
			return starlark.String(fmt.Sprintf("%v", val))
		}
	}
}

// MarshalMap converts a Go map[string]any to a *starlark.Dict.
// MarshalResult converts a Go value to a starlark.Value, wrapping a non-nil error
// with the builtin-name prefix. 收敛每个能力 builtin 手写的收尾样板：
//
//	if err != nil { return nil, fmt.Errorf("name: %w", err) }
//	return MarshalValue(v), nil
//
// UnpackArgs 的错误自带 name 前缀，builtin 直接返回即可，无需走这里。
func MarshalResult(name string, v any, err error) (starlark.Value, error) {
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return MarshalValue(v), nil
}

func MarshalMap(m map[string]any) *starlark.Dict {
	d := starlark.NewDict(len(m))
	for k, v := range m {
		d.SetKey(starlark.String(k), MarshalValue(v))
	}
	return d
}

// JSONFieldName 从 struct field 的 json tag 解析输出名。
// 返回 (name, skip)：skip=true 表示 json:"-"（不输出）；name 为空则回退 Go 字段名。
// 原实现于 internal/common/collector（删声明机制后迁入，structToDict 与 schema 共用，
// 保证数据键名与 schema 一致）。
func JSONFieldName(f reflect.StructField) (string, bool) {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return "", true
	}
	if i := strings.Index(tag, ","); i >= 0 {
		tag = tag[:i]
	}
	return tag, false
}

// structToDict converts a Go struct to a *starlark.Dict using reflection.
// Keys follow json tags (fallback to Go field name; json:"-" excluded),
// matching DataFieldsFrom so schema and data stay aligned. Anonymous embedded
// structs are inlined (encoding/json semantics).
func structToDict(v reflect.Value) *starlark.Dict {
	v = reflect.Indirect(v)
	if v.Kind() != reflect.Struct {
		return starlark.NewDict(0)
	}
	t := v.Type()
	d := starlark.NewDict(t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, skip := JSONFieldName(f)
		if skip {
			continue
		}
		fv := v.Field(i)
		// Inline anonymous embedded structs: merge their fields into the parent.
		if f.Anonymous && name == "" && fv.Kind() == reflect.Struct {
			sub := structToDict(fv)
			for _, item := range sub.Items() {
				d.SetKey(item[0], item[1])
			}
			continue
		}
		if name == "" {
			name = f.Name
		}
		d.SetKey(starlark.String(name), MarshalValue(fv.Interface()))
	}
	return d
}

// sliceToStarlark converts a reflect slice/array to a *starlark.List.
func sliceToStarlark(v reflect.Value) *starlark.List {
	n := v.Len()
	elems := make([]starlark.Value, n)
	for i := 0; i < n; i++ {
		elems[i] = MarshalValue(v.Index(i).Interface())
	}
	return starlark.NewList(elems)
}

// ── Starlark → Go ─────────────────────────────────────────────────────────────

// FromStarlark converts a starlark.Value to a Go value.
func FromStarlark(v starlark.Value) any {
	switch val := v.(type) {
	case starlark.NoneType:
		return nil
	case starlark.String:
		return string(val)
	case starlark.Int:
		if n, ok := val.Int64(); ok {
			return n
		}
		// 超出 int64 的大整数：保留十进制文本，避免静默变成 0。
		return val.String()
	case starlark.Float:
		return float64(val)
	case starlark.Bool:
		return bool(val)
	case *starlark.List:
		elems := make([]any, val.Len())
		for i := 0; i < val.Len(); i++ {
			elems[i] = FromStarlark(val.Index(i))
		}
		return elems
	case *starlark.Dict:
		m := make(map[string]any, val.Len())
		for _, item := range val.Items() {
			// JSON 对象键必须是字符串：非字符串键转文本而非 panic（starlark 允许
			// dict 用任意 hashable 作键，out_json 直接吃用户 dict）。
			k, ok := item[0].(starlark.String)
			if !ok {
				k = starlark.String(fmt.Sprint(item[0]))
			}
			m[string(k)] = FromStarlark(item[1])
		}
		return m
	case starlark.Tuple:
		elems := make([]any, len(val))
		for i, item := range val {
			elems[i] = FromStarlark(item)
		}
		return elems
	default:
		return v.String()
	}
}

// ValueToString converts a starlark.Value to a Go string representation.
func ValueToString(v starlark.Value) string {
	switch val := v.(type) {
	case starlark.String:
		return string(val)
	case starlark.Int:
		n, _ := val.Int64()
		return fmt.Sprintf("%d", n)
	case starlark.Float:
		return fmt.Sprintf("%v", float64(val))
	case starlark.Bool:
		if val {
			return "true"
		}
		return "false"
	case starlark.NoneType:
		return ""
	default:
		return val.String()
	}
}
