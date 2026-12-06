package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
)

// ── ：@std:dns/@std:os 标准库模块 + samples/action/cli/ 10 文件命令树 ─────

// TestStdlib_DnsOsModules 验证 @std:dns/@std:os 模块（发现的硬缺口）：
// 项目模块受限谓词不能裸调 dns_cache/os_info/os_memory（编译错误），必须经
// 标准库模块暴露；模块把 builtin 经 err.safe 包成 Result，unwrap_or 兜底。
func TestStdlib_DnsOsModules(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"dns.cache", `load("@std:dns", "dns")
r = dns.cache().unwrap_or([])
got = type(r)`, "list"},
		{"os.info", `load("@std:os", "os")
r = os.info().unwrap_or({})
got = type(r)`, "dict"},
		{"os.memory", `load("@std:os", "os")
r = os.memory().unwrap_or({})
got = type(r)`, "dict"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := newTestEnv(t)
			if err := runSource(env, "main.star", []byte(c.src)); err != nil {
				t.Fatalf("runSource: %v", err)
			}
			if v := env.Globals()["got"]; v == nil || v.String() != `"`+c.want+`"` {
				t.Errorf("got = %v, want %q", v, c.want)
			}
		})
	}
}

// TestSamplesCLI_DomainModulesShape 验证 samples/action/cli/<域>.star 的域模块形态
// （Step 1：starlark-go load() 不能改名，绑定名必须匹配导出名）：
// 每域文件导出 <域>_cmds = struct(register = register)。
func TestSamplesCLI_DomainModulesShape(t *testing.T) {
	root := findProjectRoot(t)
	samplesRoot := filepath.Join(root, "samples")
	for _, d := range []struct{ mod, export string }{
		{"fs", "fs_cmds"}, {"ps", "ps_cmds"}, {"net", "net_cmds"}, {"svc", "svc_cmds"},
		{"dns", "dns_cmds"}, {"os", "os_cmds"}, {"sys", "sys_cmds"}, {"util", "util_cmds"},
		{"startup", "startup_cmds"},
	} {
		t.Run(d.mod, func(t *testing.T) {
			env := newTestEnv(t)
			if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), NewDiskProvider(samplesRoot),
				"//action/cli/"+d.mod+".star"); err != nil {
				t.Fatalf("load //action/cli/%s.star: %v", d.mod, err)
			}
			v := env.Globals()[d.export]
			if v == nil {
				t.Fatalf("//action/cli/%s.star 未导出 %s", d.mod, d.export)
			}
			if v.Type() != "struct" {
				t.Errorf("%s type = %s, want struct", d.export, v.Type())
			}
		})
	}
}

// TestSamplesCLI_MainEntry_ExecutesVersion 端到端：main.star 全树组装
// （9 域 register + root 全局 persistent flag）+ util version 命令执行。
// argv 经 runEntry 注入，_entry() 走 cli.execute 分支——验证 10 文件命令树
// 编译/组装/分派全链。
func TestSamplesCLI_MainEntry_ExecutesVersion(t *testing.T) {
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	root := findProjectRoot(t)
	env := newTestEnv(t)
	if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), NewDiskProvider(filepath.Join(root, "samples")),
		"//action/cli/main.star", []string{"util", "version"}); err != nil {
		t.Fatalf("run main.star: %v", err)
	}
}

// TestSamplesCLI_FsCopy 验证 `fs copy` 迁 @lib:copy后的语义保持：
// - 文件源 → copy_file（dest 目录语义：basename 追加），dest 目录不存在时创建
// （旧 fs.copy 的 EnsureDir 语义，copy_file 不建父目录需 fs.mkdir 兜底）；
// - 正斜杠源路径 → basename 归一后落盘（对齐 copy_dir 的入口规整——旧 fs.copy 用
// filepath.Base 本就斜杠无关，迁移后不能回退）。
func TestSamplesCLI_FsCopy(t *testing.T) {
	root := findProjectRoot(t)
	samplesRoot := filepath.Join(root, "samples")
	srcDir := t.TempDir()
	dstDir := filepath.Join(t.TempDir(), "sub", "dest") // 不存在的嵌套 dest
	srcFile := filepath.Join(srcDir, "a.txt")
	if err := os.WriteFile(srcFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	env := newTestEnv(t)
	// 正斜杠源 + 不存在 dest：应创建 dest 并落 a.txt（非嵌套源目录）。
	if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), NewDiskProvider(samplesRoot),
		"//action/cli/main.star", []string{"fs", "copy", filepath.ToSlash(srcFile), filepath.ToSlash(dstDir)}); err != nil {
		t.Fatalf("fs copy: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dstDir, "a.txt"))
	if err != nil {
		t.Fatalf("copied file missing (dest dir should be created + basename appended): %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("content = %q, want hello", data)
	}
}

// TestSamplesCLI_ArgValidation 验证 CLI 层对必填位置参数的校验（review 修复）：
// 缺参时 cobra/handler 报错——而非 handler 把 ctx.arg() 的 None 传给 builtin，
// 被 err.safe 吞掉 → 静默空输出 + exit 0（显式优于隐式）。
// fs list/tree/find 的 path 是 builtin 必填参数；fs find 的 pattern 同是必填位置参数
// （matrix 契约 fs find <root> <pattern>）；ps find 需 name 或 --pid 至少其一。
func TestSamplesCLI_ArgValidation(t *testing.T) {
	root := findProjectRoot(t)
	samplesRoot := filepath.Join(root, "samples")
	cases := []struct {
		name string
		argv []string
	}{
		{"fs list 缺 path", []string{"fs", "list"}},
		{"fs tree 缺 path", []string{"fs", "tree"}},
		{"fs find 缺 path", []string{"fs", "find"}},
		{"fs find 缺 pattern", []string{"fs", "find", "C:/"}},
		{"ps find 缺 name/pid", []string{"ps", "find"}},
		{"ps find 空 name", []string{"ps", "find", ""}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := newTestEnv(t)
			if err := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), NewDiskProvider(samplesRoot),
				"//action/cli/main.star", c.argv); err == nil {
				t.Fatal("期望缺参报错，得到 nil（静默空输出，错误被 err.safe 吞掉）")
			}
		})
	}
}
