package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessEnv_MissingPID(t *testing.T) {
	_, err := ProcessEnv(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_env") {
		t.Errorf("error %q missing 'process_env' prefix", err)
	}
}

// TestProcessEnv_CurrentProcess：活体验证——自身 PEB 环境块至少含一个变量
// （如 SystemRoot）；读自身进程无需提权。
func TestProcessEnv_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessEnv(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessEnv(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	vars, found, _ := d.Get(starlark.String("vars"))
	if !found {
		t.Fatal("dict missing 'vars' key")
	}
	if n := vars.(*starlark.List).Len(); n < 1 {
		t.Errorf("vars len = %d, want >= 1", n)
	}
}
