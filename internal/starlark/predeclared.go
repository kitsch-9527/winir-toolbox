// Package starlark provides shared utilities for the Starlark-based collection engine.
//
// This package lives in internal/ to be importable by both internal/engage/ (runtime)
// and cmd/compile-star/ (compile-time) without creating circular dependencies.
package starlark

// ActionBuiltin 描述一个动作 builtin 的注册项。
// Name 是 @std 模块可见的 builtin 名；EngageOnly 为 true 表示仅 engage 编排 set
// 注册（SetEngage），toolbox-run 执行器 set（SetRun）跳过。
type ActionBuiltin struct {
	Name       string
	EngageOnly bool
}

// ActionBuiltinCatalog 返回动作 builtin 名册（39 项）——动作 builtin 名集的单一事实来源。
// 取代 internal/engine 手写的三份列表（cliBuiltinNames/capabilityToolBuiltinNames/
// orchestrationBuiltinNames）+ 4 个硬编码直连（out_table/out_csv_stdout/out_json_stdout/version），
// 运行期注册（RegisterPredeclared）与 compile-star 编译期谓词都从本表派生，零漂移。
//
// 边界教训：能力层工具原语（mkdir_all/fs_move/exe_dir 等）是标准库模块
// （lib|tools/*.star）顶层 struct 的加载依赖，SetRun 必须带，否则 load(@std:fs) 因
// "predeclared variable mkdir_all is uninitialized" 失败——它们 EngageOnly=false，
// 两 set 都注册。
// 4 个 EngageOnly 编排 builtin（out_csv/out_json/out_text/finalize_manifest）仅 SetEngage
// 注册（run「不需要多余能力」= 砍编排层，不砍能力层）。manifest/write_report 已随
// 报表 Go 死路径退役（report-v6：单一 schema 在 @std:report，Go 报表模型删除）。
func ActionBuiltinCatalog() []ActionBuiltin {
	return []ActionBuiltin{
		{Name: "log_impl"}, {Name: "assert"}, {Name: "time_format"},
		{Name: "re_match"}, {Name: "mkdir_all"}, {Name: "ticks"},
		{Name: "out_csv", EngageOnly: true},
		{Name: "out_json", EngageOnly: true},
		{Name: "out_text", EngageOnly: true},
		{Name: "out_table"}, {Name: "out_csv_stdout"}, {Name: "out_json_stdout"},
		{Name: "finalize_manifest", EngageOnly: true},
		{Name: "version"},
		{Name: "fs_move"}, {Name: "fs_remove"},
		{Name: "exe_dir"}, {Name: "windows_trace"},
		{Name: "cli_command"}, {Name: "cli_flag"}, {Name: "cli_arg"},
		{Name: "cli_add"}, {Name: "cli_handler"}, {Name: "cli_execute"},
		{Name: "cli_env"}, {Name: "cli_repl"},
		// io+copy 重设计：六复制原语（EngageOnly=false，run/engage 都可用）。
		// 无状态、无策略、无会话——三环选择/VSS 兜底/结果收集全在 star（@lib:copy）。
		{Name: "copy_fileex"}, {Name: "walk_filtered"},
		{Name: "vss_create"}, {Name: "vss_delete"}, {Name: "vss_map"},
		{Name: "vss_list"}, {Name: "disk_free"},
		// io 层2 文本快捷（io-shrink 后仅快捷，句柄层已退役）：read/write 分名。
		{Name: "file_read_text"}, {Name: "file_read_bytes"},
		{Name: "file_write_text"}, {Name: "file_write_bytes"},
		// 文本编码标准库（解码值单源 internal/common/textenc）：bytes↔str 显式转换。
		// 补充前命令输出乱码根因（command_run 把 GBK 字节塞进 str 域 → write_text
		// 静默替换 U+FFFD）：run 返 bytes（保真）、字符串消费走 decode（UTF-8）。
		{Name: "encoding_decode"}, {Name: "encoding_encode"},
	}
}

// ActionBuiltinNames returns the names of action builtins consumed by tools/ modules.
// 这是 ActionBuiltinCatalog 的 Name 投影（保序）——compile-star 编译标准库模块用。
// 单一事实来源是 ActionBuiltinCatalog；本函数签名不变，仅实现改为投影，杜绝重复清单。
func ActionBuiltinNames() []string {
	catalog := ActionBuiltinCatalog()
	names := make([]string, len(catalog))
	for i, a := range catalog {
		names[i] = a.Name
	}
	return names
}

// EngageOnlyNames 返回仅 SetEngage 注册的编排 builtin 名（out_csv/out_json/out_text/
// finalize_manifest）—— ActionBuiltinCatalog 的 EngageOnly 投影（保序）。
// 这是「哪些 builtin 需要编排侧」的单一事实来源：capability profile 派生（compile-star）、
// 与 SetRun 惰性缺名错误的消歧（loader）都从本函数派生，与运行集共享同一名册，零漂移。
// 名册的 EngageOnly 标志与 internal/engine 的 actionBuiltinTable 一致性由后者 init() 不变量
// 强制，故本投影永不与真实运行集脱节。
func EngageOnlyNames() []string {
	catalog := ActionBuiltinCatalog()
	names := []string{}
	for _, a := range catalog {
		if a.EngageOnly {
			names = append(names, a.Name)
		}
	}
	return names
}

// FullPredeclaredNameSet returns the FULL predeclared name set
// (language primitives + action builtins), used to compile standard library
// modules（stdlib 模块用全量谓词）。
// CommandSpecProvider 遍历已移除（全部采集器迁 internal/capabilities 纯 builtin，
// compile-star 在调用点另行并入 CapabilityBuiltinNames() 全表）。
func FullPredeclaredNameSet() map[string]bool {
	names := PredeclaredNameSet()
	for _, n := range ActionBuiltinNames() {
		names[n] = true
	}
	// __test_file__：引擎运行时经 runEntry 注入（struct(file,root)，供 @std:test 快照定位
	// __snapshots__ 目录）。编译期全量谓词须认得它，@std:test 框架模块才能在 .starc 字节码里
	// 引用（只补了运行期注入，编译期名集缺口由 快照功能暴露）。
	// 只在全量集：用户受限集（PredeclaredNameSet）不含，用户脚本仍不可见。
	names["__test_file__"] = true
	return names
}

// LanguagePrimitiveNames returns the names of engine language-level primitives.
// These are the ONLY predeclared names visible to user scripts after the
// aggressive migration (all collectors and action builtins moved to standard
// library modules). Both the runtime executor and the compile-star compiler
// treat exactly these names as predeclared for user scripts.
func LanguagePrimitiveNames() []string {
	return []string{
		"struct",
		"attempt",
		"print",
		"fail",
		"argv", // CLI 尾参（-- 后）→ 入口 predeclared 列表；运行时经 runEntry 注入
	}
}

// PredeclaredNameSet returns the set of predeclared names visible to user scripts.
//
// After the aggressive migration, collectors (registry_query, ...) and action
// builtins (out_csv, log, mkdir_all, ...) are NO LONGER predeclared for user
// scripts — they are only reachable via load() of standard library modules in
// starlark/lib and starlark/tools. A script referencing a bare collector name
// will fail to compile.
//
// This is the single source of truth for both the runtime executor and the
// compile-star compiler, ensuring they stay in sync.
func PredeclaredNameSet() map[string]bool {
	names := make(map[string]bool)
	for _, name := range LanguagePrimitiveNames() {
		names[name] = true
	}
	return names
}
