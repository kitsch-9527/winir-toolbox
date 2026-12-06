package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// pack 构建 v2 .tbp 容器：
//
// - 用户模块（入口 + helpers）用受限谓词（仅语言原语）编译——裸 builtin = 打包期编译错误
// - 标准库模块（--stdlib-root 下 lib/ + tools/ 全部 .star）用全量谓词编译
// - 产出 v2 Bundle：Files 用户 / Stdlib 标准库，值均为 base64 .starc
//
// encrypt 时返回 "TBP2E" + AES-GCM 密文，否则 "TBP2" + JSON。
func pack(entryPath, stdlibRoot string, encrypt bool, key []byte) ([]byte, error) {
	userModules, err := walkProject(entryPath)
	if err != nil {
		return nil, err
	}
	stdlibModules, err := collectStdlib(stdlibRoot)
	if err != nil {
		return nil, err
	}
	officialModules, err := collectOfficial(stdlibRoot)
	if err != nil {
		return nil, err
	}

	// 命名空间决定 isPredeclared：用户受限 / @std 全量 / @lib 受限（纯 star 纪律）
	restricted := func(name string) bool { return starlarkrt.PredeclaredNameSet()[name] }
	fullSet := fullPredeclaredSet()
	full := func(name string) bool { return fullSet[name] }

	// Entry 相对工程根（samples 根；无 .collectroot 标记则退回入口目录，向后兼容）。
	// 与 walkProject 共用同一 ProjectEntry 约定。
	_, entryRel, err := starlarkrt.ProjectEntry(entryPath)
	if err != nil {
		return nil, err
	}
	entryCanonical := "//" + entryRel

	// 能力 profile（candidate-capability）：从三路源码的传递 load 闭包派生 role/needs，
	// 派生前不重复读盘（walkProject/collectStdlib/collectOfficial 已收齐源码）。
	profile := capabilityProfile(
		buildSourceMap(userModules, stdlibModules, officialModules),
		entryCanonical,
	)

	b := &starlarkrt.Bundle{
		Version: starlarkrt.BundleVersion,
		Entry:   entryCanonical,
		Files:   make(map[string]string, len(userModules)),
		Stdlib:  make(map[string]string, len(stdlibModules)+len(officialModules)),
		Role:    string(profile.Role),
		Needs:   profile.Needs,
	}

	for canon, src := range userModules {
		starc, err := compileModule(canon, []byte(src), restricted)
		if err != nil {
			return nil, err
		}
		b.Files[starlarkrt.CanonicalKey("", canon)] = base64.StdEncoding.EncodeToString(starc)
	}
	for rel, src := range stdlibModules {
		starc, err := compileModule(rel, []byte(src), full)
		if err != nil {
			return nil, err
		}
		b.Stdlib[starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, rel)] = base64.StdEncoding.EncodeToString(starc)
	}
	// @lib 官方库：受限谓词编译（纯 star 纪律——@lib 只依赖 @std + 语言原语，裸 builtin = 打包期错误）。
	for rel, src := range officialModules {
		starc, err := compileModule(rel, []byte(src), restricted)
		if err != nil {
			return nil, err
		}
		b.Stdlib[starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, rel)] = base64.StdEncoding.EncodeToString(starc)
	}

	if encrypt {
		return starlarkrt.EncryptTBP(b, key)
	}
	return starlarkrt.EncodeTBP(b)
}

// walkProject 遍历入口 + 用户模块 load 图，返回工程相对 canonical 路径（"example_av/main.star"）→ 源码。
// 工程根 = ProjectEntry 定位（FindProjectRoot 上溯；无 .collectroot 标记则退回入口目录，向后兼容）。
// @std 引用跳过（标准库由全量编译覆盖）。
func walkProject(entryPath string) (map[string]string, error) {
	projectRoot, entryCanonical, err := starlarkrt.ProjectEntry(entryPath)
	if err != nil {
		return nil, err
	}

	read := func(canon string) (string, error) {
		src, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(canon)))
		if err != nil {
			return "", err
		}
		return string(src), nil
	}

	modules := make(map[string]string)
	queue := []string{entryCanonical}
	for len(queue) > 0 {
		canon := queue[0]
		queue = queue[1:]
		if _, done := modules[canon]; done {
			continue
		}
		src, err := read(canon)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", canon, err)
		}
		modules[canon] = src

		labels, err := extractLoadLabels(src)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", canon, err)
		}
		for _, label := range labels {
			importerDir := path.Dir(canon)
			if importerDir == "." {
				importerDir = "" // 工程根模块
			}
			l, err := starlarkrt.ParseLabel(label, importerDir)
			if err != nil {
				return nil, fmt.Errorf("%s: parse load %q: %w", canon, label, err)
			}
			if l.Repo == starlarkrt.StdlibRepo || l.Repo == starlarkrt.OfficialRepo {
				continue // @std / @lib 不进容器用户区（@lib 由 collectOfficial 全量覆盖）
			}
			queue = append(queue, l.Path)
		}
	}
	return modules, nil
}

// extractLoadLabels 提取源码中所有 load("...") 的模块标签。
func extractLoadLabels(src string) ([]string, error) {
	f, err := syntax.LegacyFileOptions().Parse("load-deps.star", []byte(src), 0)
	if err != nil {
		return nil, err
	}
	var labels []string
	syntax.Walk(f, func(n syntax.Node) bool {
		if ls, ok := n.(*syntax.LoadStmt); ok {
			labels = append(labels, ls.ModuleName())
		}
		return true
	})
	return labels, nil
}

// collectOfficial 枚举 stdlibRoot 下 official/ 全部 .star，返回 "official/<name>.star" → 源码
// （@lib 官方库平铺目录，无 lib/tools 分叉；与 loader 的 @lib 候选一致）。
func collectOfficial(stdlibRoot string) (map[string]string, error) {
	dir := filepath.Join(stdlibRoot, "official")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil // official/ 可缺省（@lib 尚未使用时）
	}
	if err != nil {
		return nil, fmt.Errorf("read official dir %s: %w", dir, err)
	}
	official := make(map[string]string)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".star") {
			continue
		}
		rel := "official/" + e.Name()
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read official %s: %w", rel, err)
		}
		official[rel] = string(src)
	}
	return official, nil
}

// collectStdlib 枚举 stdlibRoot 下 lib/ + tools/ 全部 .star，返回 "lib/<name>.star" → 源码。
// 目录枚举、无手工清单（覆盖 MVP 期新增模块）。
func collectStdlib(stdlibRoot string) (map[string]string, error) {
	if _, err := os.Stat(stdlibRoot); err != nil {
		return nil, fmt.Errorf("stdlib root %s: %w", stdlibRoot, err)
	}
	stdlib := make(map[string]string)
	for _, sub := range []string{"lib", "tools"} {
		dir := filepath.Join(stdlibRoot, sub)
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue // 允许缺一个子目录（lib-only / tools-only）
		}
		if err != nil {
			return nil, fmt.Errorf("read stdlib dir %s: %w", dir, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".star") {
				continue
			}
			rel := sub + "/" + e.Name()
			src, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				return nil, fmt.Errorf("read stdlib %s: %w", rel, err)
			}
			stdlib[rel] = string(src)
		}
	}
	return stdlib, nil
}

// compileModule 编译源码 → .starc 字节码。isPredeclared 决定名字按 predeclared 解析
// （用户模块裸 builtin 因不在受限集而在 resolve 阶段报错）。
func compileModule(filename string, src []byte, isPredeclared func(string) bool) ([]byte, error) {
	_, prog, err := starlark.SourceProgramOptions(
		sourceOptions(filename), filename, src, isPredeclared,
	)
	if err != nil {
		return nil, fmt.Errorf("compile %s: %w", filename, err)
	}
	var buf bytes.Buffer
	if err := prog.Write(&buf); err != nil {
		return nil, fmt.Errorf("write %s: %w", filename, err)
	}
	return buf.Bytes(), nil
}
