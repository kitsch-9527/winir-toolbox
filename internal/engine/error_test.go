package engine

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// ── StructuredError ─────────────────────────────────────────────────────────

func TestStructuredError_ErrorFormat(t *testing.T) {
	se := NewStructuredError("CONFIG_MISSING_KEY", "usage", map[string]string{"key": "name"})
	if got, want := se.Error(), "FAIL[CONFIG_MISSING_KEY] key=name"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	// Params 键排序，确定性渲染。
	se2 := NewStructuredError("X", "usage", map[string]string{"b": "2", "a": "1"})
	if got, want := se2.Error(), "FAIL[X] a=1 b=2"; got != want {
		t.Errorf("Error() sorted = %q, want %q", got, want)
	}
}

// ── kind → exit（Termination 表）────────────────────────────────────────

func TestExitCodeForKind(t *testing.T) {
	cases := []struct {
		kind string
		want int
	}{
		{"usage", 2},
		{"perm", 3},
		{"runtime", 1},
		{"", 1},
		{"unknown", 1},
	}
	for _, c := range cases {
		if got := ExitCodeForKind(c.kind); got != c.want {
			t.Errorf("ExitCodeForKind(%q) = %d, want %d", c.kind, got, c.want)
		}
	}
}

// ── errors.As 穿透 EvalError %w 链恢复 StructuredError ──────────────────────

func TestAsStructured(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`fail("CONFIG_MISSING_KEY", "usage", key = "name")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("expected fail to raise an error")
	}
	se, ok := AsStructured(err)
	if !ok {
		t.Fatalf("AsStructured(%v) = (nil,false), want recovery through EvalError chain", err)
	}
	if se.Code != "CONFIG_MISSING_KEY" {
		t.Errorf("Code = %q, want CONFIG_MISSING_KEY", se.Code)
	}
	if se.Kind != "usage" {
		t.Errorf("Kind = %q, want usage", se.Kind)
	}
	if got := se.Params["key"]; got != "name" {
		t.Errorf("Params[key] = %q, want name", got)
	}
}

// ── RenderErrorString（FAIL[CODE] k=v + 堆栈滤 Go 内部帧）────────────────────

func TestRenderErrorString_Structured(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`fail("CONFIG_MISSING_KEY", "usage", key = "name")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("expected fail to raise an error")
	}
	got := RenderErrorString(err)
	if !strings.Contains(got, "FAIL[CONFIG_MISSING_KEY] key=name") {
		t.Errorf("RenderErrorString = %q, want FAIL[CONFIG_MISSING_KEY] key=name prefix", got)
	}
	if !strings.Contains(got, "  at ") {
		t.Errorf("RenderErrorString = %q, want stack frames", got)
	}
	if strings.Contains(got, "<builtin>") {
		t.Errorf("RenderErrorString = %q, want Go builtin frames filtered", got)
	}
}

// ── RenderError（stderr 输出 + kind→exit 退出码）─────────────────────────────

func TestRenderError_ExitCode(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`fail("CONFIG_MISSING_KEY", "usage", key = "name")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("expected fail to raise an error")
	}
	var buf bytes.Buffer
	stdio.SetErrOutput(&buf)
	defer stdio.SetErrOutput(os.Stderr) // 还原，避免后续测试的 stderr 被吞
	code := RenderError(err)
	if code != 2 {
		t.Errorf("RenderError exit code = %d, want 2 (usage)", code)
	}
	if !strings.Contains(buf.String(), "FAIL[CONFIG_MISSING_KEY]") {
		t.Errorf("stderr = %q, want FAIL[CONFIG_MISSING_KEY]", buf.String())
	}
}

// ── attempt 结构穿透（失败返 {code, kind, params} dict，不降级）────────────────

func TestAttempt_StructuredPassThrough(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`
def boom():
    fail("CONFIG_MISSING_KEY", "usage", key = "name")
result = attempt(boom)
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
	if bool(tup[0].(starlark.Bool)) {
		t.Error("attempt ok = true, want false")
	}
	d, ok := tup[1].(*starlark.Dict)
	if !ok {
		t.Fatalf("attempt error = %T, want *starlark.Dict {code,kind,params}", tup[1])
	}
	if got := dictGetString(t, d, "code"); got != "CONFIG_MISSING_KEY" {
		t.Errorf("code = %q, want CONFIG_MISSING_KEY", got)
	}
	if got := dictGetString(t, d, "kind"); got != "usage" {
		t.Errorf("kind = %q, want usage", got)
	}
	params := dictGetNested(t, d, "params")
	if got := dictGetString(t, params, "key"); got != "name" {
		t.Errorf("params.key = %q, want name", got)
	}
}

// TestFail_SingleStringArityError 验证 fail("msg") 单字符串不再产出 OPAQUE_ERROR shim
// （完全破坏性）：单字符串 fail 报 arity 错误（需 code+kind），不是结构化错误。
func TestFail_SingleStringArityError(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	src := []byte(`fail("oops")`)
	err = runSource(env, "test.star", src)
	if err == nil {
		t.Fatal("fail(\"msg\") single-string should raise an arity error")
	}
	if se, ok := AsStructured(err); ok {
		t.Fatalf("fail(\"msg\") should NOT be structured (shim removed); got %+v", se)
	}
	if !strings.Contains(err.Error(), "requires code and kind") {
		t.Errorf("fail(\"msg\") error = %v, want arity error mentioning code+kind", err)
	}
}

func dictGetString(t *testing.T, d *starlark.Dict, key string) string {
	t.Helper()
	v, ok, err := d.Get(starlark.String(key))
	if err != nil || !ok {
		t.Fatalf("dict missing key %q (err=%v)", key, err)
	}
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("dict[%q] = %T, want starlark.String", key, v)
	}
	return string(s)
}

func dictGetNested(t *testing.T, d *starlark.Dict, key string) *starlark.Dict {
	t.Helper()
	v, ok, err := d.Get(starlark.String(key))
	if err != nil || !ok {
		t.Fatalf("dict missing key %q (err=%v)", key, err)
	}
	sub, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("dict[%q] = %T, want *starlark.Dict", key, v)
	}
	return sub
}
