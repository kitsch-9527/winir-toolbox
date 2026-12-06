package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// magic is the expected magic bytes prefix for compiled Starlark programs.
const magic = "!sky"

func TestRun_CompilesMinimalStarToStarc(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()
	inputPath := filepath.Join(tmpDir, "test.star")
	outputPath := filepath.Join(tmpDir, "test.starc")

	// Write a minimal valid Starlark script
	inputSrc := `x = 42
def foo():
    return x
`
	if err := os.WriteFile(inputPath, []byte(inputSrc), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Run the compile
	err := run(inputPath, outputPath, false)
	if err != nil {
		t.Fatalf("run() failed: %v", err)
	}

	// Verify output exists
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	// Verify magic bytes
	if len(data) < 4 || string(data[:4]) != magic {
		t.Errorf("output does not start with magic bytes %q: got %q", magic, string(data[:4]))
	}
}

func TestRun_ReportsMissingInput(t *testing.T) {
	err := run("", "out.starc", false)
	if err == nil {
		t.Fatal("expected error for missing input, got nil")
	}
	if !strings.Contains(err.Error(), "input file is required") {
		t.Errorf("error message doesn't mention input requirement: %v", err)
	}
}

func TestRun_ReportsInvalidSyntax(t *testing.T) {
	tmpDir := t.TempDir()
	inputPath := filepath.Join(tmpDir, "bad.star")

	// Invalid Starlark: unterminated string
	inputSrc := `x = "unterminated`
	if err := os.WriteFile(inputPath, []byte(inputSrc), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	err := run(inputPath, filepath.Join(tmpDir, "bad.starc"), false)
	if err == nil {
		t.Fatal("expected error for invalid syntax, got nil")
	}
	if !strings.Contains(err.Error(), "compile:") {
		t.Errorf("error doesn't look like a compile error: %v", err)
	}
}

func TestRun_CompilesScriptWithLoad(t *testing.T) {
	tmpDir := t.TempDir()
	inputPath := filepath.Join(tmpDir, "main.star")
	outputPath := filepath.Join(tmpDir, "out.starc")

	// Script with load() — load is not resolved at compile time, so
	// the script compiles successfully even though the module doesn't exist.
	mainSrc := `load("//lib/helper.star", "greet")
x = greet("world")
`
	if err := os.WriteFile(inputPath, []byte(mainSrc), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Compile - should succeed even though load is resolved at runtime
	err := run(inputPath, outputPath, false)
	if err != nil {
		t.Fatalf("run() with load() failed: %v", err)
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}
	if len(data) < 4 || string(data[:4]) != magic {
		t.Errorf("output does not start with magic bytes %q: got %q", magic, string(data[:4]))
	}
}

func TestRun_StdlibModeCompilesCollectorBuiltin(t *testing.T) {
	tmpDir := t.TempDir()
	inputPath := filepath.Join(tmpDir, "reg.star")
	outputPath := filepath.Join(tmpDir, "reg.starc")
	// registry_query 是采集器 builtin——只在全量谓词里
	if err := os.WriteFile(inputPath, []byte(`q = registry_query`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(inputPath, outputPath, true); err != nil {
		t.Fatalf("run stdlib mode failed: %v", err)
	}
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 4 || string(data[:4]) != magic {
		t.Errorf("output missing magic bytes: %q", data)
	}
}

func TestRun_NonStdlibRejectsCollectorBuiltin(t *testing.T) {
	tmpDir := t.TempDir()
	inputPath := filepath.Join(tmpDir, "user.star")
	outputPath := filepath.Join(tmpDir, "user.starc")
	if err := os.WriteFile(inputPath, []byte(`q = registry_query`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(inputPath, outputPath, false); err == nil {
		t.Fatal("expected error for collector builtin in user module (restricted predicate)")
	}
}

func BenchmarkCompile(b *testing.B) {
	tmpDir := b.TempDir()
	inputPath := filepath.Join(tmpDir, "bench.star")
	outputPath := filepath.Join(tmpDir, "bench.starc")

	inputSrc := `x = 42
def foo():
    return x
`
	if err := os.WriteFile(inputPath, []byte(inputSrc), 0644); err != nil {
		b.Fatalf("failed to write input file: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := run(inputPath, outputPath, false); err != nil {
			b.Fatalf("run() failed: %v", err)
		}
	}
}
