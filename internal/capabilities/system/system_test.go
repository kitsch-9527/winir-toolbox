package system

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestSystemInfo_ExtraArg(t *testing.T) {
	_, err := SystemInfo(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "system_info") {
		t.Errorf("error %q missing 'system_info' prefix", err)
	}
}

func TestSystemHardware_ExtraArg(t *testing.T) {
	_, err := SystemHardware(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "system_hardware") {
		t.Errorf("error %q missing 'system_hardware' prefix", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestSystemInfo_ReturnsDict(t *testing.T) {
	v, err := SystemInfo(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("SystemInfo: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{"os_name", "os_version", "computer_name", "processor_count"} {
		if _, found, _ := d.Get(starlark.String(key)); !found {
			t.Errorf("result dict missing %q", key)
		}
	}
}

func TestSystemHardware_ReturnsDict(t *testing.T) {
	v, err := SystemHardware(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("SystemHardware: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{"cpu", "bios", "motherboard", "memory", "gpu", "disk"} {
		if _, found, _ := d.Get(starlark.String(key)); !found {
			t.Errorf("result dict missing %q", key)
		}
	}
}
