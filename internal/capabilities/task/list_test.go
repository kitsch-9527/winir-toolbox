package task

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestTaskList_ExtraArg(t *testing.T) {
	_, err := TaskList(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "task_list") {
		t.Errorf("error %q missing 'task_list' prefix", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestTaskList_ReturnsList(t *testing.T) {
	v, err := TaskList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("TaskList: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Log("no scheduled tasks found on this system (possible)")
		return
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}
