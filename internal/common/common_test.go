package common

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const timeFormat = "2006-01-02 15:04:05"

func TestCurrentTimeFmt(t *testing.T) {
	result := CurrentTimeFmt()
	if len(result) != 19 {
		t.Errorf("expected length 19, got %d: %s", len(result), result)
	}
	_, err := time.Parse(timeFormat, result)
	if err != nil {
		t.Errorf("result should be parseable: %v", err)
	}
}

func TestTsToTimeStr(t *testing.T) {
	tests := []struct {
		name     string
		ts       int64
		wantYear int
	}{
		{"epoch zero", 0, 1970},
		{"positive timestamp", 1700000000000000000, 2023},
		{"negative (before epoch)", -1000000000000000000, 1938},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TsToTimeStr(tt.ts)
			parsed, err := time.Parse(timeFormat, got)
			if err != nil {
				t.Fatalf("TsToTimeStr(%d) = %q, not parseable: %v", tt.ts, got, err)
			}
			if parsed.Year() != tt.wantYear {
				t.Errorf("TsToTimeStr(%d) year = %d, want %d", tt.ts, parsed.Year(), tt.wantYear)
			}
		})
	}
}

func TestFormatBytesSize(t *testing.T) {
	tests := []struct {
		name string
		size int64
		want string
	}{
		{"zero", 0, "0 B"},
		{"just bytes", 512, "512 B"},
		{"one KB boundary", 1024, "1.00 KB"},
		{"KB with decimal", 1536, "1.50 KB"},
		{"one MB boundary", 1048576, "1.00 MB"},
		{"MB with decimal", 1572864, "1.50 MB"},
		{"one GB boundary", 1073741824, "1.00 GB"},
		{"large GB", 3221225472, "3.00 GB"},
		{"negative size", -1024, "-1024 B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatBytesSize(tt.size); got != tt.want {
				t.Errorf("FormatBytesSize(%d) = %q, want %q", tt.size, got, tt.want)
			}
		})
	}
}

func TestFormatBytesSize_EdgeCases(t *testing.T) {
	got := FormatBytesSize(9223372036854775807)
	if !strings.HasSuffix(got, "GB") {
		t.Errorf("expected GB suffix for large value, got %q", got)
	}
	// Verify non-boundary values work
	if got := FormatBytesSize(1023); got != "1023 B" {
		t.Errorf("expected 1023 B, got %q", got)
	}
	if got := FormatBytesSize(1025); got != "1.00 KB" {
		t.Errorf("expected 1.00 KB, got %q", got)
	}
}

func TestNewErrorf(t *testing.T) {
	err := NewErrorf("code %d: %s", 404, "not found")
	if err == nil {
		t.Fatal("expected non-nil error")
	}
	if err.Error() != "code 404: not found" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	err2 := NewErrorf("wrapped: %w", err)
	if err2 == nil {
		t.Fatal("expected non-nil error")
	}
	if !errors.Is(err2, err) {
		t.Error("NewErrorf with %%w should support errors.Is")
	}
}

func TestNewError(t *testing.T) {
	err := NewError("hello", " ", "world")
	if err == nil {
		t.Fatal("expected non-nil error")
	}
	if err.Error() != "hello world" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	err2 := NewError("single")
	if err2.Error() != "single" {
		t.Errorf("unexpected message: %s", err2.Error())
	}
	err3 := NewError()
	if err3.Error() != "" {
		t.Errorf("expected empty, got %s", err3.Error())
	}
}

func TestCallerActionName(t *testing.T) {
	name := CallerActionName()
	if name == "" {
		t.Error("CallerActionName() returned empty string")
	}
	if name == "unknown" {
		t.Error("CallerActionName() returned 'unknown' — stack depth may be wrong for direct call")
	}
}

// ── Logger pass-through tests ─────────────────────────────────────

func TestLog_NoPanic(t *testing.T) {
	Log("simple test msg")
	LogF("simple test msg")
	ErrLog("simple test msg")
	ErrLogF("simple test msg")
}

func TestLog_WithMultipleArgs(t *testing.T) {
	Log("multiple", "args", "here")
	ErrLog("multiple", "args", "here")
}

func TestLogF_WithArgs(t *testing.T) {
	LogF("format test %d %s", 1, "v")
	ErrLogF("format test %d %s", 1, "v")
}
