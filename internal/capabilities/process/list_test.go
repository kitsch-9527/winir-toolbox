package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessList_ExtraArg(t *testing.T) {
	_, err := ProcessList(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "process_list") {
		t.Errorf("error %q missing 'process_list' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessList_ReturnsList(t *testing.T) {
	v, err := ProcessList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("ProcessList failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least one process entry")
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}

func TestProcessList_NoSha1(t *testing.T) {
	// 减薄契约（签名即契约）：process_list 不内建文件哈希——@sha1 键结构性不存在
	// （跨域：文件哈希归 @std:file，enrich 管线经 procs.star data.json 按需引用）。
	v, err := ProcessList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("ProcessList failed: %v", err)
	}
	lst := v.(*starlark.List)
	for i := 0; i < lst.Len(); i++ {
		d, ok := lst.Index(i).(*starlark.Dict)
		if !ok {
			continue
		}
		if _, found, _ := d.Get(starlark.String("@sha1")); found {
			t.Fatalf("entry %d has @sha1 key（减薄后 process_list 不应内建文件哈希）", i)
		}
	}
}

func TestProcessList_IncludesCurrentProcess(t *testing.T) {
	v, err := ProcessList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("ProcessList failed: %v", err)
	}
	lst := v.(*starlark.List)

	curPid := uint32(os.Getpid())
	found := false
	for i := 0; i < lst.Len(); i++ {
		d, ok := lst.Index(i).(*starlark.Dict)
		if !ok {
			continue
		}
		pidVal, _, gerr := d.Get(starlark.String("pid"))
		if gerr != nil {
			continue
		}
		if n, ok := pidVal.(starlark.Int); ok {
			n64, _ := n.Int64()
			if uint32(n64) == curPid {
				found = true
				t.Logf("Current process: %s", d)
				break
			}
		}
	}
	if !found {
		t.Errorf("current process PID %d not found in list", curPid)
	}
}
