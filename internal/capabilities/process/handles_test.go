package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessHandles_MissingPID(t *testing.T) {
	_, err := ProcessHandles(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_handles") {
		t.Errorf("error %q missing 'process_handles' prefix", err)
	}
}

// TestProcessHandles_CurrentProcess：活体验证——自身进程句柄表非空
// （自身句柄可枚举；非提权下其他进程 TypeName 可能为空，不在断言面）。
func TestProcessHandles_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessHandles(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessHandles(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	handles, found, _ := d.Get(starlark.String("handles"))
	if !found {
		t.Fatal("dict missing 'handles' key")
	}
	if n := handles.(*starlark.List).Len(); n < 1 {
		t.Errorf("handles len = %d, want >= 1", n)
	}
}
