package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessThreads_MissingPID(t *testing.T) {
	_, err := ProcessThreads(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_threads") {
		t.Errorf("error %q missing 'process_threads' prefix", err)
	}
}

// TestProcessThreads_CurrentProcess：活体验证——自身进程至少 1 线程。
func TestProcessThreads_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessThreads(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessThreads(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	threads, found, _ := d.Get(starlark.String("threads"))
	if !found {
		t.Fatal("dict missing 'threads' key")
	}
	if n := threads.(*starlark.List).Len(); n < 1 {
		t.Errorf("threads len = %d, want >= 1", n)
	}
}
