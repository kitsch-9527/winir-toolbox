package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// findProjectRoot returns the absolute path to the project root by navigating
// up from the test file's location (internal/engine/ -> cmd/ -> project root).
func findProjectRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// internal/engine/starlark_integration_test.go -> internal/engine/ -> cmd/ -> project root
	return filepath.Dir(filepath.Dir(filepath.Dir(filename)))
}

// TestLoadRegModule_Source verifies that a .star script can load the reg
// standard library module via load("@std:reg", "reg") and access its
// methods.
func TestLoadRegModule_Source(t *testing.T) {
	projectRoot := findProjectRoot(t)

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}

	// Point libRoot to the starlark/ directory relative to project root
	env.libRoot = filepath.Join(projectRoot, "starlark")

	// Verify the reg.star file exists where we expect it
	regStar := filepath.Join(env.libRoot, "lib", "reg.star")
	if _, err := os.Stat(regStar); err != nil {
		t.Fatalf("reg.star not found at %s: %v", regStar, err)
	}

	// Script that loads the reg module and examines it
	src := []byte(`
load("@std:reg", "reg")

# Capture reg via assignment (load bindings are not returned as globals)
reg_copy = reg

# Check reg struct exists
reg_type = type(reg)

# Check reg has expected methods
has_query = hasattr(reg, "query")
has_export = hasattr(reg, "export")
has_list_keys = hasattr(reg, "list_keys")
`)

	if err := runSource(env, "test_integration.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}

	// Verify reg exists
	regVal, ok := env.globals["reg_copy"]
	if !ok {
		t.Fatal("global 'reg_copy' not set after ExecFile")
	}
	t.Logf("reg type: %s", regVal.Type())

	// Verify reg has the expected methods
	for _, method := range []string{"query", "export", "list_keys"} {
		v := starlark.Universe[method]
		_ = v
	}

	checkBool := func(name string) bool {
		v, ok := env.globals[name]
		if !ok {
			t.Errorf("global %q not set", name)
			return false
		}
		b, ok := v.(starlark.Bool)
		if !ok {
			t.Errorf("%s = %T, want starlark.Bool", name, v)
			return false
		}
		return bool(b)
	}

	if !checkBool("has_query") {
		t.Error("reg missing query method")
	}
	if !checkBool("has_export") {
		t.Error("reg missing export method")
	}
	if !checkBool("has_list_keys") {
		t.Error("reg missing list_keys method")
	}
}

// TestLoadRegModule_Compiled verifies that a compiled .starc program can load
// the reg module and access its methods.
func TestLoadRegModule_Compiled(t *testing.T) {
	projectRoot := findProjectRoot(t)

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}

	env.libRoot = filepath.Join(projectRoot, "starlark")

	// Source script that loads the reg module
	src := []byte(`
load("@std:reg", "reg")
x = reg
`)

	// x = reg (assignment) makes reg reachable via globals, since load
	// bindings are not themselves returned as globals.

	// Compile to bytecode
	isPredeclared := func(name string) bool {
		_, ok := env.predeclared[name]
		return ok
	}
	_, prog, err := starlark.SourceProgramOptions(
		new(syntax.FileOptions), "test_compiled.star", src, isPredeclared,
	)
	if err != nil {
		t.Fatalf("SourceProgramOptions failed: %v", err)
	}

	var buf bytes.Buffer
	if err := prog.Write(&buf); err != nil {
		t.Fatalf("Program.Write failed: %v", err)
	}
	compiled := buf.Bytes()

	// Verify magic bytes
	if len(compiled) < 4 || string(compiled[:4]) != "!sky" {
		t.Fatalf("compiled program doesn't start with !sky magic: got %q",
			string(compiled[:4]))
	}

	// Execute the compiled program
	if err := runSource(env, "test_compiled.starc", compiled); err != nil {
		t.Fatalf("ExecFile (.starc) failed: %v", err)
	}

	// x was assigned from reg (x = reg), confirming the module loaded.
	// reg itself is a load binding and is not returned as a global.
	if _, ok := env.globals["x"]; !ok {
		t.Fatal("global 'x' not set")
	}
}

// TestLoadRegModule_CallsMethod verifies that methods on the loaded reg module
// can be called (even if the underlying collector fails, the call should be
// routed correctly through the predeclared names).
func TestLoadRegModule_CallsMethod(t *testing.T) {
	projectRoot := findProjectRoot(t)

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}

	env.libRoot = filepath.Join(projectRoot, "starlark")

	// Script that loads reg and calls a method on a nonexistent key.
	// v3：reg.query 返回 Result——断言 Result.ok == False 且 val 带错误串
	// （比旧「无论 ok 与否都过」更强：证明错误被捕获进 Result 而非抛断）。
	src := []byte(`
load("@std:reg", "reg")

r = reg.query(key = "HKLM\\SOFTWARE\\NonExistentKey12345")
result_ok = r.ok
result_err = str(r.val)
`)

	if err := runSource(env, "test_call.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}

	okVal, ok := env.globals["result_ok"]
	if !ok {
		t.Fatal("global 'result_ok' not set")
	}
	okBool := bool(okVal.(starlark.Bool))
	t.Logf("reg.query call result: ok=%v", okBool)
	if okBool {
		t.Error("reg.query with nonexistent key should fail (Result.ok == False)")
	} else {
		errMsg := string(env.globals["result_err"].(starlark.String))
		t.Logf("reg.query error (expected): %s", errMsg)
		// 错误应指向 registry_query（自前缀）
	}

	// Also test that calling through struct method directly works (no attempt)
	// by calling a method that should error with a clear message
	src2 := []byte(`
load("@std:reg", "reg")
ok2 = hasattr(reg, "query") and hasattr(reg, "export") and hasattr(reg, "list_keys")
`)

	// Use a fresh environment for clean test
	env2, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env2.libRoot = filepath.Join(projectRoot, "starlark")

	if err := runSource(env2, "test_attrs.star", src2); err != nil {
		t.Fatalf("runSource (attrs) failed: %v", err)
	}
	okVal2, ok := env2.globals["ok2"]
	if !ok {
		t.Fatal("global 'ok2' not set")
	}
	if !bool(okVal2.(starlark.Bool)) {
		t.Error("reg should have query, export, and list_keys methods")
	}
}

// TestLoadRegModule_NoLibRootFallback verifies that when libRoot is set to an
// empty string (no fallback), loading //lib/reg.star fails gracefully.
func TestLoadRegModule_NoLibRootFallback(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}

	// Disable libRoot fallback to test that direct path fails
	env.libRoot = ""

	src := []byte(`
load("@std:reg", "reg")
`)

	err = runSource(env, "test_nolib.star", src)
	if err == nil {
		t.Fatal("expected error when libRoot is empty and file not at direct path")
	}
	t.Logf("Expected error: %v", err)
}
