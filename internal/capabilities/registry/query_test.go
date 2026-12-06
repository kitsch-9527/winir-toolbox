package registry

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestRegistryQuery_MissingKey(t *testing.T) {
	_, err := RegistryQuery(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'key' param")
	}
}

func TestRegistryQuery_InvalidKey(t *testing.T) {
	_, err := RegistryQuery(thread(), nil,
		starlark.Tuple{starlark.String(`INVALID\PATH\XXXX`)}, nil)
	if err == nil {
		t.Error("expected error for invalid registry key")
	}
	// 错误串自前缀下划线名
	if err != nil && !strings.Contains(err.Error(), "registry_query") {
		t.Errorf("error %q missing 'registry_query' prefix", err)
	}
}

// ── 行为（真实注册表）────────────────────────────────────────────────────────

func TestRegistryQuery_AllValues(t *testing.T) {
	v, err := RegistryQuery(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)}, nil)
	if err != nil {
		t.Fatalf("RegistryQuery failed: %v", err)
	}
	if _, ok := v.(*starlark.Dict); !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
}

func TestRegistryQuery_SingleValue(t *testing.T) {
	v, err := RegistryQuery(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)},
		[]starlark.Tuple{{starlark.String("value"), starlark.String("CurrentBuild")}})
	if err != nil {
		t.Fatalf("RegistryQuery(value) failed: %v", err)
	}
	if _, ok := v.(starlark.String); !ok {
		t.Fatalf("result = %T, want starlark.String", v)
	}
}

func TestRegistryQuery_WrapMode(t *testing.T) {
	v, err := RegistryQuery(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)},
		[]starlark.Tuple{{starlark.String("wrap"), starlark.Bool(true)}})
	if err != nil {
		t.Fatalf("RegistryQuery(wrap=true) failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least 1 wrapped value entry")
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("list[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}
