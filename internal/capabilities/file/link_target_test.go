package file

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// makeLnk 用 WScript.Shell COM 生成指向 target 的真实 .lnk（验证解析器对抗系统产 .lnk）。
// 测试运行在 Windows 上，PowerShell + COM 可用（仓库仅 Windows 目标）。
func makeLnk(t *testing.T, target string) string {
	t.Helper()
	dir := t.TempDir()
	lnk := filepath.Join(dir, "test.lnk")
	ps := fmt.Sprintf(
		"$ws = New-Object -ComObject WScript.Shell; "+
			"$s = $ws.CreateShortcut('%s'); $s.TargetPath = '%s'; $s.Save()",
		lnk, target)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create .lnk fixture: %v: %s", err, out)
	}
	return lnk
}

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestFileLinkTarget_MissingPath(t *testing.T) {
	_, err := FileLinkTarget(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing path")
	}
	if err != nil && !strings.Contains(err.Error(), "file_link_target") {
		t.Errorf("error %q missing 'file_link_target' prefix", err)
	}
}

// ── 行为（真实 .lnk fixture）──────────────────────────────────────────────

func TestFileLinkTarget_ResolvesRealLnk(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target.exe")
	if err := os.WriteFile(target, []byte("MZ fake pe"), 0644); err != nil {
		t.Fatalf("write target: %v", err)
	}
	lnk := makeLnk(t, target)

	v, err := FileLinkTarget(thread(), nil, starlark.Tuple{starlark.String(lnk)}, nil)
	if err != nil {
		t.Fatalf("FileLinkTarget(real lnk): %v", err)
	}
	s, ok := starlark.AsString(v)
	if !ok {
		t.Fatalf("result = %T, want starlark.String", v)
	}
	// Compare file identity, not the path string: the COM shortcut API may
	// return the long path while t.TempDir() can carry an 8.3 short name.
	gotInfo, err := os.Stat(s)
	if err != nil {
		t.Fatalf("stat resolved target %q: %v", s, err)
	}
	wantInfo, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat expected target %q: %v", target, err)
	}
	if !os.SameFile(gotInfo, wantInfo) {
		t.Errorf("resolved target = %q, want the same file as %q", s, target)
	}
}

func TestFileLinkTarget_NotLnk(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "not_a_shortcut.txt")
	if err := os.WriteFile(plain, []byte("hello"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	v, err := FileLinkTarget(thread(), nil, starlark.Tuple{starlark.String(plain)}, nil)
	if err != nil {
		t.Fatalf("FileLinkTarget(not-lnk): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != "" {
		t.Errorf("not-a-lnk result = %v, want empty string", v)
	}
}

func TestFileLinkTarget_MissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.lnk")

	if _, err := FileLinkTarget(thread(), nil, starlark.Tuple{starlark.String(missing)}, nil); err == nil {
		t.Fatal("expected error for missing .lnk file")
	}
}

func TestFileLinkTarget_KeywordPath(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target.exe")
	os.WriteFile(target, []byte("MZ fake pe"), 0644)
	lnk := makeLnk(t, target)

	v, err := FileLinkTarget(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(lnk)},
	})
	if err != nil {
		t.Fatalf("FileLinkTarget(path=...): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s == "" {
		t.Errorf("keyword result = %v, want non-empty target", v)
	}
}
