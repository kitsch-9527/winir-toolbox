package json

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestJsonRead_MissingPath(t *testing.T) {
	_, err := JsonRead(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing path param")
	}
	if err != nil && !strings.Contains(err.Error(), "json_read") {
		t.Errorf("error %q missing 'json_read' prefix", err)
	}
}

// ── 行为（临时 JSON 文件）──────────────────────────────────────────────────

func TestJsonRead_ReadFile(t *testing.T) {
	dir := t.TempDir()
	jsonFile := filepath.Join(dir, "test.json")
	os.WriteFile(jsonFile, []byte(`{"name":"hello","value":42}`), 0644)

	v, err := JsonRead(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(jsonFile)},
		{starlark.String("key"), starlark.String("name")},
	})
	if err != nil {
		t.Fatalf("JsonRead: %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != "hello" {
		t.Errorf("result = %v, want 'hello'", v)
	}
}

func TestJsonRead_NestedKey(t *testing.T) {
	dir := t.TempDir()
	jsonFile := filepath.Join(dir, "test.json")
	os.WriteFile(jsonFile, []byte(`{"path":{"backup":"C:\\backup"}}`), 0644)

	v, err := JsonRead(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(jsonFile)},
		{starlark.String("key"), starlark.String("path.backup")},
	})
	if err != nil {
		t.Fatalf("JsonRead: %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != "C:\\backup" {
		t.Errorf("result = %v, want 'C:\\backup'", v)
	}
}

func TestJsonRead_NoKeyReturnsWholeFile(t *testing.T) {
	dir := t.TempDir()
	jsonFile := filepath.Join(dir, "test.json")
	content := `{"name":"hello"}`
	os.WriteFile(jsonFile, []byte(content), 0644)

	v, err := JsonRead(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(jsonFile)},
	})
	if err != nil {
		t.Fatalf("JsonRead: %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != content {
		t.Errorf("result = %v, want whole file content", v)
	}
}

func TestJsonRead_FileNotFound(t *testing.T) {
	_, err := JsonRead(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String("nonexistent.json")},
	})
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestJsonRead_KeyNotFound(t *testing.T) {
	dir := t.TempDir()
	jsonFile := filepath.Join(dir, "test.json")
	os.WriteFile(jsonFile, []byte(`{"name":"hello"}`), 0644)

	_, err := JsonRead(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(jsonFile)},
		{starlark.String("key"), starlark.String("missing.key")},
	})
	if err == nil {
		t.Fatal("expected error for key not found in JSON")
	}
}
