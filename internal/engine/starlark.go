package engine

import (
	"os"
	"path/filepath"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// StarlarkEnv holds a Starlark execution environment.
type StarlarkEnv struct {
	globals     starlark.StringDict
	predeclared starlark.StringDict
	thread      *starlark.Thread
	lang        string
	set         PredeclaredSet // 本环境注册的 builtin 集（SetRun/SetEngage）——运行时角色守卫用
	manifest    *RunManifest
	libRoot     string    // 标准库磁盘根（exe 相对，dev 模式）
	maxSteps    uint64    // 执行步数上限（--max-steps 可覆盖，默认 defaultMaxSteps）
	cli         *cliState // @std:cli 句柄表（execute 后清空，句柄不逃逸）

	// testFileLabel / testProjectRoot：测试运行上下文（非空时向入口与 @std 模块注入
	// __test_file__ = struct(file, root)，供 @std:test 快照机制定位 __snapshots__ 目录）。
	testFileLabel   string
	testProjectRoot string
}

// NewEnv 创建带指定 set builtin 子集的执行环境（参数化构造器）。
// SetEngage = 全量（collect/engage 编排）；SetRun = 执行器子集（toolbox-run，
// 不含 engage 编排 builtin）。builtin 注册走 RegisterPredeclared。
// Go builtins (collectors + utilities + action builtins) are placed in
// env.predeclared and made available to standard library modules (@std) via the
// loader; user scripts see only the language primitives (externalPredeclared).
// Entry execution happens per run via runEntry, which merges the entry globals
// into env.globals (the result store).
func NewEnv(lang string, set PredeclaredSet) (*StarlarkEnv, error) {
	env := &StarlarkEnv{
		thread: &starlark.Thread{
			Name: "collector",
			Print: func(thread *starlark.Thread, msg string) {
				_ = stdio.ErrFln(stdio.Enc(stdio.Encoding), "[print] %s", msg)
			},
		},
		lang:     lang,
		set:      set,
		manifest: NewRunManifest(),
		globals:  make(starlark.StringDict),
		libRoot:  defaultStdlibRoot(),
		maxSteps: defaultMaxSteps,
		cli:      newCLIState(),
	}
	RegisterPredeclared(env, set)
	return env, nil
}

// NewStarlarkEnv creates a new StarlarkEnv with the engage (full) builtin set.
func NewStarlarkEnv(lang string) (*StarlarkEnv, error) {
	return NewEnv(lang, SetEngage)
}

// NewRunEnv 创建带 SetRun builtin 子集的执行环境（toolbox-run 执行器用）：
// 语言原语 + 名册非 EngageOnly 动作 builtin + capabilities，
// 不含 engage 编排 builtin（run「不需要多余能力」= 砍编排层，不砍能力层）。
func NewRunEnv(lang string) (*StarlarkEnv, error) {
	return NewEnv(lang, SetRun)
}

// SetMaxSteps 覆盖执行步数上限（CLI --max-steps；0 = 不覆盖，保持默认）。
func (env *StarlarkEnv) SetMaxSteps(n uint64) {
	if n > 0 {
		env.maxSteps = n
	}
}

// Globals 返回入口执行后的结果存储（入口顶层赋值产生的 globals，如 result = ...）。
// runEntry 把入口 globals 并入 env.globals；外部（CLI / 打包测试）经此读取执行结果。
func (env *StarlarkEnv) Globals() starlark.StringDict {
	return env.globals
}

// defaultStdlibRoot 返回 exe 旁 starlark/ 目录（dev 磁盘标准库，exe 相对解析）。
func defaultStdlibRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return "starlark" // 兜底：CWD 相对
	}
	return filepath.Join(filepath.Dir(exe), "starlark")
}

// argvToValues 把 CLI 尾参转成 starlark 字符串列表；nil/空 → 空 list。
func argvToValues(argv [][]string) []starlark.Value {
	if len(argv) == 0 {
		return nil
	}
	vals := make([]starlark.Value, len(argv[0]))
	for i, a := range argv[0] {
		vals[i] = starlark.String(a)
	}
	return vals
}
