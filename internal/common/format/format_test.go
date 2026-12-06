package format

import (
	"strings"
	"testing"
)

type testRow struct {
	Name string
	Age  int
}

func TestSerialize_CSV_HasHeaderAndRows(t *testing.T) {
	data := []testRow{{Name: "Alice", Age: 30}, {Name: "Bob", Age: 25}}
	out, err := Serialize(data, CSV)
	if err != nil {
		t.Fatalf("Serialize csv failed: %v", err)
	}

	lines := strings.Split(string(out), "\r\n")
	// BOM + header + 2 data rows + trailing empty after final \r\n
	if len(lines) < 4 {
		t.Fatalf("expected >=4 lines, got %d: %q", len(lines), string(out))
	}

	// Line 0: BOM + header
	if !strings.Contains(lines[0], "Name") || !strings.Contains(lines[0], "Age") {
		t.Errorf("header missing Name/Age in %q", lines[0])
	}
	if !strings.Contains(lines[1], "Alice") || !strings.Contains(lines[1], "30") {
		t.Errorf("row 1 missing data: %q", lines[1])
	}
	if !strings.Contains(lines[2], "Bob") || !strings.Contains(lines[2], "25") {
		t.Errorf("row 2 missing data: %q", lines[2])
	}
}

func TestSerialize_JSON_Compact(t *testing.T) {
	data := testRow{Name: "Alice", Age: 30}
	out, err := Serialize(data, JSON)
	if err != nil {
		t.Fatalf("Serialize json failed: %v", err)
	}

	s := string(out)
	if !strings.Contains(s, "Alice") || !strings.Contains(s, "30") {
		t.Errorf("json output missing data: %q", s)
	}
	// Compact JSON: no indentation
	if strings.Contains(s, "\n  ") {
		t.Errorf("json compact should not be indented: %q", s)
	}
}

func TestSerialize_JSONF_Pretty(t *testing.T) {
	data := testRow{Name: "Alice", Age: 30}
	out, err := Serialize(data, JSONF)
	if err != nil {
		t.Fatalf("Serialize jsonf failed: %v", err)
	}

	s := string(out)
	// Pretty JSON: should have indentation
	if !strings.Contains(s, "\n  ") {
		t.Errorf("jsonf should be indented, got: %q", s)
	}
	if !strings.Contains(s, "Alice") {
		t.Errorf("jsonf output missing data: %q", s)
	}
}

func TestInferFromExt_CSV(t *testing.T) {
	ft, ok := InferFromExt("output/procList.csv")
	if !ok {
		t.Fatal("InferFromExt(.csv) should be ok")
	}
	if ft != CSV {
		t.Errorf("InferFromExt(.csv) = %v, want csv", ft)
	}
}

func TestInferFromExt_JSON(t *testing.T) {
	ft, ok := InferFromExt("data/result.json")
	if !ok {
		t.Fatal("InferFromExt(.json) should be ok")
	}
	if ft != JSON {
		t.Errorf("InferFromExt(.json) = %v, want json", ft)
	}
}

func TestInferFromExt_Unknown(t *testing.T) {
	_, ok := InferFromExt("log.evtx")
	if ok {
		t.Error("InferFromExt(.evtx) should be false")
	}
}

func TestInferFromExt_NoExt(t *testing.T) {
	_, ok := InferFromExt("somefile")
	if ok {
		t.Error("InferFromExt(no-ext) should be false")
	}
}
