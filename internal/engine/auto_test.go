package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestFindPlaybook_FixedNameWins 验证固定名 playbook.tbp 存在时优先（即使有多个 tbp）。
func TestFindPlaybook_FixedNameWins(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"playbook.tbp", "other.tbp"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	got, err := findPlaybook(dir)
	if err != nil {
		t.Fatalf("findPlaybook: %v", err)
	}
	want := filepath.Join(dir, "playbook.tbp")
	if got != want {
		t.Errorf("findPlaybook = %q, want %q", got, want)
	}
}

// TestFindPlaybook_SingleUnique 验证无固定名但恰好一个 tbp 时用之。
func TestFindPlaybook_SingleUnique(t *testing.T) {
	dir := t.TempDir()
	name := "incident-20260731.tbp"
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := findPlaybook(dir)
	if err != nil {
		t.Fatalf("findPlaybook: %v", err)
	}
	want := filepath.Join(dir, name)
	if got != want {
		t.Errorf("findPlaybook = %q, want %q", got, want)
	}
}

// TestFindPlaybook_Ambiguous 验证无固定名且多个 tbp → ErrAmbiguousPlaybook。
func TestFindPlaybook_Ambiguous(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.tbp", "b.tbp"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	_, err := findPlaybook(dir)
	if !errors.Is(err, ErrAmbiguousPlaybook) {
		t.Errorf("findPlaybook error = %v, want ErrAmbiguousPlaybook", err)
	}
}

// TestFindPlaybook_NotFound 验证目录无 tbp → ErrNoPlaybook。
func TestFindPlaybook_NotFound(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := findPlaybook(dir)
	if !errors.Is(err, ErrNoPlaybook) {
		t.Errorf("findPlaybook error = %v, want ErrNoPlaybook", err)
	}
}

// TestFindPlaybook_IgnoresNested 验证只扫描顶层，不递归。
func TestFindPlaybook_IgnoresNested(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "playbooks")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sub, "playbook.tbp"), nil, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := findPlaybook(dir)
	if !errors.Is(err, ErrNoPlaybook) {
		t.Errorf("findPlaybook error = %v, want ErrNoPlaybook (top-level only)", err)
	}
}

// TestHasNoAutoArg 验证 argv 扫描识别 --no-auto。
func TestHasNoAutoArg(t *testing.T) {
	if hasNoAutoArg([]string{"run", "x.tbp"}) {
		t.Error("hasNoAutoArg without --no-auto = true, want false")
	}
	if !hasNoAutoArg([]string{"--no-auto", "run"}) {
		t.Error("hasNoAutoArg with --no-auto = false, want true")
	}
}

// TestShouldAutoMode 验证双击自动模式的判定矩阵。
func TestShouldAutoMode(t *testing.T) {
	cases := []struct {
		name     string
		launched bool
		err      error
		noAuto   bool
		want     bool
	}{
		{"双击启动，无 no-auto", false, nil, false, true},
		{"终端启动（有控制台）", true, nil, false, false},
		{"启动检测失败", false, errors.New("detect failed"), false, false},
		{"双击但传 --no-auto", false, nil, true, false},
		{"终端 + --no-auto", true, nil, true, false},
	}
	for _, c := range cases {
		if got := shouldAutoMode(c.launched, c.err, c.noAuto); got != c.want {
			t.Errorf("%s: shouldAutoMode(%v, %v, %v) = %v, want %v",
				c.name, c.launched, c.err, c.noAuto, got, c.want)
		}
	}
}
