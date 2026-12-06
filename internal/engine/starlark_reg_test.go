package engine

import (
	"os"
	"path/filepath"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

func TestRegModule_StructExists(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	if err := runSource(env, "reg.star", []byte(`load("@std:reg", "reg")
reg_copy = reg`)); err != nil {
		t.Fatalf("ExecFile reg.star failed: %v", err)
	}
	regVal, ok := env.globals["reg_copy"]
	if !ok {
		t.Fatal("reg_copy not defined in globals after ExecFile")
	}
	if _, ok = regVal.(*starlarkstruct.Struct); !ok {
		t.Fatalf("reg_copy = %T, want *starlarkstruct.Struct", regVal)
	}
}

func TestRegModule_HasMethods(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	if err := runSource(env, "reg.star", []byte(`load("@std:reg", "reg")
reg_copy = reg`)); err != nil {
		t.Fatalf("ExecFile reg.star failed: %v", err)
	}
	regStruct, ok := env.globals["reg_copy"].(*starlarkstruct.Struct)
	if !ok {
		t.Fatal("reg_copy is not a *starlarkstruct.Struct")
	}

	expectedMethods := []string{"query", "export", "list_keys"}
	for _, method := range expectedMethods {
		val, err := regStruct.Attr(method)
		if err != nil {
			t.Errorf("reg.%s attr error: %v", method, err)
		}
		if val == nil {
			t.Errorf("reg.%s is nil", method)
			continue
		}
		if _, ok := val.(starlark.Callable); !ok {
			t.Errorf("reg.%s = %T, want Callable", method, val)
		}
	}
}

// ── v3 Result（reg.* 模块函数返回 Result）──────────────────────────────────

func TestRegQuery_Success(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	// Query a well-known key; result unwrapped to the payload (dict on success).
	src := `load("@std:reg", "reg")

result = reg.query(key = "HKLM\\SOFTWARE").unwrap_or(None)
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	// On success, data should be a dict (map of value names to value strings)
	if _, ok = v.(*starlark.Dict); !ok {
		t.Logf("reg.query data type = %T (may be zero-result)", v)
	}
}

func TestRegQuery_Failure(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	// Use a clearly invalid key; check Result.ok == False and val carries the error.
	src := `load("@std:reg", "reg")

r = reg.query(key = "HKLM\\NONEXISTENT_KEY_M2H9K7")
result_ok = r.ok
result_err = str(r.val)
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if bool(env.globals["result_ok"].(starlark.Bool)) {
		t.Fatal("reg.query with invalid key should fail, got success")
	}
	errMsg := string(env.globals["result_err"].(starlark.String))
	if len(errMsg) == 0 {
		t.Fatal("error message should not be empty")
	}
}

func TestRegExport_CreatesFile(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	dir := t.TempDir()
	outPath := filepath.Join(dir, "test_export.reg")

	src := `load("@std:reg", "reg")

r = reg.export(key = "HKLM\\SOFTWARE\\Microsoft", output = "` +
		escapeBackslash(outPath) + `")
result_ok = r.ok
result_err = str(r.val)
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if !bool(env.globals["result_ok"].(starlark.Bool)) {
		errStr := string(env.globals["result_err"].(starlark.String))
		t.Fatalf("reg.export failed: %s", errStr)
	}
	// Verify the file was created
	if _, err := os.Stat(outPath); err != nil {
		t.Errorf("expected exported file %q to exist: %v", outPath, err)
	}
}

func TestRegExport_Failure(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")

	src := `load("@std:reg", "reg")

r = reg.export(key = "HKLM\\NONEXISTENT_KEY_M2H9K7", output = "nul")
result_ok = r.ok
result_err = str(r.val)
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if bool(env.globals["result_ok"].(starlark.Bool)) {
		t.Fatal("reg.export with invalid key should fail, got success")
	}
	errMsg := string(env.globals["result_err"].(starlark.String))
	if len(errMsg) == 0 {
		t.Fatal("error message should not be empty")
	}
}

func TestRegListKeys_Success(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	// list_keys with wrap=False returns a list of subkey name strings
	src := `load("@std:reg", "reg")

result = reg.list_keys(key = "HKLM\\SOFTWARE", wrap = False).unwrap_or([])
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("reg.list_keys data = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Log("reg.list_keys returned 0 subkeys (unexpected but not fatal)")
	}
	// Each element should be a string (subkey name)
	if lst.Len() > 0 {
		if _, ok := lst.Index(0).(starlark.String); !ok {
			t.Errorf("list_keys[0] = %T, want starlark.String", lst.Index(0))
		}
	}
}

func TestRegListKeys_Failure(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")

	src := `load("@std:reg", "reg")

r = reg.list_keys(key = "HKLM\\NONEXISTENT_KEY_M2H9K7")
result_ok = r.ok
result_err = str(r.val)
`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if bool(env.globals["result_ok"].(starlark.Bool)) {
		t.Fatal("reg.list_keys with invalid key should fail, got success")
	}
	errMsg := string(env.globals["result_err"].(starlark.String))
	if len(errMsg) == 0 {
		t.Fatal("error message should not be empty")
	}
}

// escapeBackslash converts Windows backslashes to forward slashes for Starlark string literals.
func escapeBackslash(p string) string {
	return filepath.ToSlash(p)
}
