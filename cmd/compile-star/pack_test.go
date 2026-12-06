package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/engine"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// setupPackFixtures 造一个临时工程 + 标准库树。
func setupPackFixtures(t *testing.T) (entryPath, stdlibRoot string) {
	t.Helper()
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`load(":helper.star", "h")
result = h()`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "helper.star"), []byte(`def h():
    return 42`), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte(`x = 1`), 0644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(proj, "main.star"), stdlib
}

func TestPack_Basic(t *testing.T) {
	entry, stdlib := setupPackFixtures(t)

	data, err := pack(entry, stdlib, false, nil)
	if err != nil {
		t.Fatalf("pack failed: %v", err)
	}
	b, encrypted, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if encrypted {
		t.Error("plaintext pack should not be encrypted")
	}
	if b.Entry != "//main.star" {
		t.Errorf("Entry = %q, want //main.star", b.Entry)
	}
	if _, ok := b.Files["//main.star"]; !ok {
		t.Error("entry missing from Files")
	}
	if _, ok := b.Files["//helper.star"]; !ok {
		t.Error("helper missing from Files")
	}
	if _, ok := b.Stdlib["@std//lib/reg.star"]; !ok {
		t.Error("stdlib missing from Stdlib")
	}
}

func TestPack_UserModuleBareBuiltinRejected(t *testing.T) {
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`x = out_csv`), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte(`x = 1`), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := pack(filepath.Join(proj, "main.star"), stdlib, false, nil); err == nil {
		t.Fatal("expected pack error for bare action builtin in user module, got nil")
	}
}

func TestPack_StdlibUsesCollectorBuiltin(t *testing.T) {
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`x = 1`), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	// 标准库模块引用真实采集器 builtin（全量谓词必须含 registry_query）
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte(`q = registry_query`), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := pack(filepath.Join(proj, "main.star"), stdlib, false, nil)
	if err != nil {
		t.Fatalf("pack failed (stdlib must see full predeclared): %v", err)
	}
	if !strings.HasPrefix(string(data), "TBP2") {
		t.Fatal("pack output missing TBP2 magic")
	}
}

func TestPack_LoadRoundTrip(t *testing.T) {
	// 入口同时加载用户模块（helper）与标准库（@std:reg），
	// 回环验证 pack 产出的键约定与执行器 provider/loader 的查找约定一致。
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`load(":helper.star", "h")
load("@std:reg", "reg")
result = h() + reg.x`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "helper.star"), []byte(`def h():
    return 40`), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte(`reg = struct(x = 2)`), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := pack(filepath.Join(proj, "main.star"), stdlib, false, nil)
	if err != nil {
		t.Fatalf("pack failed: %v", err)
	}
	b, encrypted, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if encrypted {
		t.Fatal("unexpected encrypted bundle")
	}

	// 回环：pack 产物直接喂进执行器——编译/执行两半在同一接缝相遇。
	// RunTBP 成功即证明 pack 产出的键（Files/Stdlib）能被执行器正确查找。
	env, err := engine.NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("RunTBP(pack bundle) failed: %v", err)
	}
}

func TestPack_Encrypt(t *testing.T) {
	entry, stdlib := setupPackFixtures(t)
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	data, err := pack(entry, stdlib, true, key)
	if err != nil {
		t.Fatalf("pack encrypt failed: %v", err)
	}
	if !strings.HasPrefix(string(data), "TBP2E") {
		t.Fatalf("data = %q, want TBP2E magic", data)
	}
	b, err := starlarkrt.DecryptTBP(data, key)
	if err != nil {
		t.Fatalf("DecryptTBP: %v", err)
	}
	if b.Entry != "//main.star" {
		t.Errorf("Entry = %q, want //main.star", b.Entry)
	}
}

func TestPack_CrossDirLoadViaProjectRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, starlarkrt.ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	apps := filepath.Join(root, "apps")
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(apps, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(apps, "main.star"),
		[]byte("load(\"//lib/helper.star\", \"h\")\nresult = h()"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "helper.star"),
		[]byte("def h():\n    return 42"), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte("x = 1"), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := pack(filepath.Join(apps, "main.star"), stdlib, false, nil)
	if err != nil {
		t.Fatalf("pack failed: %v", err)
	}
	b, encrypted, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if encrypted {
		t.Fatal("unexpected encrypted bundle")
	}
	if b.Entry != "//apps/main.star" {
		t.Errorf("Entry = %q, want //apps/main.star", b.Entry)
	}
	if _, ok := b.Files["//apps/main.star"]; !ok {
		t.Error("entry missing from Files")
	}
	if _, ok := b.Files["//lib/helper.star"]; !ok {
		t.Error("cross-dir helper missing from Files")
	}

	// 回环：跨目录 bundle 直接喂进执行器——RunTBP 成功 + result 正确，
	// 证明 pack 产出的跨目录键（//lib/helper.star）能被执行器正确解析执行。
	env, err := engine.NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("RunTBP(cross-dir bundle) failed: %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "42" {
		t.Errorf("result = %v, want 42", v)
	}
}
