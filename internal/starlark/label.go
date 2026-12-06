package starlark

import (
	"fmt"
	"strings"
)

// StdlibRepo 是唯一命名仓库（标准库，完整内部 predeclared）。
// OfficialRepo 是官方库（@lib，独立于 @std；纯 star，受限 predeclared）。
// 用户工程 repo 为空串（受限 predeclared）。
const (
	StdlibRepo   = "@std"
	OfficialRepo = "@lib"
)

// TestFrameworkModulePath 是 @std:test 框架模块在标准库内的路径（tools/test.star）。
// 该模块是唯一需要「模块级可变状态 + 函数递归」的 stdlib 模块：注册树 _ROOT/_CUR
// 跨裸 test()/describe()/run() 调用共享（存模块顶层），_run_node/_fail_all 是树遍历
// 函数递归。starlark-go 默认禁用两者（ExecFile 冻结 globals / 同函数二次入栈即
// "called recursively"），loader 与 compile-star 对本模块专项豁免（见
// internal/engine/loader.go 与 cmd/compile-star）。集中此处避免跨包硬编码。
const TestFrameworkModulePath = "tools/test.star"

// Label 是解析后的模块引用（canonical）。
//
// Repo 为 "@std"（标准库）、"@lib"（官方库）或 ""（用户工程）。Path 为相对仓库根路径
// （无 "//" 前缀，如 "lib/reg.star"）；Flat 为平铺模块名（@std:xxx / @lib:xxx 形式非空）。
type Label struct {
	Repo string
	Path string
	Flat string
}

// ParseLabel 解析 load 标签 → Label。
//
// 支持形式：
// - @std:reg 仓库内平铺引用（规范，模块名无扩展名）
// - @std//lib/reg.star 仓库内路径式（备用）
// - //helpers/data.star 工程内绝对
// - :sibling.star 相对导入方同目录（importerDir 给出导入方目录，"" = 仓库根）
func ParseLabel(label, importerDir string) (Label, error) {
	// 仓库引用：@repo:module（平铺）或 @repo//path（路径式）
	if strings.HasPrefix(label, "@") {
		colon := strings.IndexByte(label, ':')
		slash := strings.Index(label, "//")
		switch {
		case colon >= 0 && (slash < 0 || colon < slash):
			// @repo:module —— 平铺形式
			repo := label[:colon]
			if err := checkRepo(repo); err != nil {
				return Label{}, fmt.Errorf("invalid label %q: %v", label, err)
			}
			module := label[colon+1:]
			if module == "" {
				return Label{}, fmt.Errorf("invalid label %q: empty module name", label)
			}
			// 平铺形式必须是裸模块名：无路径分隔符、无扩展名
			if strings.ContainsAny(module, "/.") {
				return Label{}, fmt.Errorf("invalid label %q: flat target must be a bare module name", label)
			}
			return Label{Repo: repo, Flat: module}, nil
		case slash >= 0:
			// @repo//path —— 仓库内路径式
			repo := label[:slash]
			if err := checkRepo(repo); err != nil {
				return Label{}, fmt.Errorf("invalid label %q: %v", label, err)
			}
			path := label[slash+2:]
			if err := validatePath(path); err != nil {
				return Label{}, fmt.Errorf("invalid label %q: %v", label, err)
			}
			return Label{Repo: repo, Path: path}, nil
		default:
			return Label{}, fmt.Errorf("invalid label %q: malformed repo reference", label)
		}
	}

	// 工程内绝对：//path
	if strings.HasPrefix(label, "//") {
		path := label[2:]
		if err := validatePath(path); err != nil {
			return Label{}, fmt.Errorf("invalid label %q: %v", label, err)
		}
		return Label{Path: path}, nil
	}

	// 相对导入方同目录：:file
	if strings.HasPrefix(label, ":") {
		file := label[1:]
		path := file
		if importerDir != "" {
			path = importerDir + "/" + file
		}
		if err := validatePath(path); err != nil {
			return Label{}, fmt.Errorf("invalid label %q: %v", label, err)
		}
		return Label{Path: path}, nil
	}

	return Label{}, fmt.Errorf("invalid label %q: unsupported form (bare module name not allowed)", label)
}

// StdlibCandidates 返回平铺 @std 模块的候选物理路径（lib/ 优先，tools/ 兜底）。
// 仅对 @std:module 平铺标签有效；pack 阶段已保证两候选不同时存在。
func (l Label) StdlibCandidates() ([]string, error) {
	if l.Repo != StdlibRepo || l.Flat == "" {
		return nil, fmt.Errorf("StdlibCandidates only valid for flat @std labels, got %+v", l)
	}
	return []string{"lib/" + l.Flat + ".star", "tools/" + l.Flat + ".star"}, nil
}

// OfficialCandidates 返回平铺 @lib 模块的候选物理路径（official/ 平铺，无 lib/tools 分叉）。
// 仅对 @lib:module 平铺标签有效。
func (l Label) OfficialCandidates() ([]string, error) {
	if l.Repo != OfficialRepo || l.Flat == "" {
		return nil, fmt.Errorf("OfficialCandidates only valid for flat @lib labels, got %+v", l)
	}
	return []string{"official/" + l.Flat + ".star"}, nil
}

// FlatCandidates 按 repo 分派平铺标签的候选路径：@std → lib/ + tools/；@lib → official/。
// loader 的候选展开统一入口（对齐「命名规则单点」）。
func (l Label) FlatCandidates() ([]string, error) {
	switch l.Repo {
	case StdlibRepo:
		return l.StdlibCandidates()
	case OfficialRepo:
		return l.OfficialCandidates()
	}
	return nil, fmt.Errorf("FlatCandidates only valid for flat @std/@lib labels, got %+v", l)
}

// checkRepo 校验仓库名：@std（标准库）与 @lib（官方库）存在。
func checkRepo(repo string) error {
	if repo != StdlibRepo && repo != OfficialRepo {
		return fmt.Errorf("unknown repo %q (only %s and %s exist)", repo, StdlibRepo, OfficialRepo)
	}
	return nil
}

// validatePath 校验仓库内相对路径：禁止 `..`/`.` 段与空白段（逃逸由文法排除）。
func validatePath(path string) error {
	if path == "" {
		return fmt.Errorf("empty path")
	}
	for _, seg := range strings.Split(path, "/") {
		if seg == ".." || seg == "." {
			return fmt.Errorf("path %q contains %q segment (escape not allowed)", path, seg)
		}
		if seg == "" {
			return fmt.Errorf("path %q contains empty segment", path)
		}
	}
	return nil
}
