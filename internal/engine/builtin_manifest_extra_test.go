package engine

import (
	"os"
	"path/filepath"
	"testing"

	"go.starlark.net/starlark"
)

// TestFinalizeManifestBuiltin_Errors 覆盖 finalize_manifest 的 wrapper 错误分支：
// 缺 output_dir / 未初始化 manifest 都必须报错，而不是静默 no-op。
func TestFinalizeManifestBuiltin_Errors(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	thread := &starlark.Thread{Name: "finalize-test"}

	t.Run("missing_output_dir", func(t *testing.T) {
		if _, err := env.starlarkFinalize(thread, nil, nil, nil); err == nil {
			t.Fatal("finalize_manifest without output_dir should fail")
		}
	})

	t.Run("nil_manifest", func(t *testing.T) {
		env.manifest = nil
		_, err := env.starlarkFinalize(thread, nil,
			starlark.Tuple{starlark.String(t.TempDir())}, nil)
		if err == nil {
			t.Fatal("finalize_manifest with nil manifest should fail")
		}
	})
}

// TestFinalizeManifestBuiltin_Finalizes 覆盖 wrapper 成功路径：manifest.json + zip。
func TestFinalizeManifestBuiltin_Finalizes(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.csv"), []byte("a,b\n1,2"), 0644); err != nil {
		t.Fatal(err)
	}
	env.manifest = NewRunManifest()
	env.manifest.AddOutput(filepath.Join(dir, "a.csv"), "csv", 8)

	if _, err := env.starlarkFinalize(&starlark.Thread{Name: "finalize-test"}, nil,
		starlark.Tuple{starlark.String(dir)}, nil); err != nil {
		t.Fatalf("finalize_manifest: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		t.Fatalf("manifest.json missing: %v", err)
	}
	if _, err := os.Stat(dir + ".zip"); err != nil {
		t.Fatalf("zip missing: %v", err)
	}
}
