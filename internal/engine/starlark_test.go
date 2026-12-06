package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// ── marshalValue ─────────────────────────────────────────────────────────

func TestMarshalValue_Nil(t *testing.T) {
	v := starlarkrt.MarshalValue(nil)
	if v != starlark.None {
		t.Errorf("marshalValue(nil) = %v, want None", v)
	}
}

func TestMarshalValue_String(t *testing.T) {
	v := starlarkrt.MarshalValue("hello")
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("marshalValue(string) = %T, want starlark.String", v)
	}
	if string(s) != "hello" {
		t.Errorf("marshalValue(string) = %q, want %q", string(s), "hello")
	}
}

func TestMarshalValue_Int64(t *testing.T) {
	v := starlarkrt.MarshalValue(int64(42))
	i, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("marshalValue(int64) = %T, want starlark.Int", v)
	}
	n, _ := i.Int64()
	if n != 42 {
		t.Errorf("marshalValue(int64) = %d, want 42", n)
	}
}

func TestMarshalValue_Int(t *testing.T) {
	v := starlarkrt.MarshalValue(99)
	i, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("marshalValue(int) = %T, want starlark.Int", v)
	}
	n, _ := i.Int64()
	if n != 99 {
		t.Errorf("marshalValue(int) = %d, want 99", n)
	}
}

func TestMarshalValue_Bool(t *testing.T) {
	v := starlarkrt.MarshalValue(true)
	b, ok := v.(starlark.Bool)
	if !ok {
		t.Fatalf("marshalValue(bool) = %T, want starlark.Bool", v)
	}
	if bool(b) != true {
		t.Errorf("marshalValue(true) = %v, want true", b)
	}
}

func TestMarshalValue_SliceOfMaps(t *testing.T) {
	data := []map[string]any{
		{"name": "foo", "val": int64(1)},
		{"name": "bar", "val": int64(2)},
	}
	v := starlarkrt.MarshalValue(data)
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("marshalValue(slice) = %T, want *starlark.List", v)
	}
	if lst.Len() != 2 {
		t.Fatalf("list.Len() = %d, want 2", lst.Len())
	}
	row0, ok := lst.Index(0).(*starlark.Dict)
	if !ok {
		t.Fatalf("list[0] = %T, want *starlark.Dict", lst.Index(0))
	}
	nameVal, found, _ := row0.Get(starlark.String("name"))
	if !found {
		t.Fatal("dict missing key 'name'")
	}
	if string(nameVal.(starlark.String)) != "foo" {
		t.Errorf("name = %q, want %q", string(nameVal.(starlark.String)), "foo")
	}
}

func TestMarshalValue_Map(t *testing.T) {
	data := map[string]any{
		"key1": "val1",
		"key2": int64(99),
	}
	v := starlarkrt.MarshalValue(data)
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("marshalValue(map) = %T, want *starlark.Dict", v)
	}
	if d.Len() != 2 {
		t.Fatalf("dict.Len() = %d, want 2", d.Len())
	}
	val, found, _ := d.Get(starlark.String("key1"))
	if !found {
		t.Fatal("key 'key1' not found")
	}
	if string(val.(starlark.String)) != "val1" {
		t.Errorf("key1 = %q, want %q", string(val.(starlark.String)), "val1")
	}
}

func TestMarshalValue_Struct(t *testing.T) {
	type testStruct struct {
		Name string
		Val  int64
	}
	v := starlarkrt.MarshalValue(testStruct{Name: "hello", Val: 42})
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("marshalValue(struct) = %T, want *starlark.Dict", v)
	}
	nameVal, found, _ := d.Get(starlark.String("Name"))
	if !found {
		t.Fatal("dict missing key 'Name'")
	}
	if string(nameVal.(starlark.String)) != "hello" {
		t.Errorf("Name = %q, want %q", string(nameVal.(starlark.String)), "hello")
	}
	valVal, found, _ := d.Get(starlark.String("Val"))
	if !found {
		t.Fatal("dict missing key 'Val'")
	}
	n, _ := valVal.(starlark.Int).Int64()
	if n != 42 {
		t.Errorf("Val = %d, want 42", n)
	}
}

func TestMarshalValue_StructPtr(t *testing.T) {
	type testStruct struct {
		X string
	}
	v := starlarkrt.MarshalValue(&testStruct{X: "ptr"})
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("marshalValue(*struct) = %T, want *starlark.Dict", v)
	}
	xVal, found, _ := d.Get(starlark.String("X"))
	if !found {
		t.Fatal("dict missing key 'X'")
	}
	if string(xVal.(starlark.String)) != "ptr" {
		t.Errorf("X = %q, want %q", string(xVal.(starlark.String)), "ptr")
	}
}

func TestMarshalValue_NilPtr(t *testing.T) {
	type testStruct struct{ X string }
	v := starlarkrt.MarshalValue((*testStruct)(nil))
	if v != starlark.None {
		t.Errorf("marshalValue(nil *struct) = %v, want None", v)
	}
}

func TestMarshalValue_SliceOfStructs(t *testing.T) {
	type row struct {
		K string
		V int
	}
	data := []row{{K: "a", V: 1}, {K: "b", V: 2}}
	v := starlarkrt.MarshalValue(data)
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("marshalValue([]struct) = %T, want *starlark.List", v)
	}
	if lst.Len() != 2 {
		t.Fatalf("list.Len() = %d, want 2", lst.Len())
	}
	row0, ok := lst.Index(0).(*starlark.Dict)
	if !ok {
		t.Fatalf("list[0] = %T, want *starlark.Dict", lst.Index(0))
	}
	kVal, found, _ := row0.Get(starlark.String("K"))
	if !found || string(kVal.(starlark.String)) != "a" {
		t.Errorf("row0.K = %v, want 'a'", kVal)
	}
}

func TestMarshalValue_MapStringString(t *testing.T) {
	data := map[string]string{"key1": "val1", "key2": "val2"}
	v := starlarkrt.MarshalValue(data)
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("marshalValue(map[string]string) = %T, want *starlark.Dict", v)
	}
	if d.Len() != 2 {
		t.Fatalf("dict.Len() = %d, want 2", d.Len())
	}
}

func TestMarshalValue_Float64(t *testing.T) {
	v := starlarkrt.MarshalValue(float64(3.14))
	f, ok := v.(starlark.Float)
	if !ok {
		t.Fatalf("marshalValue(float64) = %T, want starlark.Float", v)
	}
	if float64(f) != 3.14 {
		t.Errorf("float64 value = %v, want 3.14", float64(f))
	}
}

func TestMarshalValue_UntypedSlice(t *testing.T) {
	v := starlarkrt.MarshalValue([]any{int64(1), "two", true})
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("marshalValue([]any) = %T, want *starlark.List", v)
	}
	if lst.Len() != 3 {
		t.Fatalf("list.Len() = %d, want 3", lst.Len())
	}
}

func TestMarshalValue_DefaultFallback(t *testing.T) {
	// Named types that aren't structs should still stringify
	type namedString string
	v := starlarkrt.MarshalValue(namedString("fallback"))
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("marshalValue(namedString) = %T, want starlark.String", v)
	}
	if string(s) != "fallback" {
		t.Errorf("marshalValue(namedString) = %q, want 'fallback'", string(s))
	}
}

// ── marshalMap ─────────────────────────────────────────────────────────────

func TestMarshalMap(t *testing.T) {
	m := map[string]any{
		"a": "alpha",
		"b": int64(42),
	}
	d := starlarkrt.MarshalMap(m)
	if d.Len() != 2 {
		t.Fatalf("dict.Len() = %d, want 2", d.Len())
	}
	val, found, _ := d.Get(starlark.String("a"))
	if !found {
		t.Fatal("key 'a' not found")
	}
	if string(val.(starlark.String)) != "alpha" {
		t.Errorf("a = %q, want %q", string(val.(starlark.String)), "alpha")
	}
}

// ── resolveLangString ──────────────────────────────────────────────────────

func TestResolveLangString_String(t *testing.T) {
	env := &StarlarkEnv{lang: "en"}
	result := env.resolveLangString(starlark.String("hello"))
	if result != "hello" {
		t.Errorf("resolveLangString(string) = %q, want %q", result, "hello")
	}
}

func TestResolveLangString_Dict(t *testing.T) {
	env := &StarlarkEnv{lang: "en"}
	d := starlark.NewDict(2)
	d.SetKey(starlark.String("zh"), starlark.String("ni hao"))
	d.SetKey(starlark.String("en"), starlark.String("hello"))
	result := env.resolveLangString(d)
	if result != "hello" {
		t.Errorf("resolveLangString(dict, en) = %q, want %q", result, "hello")
	}
}

func TestResolveLangString_DictFallback(t *testing.T) {
	env := &StarlarkEnv{lang: "fr"}
	d := starlark.NewDict(1)
	d.SetKey(starlark.String("en"), starlark.String("hello"))
	result := env.resolveLangString(d)
	if result != "hello" {
		t.Errorf("resolveLangString(dict, fr) = %q, want %q", result, "hello")
	}
}

func TestResolveLangString_DictEmptyOnLangMismatch(t *testing.T) {
	env := &StarlarkEnv{lang: "de"}
	d := starlark.NewDict(2)
	d.SetKey(starlark.String("en"), starlark.String("hello"))
	d.SetKey(starlark.String("zh"), starlark.String("ni hao"))
	result := env.resolveLangString(d)
	// Should fallback to first key's value
	if result == "" {
		t.Errorf("resolveLangString(dict, de) = empty, want fallback")
	}
}

// ── NewStarlarkEnv ─────────────────────────────────────────────────────────

func TestNewStarlarkEnv_HasBuiltins(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	expected := []string{"struct", "fail", "print", "attempt", "log_impl", "assert", "time_format", "re_match"}
	for _, name := range expected {
		if _, ok := env.predeclared[name]; !ok {
			t.Errorf("missing builtin in predeclared: %s", name)
		}
	}
}

func TestActionBuiltinsAllRegistered(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	// 契约：ActionBuiltinNames 是事实来源（compile-star 共用），运行期必须
	// 为其中每个名字注册 predeclared builtin——单表派生不再有重复清单可漂移。
	for _, name := range starlarkrt.ActionBuiltinNames() {
		if _, ok := env.predeclared[name]; !ok {
			t.Errorf("action builtin %q not registered in predeclared", name)
		}
	}
}

func TestNewStarlarkEnv_HasCollectors(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	// At least a few core collectors should be registered in predeclared
	known := []string{"system_info", "sec_elevation", "registry_query", "filesystem_list", "svc_list"}
	for _, name := range known {
		if _, ok := env.predeclared[name]; !ok {
			t.Logf("collector %q not registered (may be platform-dependent)", name)
		}
	}
}

func TestNewStarlarkEnv_StructBuiltin(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	builtin, ok := env.predeclared["struct"]
	if !ok {
		t.Fatal("struct builtin missing from predeclared")
	}
	b, ok := builtin.(*starlark.Builtin)
	if !ok {
		t.Fatalf("struct = %T, want *starlark.Builtin", builtin)
	}
	if b.Name() != "struct" {
		t.Errorf("struct.Name() = %q, want %q", b.Name(), "struct")
	}
}

func TestNewStarlarkEnv_Lang(t *testing.T) {
	env, err := NewStarlarkEnv("zh")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	if env.lang != "zh" {
		t.Errorf("env.lang = %q, want %q", env.lang, "zh")
	}
}

func TestNewStarlarkEnv_ThreadName(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	if env.thread.Name != "collector" {
		t.Errorf("thread.Name = %q, want %q", env.thread.Name, "collector")
	}
}

// ── Predeclared Dict ───────────────────────────────────────────────────────

func TestPredeclared_HasAllBuiltins(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	expected := []string{
		"struct", "fail", "print", "attempt",
		"log_impl", "assert", "time_format", "re_match",
		"mkdir_all",
		"out_csv", "out_json", "out_text",
		"finalize_manifest",
	}
	for _, name := range expected {
		if _, ok := env.predeclared[name]; !ok {
			t.Errorf("missing predeclared builtin: %s", name)
		}
	}
}

func TestPredeclared_HasCollectors(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	// Verify at least one collector is present to confirm registration works
	if _, ok := env.predeclared["registry_query"]; !ok {
		t.Error("expected registry_query in predeclared, not found")
	}
}

func TestPredeclared_NotInGlobals(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	// Builtins should NOT be in globals — they are in predeclared only
	if _, ok := env.globals["attempt"]; ok {
		t.Error("attempt should not be in globals (should be in predeclared)")
	}
	if _, ok := env.globals["struct"]; ok {
		t.Error("struct should not be in globals (should be in predeclared)")
	}
}

// ── argv predeclared（CLI 尾参 → 入口受限谓词）──────────────────────────────

func TestArgvPredeclared_VisibleToEntry(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	proj := NewInMemoryProvider(map[string]string{
		"argv.star": `got = argv
count = len(argv)`,
	})
	if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), proj, "//argv.star", []string{"a", "b"}); err != nil {
		t.Fatalf("runEntry failed: %v", err)
	}
	lst, ok := env.globals["got"].(*starlark.List)
	if !ok {
		t.Fatalf("argv = %T, want *starlark.List", env.globals["got"])
	}
	if lst.Len() != 2 {
		t.Fatalf("len(argv) = %d, want 2", lst.Len())
	}
	if string(lst.Index(0).(starlark.String)) != "a" || string(lst.Index(1).(starlark.String)) != "b" {
		t.Errorf("argv = %v, want [a b]", lst)
	}
	count, ok := env.globals["count"].(starlark.Int)
	if !ok {
		t.Fatalf("count = %T, want starlark.Int", env.globals["count"])
	}
	if n, _ := count.Int64(); n != 2 {
		t.Errorf("len(argv) = %d, want 2", n)
	}
}

func TestArgvPredeclared_EmptyDefault(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	proj := NewInMemoryProvider(map[string]string{
		"argv.star": `got = argv`,
	})
	// 无 argv 传参 → argv 为空 list（nil 兜底）
	if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), proj, "//argv.star"); err != nil {
		t.Fatalf("runEntry failed: %v", err)
	}
	lst, ok := env.globals["got"].(*starlark.List)
	if !ok {
		t.Fatalf("argv = %T, want *starlark.List", env.globals["got"])
	}
	if lst.Len() != 0 {
		t.Errorf("len(argv) = %d, want 0", lst.Len())
	}
}

// ── .starc Compiled Execution ──────────────────────────────────────────────

func TestExecCompiled_Basic(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`x = 42`)
	f, prog, err := starlark.SourceProgramOptions(
		new(syntax.FileOptions), "test.star", src, env.predeclared.Has,
	)
	if err != nil {
		t.Fatalf("SourceProgramOptions failed: %v", err)
	}
	_ = f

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

	if err := runSource(env, "test.starc", compiled); err != nil {
		t.Fatalf("ExecFile (.starc) failed: %v", err)
	}
	v, ok := env.globals["x"]
	if !ok {
		t.Fatal("global 'x' not set after ExecFile (.starc)")
	}
	i, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("x = %T, want starlark.Int", v)
	}
	n, _ := i.Int64()
	if n != 42 {
		t.Errorf("x = %d, want 42", n)
	}
}

func TestExecCompiled_WithPredeclared(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`
def add(a, b):
    return a + b
result = attempt(add, 1, 2)
`)
	f, prog, err := starlark.SourceProgramOptions(
		new(syntax.FileOptions), "test.star", src, env.predeclared.Has,
	)
	if err != nil {
		t.Fatalf("SourceProgramOptions failed: %v", err)
	}
	_ = f

	var buf bytes.Buffer
	if err := prog.Write(&buf); err != nil {
		t.Fatalf("Program.Write failed: %v", err)
	}

	if err := runSource(env, "test.starc", buf.Bytes()); err != nil {
		t.Fatalf("ExecFile (.starc) with attempt failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	tup, ok := v.(starlark.Tuple)
	if !ok {
		t.Fatalf("result = %T, want starlark.Tuple", v)
	}
	okVal := bool(tup[0].(starlark.Bool))
	if !okVal {
		t.Errorf("attempt ok = false, want true")
	}
	numVal := tup[1].(starlark.Int)
	n, _ := numVal.Int64()
	if n != 3 {
		t.Errorf("attempt result = %d, want 3", n)
	}
}

func TestExecCompiled_RejectsCompiledProgram(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	// Try to execute raw bytes that aren't a valid compiled program
	// but start with !sky magic
	err = runSource(env, "test.starc", []byte("!sky\x00\x00\x00invalid"))
	if err == nil {
		t.Fatal("expected error for invalid compiled program, got nil")
	}
}

// ── ExecFile ───────────────────────────────────────────────────────────────

func TestExecFile(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`x = 42`)
	err = runSource(env, "test.star", src)
	if err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["x"]
	if !ok {
		t.Fatal("global 'x' not set after ExecFile")
	}
	i, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("x = %T, want starlark.Int", v)
	}
	n, _ := i.Int64()
	if n != 42 {
		t.Errorf("x = %d, want 42", n)
	}
}

func TestExecFile_Error(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`invalid syntax !@#$`)
	err = runSource(env, "bad.star", src)
	if err == nil {
		t.Fatal("expected error for invalid syntax, got nil")
	}
}

// ── Builtins ───────────────────────────────────────────────────────────────

func TestAttempt_Success(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`
def add(a, b):
    return a + b
result = attempt(add, 1, 2)
`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	tup, ok := v.(starlark.Tuple)
	if !ok {
		t.Fatalf("result = %T, want starlark.Tuple", v)
	}
	okVal := tup[0].(starlark.Bool)
	if !bool(okVal) {
		t.Errorf("attempt ok = false, want true")
	}
	numVal := tup[1].(starlark.Int)
	n, _ := numVal.Int64()
	if n != 3 {
		t.Errorf("attempt result = %d, want 3", n)
	}
}

func TestAttempt_Error(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`
def fail_fn():
    fail("CONFIG_MISSING_KEY", "usage", key = "name")
result = attempt(fail_fn)
`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok {
		t.Fatal("global 'result' not set")
	}
	tup, ok := v.(starlark.Tuple)
	if !ok {
		t.Fatalf("result = %T, want starlark.Tuple", v)
	}
	okVal := tup[0].(starlark.Bool)
	if bool(okVal) {
		t.Errorf("attempt ok = true, want false")
	}
	d, ok := tup[1].(*starlark.Dict)
	if !ok {
		t.Fatalf("attempt error = %T, want *starlark.Dict {code,kind,params}", tup[1])
	}
	if got := dictGetString(t, d, "code"); got != "CONFIG_MISSING_KEY" {
		t.Errorf("attempt error code = %q, want CONFIG_MISSING_KEY", got)
	}
	if got := dictGetString(t, d, "kind"); got != "usage" {
		t.Errorf("attempt error kind = %q, want usage", got)
	}
	params := dictGetNested(t, d, "params")
	if got := dictGetString(t, params, "key"); got != "name" {
		t.Errorf("attempt error params.key = %q, want name", got)
	}
}

func TestAttempt_NoArgs(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`attempt()`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("attempt() with no args should raise an error")
	}
}

func TestAttempt_NonCallable(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`attempt("not_a_function")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("attempt(non-callable) should raise an error")
	}
}

// TestAttempt_CatchesPanic 验证 attempt 能捕获底层 Go 调用抛出的 panic
// （XP 上 system.hardware 因 GetNativeSystemInfo 缺失 panic 即此场景），
// 将其转换为 (False, "panic: ...") 而不是让整个进程闪退。
func TestAttempt_CatchesPanic(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}

	boom := starlark.NewBuiltin("boom", func(
		thread *starlark.Thread, fn *starlark.Builtin,
		args starlark.Tuple, kwargs []starlark.Tuple,
	) (starlark.Value, error) {
		panic("boom")
	})

	v, err := env.starlarkAttempt(&starlark.Thread{Name: "test"}, nil, starlark.Tuple{boom}, nil)
	if err != nil {
		t.Fatalf("attempt should not return error on panic, got %v", err)
	}
	tup, ok := v.(starlark.Tuple)
	if !ok || tup.Len() != 2 {
		t.Fatalf("result = %T, want (False, msg) tuple", v)
	}
	if bool(tup[0].(starlark.Bool)) {
		t.Error("attempt ok = true, want false for panic")
	}
	d, ok := tup[1].(*starlark.Dict)
	if !ok {
		t.Fatalf("attempt error = %T, want *starlark.Dict {code,kind,params}", tup[1])
	}
	if got := dictGetString(t, d, "code"); got != "OPAQUE_ERROR" {
		t.Errorf("attempt error code = %q, want OPAQUE_ERROR", got)
	}
	params := dictGetNested(t, d, "params")
	msg := dictGetString(t, params, "msg")
	if !strings.Contains(msg, "panic") || !strings.Contains(msg, "boom") {
		t.Errorf("attempt error msg = %q, want it to mention the panic value", msg)
	}
}

func TestAssert_Pass(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:log", "log")
log.assert(True)`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("assert(True) should pass: %v", err)
	}
}

func TestAssert_Fail(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:log", "log")
log.assert(False, "must be true")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("assert(False) should fail")
	}
}

func TestAssert_FailDefaultMessage(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:log", "log")
log.assert(False)`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("assert(False) should fail")
	}
}

func TestFail(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`fail("CONFIG_MISSING_KEY", "usage", key = "name")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("fail() should return error")
	}
	se, ok := AsStructured(err)
	if !ok {
		t.Fatalf("fail() error not structured: %v", err)
	}
	if se.Code != "CONFIG_MISSING_KEY" || se.Kind != "usage" {
		t.Errorf("fail() = {code:%q, kind:%q}, want CONFIG_MISSING_KEY/usage", se.Code, se.Kind)
	}
}

func TestReMatch_Match(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:util", "util")
r = util.re_match("^hello", "hello world")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	r := bool(env.globals["r"].(starlark.Bool))
	if !r {
		t.Errorf("re_match('^hello', 'hello world') = false, want true")
	}
}

func TestReMatch_NoMatch(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:util", "util")
r = util.re_match("^hello", "world")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	r := bool(env.globals["r"].(starlark.Bool))
	if r {
		t.Errorf("re_match('^hello', 'world') = true, want false")
	}
}

func TestReMatch_InvalidPattern(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:util", "util")
r = util.re_match("[invalid", "test")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("re_match with invalid pattern should fail, got nil")
	}
	if !strings.Contains(err.Error(), "invalid pattern") {
		t.Errorf("error = %v, want invalid-pattern error", err)
	}
}

func TestTimeFormat(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:util", "util")
ts = util.time_format("2006")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	v, ok := env.globals["ts"]
	if !ok {
		t.Fatal("global 'ts' not set")
	}
	s := string(v.(starlark.String))
	if len(s) != 4 {
		t.Errorf("time_format('2006') = %q, want 4-digit year", s)
	}
}

func TestLog_RunsWithoutError(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	src := []byte(`load("@std:log", "log")
log.write("info", "test message")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
}

// ── fromStarlark ───────────────────────────────────────────────────────────

func TestFromStarlark_Nil(t *testing.T) {
	v := starlarkrt.FromStarlark(starlark.None)
	if v != nil {
		t.Errorf("fromStarlark(None) = %v, want nil", v)
	}
}

func TestFromStarlark_String(t *testing.T) {
	v := starlarkrt.FromStarlark(starlark.String("hello"))
	s, ok := v.(string)
	if !ok {
		t.Fatalf("fromStarlark(string) = %T, want string", v)
	}
	if s != "hello" {
		t.Errorf("fromStarlark(string) = %q, want %q", s, "hello")
	}
}

func TestFromStarlark_Int(t *testing.T) {
	v := starlarkrt.FromStarlark(starlark.MakeInt64(42))
	n, ok := v.(int64)
	if !ok {
		t.Fatalf("fromStarlark(int) = %T, want int64", v)
	}
	if n != 42 {
		t.Errorf("fromStarlark(int) = %d, want 42", n)
	}
}

func TestFromStarlark_Bool(t *testing.T) {
	v := starlarkrt.FromStarlark(starlark.Bool(true))
	b, ok := v.(bool)
	if !ok {
		t.Fatalf("fromStarlark(bool) = %T, want bool", v)
	}
	if b != true {
		t.Errorf("fromStarlark(true) = %v, want true", b)
	}
}

func TestFromStarlark_Dict(t *testing.T) {
	d := starlark.NewDict(1)
	d.SetKey(starlark.String("key"), starlark.String("val"))
	v := starlarkrt.FromStarlark(d)
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("fromStarlark(Dict) = %T, want map[string]any", v)
	}
	if m["key"] != "val" {
		t.Errorf("fromStarlark(Dict)[key] = %v, want %q", m["key"], "val")
	}
}

func TestFromStarlark_List(t *testing.T) {
	l := starlark.NewList([]starlark.Value{starlark.String("a"), starlark.String("b")})
	v := starlarkrt.FromStarlark(l)
	s, ok := v.([]any)
	if !ok {
		t.Fatalf("fromStarlark(List) = %T, want []any", v)
	}
	if len(s) != 2 {
		t.Errorf("len = %d, want 2", len(s))
	}
}

// ── mkdir_all ────────────────────────────────────────────────────────────

func TestMkdirAll_CreatesDir(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	dir := t.TempDir()
	target := dir + "/newdir"

	src := []byte(`load("@std:fs", "fs")
fs.mkdir(path="` + strings.ReplaceAll(target, `\`, `/`) + `")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("fs.mkdir failed: %v", err)
	}

	if _, err := os.Stat(target); err != nil {
		t.Errorf("expected %q to exist: %v", target, err)
	}
}

func TestMkdirAll_CreatesNestedDirs(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	dir := t.TempDir()
	target := dir + "/a/b/c/d"

	src := []byte(`load("@std:fs", "fs")
fs.mkdir(path="` + strings.ReplaceAll(target, `\`, `/`) + `")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("fs.mkdir nested failed: %v", err)
	}

	if _, err := os.Stat(target); err != nil {
		t.Errorf("expected %q to exist: %v", target, err)
	}
}

func TestMkdirAll_ExistingDir(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	dir := t.TempDir()

	src := []byte(`load("@std:fs", "fs")
fs.mkdir(path="` + strings.ReplaceAll(dir, `\`, `/`) + `")`)
	if err := runSource(env, "test.star", src); err != nil {
		t.Fatalf("fs.mkdir on existing dir failed: %v", err)
	}
}

func TestNewStarlarkEnv_HasMkdirAll(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	if _, ok := env.predeclared["mkdir_all"]; !ok {
		t.Error("missing builtin: mkdir_all in predeclared")
	}
}
