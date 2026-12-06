package process

import (
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessWindows_NoArgsNeeded(t *testing.T) {
	v, err := ProcessWindows(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("ProcessWindows: %v", err)
	}
	d := v.(*starlark.Dict)
	wins, found, _ := d.Get(starlark.String("windows"))
	if !found {
		t.Fatal("dict missing 'windows' key")
	}
	list := wins.(*starlark.List)
	// 桌面会话内至少有窗口（系统进程/自身）；服务会话 0 可能无窗口——只验证形状与字段自洽。
	for i := 0; i < list.Len() && i < 5; i++ {
		row := list.Index(i).(*starlark.Dict)
		if _, found, _ := row.Get(starlark.String("hwnd")); !found {
			t.Fatalf("window row %d missing 'hwnd'", i)
		}
		if _, found, _ := row.Get(starlark.String("pid")); !found {
			t.Fatalf("window row %d missing 'pid'", i)
		}
	}
}
