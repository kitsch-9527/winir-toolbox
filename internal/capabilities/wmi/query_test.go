package wmi

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestWmiQuery_MissingQuery(t *testing.T) {
	_, err := WmiQuery(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing 'query' param")
	}
	if err != nil && !strings.Contains(err.Error(), "wmi_query") {
		t.Errorf("error %q missing 'wmi_query' prefix", err)
	}
}

func TestWmiQuery_ExtraArg(t *testing.T) {
	_, err := WmiQuery(thread(), nil, starlark.Tuple{starlark.String("x"), starlark.String("y")}, nil)
	if err == nil {
		t.Error("expected error for unexpected extra positional arg")
	}
}

// ── 行为（真实系统 WQL 查询）────────────────────────────────────────────────

func TestWmiQuery_Runs(t *testing.T) {
	v, err := WmiQuery(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("query"), starlark.String("SELECT Caption FROM Win32_OperatingSystem")},
	})
	if err != nil {
		t.Fatalf("WmiQuery: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	if rows, _, _ := d.Get(starlark.String("Rows")); rows == nil {
		t.Error("result dict missing 'Rows' key")
	}
}
