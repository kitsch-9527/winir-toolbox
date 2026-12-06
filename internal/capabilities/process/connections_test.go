package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessConnections_MissingPID(t *testing.T) {
	_, err := ProcessConnections(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'pid' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_connections") {
		t.Errorf("error %q missing 'process_connections' prefix", err)
	}
}

func TestProcessConnections_NonNumericPID(t *testing.T) {
	_, err := ProcessConnections(thread(), nil,
		starlark.Tuple{starlark.String("abc")}, nil)
	if err == nil {
		t.Error("expected error for non-numeric pid")
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessConnections_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessConnections(thread(), nil,
		starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessConnections(%d): %v", pid, err)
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
