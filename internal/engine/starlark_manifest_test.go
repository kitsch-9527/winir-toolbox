package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ── RunManifest basic structure ─────────────────────────────────────────────

func TestRunManifest_Collectors(t *testing.T) {
	m := NewRunManifest()
	m.AddCollector("process.list", map[string]any{"pid": int64(1234)}, 500, true, 10)
	m.AddCollector("registry.query", nil, 200, true, 5)

	collectors := m.Collectors()
	if len(collectors) != 2 {
		t.Fatalf("got %d collectors, want 2", len(collectors))
	}
	if collectors[0].Name != "process.list" {
		t.Errorf("collectors[0].Name = %q, want %q", collectors[0].Name, "process.list")
	}
	if collectors[1].Name != "registry.query" {
		t.Errorf("collectors[1].Name = %q, want %q", collectors[1].Name, "registry.query")
	}
	if collectors[0].Duration != 500 {
		t.Errorf("collectors[0].Duration = %d, want 500", collectors[0].Duration)
	}
	if collectors[0].Success != true {
		t.Errorf("collectors[0].Success = %v, want true", collectors[0].Success)
	}
	if collectors[0].Rows != 10 {
		t.Errorf("collectors[0].Rows = %d, want 10", collectors[0].Rows)
	}
}

func TestRunManifest_Outputs(t *testing.T) {
	m := NewRunManifest()
	m.AddOutput("output/process.csv", "csv", 1234)
	m.AddOutput("output/system.json", "json", 567)

	outputs := m.Outputs()
	if len(outputs) != 2 {
		t.Fatalf("got %d outputs, want 2", len(outputs))
	}
	if outputs[0].Path != "output/process.csv" {
		t.Errorf("outputs[0].Path = %q", outputs[0].Path)
	}
	if outputs[0].Format != "csv" {
		t.Errorf("outputs[0].Format = %q", outputs[0].Format)
	}
	if outputs[0].Size != 1234 {
		t.Errorf("outputs[0].Size = %d, want 1234", outputs[0].Size)
	}
}

func TestRunManifest_JSONRoundTrip(t *testing.T) {
	m := NewRunManifest()
	m.AddCollector("ps.list", nil, 100, true, 3)
	m.AddOutput("out.csv", "csv", 99)

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var restored struct {
		Collectors []CollectorRun `json:"collectors"`
		Outputs    []OutputRun    `json:"outputs"`
	}
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if len(restored.Collectors) != 1 {
		t.Fatalf("got %d collectors, want 1", len(restored.Collectors))
	}
	if restored.Collectors[0].Name != "ps.list" {
		t.Errorf("Name = %q", restored.Collectors[0].Name)
	}
	if len(restored.Outputs) != 1 {
		t.Fatalf("got %d outputs, want 1", len(restored.Outputs))
	}
	if restored.Outputs[0].Path != "out.csv" {
		t.Errorf("Path = %q", restored.Outputs[0].Path)
	}
}

// ── manifest init ───────────────────────────────────────────────────────────

func TestManifest_Initialized(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	if env.manifest == nil {
		t.Fatal("RunManifest should be initialized")
	}
	env.manifest = NewRunManifest()
}

// ── Finalize ────────────────────────────────────────────────────────────────

// TestFinalize_NoLongerEnriches verifies that Go Finalize no longer runs the
// enrich engine — enrich migrated to star (@lib:enrich). After Finalize,
// fileinfo_manifest.json must NOT exist (even with an @sha1 reference in the
// output dir); manifest.json + zip are still produced.
func TestFinalize_NoLongerEnriches(t *testing.T) {
	outputDir := t.TempDir()

	// Real file the CSV references (MZ header so fileinfo parsing succeeds).
	exePath := filepath.Join(outputDir, "bin", "svchost.exe")
	writeTestPE(t, exePath)

	// CSV inside outputDir with @sha1 + path columns, referencing exePath.
	csvPath := filepath.Join(outputDir, "process_list", "data.csv")
	if err := os.MkdirAll(filepath.Dir(csvPath), 0755); err != nil {
		t.Fatal(err)
	}
	csvContent := "@sha1,path,pid\n" + "a1b2c3d4e5f6," + exePath + ",1234\n"
	if err := os.WriteFile(csvPath, []byte(csvContent), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewRunManifest()
	m.AddCollector("ps.list", nil, 100, true, 1)
	m.AddOutput(csvPath, "csv", len(csvContent))

	if err := m.Finalize(outputDir, false); err != nil {
		t.Fatalf("Finalize failed: %v", err)
	}

	// No enrich artifacts — enrich moved to star (@lib:run → enrich(ctx)).
	if _, err := os.Stat(filepath.Join(outputDir, "fileinfo_manifest.json")); err == nil {
		t.Error("fileinfo_manifest.json should NOT be written by Go Finalize (enrich migrated to star)")
	}

	// manifest.json + zip still produced.
	if _, err := os.Stat(filepath.Join(outputDir, "manifest.json")); err != nil {
		t.Errorf("manifest.json should still be written: %v", err)
	}
	if _, err := os.Stat(outputDir + ".zip"); err != nil {
		t.Errorf("zip archive should still be written: %v", err)
	}
}

// writeTestPE writes a minimal PE-like file (MZ header) so fileinfo parsing succeeds.
func writeTestPE(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	content := make([]byte, 256)
	content[0] = 'M'
	content[1] = 'Z'
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestRunManifest_FinalizeZipsOutputDir(t *testing.T) {
	outputDir := t.TempDir()
	// Create a dummy output file
	dummyPath := filepath.Join(outputDir, "test.csv")
	if err := os.WriteFile(dummyPath, []byte("a,b\n1,2"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewRunManifest()
	m.AddCollector("test.c", nil, 100, true, 1)
	m.AddOutput(dummyPath, "csv", 6)

	if err := m.Finalize(outputDir, false); err != nil {
		t.Fatalf("Finalize failed: %v", err)
	}

	// Check zip exists
	zipPath := outputDir + ".zip"
	if _, err := os.Stat(zipPath); err != nil {
		t.Errorf("zip archive not created at %s: %v", zipPath, err)
	}
}

func TestRunManifest_FinalizeWritesManifestJSON(t *testing.T) {
	outputDir := t.TempDir()

	m := NewRunManifest()
	m.AddCollector("ps.list", map[string]any{"pid": int64(1)}, 50, true, 2)
	m.AddOutput(filepath.Join(outputDir, "out.csv"), "csv", 99)

	if err := m.Finalize(outputDir, false); err != nil {
		t.Fatalf("Finalize failed: %v", err)
	}

	// Verify manifest.json content
	mPath := filepath.Join(outputDir, "manifest.json")
	data, err := os.ReadFile(mPath)
	if err != nil {
		t.Fatal("manifest.json not found:", err)
	}

	var parsed struct {
		Collectors []CollectorRun `json:"collectors"`
		Outputs    []OutputRun    `json:"outputs"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("invalid manifest.json: %v", err)
	}
	if len(parsed.Collectors) != 1 || parsed.Collectors[0].Name != "ps.list" {
		t.Errorf("unexpected collectors in manifest.json")
	}
	if len(parsed.Outputs) != 1 {
		t.Errorf("unexpected outputs in manifest.json")
	}
}

func TestRunManifest_FinalizeCreatesZipFile(t *testing.T) {
	outputDir := t.TempDir()
	dummyPath := filepath.Join(outputDir, "test.csv")
	if err := os.WriteFile(dummyPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewRunManifest()
	m.AddCollector("test.c", nil, 100, true, 1)
	m.AddOutput(dummyPath, "csv", 4)

	if err := m.Finalize(outputDir, false); err != nil {
		t.Fatalf("Finalize failed: %v", err)
	}

	zipPath := outputDir + ".zip"
	info, err := os.Stat(zipPath)
	if err != nil {
		t.Fatal("zip file not found:", err)
	}
	if info.Size() == 0 {
		t.Error("zip file is empty")
	}
}

// TestRunManifest_FinalizeRemovesOutputDir 覆盖 removeDir=true 分支：
// zip 保留、输出目录删除（run 的默认 remove_dir=True 交付契约）。
func TestRunManifest_FinalizeRemovesOutputDir(t *testing.T) {
	outputDir := t.TempDir()
	dummyPath := filepath.Join(outputDir, "test.csv")
	if err := os.WriteFile(dummyPath, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewRunManifest()
	m.AddOutput(dummyPath, "csv", 4)

	if err := m.Finalize(outputDir, true); err != nil {
		t.Fatalf("Finalize(removeDir=true) failed: %v", err)
	}
	if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
		t.Fatalf("output dir should be removed, stat err = %v", err)
	}
	if _, err := os.Stat(outputDir + ".zip"); err != nil {
		t.Fatalf("zip should still exist after removeDir: %v", err)
	}
}

// ── Params serialization ────────────────────────────────────────────────────

func TestCollectorRun_ParamsSerialization(t *testing.T) {
	cr := CollectorRun{
		Name:     "test.c",
		Params:   map[string]any{"pid": int64(1234), "verbose": true},
		Duration: 100,
		Success:  true,
		Rows:     5,
	}
	data, err := json.Marshal(cr)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	if !strings.Contains(string(data), `"pid"`) {
		t.Errorf("params missing from JSON: %s", data)
	}
}
