package log

import (
	"fmt"
	"sync"
	"testing"
)

type testLogger struct {
	mu     sync.Mutex
	buffer []string
}

func (l *testLogger) Debug(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buffer = append(l.buffer, "DEBUG: "+fmt.Sprintf(format, args...))
}
func (l *testLogger) Info(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buffer = append(l.buffer, "INFO: "+fmt.Sprintf(format, args...))
}
func (l *testLogger) Error(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buffer = append(l.buffer, "ERROR: "+fmt.Sprintf(format, args...))
}

func TestLogger(t *testing.T) {
	tl := &testLogger{}
	SetLogger(tl)

	Info("hello %s", "world")
	if len(tl.buffer) != 1 || tl.buffer[0] != "INFO: hello world" {
		t.Errorf("unexpected log: %v", tl.buffer)
	}

	Debug("debug %d", 42)
	if len(tl.buffer) != 2 || tl.buffer[1] != "DEBUG: debug 42" {
		t.Errorf("unexpected log: %v", tl.buffer)
	}

	Error("error: %v", fmt.Errorf("test err"))
	if len(tl.buffer) != 3 || tl.buffer[2] != "ERROR: error: test err" {
		t.Errorf("unexpected log: %v", tl.buffer)
	}
}

func TestLogger_NilLogger(t *testing.T) {
	SetLogger(nil)
	// Should not panic
	Info("test")
	Debug("test")
	Error("test")
}
