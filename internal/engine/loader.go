package engine

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// 本 loader 对 @std:test 框架模块（starlarkrt.TestFrameworkModulePath）专项
// 执行：该模块是唯一需要「模块级可变状态 + 函数递归」的 stdlib 模块（详见
// internal/starlark 该常量注释）。starlark-go 的 ExecFile 会深层冻结模块 globals
// （EvalError "cannot assign to element of frozen list"），且默认递归检查拦截任何
// 同函数二次入栈（"called recursively"）——故框架模块走 Program.Init 不冻结 +
// Recursion 豁免（语义与 ExecFile 完全一致，仅跳过冻结；100K stack overflow 兜底
// 仍在）。顺带允许 describe 嵌套（hooks 需要）。其余 stdlib 模块沿用 ExecFile。

// ModuleLoader 是符合 starlark-go Thread.Load 契约的模块加载器。
//
// repos 按 repo 名（"@std" / ""）提供模块内容；predeclared 按 repo 分派——
// @std 标准库拿完整内部 predeclared，// 用户工程拿受限（语言原语）。
// entry 也经 Load 加载（走项目 provider + 受限 predeclared）。
type ModuleLoader struct {
	repos       map[string]RepoProvider
	predeclared map[string]starlark.StringDict
	cache       map[string]starlark.StringDict // canonical label → 模块 globals
	loading     map[string]bool                // 环检测占位
	currentPath string                         // 当前执行模块的 canonical 路径（相对解析用）
	maxSteps    uint64
}

// NewModuleLoader 构造加载器。
// official 是 @lib 官方库的 provider（dev 可与 stdlib 同 disk root；delivery 独立 bundle）；
// officialPredeclared 是 @lib 的受限 predeclared（语言原语，纯 star 纪律——@lib 只依赖 @std + 原语）。
func NewModuleLoader(stdlib, official, project RepoProvider, stdlibPredeclared, officialPredeclared, projectPredeclared starlark.StringDict, maxSteps uint64) *ModuleLoader {
	return &ModuleLoader{
		repos: map[string]RepoProvider{
			starlarkrt.StdlibRepo:   stdlib,
			starlarkrt.OfficialRepo: official,
			"":                      project,
		},
		predeclared: map[string]starlark.StringDict{
			starlarkrt.StdlibRepo:   stdlibPredeclared,
			starlarkrt.OfficialRepo: officialPredeclared,
			"":                      projectPredeclared,
		},
		cache:    make(map[string]starlark.StringDict),
		loading:  make(map[string]bool),
		maxSteps: maxSteps,
	}
}

// Attach 将本加载器挂到 thread（thread.Load = ml.Load），
// 使模块内 load() 走本加载器。env 创建线程后调用一次。
func (ml *ModuleLoader) Attach(thread *starlark.Thread) {
	thread.Load = ml.Load
}

// Load 是 thread.Load 的回调，也是入口统一入口。
func (ml *ModuleLoader) Load(thread *starlark.Thread, label string) (starlark.StringDict, error) {
	if ml.maxSteps > 0 {
		thread.SetMaxExecutionSteps(ml.maxSteps)
	}

	importerDir := ""
	if ml.currentPath != "" {
		importerDir = path.Dir(ml.currentPath)
		if importerDir == "." {
			importerDir = "" // 仓库根模块
		}
	}
	l, err := starlarkrt.ParseLabel(label, importerDir)
	if err != nil {
		return nil, fmt.Errorf("parse label %q: %w", label, err)
	}

	candidates := []string{l.Path}
	if l.Flat != "" {
		candidates, err = l.FlatCandidates()
		if err != nil {
			return nil, fmt.Errorf("expand label %q: %w", label, err)
		}
	}

	provider, ok := ml.repos[l.Repo]
	if !ok {
		return nil, fmt.Errorf("module %q: unknown repo %q", label, l.Repo)
	}
	predeclared := ml.predeclared[l.Repo]

	for _, cand := range candidates {
		data, isBytecode, err := provider.Read(cand)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", cand, err)
		}
		canonical := starlarkrt.CanonicalKey(l.Repo, cand)
		globals, err := ml.execCanonical(thread, canonical, cand, data, isBytecode, predeclared)
		if err != nil {
			return nil, ml.wrapLoadError(l, err)
		}
		return globals, nil
	}
	return nil, fmt.Errorf("module %q not found (repo %q)", label, l.Repo)
}

// wrapLoadError 对标准库模块的"缺失 predeclared"错误包装为可操作提示
// （版本契约 ：剧本标准库比引擎新，危险方向被天然拦截后给出行动指引）。
// starlark-go 对编译程序引用缺失 predeclared 报 "predeclared variable X is uninitialized"，
// 对源码引用缺失报 "undefined: X"。
//
// 若缺失的名字恰好是 EngageOnly 编排 builtin（out_csv/out_json/out_text/finalize_manifest），
// 则真因是「此剧本需要编排侧」而非「剧本比引擎新」——给出 engage 专属行动指引
// （candidate-capability 防御纵深：捕获旧工具打的 engage 包或无 Role 的 dev 脚本误跑）。
func (ml *ModuleLoader) wrapLoadError(l starlarkrt.Label, err error) error {
	if l.Repo == starlarkrt.StdlibRepo && (strings.Contains(err.Error(), "uninitialized") || strings.Contains(err.Error(), "undefined:")) {
		for _, name := range starlarkrt.EngageOnlyNames() {
			if strings.Contains(err.Error(), name) {
				return fmt.Errorf("%v — 该剧本依赖编排侧 builtin %q（toolbox-run run 精简集不含）；请用 toolbox-engage collect 或在双击 auto-mode 下运行", err, name)
			}
		}
		return fmt.Errorf("%v — 剧本标准库需要引擎未提供的 builtin（剧本可能比引擎新）；请联系分发者重新打包或升级引擎", err)
	}
	return err
}

// execCanonical 执行（或缓存命中/环检测后拒绝）一个模块。
// canonical 是 cache/环检测键（如 "@std//lib/reg.star"）；cand 是 repo 内路径（相对解析用）。
func (ml *ModuleLoader) execCanonical(thread *starlark.Thread, canonical, cand string, data []byte, isBytecode bool, predeclared starlark.StringDict) (starlark.StringDict, error) {
	if ml.loading[canonical] {
		return nil, fmt.Errorf("cycle in load graph: %s", canonical)
	}
	if cached, ok := ml.cache[canonical]; ok {
		return cached, nil
	}

	ml.loading[canonical] = true
	prev := ml.currentPath
	ml.currentPath = cand

	var (
		globals starlark.StringDict
		err     error
	)
	if isBytecode {
		var prog *starlark.Program
		prog, err = starlark.CompiledProgram(bytes.NewReader(data))
		if err == nil {
			globals, err = prog.Init(thread, predeclared)
			// 与源码径 ExecFileOptions 对齐：模块 globals 执行后冻结。
			// @std:test 框架是唯一例外（模块级可变注册树，见文件头注释）。
			if err == nil && canonical != starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, starlarkrt.TestFrameworkModulePath) {
				globals.Freeze()
			}
		}
	} else if canonical == starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, starlarkrt.TestFrameworkModulePath) {
		// @std:test 框架模块专项执行（不冻结 + Recursion 豁免），详见本文件顶部注释。
		opts := syntax.LegacyFileOptions()
		opts.Recursion = true
		var prog *starlark.Program
		_, prog, err = starlark.SourceProgramOptions(opts, canonical, data, predeclared.Has)
		if err == nil {
			globals, err = prog.Init(thread, predeclared)
		}
	} else {
		globals, err = starlark.ExecFileOptions(syntax.LegacyFileOptions(), thread, canonical, data, predeclared)
	}

	ml.currentPath = prev
	delete(ml.loading, canonical)
	if err != nil {
		return nil, fmt.Errorf("exec %s: %w", canonical, err)
	}
	ml.cache[canonical] = globals
	return globals, nil
}
