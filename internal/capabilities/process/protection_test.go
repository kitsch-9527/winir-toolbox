package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessProtection_MissingPID(t *testing.T) {
	_, err := ProcessProtection(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_protection") {
		t.Errorf("error %q missing 'process_protection' prefix", err)
	}
}

// TestProcessProtection_CurrentProcess：活体验证——形状即可
// （自身非保护进程 → protected=false；<8.1 系统 → err=版本不支持，两者都合法）。
func TestProcessProtection_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessProtection(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessProtection(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	if _, found, _ := d.Get(starlark.String("protected")); !found {
		t.Fatal("dict missing 'protected' key")
	}
}
