package engine

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/capabilities"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// PredeclaredSet 是 builtin 注册的 set 枚举（引擎核 builtin 注册参数化）。
type PredeclaredSet int

const (
	// SetRun 是 toolbox-run 执行器的 builtin 子集：
	// 语言原语 + cli_*（@std:cli 薄封装）+ out_table + 全量采集 builtin（含 capabilities 全表）
	// + 能力层工具原语（log_impl/assert/time_format/re_match/mkdir_all/fs_move/
	// fs_remove/exe_dir/windows_trace——标准库模块顶层加载依赖）。
	// 不含 engage 编排 builtin（out_csv/out_json/out_text/finalize_manifest）——run
	// 「不需要多余能力」= 砍编排层（finalize/证据文件），不砍能力层（含工具原语，
	// 它们是 lib|tools 模块的加载依赖，砍了 load 即失败）。
	SetRun PredeclaredSet = iota
	// SetEngage 是 collect/engage 编排的 builtin 全量（SetRun + 动作 builtin）。
	SetEngage
)

// actionBuiltinDef 描述一个动作 builtin 的完整注册项：名 + EngageOnly 标志 + 构造器。
// 这是动作 builtin 的「单张带构造器的表」（implByName 与
// internal/starlark.ActionBuiltinCatalog 名册合并）——构造器闭包捕获 *StarlarkEnv，
// 故整表必须留在 internal/engine；名册（名+EngageOnly）在 internal/starlark 供 compile-star
// 编译期谓词使用（compile-star 不依赖 internal/engine）。init 不变量保证两表逐项一致
// （缺实现 / 多余实现 / EngageOnly 漂移启动即 panic）。
type actionBuiltinDef struct {
	Name       string
	EngageOnly bool
	Build      func(*StarlarkEnv) starlark.Callable
}

// actionBuiltinTable 是动作 builtin 的单一登记表（39 项，顺序对齐 ActionBuiltinCatalog）。
// 每项返回 starlark.Callable（starlark.NewBuiltin 包装 env 方法）。version 在此表——
// 修复原 actionBuiltinImpl switch 无 version case 的地雷（谁改走 switch 就 panic）。
// 与 internal/starlark.ActionBuiltinCatalog 的逐项一致性由 init() 不变量强制。
var actionBuiltinTable = []actionBuiltinDef{
	{Name: "log_impl", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("log_impl", env.starlarkLog) }},
	{Name: "assert", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("assert", env.starlarkAssert) }},
	{Name: "time_format", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("time_format", env.starlarkTimeFormat)
	}},
	{Name: "re_match", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("re_match", env.starlarkReMatch) }},
	{Name: "mkdir_all", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("mkdir_all", env.starlarkMkdirAll)
	}},
	{Name: "ticks", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("ticks", env.starlarkTicks) }},
	{Name: "out_csv", EngageOnly: true, Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_csv", env.starlarkOutCSV)
	}},
	{Name: "out_json", EngageOnly: true, Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_json", env.starlarkOutJSON)
	}},
	{Name: "out_text", EngageOnly: true, Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_text", env.starlarkOutText)
	}},
	{Name: "out_table", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_table", env.starlarkOutTable)
	}},
	{Name: "out_csv_stdout", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_csv_stdout", env.starlarkOutCSVStdout)
	}},
	{Name: "out_json_stdout", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("out_json_stdout", env.starlarkOutJSONStdout)
	}},
	{Name: "finalize_manifest", EngageOnly: true, Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("finalize_manifest", env.starlarkFinalize)
	}},
	{Name: "version", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("version", env.starlarkVersion) }},
	{Name: "fs_move", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("fs_move", env.starlarkFSMove) }},
	{Name: "fs_remove", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("fs_remove", env.starlarkFSRemove)
	}},
	{Name: "exe_dir", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("exe_dir", env.starlarkExeDir) }},
	{Name: "windows_trace", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("windows_trace", env.starlarkWindowsTrace)
	}},
	{Name: "cli_command", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("cli_command", env.starlarkCLICommand)
	}},
	{Name: "cli_flag", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("cli_flag", env.starlarkCLIFlag) }},
	{Name: "cli_arg", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("cli_arg", env.starlarkCLIArg) }},
	{Name: "cli_add", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("cli_add", env.starlarkCLIAdd) }},
	{Name: "cli_handler", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("cli_handler", env.starlarkCLIHandler)
	}},
	{Name: "cli_execute", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("cli_execute", env.starlarkCLIExecute)
	}},
	{Name: "cli_env", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("cli_env", env.starlarkCLIEnv) }},
	{Name: "cli_repl", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("cli_repl", env.starlarkCLIRepl) }},
	// io+copy 重设计：六复制原语（无状态包级 BuiltinFunc）。
	{Name: "copy_fileex", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("copy_fileex", starlarkCopyFileEx)
	}},
	{Name: "walk_filtered", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("walk_filtered", starlarkWalkFiltered)
	}},
	{Name: "vss_create", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("vss_create", starlarkVSSCreate) }},
	{Name: "vss_delete", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("vss_delete", starlarkVSSDelete) }},
	{Name: "vss_map", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("vss_map", starlarkVSSMap) }},
	{Name: "vss_list", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("vss_list", starlarkVSSList) }},
	{Name: "disk_free", Build: func(env *StarlarkEnv) starlark.Callable { return starlark.NewBuiltin("disk_free", starlarkDiskFree) }},
	// io 层2 文本快捷：read/write 分名（句柄层随 io-shrink 退役）。
	{Name: "file_read_text", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("file_read_text", env.starlarkFileReadText)
	}},
	{Name: "file_read_bytes", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("file_read_bytes", env.starlarkFileReadBytes)
	}},
	{Name: "file_write_text", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("file_write_text", env.starlarkFileWriteText)
	}},
	{Name: "file_write_bytes", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("file_write_bytes", env.starlarkFileWriteBytes)
	}},
	// 文本编码标准库（值单源 internal/common/textenc）：bytes↔str 显式转换。
	{Name: "encoding_decode", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("encoding_decode", env.starlarkEncodingDecode)
	}},
	{Name: "encoding_encode", Build: func(env *StarlarkEnv) starlark.Callable {
		return starlark.NewBuiltin("encoding_encode", env.starlarkEncodingEncode)
	}},
}

// init 不变量：actionBuiltinTable（构造器表）与 internal/starlark.ActionBuiltinCatalog
// （名册）逐项一致——名册有名字缺构造器、表有多余名字、EngageOnly 标志漂移、构造器
// 为 nil、或任一侧重复，启动即 panic（把原 RegisterPredeclared 第一次注册时的缺 impl
// panic 提前到包加载期，启动即炸）。
func init() {
	catalog := starlarkrt.ActionBuiltinCatalog()
	if len(actionBuiltinTable) != len(catalog) {
		panic(fmt.Sprintf("action builtin table %d entries != catalog %d entries", len(actionBuiltinTable), len(catalog)))
	}
	cat := make(map[string]bool, len(catalog))
	for _, a := range catalog {
		if cat[a.Name] {
			panic(fmt.Sprintf("action builtin catalog has duplicate %q", a.Name))
		}
		cat[a.Name] = a.EngageOnly
	}
	tableNames := make(map[string]bool, len(actionBuiltinTable))
	for _, b := range actionBuiltinTable {
		if tableNames[b.Name] {
			panic(fmt.Sprintf("action builtin table has duplicate %q", b.Name))
		}
		tableNames[b.Name] = true
		wantEng, ok := cat[b.Name]
		if !ok {
			panic(fmt.Sprintf("action builtin table has %q not in catalog", b.Name))
		}
		if b.EngageOnly != wantEng {
			panic(fmt.Sprintf("action builtin %q EngageOnly=%v, catalog wants %v", b.Name, b.EngageOnly, wantEng))
		}
		if b.Build == nil {
			panic(fmt.Sprintf("action builtin %q has nil Build", b.Name))
		}
	}
	for _, a := range catalog {
		if !tableNames[a.Name] {
			panic(fmt.Sprintf("action builtin %q in catalog has no impl entry", a.Name))
		}
	}
}

// RegisterPredeclared 构建并设置 env.predeclared——@std 模块可见的 Go builtin 全表。
// set 决定注册子集（见 PredeclaredSet）：
//
//	SetRun = 语言原语 + 名册中非 EngageOnly 的动作 builtin + capabilities 全表
//	SetEngage = SetRun + 4 个 EngageOnly 编排 builtin（out_csv/out_json/out_text/finalize_manifest）
//
// 动作 builtin 遍历单张带构造器的表 actionBuiltinTable（名册一致性由 init 不变量
// 强制，注册期不再查表/panic）；能力层遍历单一声明切片 capabilities.AllBuiltinDefs()。
// log 注册为 log_impl：tools/log.star 导出模块变量 "log" 遮蔽 Go builtin。
//
// 返回构建的 dict（同时写入 env.predeclared）。
func RegisterPredeclared(env *StarlarkEnv, set PredeclaredSet) starlark.StringDict {
	predeclared := make(starlark.StringDict)

	// 语言原语（两 set 共用；用户脚本唯一可见的 predeclared）
	registerLanguagePrimitives(env, predeclared)

	// 动作 builtin：遍历单张带构造器的表（SetRun 跳过 EngageOnly = 砍编排层，不砍能力层）
	for _, b := range actionBuiltinTable {
		if set == SetRun && b.EngageOnly {
			continue
		}
		predeclared[b.Name] = b.Build(env)
	}

	// v3 能力层：capabilities 全表（18 域）显式注册（签名即契约，无 CommandSpec 声明）
	for _, def := range capabilities.AllBuiltinDefs() {
		predeclared[def.Name] = starlark.NewBuiltin(def.Name, def.Fn)
	}

	env.predeclared = predeclared
	return predeclared
}

// registerLanguagePrimitives adds the language-level primitives to a predeclared dict.
func registerLanguagePrimitives(env *StarlarkEnv, predeclared starlark.StringDict) {
	predeclared["struct"] = starlark.NewBuiltin("struct", starlarkstruct.Make)
	predeclared["fail"] = starlark.NewBuiltin("fail", env.starlarkFail)
	predeclared["print"] = starlark.NewBuiltin("print", env.starlarkPrint)
	predeclared["attempt"] = starlark.NewBuiltin("attempt", env.starlarkAttempt)
}

// externalPredeclared returns the predeclared names visible to user scripts:
// only language primitives. Collectors and action builtins are reached via
// load() of standard library modules, so referencing a bare name (registry_query,
// out_csv, ...) in a user script is a compile error.
//
// It extracts the primitives from env.predeclared so builtin instances are
// created exactly once and stay consistent with LanguagePrimitiveNames.
func externalPredeclared(env *StarlarkEnv) starlark.StringDict {
	namedict := make(starlark.StringDict)
	for _, name := range starlarkrt.LanguagePrimitiveNames() {
		if v, ok := env.predeclared[name]; ok {
			namedict[name] = v
		}
	}
	return namedict
}
