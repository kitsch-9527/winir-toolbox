package starlark

import (
	"fmt"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── MarshalValue struct → json-tag keys ────────────────────────────────────

// TestMarshalValue_StructUsesJSONTags verifies structToDict keys follow json
// tags: tag name wins, json:"-" is excluded, and fields without a tag fall back
// to the Go field name. This keeps schema (DataFieldsFrom) and data aligned on
// the same key naming.
func TestMarshalValue_StructUsesJSONTags(t *testing.T) {
	type sample struct {
		Pid    uint32 `json:"pid"`
		Path   string `json:"image_path"`
		Hidden string `json:"-"`
		NoTag  string
	}

	d, ok := MarshalValue(sample{Pid: 1, Path: "a", Hidden: "x", NoTag: "y"}).(*starlark.Dict)
	if !ok {
		t.Fatalf("expected *starlark.Dict, got %T", MarshalValue(sample{}))
	}

	checks := []struct {
		key  string
		want bool
	}{
		{"pid", true},  // json tag name
		{"Pid", false}, // Go field name must not appear
		{"image_path", true},
		{"Hidden", false}, // json:"-" excluded
		{"NoTag", true},   // no tag → Go field name
	}
	for _, c := range checks {
		_, found, err := d.Get(starlark.String(c.key))
		if err != nil {
			t.Fatalf("Get(%q): %v", c.key, err)
		}
		if found != c.want {
			t.Errorf("key %q present = %v, want %v", c.key, found, c.want)
		}
	}
}

// TestMarshalValue_InlineEmbeddedStruct verifies anonymous embedded structs are
// inlined (encoding/json semantics) so file.info's FileInfo+@sha1 row flattens.
func TestMarshalValue_InlineEmbeddedStruct(t *testing.T) {
	type Inner struct {
		Company string `json:"company"`
	}
	type outer struct {
		Inner
		SHA1Short string `json:"@sha1"`
	}

	d, ok := MarshalValue(outer{Inner: Inner{Company: "MS"}, SHA1Short: "abc"}).(*starlark.Dict)
	if !ok {
		t.Fatalf("expected *starlark.Dict, got %T", MarshalValue(outer{}))
	}
	keyPresent := func(key string) bool {
		_, found, err := d.Get(starlark.String(key))
		if err != nil {
			t.Fatalf("Get(%q): %v", key, err)
		}
		return found
	}
	if !keyPresent("company") {
		t.Error("embedded struct fields should be inlined into the parent dict")
	}
	if keyPresent("inner") {
		t.Error("embedded struct should not appear as a nested key")
	}
	if !keyPresent("@sha1") {
		t.Error("expected @sha1 key from json tag")
	}
}

// ── MarshalResult（能力 builtin 收尾脚手架 helper）──────────────────────────

func TestMarshalResult_Success(t *testing.T) {
	v, err := MarshalResult("foo", "hello", nil)
	if err != nil {
		t.Fatalf("MarshalResult(nil err) unexpected error: %v", err)
	}
	if s, ok := v.(starlark.String); !ok || string(s) != "hello" {
		t.Errorf("got %v (%T), want starlark.String \"hello\"", v, v)
	}
}

func TestMarshalResult_Error(t *testing.T) {
	v, err := MarshalResult("foo", nil, fmt.Errorf("boom"))
	if err == nil {
		t.Fatal("MarshalResult should propagate error")
	}
	if !strings.Contains(err.Error(), "foo:") {
		t.Errorf("err = %q, want prefix \"foo:\"", err.Error())
	}
	if v != nil {
		t.Errorf("v = %v, want nil on error", v)
	}
}

// ── FromStarlark 健壮性 ────────────────────────────────────────────────────

// TestFromStarlark_NonStringDictKey 非字符串 dict 键不能 panic（out_json 直接
// 消费用户 dict；JSON 对象键必须是字符串）。
func TestFromStarlark_NonStringDictKey(t *testing.T) {
	d := starlark.NewDict(1)
	if err := d.SetKey(starlark.MakeInt(7), starlark.String("v")); err != nil {
		t.Fatalf("SetKey: %v", err)
	}
	got := FromStarlark(d)
	m, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("FromStarlark(dict) = %T, want map[string]any", got)
	}
	if m["7"] != "v" {
		t.Errorf("m[7] = %v, want v (keys: %v)", m["7"], m)
	}
}

// TestFromStarlark_BigInt 超出 int64 的整数保留文本而非静默变 0。
func TestFromStarlark_BigInt(t *testing.T) {
	big := starlark.MakeInt64(1 << 40).Mul(starlark.MakeInt64(1 << 40))
	got := FromStarlark(big)
	if s, ok := got.(string); !ok || s != big.String() {
		t.Errorf("FromStarlark(big) = %v (%T), want %q", got, got, big.String())
	}
}
