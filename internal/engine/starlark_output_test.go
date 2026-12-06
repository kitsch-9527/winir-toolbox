package engine

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// ── out_csv ─────────────────────────────────────────────────────────────────

func TestOutCSV_WritesToFile(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1"}, {"name": "bar", "val": "2"}]
out.csv(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "name") || !strings.Contains(content, "foo") {
		t.Errorf("CSV missing expected columns/values: %q", content)
	}
}

func TestOutCSV_WithHeadersDict(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1"}]
headers = {"en": "name,val", "zh": "名称,值"}
out.csv(data, %q, headers=headers)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "name,val") {
		t.Errorf("CSV should use English headers: %q", content)
	}
	if !strings.Contains(content, "foo,1") {
		t.Errorf("CSV data should be aligned with header: %q", content)
	}
}

func TestOutCSV_WithHeadersDictChinese(t *testing.T) {
	env, err := NewStarlarkEnv("zh")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data =[{"名称": "foo", "值": "1"}]
headers = {"en": "name,val", "zh": "名称,值"}
out.csv(data, %q, headers=headers)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "名称,值") {
		t.Errorf("CSV should use Chinese headers: %q", content)
	}
	if !strings.Contains(content, "foo,1") {
		t.Errorf("CSV data should be aligned with Chinese headers: %q", content)
	}
}

func TestOutCSV_WithBOM(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo"}]
out.csv(data, %q, bom=True)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	if len(b) < 3 || b[0] != 0xEF || b[1] != 0xBB || b[2] != 0xBF {
		t.Errorf("expected UTF-8 BOM at start, got %x", b[:3])
	}
}

func TestOutCSV_WithCustomSep(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1"}]
out.csv(data, %q, sep="|")
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "foo|1") {
		t.Errorf("CSV should use pipe separator: %q", content)
	}
}

func TestOutCSV_EmptyData(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data =[]
out.csv(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Fatal("output file should exist even with empty data:", err)
	}
}

func TestOutCSV_ColumnOrderFromHeaders(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1", "x": "extra"}]
headers = {"en": "x,name"}
out.csv(data, %q, headers=headers)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}
	// Headers define the columns; "val" is excluded since not in headers
	if lines[0] != "x,name" {
		t.Errorf("header line = %q, want %q", lines[0], "x,name")
	}
	if lines[1] != "extra,foo" {
		t.Errorf("data line = %q, want %q", lines[1], "extra,foo")
	}
}

func TestOutCSV_ColumnOrderAlphabeticalNoHeaders(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.csv")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1", "x": "extra"}]
out.csv(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}
	if lines[0] != "name,val,x" {
		t.Errorf("header line = %q, want %q (alphabetical)", lines[0], "name,val,x")
	}
	if lines[1] != "foo,1,extra" {
		t.Errorf("data line = %q, want %q", lines[1], "foo,1,extra")
	}
}

// ── out_json ────────────────────────────────────────────────────────────────

func TestOutJSON_WritesToFile(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.json")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": 1}]
out.json(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "foo") || !strings.Contains(content, "1") {
		t.Errorf("JSON missing expected values: %q", content)
	}
}

func TestOutJSON_DefaultIndent(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.json")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo"}]
out.json(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	if !strings.Contains(string(b), "  ") {
		t.Errorf("expected indented JSON (2 spaces), got: %q", string(b))
	}
}

func TestOutJSON_CustomIndent(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.json")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo"}]
out.json(data, %q, indent=4)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "    ") {
		t.Errorf("expected 4-space indentation, got: %q", content)
	}
}

// ── out_text ────────────────────────────────────────────────────────────────

func TestOutText_WritesToFile(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.txt")
	src := fmt.Sprintf(`
load("@std:out", "out")
data = [{"name": "foo", "val": "1"}, {"name": "bar", "val": "2"}]
out.text(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("output file not written:", err)
	}
	content := string(b)
	if !strings.Contains(content, "name: foo") || !strings.Contains(content, "val: 1") {
		t.Errorf("text missing expected key:val pairs: %q", content)
	}
	if !strings.Contains(content, "---") {
		t.Errorf("text expected row separator '---': %q", content)
	}
}

func TestOutText_EmptyData(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	outPath := filepath.Join(t.TempDir(), "output.txt")
	src := fmt.Sprintf(`
load("@std:out", "out")
data =[]
out.text(data, %q)
`, outPath)
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Fatal("output file should exist even with empty data:", err)
	}
}

// ── out_csv_stdout / out_json_stdout（stdout 数据导出）───────────────

// captureStdout 重定向 os.Stdout 到 pipe，执行 fn 后还原，返回捕获文本。
func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	runErr := fn()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	if runErr != nil {
		t.Fatalf("fn: %v", runErr)
	}
	return string(out)
}

func TestOutCSVStdout_WritesToStdout(t *testing.T) {
	env := newTestEnv(t)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("utf8")
	src := `
load("@std:out", "out")
data = [{"name": "foo", "val": "1"}]
out.csv_stdout(data)
`
	out := captureStdout(t, func() error {
		return runSource(env, "test.star", []byte(src))
	})
	if !strings.Contains(out, "name") || !strings.Contains(out, "foo") {
		t.Errorf("CSV stdout missing expected columns/values: %q", out)
	}
	if len(env.manifest.Outputs()) != 0 {
		t.Errorf("out_csv_stdout 不应记 manifest，got %d outputs", len(env.manifest.Outputs()))
	}
}

func TestOutJSONStdout_WritesToStdout(t *testing.T) {
	env := newTestEnv(t)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("utf8")
	src := `
load("@std:out", "out")
data = [{"name": "foo", "val": 1}]
out.json_stdout(data)
`
	out := captureStdout(t, func() error {
		return runSource(env, "test.star", []byte(src))
	})
	if !strings.Contains(out, "foo") || !strings.Contains(out, "1") {
		t.Errorf("JSON stdout missing expected values: %q", out)
	}
	if len(env.manifest.Outputs()) != 0 {
		t.Errorf("out_json_stdout 不应记 manifest，got %d outputs", len(env.manifest.Outputs()))
	}
}

func TestOutJSONStdout_DefaultIndent(t *testing.T) {
	env := newTestEnv(t)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("utf8")
	src := `
load("@std:out", "out")
data = [{"name": "foo"}]
out.json_stdout(data)
`
	out := captureStdout(t, func() error {
		return runSource(env, "test.star", []byte(src))
	})
	if !strings.Contains(out, "  ") {
		t.Errorf("expected indented JSON (2 spaces), got: %q", out)
	}
}

// TestOutCSVStdout_EmptySepErrors sep="" 不得 panic（[]rune("")[0] 越界），应返回错误。
func TestOutCSVStdout_EmptySepErrors(t *testing.T) {
	env := newTestEnv(t)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("utf8")
	src := `
load("@std:out", "out")
data = [{"name": "foo"}]
out.csv_stdout(data, sep = "")
`
	err := runSource(env, "test.star", []byte(src))
	if err == nil {
		t.Fatalf("out_csv_stdout sep=\"\" 应报错而非静默成功")
	}
	if !strings.Contains(err.Error(), "sep") {
		t.Errorf("错误应提及 sep，got: %v", err)
	}
}

// TestOutJSONStdout_NegativeIndentErrors indent=-1 不得 panic（strings.Repeat 负计数），应返回错误。
func TestOutJSONStdout_NegativeIndentErrors(t *testing.T) {
	env := newTestEnv(t)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("utf8")
	src := `
load("@std:out", "out")
data = [{"name": "foo"}]
out.json_stdout(data, indent = -1)
`
	err := runSource(env, "test.star", []byte(src))
	if err == nil {
		t.Fatalf("out_json_stdout indent=-1 应报错而非静默成功")
	}
	if !strings.Contains(err.Error(), "indent") {
		t.Errorf("错误应提及 indent，got: %v", err)
	}
}

// ── serializeTable（对齐表格渲染，直测纯函数；此前 renderTable 未直测）───

func TestSerializeTable_Dict(t *testing.T) {
	d := starlark.NewDict(2)
	d.SetKey(starlark.String("b"), starlark.String("2"))
	d.SetKey(starlark.String("a"), starlark.String("1"))
	got := string(serializeTable(d))
	// 键排序，值按最大键宽对齐（a/b 宽 1 → "a 1"）
	want := "a  1\nb  2\n"
	if got != want {
		t.Errorf("dict table = %q, want %q", got, want)
	}
}

func TestSerializeTable_ListOfDicts(t *testing.T) {
	d1 := starlark.NewDict(2)
	d1.SetKey(starlark.String("name"), starlark.String("foo"))
	d1.SetKey(starlark.String("val"), starlark.String("1"))
	d2 := starlark.NewDict(2)
	d2.SetKey(starlark.String("name"), starlark.String("bar"))
	d2.SetKey(starlark.String("val"), starlark.String("2"))
	lst := starlark.NewList([]starlark.Value{d1, d2})
	got := string(serializeTable(lst))
	for _, want := range []string{"name", "val", "foo", "bar", "--"} {
		if !strings.Contains(got, want) {
			t.Errorf("list-of-dicts table missing %q: %q", want, got)
		}
	}
}

func TestSerializeTable_ListOfScalars(t *testing.T) {
	lst := starlark.NewList([]starlark.Value{starlark.String("a"), starlark.String("b")})
	if got := string(serializeTable(lst)); got != "a\nb\n" {
		t.Errorf("scalar list table = %q, want %q", got, "a\nb\n")
	}
}

func TestSerializeTable_Scalar(t *testing.T) {
	if got := string(serializeTable(starlark.String("hello"))); got != "hello\n" {
		t.Errorf("scalar table = %q, want %q", got, "hello\n")
	}
}

// ── writeFileWithRecord（写+记录 seam：证据文件唯一写路径 + manifest 产物记录）──

func TestWriteFileWithRecord_RecordsManifest(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	outPath := filepath.Join(t.TempDir(), "out.csv")
	content := "a,b\n1,2\n"
	if err := env.writeFileWithRecord(outPath, []byte(content), "csv", false); err != nil {
		t.Fatalf("writeFileWithRecord: %v", err)
	}
	outs := env.manifest.Outputs()
	if len(outs) != 1 {
		t.Fatalf("got %d manifest outputs, want 1", len(outs))
	}
	if outs[0].Path != outPath || outs[0].Format != "csv" || outs[0].Size != len(content) {
		t.Errorf("output = %+v, want path=%q format=csv size=%d", outs[0], outPath, len(content))
	}
}

func TestWriteFileWithRecord_WritesBOM(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	outPath := filepath.Join(t.TempDir(), "out.csv")
	if err := env.writeFileWithRecord(outPath, []byte("a,b\n"), "csv", true); err != nil {
		t.Fatalf("writeFileWithRecord: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal("file not written:", err)
	}
	if len(b) < 3 || b[0] != 0xEF || b[1] != 0xBB || b[2] != 0xBF {
		t.Errorf("expected UTF-8 BOM at start, got %x", b[:3])
	}
}

// ── Global registration ─────────────────────────────────────────────────────

func TestOutputBuiltins_Registered(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	for _, name := range []string{"out_csv", "out_json", "out_text"} {
		if _, ok := env.predeclared[name]; !ok {
			t.Errorf("missing output builtin in predeclared: %s", name)
		}
	}
}

func TestOutputBuiltins_Callable(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv failed: %v", err)
	}
	for _, name := range []string{"out_csv", "out_json", "out_text"} {
		b, ok := env.predeclared[name].(*starlark.Builtin)
		if !ok {
			t.Fatalf("%s is not a *starlark.Builtin", name)
		}
		_ = b
	}
}

// TestThreadPrint_GoesToStderrGBK print 经 stdio 写 stderr（不污染 stdout），按 SetEncoding 编码。
func TestThreadPrint_GoesToStderrGBK(t *testing.T) {
	env := newTestEnv(t)
	var errBuf, outBuf bytes.Buffer
	stdio.SetErrOutput(&errBuf)
	defer stdio.SetErrOutput(os.Stderr)
	stdio.SetOutput(&outBuf)
	defer stdio.SetOutput(os.Stdout)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("gbk")

	src := `print("中文消息")`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	if len(outBuf.Bytes()) != 0 {
		t.Errorf("print 不得写 stdout（会污染 out_*_stdout 管道），got %q", outBuf.Bytes())
	}
	got := errBuf.Bytes()
	if !bytes.Contains(got, []byte("[print]")) {
		t.Errorf("print stderr 应含 [print] 前缀，got %q", got)
	}
	// GBK：中=D6D0 文=CEC4
	if !bytes.Contains(got, []byte{0xD6, 0xD0, 0xCE, 0xC4}) {
		t.Errorf("print stderr 应为 GBK（D6D0CEC4），got %q", got)
	}
	if bytes.Contains(got, []byte("中文消息")) {
		t.Errorf("print stderr 不应为 UTF-8，got %q", got)
	}
}

// TestStarlarkLog_GoesToStderrGBK log.write 经 stdio 写 stderr，按 SetEncoding 编码。
func TestStarlarkLog_GoesToStderrGBK(t *testing.T) {
	env := newTestEnv(t)
	var errBuf bytes.Buffer
	stdio.SetErrOutput(&errBuf)
	defer stdio.SetErrOutput(os.Stderr)
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	stdio.SetEncoding("gbk")

	src := `load("@std:log", "log")
log.write("info", "中文消息")`
	if err := runSource(env, "test.star", []byte(src)); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}
	got := errBuf.Bytes()
	if !bytes.Contains(got, []byte("[info]")) {
		t.Errorf("log stderr 应含 [info] 前缀，got %q", got)
	}
	if !bytes.Contains(got, []byte{0xD6, 0xD0, 0xCE, 0xC4}) {
		t.Errorf("log stderr 应为 GBK（D6D0CEC4），got %q", got)
	}
	if bytes.Contains(got, []byte("中文消息")) {
		t.Errorf("log stderr 不应为 UTF-8，got %q", got)
	}
}
