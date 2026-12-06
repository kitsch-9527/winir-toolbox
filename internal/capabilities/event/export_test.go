package event

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestEventExport_MissingOutput(t *testing.T) {
	_, err := EventExport(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'output' param")
	}
	if err != nil && !strings.Contains(err.Error(), "event_export") {
		t.Errorf("error %q missing 'event_export' prefix", err)
	}
}

func TestEventExport_TooManyArgs(t *testing.T) {
	_, err := EventExport(thread(), nil, starlark.Tuple{
		starlark.String("a.evtx"), starlark.String("b.evtx"),
	}, nil)
	if err == nil {
		t.Error("expected error for too many positional args")
	}
}

func TestEventExport_InvalidDaysType(t *testing.T) {
	_, err := EventExport(thread(), nil, starlark.Tuple{starlark.String("x.evtx")},
		[]starlark.Tuple{{starlark.String("days"), starlark.String("7")}})
	if err == nil {
		t.Error("expected error for non-int days")
	}
}

// ── 行为（真实系统导出）────────────────────────────────────────────────────

// TestEventExport_ExportsToFile 导出 System 日志到临时文件，验证返回 dict
// 含 summary/files 且输出文件已创建。环境不可用（非 Windows / 权限不足）时跳过。
func TestEventExport_ExportsToFile(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "system.evtx")
	v, err := EventExport(thread(), nil, starlark.Tuple{starlark.String(outFile)}, []starlark.Tuple{
		{starlark.String("log_type"), starlark.String("System")},
		{starlark.String("days"), starlark.MakeInt(1)},
	})
	if err != nil {
		t.Skipf("event_export unavailable (skipping): %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{"summary", "files"} {
		if _, found, _ := d.Get(starlark.String(key)); !found {
			t.Errorf("dict missing key %q", key)
		}
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Error("expected output file was not created")
	}
}

// TestEventExport_DefaultLogType_System 验证 log/log_type 缺省时导出 System
// （CommandSpec 缺省 log_type=System 语义保留）。
func TestEventExport_DefaultLogType_System(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "default.evtx")
	_, err := EventExport(thread(), nil, starlark.Tuple{starlark.String(outFile)}, nil)
	if err != nil {
		t.Skipf("event_export unavailable (skipping): %v", err)
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Error("expected output file was not created")
	}
}

// TestEventExport_NumericLogParam 验证 log 数字参数（1=System）映射。
func TestEventExport_NumericLogParam(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "num.evtx")
	_, err := EventExport(thread(), nil, starlark.Tuple{starlark.String(outFile)}, []starlark.Tuple{
		{starlark.String("log"), starlark.MakeInt(1)},
	})
	if err != nil {
		t.Skipf("event_export unavailable (skipping): %v", err)
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Error("expected output file was not created")
	}
}

// TestEventExport_ExplicitEmptyLogType 验证显式 log_type="" 保持空（历史接口
// 默认），不走 CommandSpec 的 System 缺省——wcorefx ClassicExportLog 对空频道
// OpenEventLogW("") 报参数错，与 old Collect 的 absent/present-empty 区分一致
// （log_type 缺省才落 System）。
func TestEventExport_ExplicitEmptyLogType(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "empty_type.evtx")
	_, err := EventExport(thread(), nil, starlark.Tuple{starlark.String(outFile)}, []starlark.Tuple{
		{starlark.String("log_type"), starlark.String("")},
	})
	if err == nil {
		t.Error("expected error for empty log_type (OpenEventLogW(\"\") invalid)")
	}
	if err != nil && !strings.Contains(err.Error(), "event_export") {
		t.Errorf("error %q missing 'event_export' prefix", err)
	}
}
