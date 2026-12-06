package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// compileToStarc 用全真谓词编译源码 → .starc 字节码（测试内造交付物）。
func compileToStarc(t *testing.T, src string) []byte {
	t.Helper()
	_, prog, err := starlark.SourceProgramOptions(
		new(syntax.FileOptions), "test.star", []byte(src),
		func(name string) bool { return true },
	)
	if err != nil {
		t.Fatalf("compile source: %v", err)
	}
	var buf bytes.Buffer
	if err := prog.Write(&buf); err != nil {
		t.Fatalf("prog.Write: %v", err)
	}
	return buf.Bytes()
}

func TestModuleLoader_LoadProjectSource(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.star"), []byte(`result = 42`), 0644); err != nil {
		t.Fatal(err)
	}
	project := NewDiskProvider(root)
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), project, starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)
	thread := &starlark.Thread{Name: "test"}

	globals, err := ml.Load(thread, "//main.star")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	v, ok := globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	n, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("result = %T, want starlark.Int", v)
	}
	if got, _ := n.Int64(); got != 42 {
		t.Errorf("result = %d, want 42", got)
	}
}

func TestModuleLoader_StdlibFullPredeclared(t *testing.T) {
	stdRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdRoot, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdRoot, "lib", "reg.star"), []byte(`x = secret_builtin()`), 0644); err != nil {
		t.Fatal(err)
	}

	secret := starlark.NewBuiltin("secret_builtin", func(t *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		return starlark.MakeInt(42), nil
	})
	ml := NewModuleLoader(
		NewDiskProvider(stdRoot), NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()),
		starlark.StringDict{"secret_builtin": secret}, starlark.StringDict{}, starlark.StringDict{}, 0,
	)

	globals, err := ml.Load(&starlark.Thread{Name: "test"}, "@std:reg")
	if err != nil {
		t.Fatalf("Load(@std:reg) failed: %v", err)
	}
	if v := globals["x"]; v == nil || v.String() != "42" {
		t.Errorf("x = %v, want 42", v)
	}
}

func TestModuleLoader_ProjectRestrictedPredeclared(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.star"), []byte(`x = secret_builtin()`), 0644); err != nil {
		t.Fatal(err)
	}

	secret := starlark.NewBuiltin("secret_builtin", func(t *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		return starlark.MakeInt(42), nil
	})
	ml := NewModuleLoader(
		NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root),
		starlark.StringDict{"secret_builtin": secret}, starlark.StringDict{}, starlark.StringDict{}, 0,
	)

	if _, err := ml.Load(&starlark.Thread{Name: "test"}, "//main.star"); err == nil {
		t.Fatal("expected error (project module must not see full predeclared), got nil")
	}
}

func TestModuleLoader_StdFlatToolsFallback(t *testing.T) {
	stdRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdRoot, "tools"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdRoot, "tools", "out.star"), []byte(`kind = "action"`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(stdRoot), NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)

	globals, err := ml.Load(&starlark.Thread{Name: "test"}, "@std:out")
	if err != nil {
		t.Fatalf("Load(@std:out) failed: %v", err)
	}
	if v := globals["kind"]; v == nil || v.String() != `"action"` {
		t.Errorf("kind = %v, want \"action\"", v)
	}
}

func TestModuleLoader_Cache(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.star"), []byte(`x = mark()`), 0644); err != nil {
		t.Fatal(err)
	}
	calls := 0
	mark := starlark.NewBuiltin("mark", func(t *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		calls++
		return starlark.None, nil
	})
	ml := NewModuleLoader(
		NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root),
		starlark.StringDict{"mark": mark}, starlark.StringDict{}, starlark.StringDict{"mark": mark}, 0,
	)
	thread := &starlark.Thread{Name: "test"}

	g1, err := ml.Load(thread, "//main.star")
	if err != nil {
		t.Fatalf("first Load failed: %v", err)
	}
	g2, err := ml.Load(thread, "//main.star")
	if err != nil {
		t.Fatalf("second Load failed: %v", err)
	}
	if reflect.ValueOf(g1).Pointer() != reflect.ValueOf(g2).Pointer() {
		t.Error("expected same globals dict (cached), got distinct maps")
	}
	if calls != 1 {
		t.Errorf("module executed %d times, want 1", calls)
	}
}

func TestModuleLoader_Cycle(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.star"), []byte(`load("//b.star", "b_val")`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.star"), []byte(`load("//a.star", "a_val")`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)
	thread := &starlark.Thread{Name: "test"}
	ml.Attach(thread)

	_, err := ml.Load(thread, "//a.star")
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
	if !strings.Contains(err.Error(), "cycle in load graph") {
		t.Errorf("error = %v, want cycle mention", err)
	}
}

func TestModuleLoader_RelativeLoadFromRoot(t *testing.T) {
	// 回归：仓库根模块（currentPath="main.star"）的相对导入 importerDir 不得为 "."
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.star"), []byte(`load(":sib.star", "s")
result = s`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sib.star"), []byte(`s = 7`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)
	thread := &starlark.Thread{Name: "test"}
	ml.Attach(thread)

	globals, err := ml.Load(thread, "//main.star")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if v := globals["result"]; v == nil || v.String() != "7" {
		t.Errorf("result = %v, want 7", v)
	}
}

func TestModuleLoader_RelativeLoad(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "helpers"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "helpers", "sibling.star"), []byte(`sib = 99`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "helpers", "main.star"), []byte(`load(":sibling.star", "sib")
result = sib`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)
	thread := &starlark.Thread{Name: "test"}
	ml.Attach(thread)

	globals, err := ml.Load(thread, "//helpers/main.star")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if v := globals["result"]; v == nil || v.String() != "99" {
		t.Errorf("result = %v, want 99", v)
	}
}

func TestModuleLoader_NotFound(t *testing.T) {
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)
	if _, err := ml.Load(&starlark.Thread{Name: "test"}, "//missing.star"); err == nil {
		t.Fatal("expected error for missing module, got nil")
	}
}

func TestModuleLoader_StepLimit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "loop.star"), []byte(`
i = 0
while i < 1000000:
    i = i + 1
`), 0644); err != nil {
		t.Fatal(err)
	}
	// 1M 上限下 1M 次循环必然超限
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 1000)
	if _, err := ml.Load(&starlark.Thread{Name: "test"}, "//loop.star"); err == nil {
		t.Fatal("expected step limit error, got nil")
	}
}

func TestModuleLoader_LoadStarc(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.starc"), compileToStarc(t, `result = 42`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)

	globals, err := ml.Load(&starlark.Thread{Name: "test"}, "//main.star")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if v := globals["result"]; v == nil || v.String() != "42" {
		t.Errorf("result = %v, want 42", v)
	}
}

func TestModuleLoader_CorruptStarc(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.starc"), []byte("!sky-garbage"), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)

	if _, err := ml.Load(&starlark.Thread{Name: "test"}, "//main.star"); err == nil {
		t.Fatal("expected decode error for corrupt .starc, got nil")
	}
}

func TestModuleLoader_StarcMissingPredeclared(t *testing.T) {
	// 版本契约自然失败：.starc 编译时把 secret_builtin 当 predeclared，
	// 运行时 dict 缺失 → Init 报错（危险方向被天然拦截）。
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.starc"), compileToStarc(t, `x = secret_builtin()`), 0644); err != nil {
		t.Fatal(err)
	}
	ml := NewModuleLoader(NewDiskProvider(t.TempDir()), NewDiskProvider(t.TempDir()), NewDiskProvider(root), starlark.StringDict{}, starlark.StringDict{}, starlark.StringDict{}, 0)

	if _, err := ml.Load(&starlark.Thread{Name: "test"}, "//main.star"); err == nil {
		t.Fatal("expected error for missing predeclared builtin, got nil")
	}
}
