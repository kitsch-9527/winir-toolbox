// compile-star compiles .star Starlark scripts to .starc bytecode.
//
// Usage:
//
//	compile-star -i input.star -o output.starc
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/capabilities"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func main() {
	input := flag.String("i", "", "Input .star file (required)")
	output := flag.String("o", "", "Output file (.starc for compile, .tbp for --pack)")
	packFlag := flag.Bool("pack", false, "Pack entry + full stdlib into a .tbp container")
	stdlibRoot := flag.String("stdlib-root", "starlark", "Standard library root containing lib/ and tools/")
	encrypt := flag.Bool("encrypt", false, "Encrypt the .tbp container (AES-256-GCM)")
	keyHex := flag.String("key", "", "32-byte hex key (required with --encrypt)")
	stdlibCompile := flag.Bool("stdlib", false, "Compile with full predeclared name set (for stdlib modules)")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: -i flag is required")
		flag.Usage()
		os.Exit(1)
	}

	if *packFlag {
		out := *output
		if out == "" {
			out = "playbook.tbp"
		}
		if err := runPack(*input, out, *stdlibRoot, *encrypt, *keyHex); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	out := *output
	if out == "" {
		out = "output.starc"
	}
	if err := run(*input, out, *stdlibCompile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Compiled %s -> %s\n", *input, out)
}

// runPack 打包入口 → .tbp。
func runPack(input, output, stdlibRoot string, encrypt bool, keyHex string) error {
	var key []byte
	if encrypt {
		k, err := hex.DecodeString(keyHex)
		if err != nil {
			return fmt.Errorf("decode --key: %w", err)
		}
		if len(k) != 32 {
			return fmt.Errorf("--key must be 32 bytes (64 hex chars), got %d bytes", len(k))
		}
		key = k
	}
	data, err := pack(input, stdlibRoot, encrypt, key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, data, 0644); err != nil {
		return fmt.Errorf("write %s: %w", output, err)
	}
	fmt.Printf("Packed %s -> %s\n", input, output)
	return nil
}

// run compiles a .star file to .starc bytecode.
// input is the path to the .star source file.
// output is the path for the compiled .starc file.
// stdlibMode 用全量谓词（编译标准库模块，能引用采集器 builtin）；
// 否则用受限谓词（用户模块，裸 builtin = 编译错误）。
func run(input, output string, stdlibMode bool) error {
	if input == "" {
		return fmt.Errorf("input file is required")
	}

	// Read input source
	src, err := os.ReadFile(input)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	// Build predeclared name set from shared internal/starlark package
	var isPredeclared func(name string) bool
	if stdlibMode {
		full := fullPredeclaredSet()
		isPredeclared = func(name string) bool { return full[name] }
	} else {
		predeclared := starlarkrt.PredeclaredNameSet()
		isPredeclared = func(name string) bool { return predeclared[name] }
	}

	// Compile: parse, resolve, and compile
	_, prog, err := starlark.SourceProgramOptions(
		sourceOptions(input),
		input,
		src,
		isPredeclared,
	)
	if err != nil {
		return fmt.Errorf("compile: %w", err)
	}

	// Write compiled output
	outFile, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer outFile.Close()

	if err := prog.Write(outFile); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	return nil
}

// sourceOptions 返回编译某源码文件的 FileOptions。
// @std:test 框架模块（tools/test.star）需要 Recursion：_run_node/_fail_all 是函数
// 递归，默认递归检查拦截同函数二次入栈（"called recursively"）。与
// internal/engine/loader.go 的框架专项执行（Program.Init + Recursion）对齐——源码径与
// 字节码径的框架模块都需豁免，否则 collect/delivery（.starc 加载）跑不动。
// 其余模块保持默认（无递归）。
//
// 匹配两种路径形态：pack() 用标准库相对路径 "tools/test.star"（无前导斜杠），
// main.run() 用 "starlark/tools/test.star" 或绝对路径——精确等于模块路径，或
// 以 "/tools/test.star" 结尾都命中；其余模块不豁免。
func sourceOptions(filename string) *syntax.FileOptions {
	opts := new(syntax.FileOptions)
	p := filepath.ToSlash(filename)
	if p == starlarkrt.TestFrameworkModulePath ||
		strings.HasSuffix(p, "/"+starlarkrt.TestFrameworkModulePath) {
		opts.Recursion = true
	}
	return opts
}

// fullPredeclaredSet 返回全量谓词集（语言原语 + 动作 builtin + __test_file__ + 能力 builtin）。
// 单一并集点 = internal/capabilities.CapabilitiesPredeclaredNameSet()（消灭
// 并集三处拼装）。能力层 builtin（registry_query 等）由该函数并入——编译标准库模块
// （@std 全量谓词）需要它们；internal/starlark 不引 capabilities（防依赖环：registry
// builtin 用 internal/starlark.MarshalValue），并集点放 internal/capabilities 而非 internal/starlark。
func fullPredeclaredSet() map[string]bool {
	return capabilities.CapabilitiesPredeclaredNameSet()
}
