package system

import (
	"strings"
	"testing"
	"time"
)

// TestWMIQuery_Timeout verifies that a hung WMI query returns an error
// after the timeout instead of blocking forever (无人监督现场：WMI 僵死不卡死采集).
func TestWMIQuery_Timeout(t *testing.T) {
	start := time.Now()
	rows, err := wmiQueryWithTimeout("SELECT * FROM Win32_Test", 200*time.Millisecond, func(wql string) ([]map[string]interface{}, error) {
		// Simulate a hung WMI query: block until test would time out.
		time.Sleep(5 * time.Second)
		return []map[string]interface{}{}, nil
	})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatalf("expected timeout error, got nil (rows=%v)", rows)
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error %q should contain 'timed out'", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("wmiQuery should return ~200ms, took %v", elapsed)
	}
}

// TestWMIQuery_Success verifies the wrapper passes through a fast query result.
func TestWMIQuery_Success(t *testing.T) {
	want := []map[string]interface{}{{"Name": "ok"}}
	rows, err := wmiQueryWithTimeout("SELECT * FROM Win32_Test", time.Second, func(wql string) ([]map[string]interface{}, error) {
		return want, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 1 || rows[0]["Name"] != "ok" {
		t.Fatalf("rows = %v, want %v", rows, want)
	}
}

// TestWMIQuery_ErrorPropagates verifies a fast inner error propagates unchanged.
func TestWMIQuery_ErrorPropagates(t *testing.T) {
	_, err := wmiQueryWithTimeout("SELECT", time.Second, func(wql string) ([]map[string]interface{}, error) {
		return nil, &wmiTestError{"boom"}
	})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err = %v, want 'boom'", err)
	}
}

type wmiTestError struct{ msg string }

func (e *wmiTestError) Error() string { return e.msg }
