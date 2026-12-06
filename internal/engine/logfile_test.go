package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLogfileSelfTest 运行 starlark/tests/logfile.star，然后读回三个日志文件断言内容。
// 行为由 logfile.star 写入 CWD 下 _logfile_selftest/（go test 的 CWD = 包目录 internal/engine）。
func TestLogfileSelfTest(t *testing.T) {
	root := findProjectRoot(t)
	script := filepath.Join(root, "starlark", "tests", "logfile.star")
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatalf("read logfile.star: %v", err)
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(root, "starlark")
	if err := runSource(env, "tests/logfile.star", data); err != nil {
		t.Fatalf("run logfile.star: %v", err)
	}

	// logfile.star 写相对 CWD 的 _logfile_selftest/；go test 的 CWD 是包目录
	// （internal/engine），不是仓库根——读/删都必须用当前工作目录。
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	dir := filepath.Join(wd, "_logfile_selftest")
	defer os.RemoveAll(dir)
	for _, tc := range []struct{ file, level, marker string }{
		{"extract.log", "manifest", "HR_MANIFEST_LINE"},
		{"info.log", "info", "HR_INFO_LINE"},
		{"error.log", "error", "HR_ERROR_LINE"},
	} {
		p := filepath.Join(dir, tc.file)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("read %s: %v", p, err)
			continue
		}
		s := string(b)
		if !strings.Contains(s, "["+tc.level+"]") {
			t.Errorf("%s: missing level tag [%s]: %q", tc.file, tc.level, s)
		}
		if !strings.Contains(s, tc.marker) {
			t.Errorf("%s: missing marker %q: %q", tc.file, tc.marker, s)
		}
		// 时间戳格式 YYYY/MM/DD HH:MM:SS
		if len(s) < 19 || s[4] != '/' || s[7] != '/' {
			t.Errorf("%s: missing timestamp prefix: %q", tc.file, s)
		}
	}
}
