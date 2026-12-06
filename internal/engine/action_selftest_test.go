package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// TestActionSelftests runs the product-level self-tests of the public samples
// (samples/action/{software_list,services,startup_items}/tests/selftest.star).
// The template product is covered separately by TestTemplateSelftest.
//
// These .star self-tests use project-root-relative paths (report.session(base="build"),
// fs.remove("build\\...")), so the driver changes CWD to the repo root first
// (restored by t.Cleanup). Otherwise artifacts land under internal/engine/build/ and
// the scripts' cleanup paths miss. Failures are fatal so a false log.assert is
// caught (log.assert false -> RunScript error -> red).
func TestActionSelftests(t *testing.T) {
	root := findProjectRoot(t)

	// go test 的 CWD 是包目录（internal/engine/），自检脚本需在 repo 根运行。
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir to repo root %q: %v", root, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("restore cwd %q: %v", origDir, err)
		}
	})

	cases := []struct {
		name    string
		relPath string
	}{
		{name: "software_list", relPath: filepath.Join("samples", "action", "software_list", "tests", "selftest.star")},
		{name: "services", relPath: filepath.Join("samples", "action", "services", "tests", "selftest.star")},
		{name: "startup_items", relPath: filepath.Join("samples", "action", "startup_items", "tests", "selftest.star")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			script := filepath.Join(root, tc.relPath)
			env, err := NewStarlarkEnv("en")
			if err != nil {
				t.Fatalf("NewStarlarkEnv: %v", err)
			}
			env.libRoot = filepath.Join(root, "starlark")
			if err := env.RunScript(script); err != nil {
				t.Fatalf("run %s selftest: %v", tc.name, err)
			}
		})
	}
}
