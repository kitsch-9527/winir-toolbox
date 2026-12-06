package os

import (
	"errors"
	"strings"
	"testing"

	wcorefxos "github.com/kitsch-9527/wcorefx/sysinfo"
	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestOsInfo_ExtraArg(t *testing.T) {
	_, err := OsInfo(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "os_info") {
		t.Errorf("error %q missing 'os_info' prefix", err)
	}
}

func TestOsMemory_ExtraArg(t *testing.T) {
	_, err := OsMemory(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "os_memory") {
		t.Errorf("error %q missing 'os_memory' prefix", err)
	}
}

// ── 行为 ───────────────────────────────────────────────────────────────────

func TestOsInfo_ReturnsDict(t *testing.T) {
	v, err := OsInfo(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("OsInfo failed: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{
		"version", "release", "cpu_count",
		"host_name", "user_name", "tick_count", "startup_time",
	} {
		if _, found, gerr := d.Get(starlark.String(key)); gerr != nil || !found {
			t.Errorf("dict missing key %q", key)
		}
	}
}

// ── 给定 wcorefx/os.Memory 返回 → 断言 dict 键值 / 错误路径 ──────────────

func TestOsMemory_ReturnsDict(t *testing.T) {
	orig := memoryFn
	memoryFn = func() (wcorefxos.MemoryInfo, error) {
		return wcorefxos.MemoryInfo{
			Total: 100, Available: 60,
			CommitTotal: 80, CommitLimit: 200,
			Load: 40,
		}, nil
	}
	defer func() { memoryFn = orig }()

	v, err := OsMemory(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("OsMemory failed: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	expectInt(t, d, "total_physical", 100)
	expectInt(t, d, "available_physical", 60)
	expectInt(t, d, "used_physical", 40)
	expectInt(t, d, "total_virtual", 200)
	expectInt(t, d, "available_virtual", 120)
	expectInt(t, d, "used_virtual", 80)
	expectInt(t, d, "memory_load", 40)
}

func TestOsMemory_Error(t *testing.T) {
	orig := memoryFn
	memoryFn = func() (wcorefxos.MemoryInfo, error) {
		return wcorefxos.MemoryInfo{}, errors.New("boom")
	}
	defer func() { memoryFn = orig }()

	_, err := OsMemory(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error when memoryFn fails")
	}
	if !strings.Contains(err.Error(), "os_memory") {
		t.Errorf("error %q missing 'os_memory' prefix", err)
	}
}

func expectInt(t *testing.T, d *starlark.Dict, key string, want int64) {
	t.Helper()
	v, found, err := d.Get(starlark.String(key))
	if err != nil || !found {
		t.Errorf("dict missing key %q", key)
		return
	}
	got, ok := v.(starlark.Int)
	if !ok {
		t.Errorf("key %q = %T, want starlark.Int", key, v)
		return
	}
	n, _ := got.Int64()
	if n != want {
		t.Errorf("key %q = %d, want %d", key, n, want)
	}
}
