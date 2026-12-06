package engine

import (
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// runEntry 是唯一入口执行 seam（入口执行）：给定 stdlib/@lib/project
// providers 与入口标签，构造 loader → Attach → Load 入口 → 合并 globals。
// predeclared 分配规则（@std 全量 / @lib 受限 / // 受限）在此集中，dev/delivery/测试共用。
//
// argv是 per-run 数据，仅注入入口的受限谓词（externalPredeclared），
// 不进 env.predeclared（@std/@lib 模块不可见）；无 argv 时入口拿到空 list。
func (env *StarlarkEnv) runEntry(stdlib, official, project RepoProvider, entry string, argv ...[]string) error {
	ext := externalPredeclared(env)
	ext["argv"] = starlark.NewList(argvToValues(argv))
	// @lib 用受限 predeclared（语言原语，纯 star 纪律——@lib 只依赖 @std + 原语）。
	// 必须单独建表：ext 含 argv/__test_file__，只属于入口，不应泄漏给 @lib。
	libPredeclared := externalPredeclared(env)
	if env.testFileLabel != "" {
		tf := starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
			"file": starlark.String(env.testFileLabel),
			"root": starlark.String(env.testProjectRoot),
		})
		ext["__test_file__"] = tf             // 入口脚本可见
		env.predeclared["__test_file__"] = tf // @std 模块可见
		// 运行期注入只在本次 run 有效：否则同一 env 的下一次 Run 会让 @std 模块
		// 读到上一次的 file/root（快照写错目录）。
		defer delete(env.predeclared, "__test_file__")
	}
	ml := NewModuleLoader(stdlib, official, project, env.predeclared, libPredeclared, ext, env.maxSteps)
	ml.Attach(env.thread)
	globals, err := ml.Load(env.thread, entry)
	if err != nil {
		return err
	}
	for k, v := range globals {
		env.globals[k] = v
	}
	return nil
}

// RunAny 是兼容入口：按扩展名选择 Runner 请求参数，执行统一委托给 Runner。
func (env *StarlarkEnv) RunAny(entry string, argv []string, keyHex string) error {
	req := RunRequest{EntryPath: entry, Argv: argv, KeyHex: keyHex}
	_, err := NewRunner().Run(env, req)
	return err
}
