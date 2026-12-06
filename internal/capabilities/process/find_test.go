package process

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessFind_MissingName(t *testing.T) {
	_, err := ProcessFind(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'name' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_find") {
		t.Errorf("error %q missing 'process_find' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessFind_MatchCurrentProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	name := filepath.Base(exe)

	v, err := ProcessFind(thread(), nil, starlark.Tuple{starlark.String(name)}, nil)
	if err != nil {
		t.Fatalf("ProcessFind(%q): %v", name, err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Errorf("expected to find process %q", name)
	}
}
