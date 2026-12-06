package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessModules_MissingPID(t *testing.T) {
	_, err := ProcessModules(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'pid' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_modules") {
		t.Errorf("error %q missing 'process_modules' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessModules_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessModules(thread(), nil,
		starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessModules(%d): %v", pid, err)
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
}

func TestProcessModules_UnknownPID(t *testing.T) {
	v, err := ProcessModules(thread(), nil,
		starlark.Tuple{starlark.MakeInt(99999999)}, nil)
	if err != nil {
		t.Fatalf("ProcessModules(99999999): %v", err)
	}
	d := v.(*starlark.Dict)
	errVal, found, _ := d.Get(starlark.String("err"))
	if !found {
		t.Error("expected 'err' key for unknown PID")
	}
	if found && errVal == starlark.String("") {
		t.Error("expected non-empty err for unknown PID")
	}
}
