package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessMemory_MissingPID(t *testing.T) {
	_, err := ProcessMemory(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_memory") {
		t.Errorf("error %q missing 'process_memory' prefix", err)
	}
}

// TestProcessMemory_CurrentProcess：活体验证——自身进程有已提交区域，
// 且全部为 commit/reserve（free 不落表契约）。
func TestProcessMemory_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessMemory(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessMemory(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	regions, found, _ := d.Get(starlark.String("regions"))
	if !found {
		t.Fatal("dict missing 'regions' key")
	}
	list := regions.(*starlark.List)
	if list.Len() < 1 {
		t.Fatal("regions empty, want committed/reserved regions")
	}
	for i := 0; i < list.Len() && i < 20; i++ {
		row := list.Index(i).(*starlark.Dict)
		state, _, _ := row.Get(starlark.String("state"))
		if s := string(state.(starlark.String)); s == "free" {
			t.Errorf("region %d state=free, want non-free", i)
		}
	}
}

// TestProcessMemory_Cap：max_regions 截断契约（上限 1 → truncated=true）。
func TestProcessMemory_Cap(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessMemory(thread(), nil,
		starlark.Tuple{starlark.MakeInt(int(pid)), starlark.MakeInt(1)}, nil)
	if err != nil {
		t.Fatalf("ProcessMemory cap: %v", err)
	}
	d := v.(*starlark.Dict)
	regions, _, _ := d.Get(starlark.String("regions"))
	if n := regions.(*starlark.List).Len(); n > 1 {
		t.Errorf("regions len = %d, want <= 1 (capped)", n)
	}
	trunc, _, _ := d.Get(starlark.String("truncated"))
	if bool(trunc.(starlark.Bool)) != true {
		t.Error("truncated = false, want true when capped")
	}
}
