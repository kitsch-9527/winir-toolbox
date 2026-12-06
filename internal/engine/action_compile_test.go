package engine

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// actionStarDirs 返回出口层（samples/action/）+ 能力层（samples/lib/）两个编译门禁根。
func actionStarDirs(root string) []string {
	return []string{
		filepath.Join(root, "samples", "action"),
		filepath.Join(root, "samples", "lib"),
	}
}

// walkStarFiles 递归枚举 dir 下全部 .star（含子目录，如 action/example_av/、
// lib/event、lib/tests/）。
func walkStarFiles(t *testing.T, dir string) []string {
	t.Helper()
	var scripts []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".star") {
			scripts = append(scripts, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return scripts
}

// TestActionPlaybooksCompile 受限谓词编译 samples/action/ + samples/lib/ 下全部 .star
// （递归，含 action/<name>/product.star 组合片段与 lib/<域>/ 原子叶子）。用户模块禁止
// 裸 builtin（采集器/动作不暴露为全局）——编译期即拦截。_ 前缀 = 内部辅助/自测，
// 编译门禁排除（_fixtures/ 天然不在门禁内；reference/ 无 .star 天然跳过）。
func TestActionPlaybooksCompile(t *testing.T) {
	root := findProjectRoot(t)
	var scripts []string
	for _, dir := range actionStarDirs(root) {
		for _, s := range walkStarFiles(t, dir) {
			if !strings.HasPrefix(filepath.Base(s), "_") {
				scripts = append(scripts, s)
			}
		}
	}
	if len(scripts) == 0 {
		t.Fatalf("no .star scripts under %v", actionStarDirs(root))
	}
	restricted := func(name string) bool { return starlarkrt.PredeclaredNameSet()[name] }
	for _, script := range scripts {
		name := filepath.Base(script)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(script)
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			_, prog, err := starlark.SourceProgramOptions(new(syntax.FileOptions), name, src, restricted)
			if err != nil {
				t.Fatalf("%s compile failed: %v", name, err)
			}
			if prog == nil {
				t.Fatalf("%s: nil program", name)
			}
		})
	}
}

// TestActionPlaybooksRejectBareBuiltins 负例：受限谓词下用户模块裸用 builtin 必须编译失败。
func TestActionPlaybooksRejectBareBuiltins(t *testing.T) {
	restricted := func(name string) bool { return starlarkrt.PredeclaredNameSet()[name] }

	bad := `reg.query(key = "HKLM\\SOFTWARE\\ExampleAV")`
	if _, _, err := starlark.SourceProgramOptions(new(syntax.FileOptions), "bad.star", []byte(bad), restricted); err == nil {
		t.Fatalf("bare builtin reg.query must NOT compile under restricted predicate")
	}

	good := `x = struct(a = 1)`
	if _, _, err := starlark.SourceProgramOptions(new(syntax.FileOptions), "good.star", []byte(good), restricted); err != nil {
		t.Fatalf("language primitives should compile: %v", err)
	}
}

// TestActionLoadLabelGuard 静态守卫：samples/action/ + samples/lib/ 下所有 .star 的
// load 标签必须指向存在的文件。
//
// 编译门禁（TestActionPlaybooksCompile）独立编译各文件、不解析 load 图，缺/改错 load 标签
// 只能运行时才炸——此测试用 regex 把 load 图的存在性提前到编译期（不真解析 Starlark）。
// // 工程内绝对标签相对 samples/（工程根）解析；: 同目录相对标签相对导入方目录解析
// （与 loader.ParseLabel 同规则）；@std: 标准库跳过。替换旧 hr_common 成员契约测试
// （hr_common 已删，产品层重组为薄入口 + product 组合片段 + fragments 片段库）。
func TestActionLoadLabelGuard(t *testing.T) {
	root := findProjectRoot(t)
	samplesRoot := filepath.Join(root, "samples")
	loadRe := regexp.MustCompile(`load\(\s*"([^"]+)"`)

	for _, dir := range actionStarDirs(root) {
		for _, p := range walkStarFiles(t, dir) {
			relFile, err := filepath.Rel(samplesRoot, p)
			if err != nil {
				t.Fatalf("rel %s: %v", p, err)
			}
			relFile = filepath.ToSlash(relFile)
			importerDir := path.Dir(relFile)
			if importerDir == "." {
				importerDir = ""
			}
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("read %s: %v", p, err)
			}
			for _, m := range loadRe.FindAllStringSubmatch(string(src), -1) {
				label := m[1]
				switch {
				case strings.HasPrefix(label, "@std"), strings.HasPrefix(label, "@lib"):
					continue // 标准库/官方库模块（@std:flat / @std//path / @lib:flat），不进工程根解析
				case strings.HasPrefix(label, "//"):
					resolved := filepath.Join(samplesRoot, filepath.FromSlash(label[2:]))
					if !fileExists(resolved) {
						t.Errorf("%s: load label %q 目标不存在: %s", relFile, label, resolved)
					}
				case strings.HasPrefix(label, ":"):
					rel := label[1:]
					if importerDir != "" {
						rel = importerDir + "/" + rel
					}
					resolved := filepath.Join(samplesRoot, filepath.FromSlash(rel))
					if !fileExists(resolved) {
						t.Errorf("%s: load label %q 目标不存在: %s", relFile, label, resolved)
					}
				default:
					t.Errorf("%s: 不支持的 load 标签形式 %q（应为 @std / // / : 前缀）", relFile, label)
				}
			}
		}
	}
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
