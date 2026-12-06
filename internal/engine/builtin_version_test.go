package engine

import (
	"testing"

	"go.starlark.net/starlark"
)

// TestVersionBuiltin_RegisteredInSetRun 验证 version builtin 在 run set 注册
// （toolbox-run 的 util.star version handler消费）。
func TestVersionBuiltin_RegisteredInSetRun(t *testing.T) {
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if _, ok := env.predeclared["version"]; !ok {
		t.Fatal("SetRun 未注册 version builtin")
	}
}

// TestVersionBuiltin_ReturnsDict 验证 version 返回 {version, build_time, commit} dict。
func TestVersionBuiltin_ReturnsDict(t *testing.T) {
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	v := callBuiltin(t, env, "version")
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("version 应返回 dict, got %s", v.Type())
	}
	for _, k := range []string{"version", "build_time", "commit"} {
		if _, found, _ := d.Get(starlark.String(k)); !found {
			t.Errorf("version dict 缺 key %q", k)
		}
	}
}

// TestVersionBuiltin_RejectsArgs 验证 version 不接受多余参数（与其余 builtin
// 一致走 UnpackArgs 校验——调用方拼错签名不静默成功）。
func TestVersionBuiltin_RejectsArgs(t *testing.T) {
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if _, err := callBuiltinResult(t, env, "version", starlark.String("x")); err == nil {
		t.Fatal("expected error for version(x), got nil")
	}
}

// TestVersionBuiltin_InjectedValues 验证 build 注入值逐键透传（-ldflags -X 注入的契约）。
func TestVersionBuiltin_InjectedValues(t *testing.T) {
	savedV, savedB, savedC := Version, BuildTime, Commit
	defer func() { Version, BuildTime, Commit = savedV, savedB, savedC }()
	Version, BuildTime, Commit = "9.9.9", "2026-01-02", "deadbeef"

	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	v := callBuiltin(t, env, "version")
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("version 应返回 dict, got %s", v.Type())
	}
	want := map[string]string{"version": "9.9.9", "build_time": "2026-01-02", "commit": "deadbeef"}
	for k, w := range want {
		got, found, _ := d.Get(starlark.String(k))
		if !found {
			t.Errorf("version dict 缺 %q", k)
			continue
		}
		if string(got.(starlark.String)) != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
}
