package command

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestCommandRun_MissingCmd(t *testing.T) {
	_, err := CommandRun(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing cmd parameter")
	}
	if err != nil && !strings.Contains(err.Error(), "command_run") {
		t.Errorf("error %q missing 'command_run' prefix", err)
	}
}

// ── 行为（真实命令执行）────────────────────────────────────────────────────

func TestCommandRun_Echo(t *testing.T) {
	v, err := CommandRun(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("cmd"), starlark.String("echo hello")},
	})
	if err != nil {
		t.Fatalf("CommandRun: %v", err)
	}
	b, ok := v.(starlark.Bytes)
	if !ok {
		t.Fatalf("result = %T, want bytes（command_run 返回原始字节）", v)
	}
	data := string(b)
	if data != "hello\r\n" && data != "hello\n" {
		t.Errorf("data = %q, want 'hello' (with newline)", data)
	}
}

func TestCommandRun_WithArgs(t *testing.T) {
	v, err := CommandRun(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("cmd"), starlark.String("echo")},
		{starlark.String("args"), starlark.NewList([]starlark.Value{
			starlark.String("hello"), starlark.String("world"),
		})},
	})
	if err != nil {
		t.Fatalf("CommandRun: %v", err)
	}
	bb, _ := v.(starlark.Bytes)
	data := string(bb)
	if data != "hello world\r\n" && data != "hello world\n" {
		t.Errorf("data = %q, want 'hello world'", data)
	}
}

func TestCommandRun_Error(t *testing.T) {
	_, err := CommandRun(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("cmd"), starlark.String("cmd.exe /c exit 1")},
	})
	if err == nil {
		t.Fatal("expected error for non-zero exit code")
	}
	if err != nil && !strings.Contains(err.Error(), "command_run") {
		t.Errorf("error %q missing 'command_run' prefix", err)
	}
}
