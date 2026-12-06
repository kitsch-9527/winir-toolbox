package engine

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// TestOutTableBuiltin_WritesAlignedTable 覆盖 out_table wrapper（此前只有
// serializeTable 纯函数测试）：list[dict] → stdout 表头 + 行。
func TestOutTableBuiltin_WritesAlignedTable(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}

	row := starlark.NewDict(2)
	if err := row.SetKey(starlark.String("name"), starlark.String("svchost")); err != nil {
		t.Fatal(err)
	}
	if err := row.SetKey(starlark.String("pid"), starlark.String("1234")); err != nil {
		t.Fatal(err)
	}
	data := starlark.NewList([]starlark.Value{row})

	out := captureStdout(t, func() error {
		_, err := env.starlarkOutTable(&starlark.Thread{Name: "out-table-test"}, nil,
			starlark.Tuple{data}, nil)
		return err
	})
	for _, want := range []string{"name", "pid", "svchost", "1234"} {
		if !strings.Contains(out, want) {
			t.Fatalf("out_table output %q missing %q", out, want)
		}
	}
}

// TestOutTableBuiltin_RejectsMissingData 覆盖参数错误分支。
func TestOutTableBuiltin_RejectsMissingData(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if _, err := env.starlarkOutTable(&starlark.Thread{Name: "out-table-test"}, nil, nil, nil); err == nil {
		t.Fatal("out_table without data should fail")
	}
}
