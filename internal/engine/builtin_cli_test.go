package engine

import (
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// ── cli_env（@std:cli 环境变量读取——从 argv 解析目标 flag 值）────────────

// runEnvGlobal 在测试 env 上执行内存源码，返回指定全局值。
func runEnvGlobal(t *testing.T, src, name string) starlark.Value {
	t.Helper()
	env := newTestEnv(t)
	if err := runSource(env, "main.star", []byte(src)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	v := env.Globals()[name]
	if v == nil {
		t.Fatalf("global %q not set", name)
	}
	return v
}

// TestCLIEnv_DefaultFallback 未命中 → 返回 flag 默认值。
func TestCLIEnv_DefaultFallback(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8")
got = cli.env(root, "encoding", ["fs", "list"])
`, "got")
	if string(v.(starlark.String)) != "utf8" {
		t.Errorf("cli.env 未命中 = %v, want utf8", v)
	}
}

// TestCLIEnv_EqualsForm 命中 --name=value 等号形式。
func TestCLIEnv_EqualsForm(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8")
got = cli.env(root, "encoding", ["fs", "--encoding=gbk", "list"])
`, "got")
	if string(v.(starlark.String)) != "gbk" {
		t.Errorf("cli.env --encoding=gbk = %v, want gbk", v)
	}
}

// TestCLIEnv_SpaceFormString string flag 取下一元素（非 flag）。
func TestCLIEnv_SpaceFormString(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8")
got = cli.env(root, "encoding", ["fs", "--encoding", "gbk"])
`, "got")
	if string(v.(starlark.String)) != "gbk" {
		t.Errorf("cli.env --encoding gbk = %v, want gbk", v)
	}
}

// TestCLIEnv_TailArgsSkipped 遇到字面 "--" 即停（跳过尾参段）。
func TestCLIEnv_TailArgsSkipped(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8")
got = cli.env(root, "encoding", ["fs", "--", "--encoding", "gbk"])
`, "got")
	if string(v.(starlark.String)) != "utf8" {
		t.Errorf("cli.env 应跳过 -- 尾参段 = %v, want utf8（默认）", v)
	}
}

// TestCLIEnv_BoolBare bool flag 裸 --name → True。
func TestCLIEnv_BoolBare(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "debug", type = "bool", default = False)
got = cli.env(root, "debug", ["fs", "--debug"])
`, "got")
	if b, ok := v.(starlark.Bool); !ok || !bool(b) {
		t.Errorf("cli.env --debug = %v, want True", v)
	}
}

// TestCLIEnv_BoolFalseEquals bool flag --name=false → False。
func TestCLIEnv_BoolFalseEquals(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "debug", type = "bool", default = True)
got = cli.env(root, "debug", ["fs", "--debug=false"])
`, "got")
	if b, ok := v.(starlark.Bool); !ok || bool(b) {
		t.Errorf("cli.env --debug=false = %v, want False", v)
	}
}

// TestCLIEnv_IntNextElement int flag 取下一元素。
func TestCLIEnv_IntNextElement(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "count", type = "int", default = 1)
got = cli.env(root, "count", ["fs", "--count", "5"])
`, "got")
	n, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("cli.env --count = %v, want int", v)
	}
	if got, _ := n.Int64(); got != 5 {
		t.Errorf("cli.env --count 5 = %d, want 5", got)
	}
}

// TestCLIEnv_HyphenatedNameMatches argv 中同时匹配原始名与连字符化名。
func TestCLIEnv_HyphenatedNameMatches(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "out_format", default = "unix")
got = cli.env(root, "out_format", ["--out-format", "json"])
`, "got")
	if string(v.(starlark.String)) != "json" {
		t.Errorf("cli.env 连字符化名 = %v, want json", v)
	}
}

// TestCLIEnv_BoolDefaultFalse bool flag 未设默认 → False。
func TestCLIEnv_BoolDefaultFalse(t *testing.T) {
	v := runEnvGlobal(t, `
load("@std:cli", "cli")
root = cli.command("winir-toolbox")
cli.flag(root, "debug", type = "bool")
got = cli.env(root, "debug", ["fs", "list"])
`, "got")
	if b, ok := v.(starlark.Bool); !ok || bool(b) {
		t.Errorf("cli.env bool 未设默认 = %v, want False", v)
	}
}

// ── cli_execute encoding/debug 显式参数────────────────────────────────

// TestCLIExecute_EncodingParam encoding 显式参数 → stdio.Encoding 生效。
func TestCLIExecute_EncodingParam(t *testing.T) {
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	env := newTestEnv(t)
	src := `
load("@std:cli", "cli")
def _h(ctx):
    return "ok"
root = cli.command("winir-toolbox")
cli.handler(root, _h)
r = cli.execute(root, [], encoding = "gbk")
`
	if err := runSource(env, "main.star", []byte(src)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	if stdio.Encoding != "gbk" {
		t.Errorf("stdio.Encoding = %q, want gbk", stdio.Encoding)
	}
	if v := env.Globals()["r"]; v == nil || v.String() != `"ok"` {
		t.Errorf("r = %v, want ok", v)
	}
}

// TestCLIExecute_PersistentGlobalFlag 验证 root persistent flag（encoding/debug）在
// argv 透传全参时被子命令解析—— 缺口③：局部 flag 不被子命令继承会 unknown flag；
// persistent 注册后 cobra 把根级全局 flag 并入子命令 flag 集，解析不报错。
func TestCLIExecute_PersistentGlobalFlag(t *testing.T) {
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	env := newTestEnv(t)
	src := `
load("@std:cli", "cli")
def _fs_list(ctx):
    return "list-ok"
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8", persistent = True)
cli.flag(root, "debug", type = "bool", default = False, persistent = True)
fs_cmd = cli.command("fs")
lst = cli.command("list")
cli.handler(lst, _fs_list)
cli.add(fs_cmd, lst)
cli.add(root, fs_cmd)
r = cli.execute(root, ["fs", "list", "--encoding", "gbk"])
`
	if err := runSource(env, "main.star", []byte(src)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	if v := env.Globals()["r"]; v == nil || v.String() != `"list-ok"` {
		t.Errorf("r = %v, want list-ok", v)
	}
}

// TestCLIExecute_DbugParam debug 显式参数 → EnableDebugPrivilegeWin32 调用不报错。
func TestCLIExecute_DbugParam(t *testing.T) {
	env := newTestEnv(t)
	src := `
load("@std:cli", "cli")
def _h(ctx):
    return "ok"
root = cli.command("winir-toolbox")
cli.handler(root, _h)
r = cli.execute(root, [], debug = True)
`
	if err := runSource(env, "main.star", []byte(src)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	if v := env.Globals()["r"]; v == nil || v.String() != `"ok"` {
		t.Errorf("r = %v, want ok", v)
	}
}

// TestCLIFlag_RequiredEnforced required=True 必须在 flag 注册后标注，
// 否则 pflag.SetAnnotation 失败被吞，必填形同虚设。
func TestCLIFlag_RequiredEnforced(t *testing.T) {
	base := `
load("@std:cli", "cli")
def _h(ctx):
    return "ok"
root = cli.command("winir-toolbox")
cli.flag(root, "name", required = True)
cli.handler(root, _h)
`
	missing := newTestEnv(t)
	if err := runSource(missing, "main.star", []byte(base+`r = cli.execute(root, [])`)); err == nil {
		t.Fatal("cli.execute without required --name should fail")
	}

	provided := newTestEnv(t)
	src := base + `r = cli.execute(root, ["--name", "x"])`
	if err := runSource(provided, "main.star", []byte(src)); err != nil {
		t.Fatalf("cli.execute with required --name: %v", err)
	}
	if v := provided.Globals()["r"]; v == nil || v.String() != `"ok"` {
		t.Errorf("r = %v, want ok", v)
	}
}

// TestCLIExecute_PersistentFlagVisibleInCtx root persistent flag 被子命令继承解析后，
// 子命令 handler 的 ctx.flag 也必须能按名读到（祖先 persistent 定义并入 ctx）。
func TestCLIExecute_PersistentFlagVisibleInCtx(t *testing.T) {
	env := newTestEnv(t)
	src := `
load("@std:cli", "cli")
def _lst(ctx):
    return ctx.flag("encoding")
root = cli.command("winir-toolbox")
cli.flag(root, "encoding", default = "utf8", persistent = True)
fs_cmd = cli.command("fs")
lst = cli.command("list")
cli.handler(lst, _lst)
cli.add(fs_cmd, lst)
cli.add(root, fs_cmd)
r = cli.execute(root, ["fs", "list", "--encoding", "gbk"])
`
	if err := runSource(env, "main.star", []byte(src)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	if v := env.Globals()["r"]; v == nil || v.String() != `"gbk"` {
		t.Errorf("r = %v, want gbk", v)
	}
}
