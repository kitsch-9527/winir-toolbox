package registry

import (
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestRegistryListKeys_MissingKey(t *testing.T) {
	_, err := RegistryListKeys(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'key' param")
	}
}

func TestRegistryListKeys_InvalidKey(t *testing.T) {
	_, err := RegistryListKeys(thread(), nil,
		starlark.Tuple{starlark.String(`INVALID\PATH\XXXX`)}, nil)
	if err == nil {
		t.Error("expected error for invalid registry key")
	}
}

// ── 行为（真实注册表）────────────────────────────────────────────────────────

func TestRegistryListKeys_SubKeyNames(t *testing.T) {
	v, err := RegistryListKeys(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)},
		[]starlark.Tuple{{starlark.String("wrap"), starlark.Bool(false)}})
	if err != nil {
		t.Fatalf("RegistryListKeys(wrap=false) failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least 1 subkey under CurrentVersion")
	}
	if _, ok := lst.Index(0).(starlark.String); !ok {
		t.Errorf("list[0] = %T, want starlark.String", lst.Index(0))
	}
}

func TestRegistryListKeys_WrapDefaultFalse(t *testing.T) {
	// 去透传层：builtin 默认已对齐 wrap=false（旧 CommandSpec legacy 已删）：
	// 不传 wrap 时返回 list[string]（子键名），对齐历史星接口。
	v, err := RegistryListKeys(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)}, nil)
	if err != nil {
		t.Fatalf("RegistryListKeys(default wrap) failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least 1 subkey under CurrentVersion")
	}
	if _, ok := lst.Index(0).(starlark.String); !ok {
		t.Errorf("list[0] = %T, want starlark.String", lst.Index(0))
	}
}

func TestRegistryListKeys_WrapTrue(t *testing.T) {
	// wrap=True 显式：返回 list[dict{name,full_path}]
	v, err := RegistryListKeys(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`)},
		[]starlark.Tuple{{starlark.String("wrap"), starlark.Bool(true)}})
	if err != nil {
		t.Fatalf("RegistryListKeys(wrap=true) failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least 1 wrapped entry")
	}
	for i := 0; i < lst.Len(); i++ {
		item, ok := lst.Index(i).(*starlark.Dict)
		if !ok {
			t.Fatalf("item[%d] = %T, want *starlark.Dict", i, lst.Index(i))
		}
		if _, found, _ := item.Get(starlark.String("name")); !found {
			t.Errorf("item[%d] missing 'name'", i)
		}
		if _, found, _ := item.Get(starlark.String("full_path")); !found {
			t.Errorf("item[%d] missing 'full_path'", i)
		}
	}
}

func TestRegistryListKeys_ProfileList(t *testing.T) {
	v, err := RegistryListKeys(thread(), nil,
		starlark.Tuple{starlark.String(`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList`)},
		[]starlark.Tuple{{starlark.String("wrap"), starlark.Bool(false)}})
	if err != nil {
		t.Fatalf("RegistryListKeys(ProfileList) failed: %v", err)
	}
	if _, ok := v.(*starlark.List); !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
}
