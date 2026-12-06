package event

import (
	"strings"
	"testing"
	"time"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestEventLogRead_MissingLog(t *testing.T) {
	_, err := EventLogRead(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'log' param")
	}
	if err != nil && !strings.Contains(err.Error(), "eventlog_read") {
		t.Errorf("error %q missing 'eventlog_read' prefix", err)
	}
}

func TestEventLogRead_TooManyArgs(t *testing.T) {
	_, err := EventLogRead(thread(), nil, starlark.Tuple{
		starlark.String("System"), starlark.String("Application"),
	}, nil)
	if err == nil {
		t.Error("expected error for too many positional args")
	}
}

func TestEventLogRead_InvalidDaysType(t *testing.T) {
	_, err := EventLogRead(thread(), nil, starlark.Tuple{starlark.String("System")},
		[]starlark.Tuple{{starlark.String("days"), starlark.String("7")}})
	if err == nil {
		t.Error("expected error for non-int days")
	}
}

// ── 纯单元测试 ────────────────────────────────────────────────────────────

// TestRowFromEvent 纯单元测试：映射 eventXML → eventReadRow。
func TestRowFromEvent(t *testing.T) {
	now := time.Now()
	evt := eventXML{
		Provider:    providerXML{Name: "Microsoft-Windows-Kernel-Power"},
		EventID:     eventIDXML{ID: 41},
		LevelRaw:    2,
		Level:       "Error",
		TimeCreated: timeCreatedXML{SystemTime: now},
		RecordID:    42,
		Computer:    "TESTPC",
		Message:     "The system rebooted\r\nwithout cleanly shutting down.\r\n",
		Execution:   executionXML{ProcessID: 4, ThreadID: 8},
	}

	row := rowFromEvent(evt)
	if row.EventID != 41 {
		t.Errorf("EventID = %d, want 41", row.EventID)
	}
	if row.Provider != "Microsoft-Windows-Kernel-Power" {
		t.Errorf("Provider = %q, want 'Microsoft-Windows-Kernel-Power'", row.Provider)
	}
	if row.Level != "Error" {
		t.Errorf("Level = %q, want 'Error'", row.Level)
	}
	if row.RecordID != 42 {
		t.Errorf("RecordID = %d, want 42", row.RecordID)
	}
	if row.Computer != "TESTPC" {
		t.Errorf("Computer = %q, want 'TESTPC'", row.Computer)
	}
	if row.ProcessID != 4 {
		t.Errorf("ProcessID = %d, want 4", row.ProcessID)
	}
	if row.ThreadID != 8 {
		t.Errorf("ThreadID = %d, want 8", row.ThreadID)
	}
	if row.TimeCreated == "" {
		t.Error("TimeCreated should be non-empty")
	}
	// CRLF → LF 且去尾部换行
	if strings.Contains(row.Message, "\r\n") {
		t.Errorf("Message should have CRLF normalized to LF, got %q", row.Message)
	}
	if strings.HasSuffix(row.Message, "\n") {
		t.Errorf("Message should have trailing newline trimmed, got %q", row.Message)
	}
	if !strings.Contains(row.Message, "\n") {
		t.Errorf("Message should keep inner newlines, got %q", row.Message)
	}
}

func TestRowFromEvent_LevelFallback(t *testing.T) {
	// RenderingInfo 缺失（Level=""）时回退 LevelRaw 的标准级别名。
	evt := eventXML{LevelRaw: 3}
	row := rowFromEvent(evt)
	if row.Level != "Warning" {
		t.Errorf("Level = %q, want 'Warning' (fallback from LevelRaw=3)", row.Level)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

// TestEventLogRead_ReadSystemLog 读 System 日志最近几天（days 缺省 7）；
// 环境不可用（非 Windows / wevtapi 缺失 / 权限不足 / 日志为空）时跳过。
func TestEventLogRead_ReadSystemLog(t *testing.T) {
	v, err := EventLogRead(thread(), nil, starlark.Tuple{starlark.String("System")}, nil)
	if err != nil {
		t.Skipf("eventlog_read unavailable (skipping live log test): %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Skip("no events in System log last day")
	}
	for i := 0; i < lst.Len(); i++ {
		d, ok := lst.Index(i).(*starlark.Dict)
		if !ok {
			t.Fatalf("row %d type = %T, want *starlark.Dict", i, lst.Index(i))
		}
		for _, key := range []string{"event_id", "time_created", "provider", "level", "message"} {
			if _, found, _ := d.Get(starlark.String(key)); !found {
				t.Errorf("row %d missing key %q", i, key)
			}
		}
	}
}

// TestEventLogRead_SerializesToListOfDicts 验证 eventlog_read 经 MarshalValue
// 序列化为 starlark list[dict]，且 json-tag 键与 schema 对齐。
func TestEventLogRead_SerializesToListOfDicts(t *testing.T) {
	v, err := EventLogRead(thread(), nil, starlark.Tuple{starlark.String("System")},
		[]starlark.Tuple{{starlark.String("days"), starlark.MakeInt(1)}})
	if err != nil {
		t.Skipf("eventlog_read unavailable (skipping serialization test): %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Skip("no events in System log last day")
	}
	elem := lst.Index(0)
	d, ok := elem.(*starlark.Dict)
	if !ok {
		t.Fatalf("list elem type = %T, want *starlark.Dict", elem)
	}
	for _, key := range []string{"event_id", "time_created", "provider", "level", "message"} {
		if _, found, err := d.Get(starlark.String(key)); err != nil || !found {
			t.Errorf("dict missing json-tag key %q", key)
		}
	}
}
