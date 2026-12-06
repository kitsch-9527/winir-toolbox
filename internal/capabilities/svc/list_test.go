package svc

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestSvcList_ExtraArg(t *testing.T) {
	_, err := SvcList(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "svc_list") {
		t.Errorf("error %q missing 'svc_list' prefix", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestSvcList_ReturnsList(t *testing.T) {
	v, err := SvcList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("SvcList: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least one service entry")
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}

func TestSvcList_RawFields(t *testing.T) {
	// 减薄契约（签名即契约）：svc_list 只返回纯 SCM 字段——
	// 键集合精确锁定，富化字段（fileInfo/@sha1/description/loadOrder）结构性不存在。
	v, err := SvcList(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("SvcList: %v", err)
	}
	lst := v.(*starlark.List)
	if lst.Len() == 0 {
		t.Skip("no services to inspect")
	}
	d, ok := lst.Index(0).(*starlark.Dict)
	if !ok {
		t.Fatalf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
	want := []string{"serviceName", "displayName", "state", "pid", "startType",
		"serviceType", "imagePath", "userName"}
	var got []string
	for _, k := range d.Keys() {
		got = append(got, string(k.(starlark.String)))
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("entry[0] keys = %v, want %v（纯 SCM 字段，无 fileInfo/@sha1/description/loadOrder）",
			got, want)
	}
}
