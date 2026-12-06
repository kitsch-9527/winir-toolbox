package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessToken_MissingPID(t *testing.T) {
	_, err := ProcessToken(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'pid' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_token") {
		t.Errorf("error %q missing 'process_token' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessToken_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessToken(thread(), nil,
		starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessToken(%d): %v", pid, err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	pidVal, found, _ := d.Get(starlark.String("pid"))
	if !found {
		t.Fatal("dict missing 'pid' key")
	}
	n, _ := pidVal.(starlark.Int).Int64()
	if uint32(n) != pid {
		t.Errorf("pid = %d, want %d", n, pid)
	}
	userVal, found, _ := d.Get(starlark.String("user_name"))
	if !found || userVal == starlark.String("") {
		t.Error("expected non-empty user_name")
	}
	_, found, _ = d.Get(starlark.String("integrity_level"))
	if !found {
		t.Error("expected integrity_level key")
	}
}

// ── 内部辅助：integrityLevelToString 映射 ─────────────────────────────────

func TestIntegrityLevelToString(t *testing.T) {
	tests := []struct {
		level uint32
		want  string
	}{
		{0x0000, "Untrusted"},
		{0x1000, "Low"},
		{0x2000, "Medium"},
		{0x2100, "Medium Plus"},
		{0x3000, "High"},
		{0x4000, "System"},
		{0x5000, "Protected"},
		{0x6000, "Protected"},
	}
	for _, tt := range tests {
		got := integrityLevelToString(tt.level)
		if got != tt.want {
			t.Errorf("integrityLevelToString(0x%04X) = %q, want %q", tt.level, got, tt.want)
		}
	}
}
