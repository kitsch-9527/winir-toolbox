package driver

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestDriverList_ExtraArg(t *testing.T) {
	_, err := DriverList(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "driver_list") {
		t.Errorf("error %q missing 'driver_list' prefix", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestDriverList_NoSha1(t *testing.T) {
	// 减薄契约（签名即契约）：driver_list 不内建全文件哈希——@sha1 键结构性不存在。
	// company/version/description（轻量版本资源读）保留（drvlist.csv 消费）。
	v, err := DriverList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("DriverList: %v", err)
	}
	lst := v.(*starlark.List)
	for i := 0; i < lst.Len(); i++ {
		d, ok := lst.Index(i).(*starlark.Dict)
		if !ok {
			continue
		}
		if _, found, _ := d.Get(starlark.String("@sha1")); found {
			t.Fatalf("entry %d has @sha1 key（减薄后 driver_list 不应内建文件哈希）", i)
		}
	}
}

func TestDriverList_ReturnsList(t *testing.T) {
	v, err := DriverList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("DriverList: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least one driver entry")
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}
