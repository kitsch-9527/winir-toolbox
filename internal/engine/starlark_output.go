package engine

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/common"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// ── 输出 seam（serialize → write；out_* builtin 只留格式差异）─────────────────
//
// 所有 out_* builtin 共享两条写 seam：
// - writeFileWithRecord：证据文件的唯一「写+记录」seam（创建 / 可选 BOM / 写入 /
// manifest 产物记录）——此前 stat→AddOutput 块在 out_csv/out_json/out_text 逐字复制 3 份。
// - writeStdout：stdout 导出的唯一写 seam（经 stdio 编码感知 writer，不记 manifest）。
//
// 各 builtin 只负责：解析参数 + 选序列化器 + 选写 seam。格式策略（header/BOM/缩进/
// 分隔行）改动只碰对应序列化器，不再 3-6 处同步。

// writeFileWithRecord 创建 path、（可选）写 UTF-8 BOM、写入 data，并在 manifest 记录产物。
func (env *StarlarkEnv) writeFileWithRecord(path string, data []byte, format string, bom bool) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer f.Close()

	if bom {
		if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
			return fmt.Errorf("write BOM: %w", err)
		}
	}
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	// 声明即契约——不声明无输出，report source 由 @std:report 会话星侧维护。
	if env.manifest != nil {
		info, _ := os.Stat(path)
		size := 0
		if info != nil {
			size = int(info.Size())
		}
		env.manifest.AddOutput(path, format, size)
	}
	return nil
}

// writeStdout 把字节经 stdio 编码感知 writer 写到 stdout（run 现场查看/管道输出）。
func writeStdout(data []byte) error {
	w := stdio.EncodingWriter(os.Stdout, stdio.Enc(stdio.Encoding))
	_, err := w.Write(data)
	return err
}

// serializeCSV 把行数据序列化为 CSV 字节（表头 + 数据行，列序来自 csvColumns）。
// 空 sep 返回错误（统一 out_csv 与 out_csv_stdout 的校验，修掉 out_csv sep="" 的
// []rune("")[0] 越界 panic）。
func serializeCSV(rows []map[string]string, cols []string, headerLine, sep string) ([]byte, error) {
	if sep == "" {
		return nil, fmt.Errorf("sep must be non-empty, got %q", sep)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Comma = []rune(sep)[0]

	if headerLine != "" {
		if err := w.Write(strings.Split(headerLine, sep)); err != nil {
			return nil, err
		}
	} else if len(cols) > 0 {
		if err := w.Write(cols); err != nil {
			return nil, err
		}
	}
	for _, row := range rows {
		record := make([]string, len(cols))
		for j, col := range cols {
			record[j] = row[col]
		}
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// serializeJSON 把 go 值序列化为缩进 JSON 字节。
func serializeJSON(goData any, indent int) ([]byte, error) {
	indentStr := strings.Repeat(" ", indent)
	return json.MarshalIndent(goData, "", indentStr)
}

// serializeText 把 list[dict] 序列化为 "key: val" 块（行间 --- 分隔，键排序）。
// 非 dict 行或非字符串键返回错误——静默跳过会产出空证据文件。
func serializeText(data *starlark.List) ([]byte, error) {
	var buf strings.Builder
	for i := 0; i < data.Len(); i++ {
		dict, ok := data.Index(i).(*starlark.Dict)
		if !ok {
			return nil, fmt.Errorf("row %d: want dict, got %s", i, data.Index(i).Type())
		}
		items := dict.Items()
		for _, item := range items {
			if _, ok := item[0].(starlark.String); !ok {
				return nil, fmt.Errorf("row %d: dict key must be string, got %s", i, item[0].Type())
			}
		}
		if i > 0 {
			buf.WriteString("---\n")
		}
		sort.Slice(items, func(a, b int) bool {
			return string(items[a][0].(starlark.String)) < string(items[b][0].(starlark.String))
		})
		for _, item := range items {
			k := string(item[0].(starlark.String))
			v := starlarkrt.ValueToString(item[1])
			buf.WriteString(fmt.Sprintf("%s: %s\n", k, v))
		}
	}
	return []byte(buf.String()), nil
}

// serializeTable 把 starlark 值渲染为对齐表格字节（renderTable 的 buffer 版，可直测）。
func serializeTable(data starlark.Value) []byte {
	var buf bytes.Buffer
	renderTable(&buf, data)
	return buf.Bytes()
}

// ── out_csv ─────────────────────────────────────────────────────────────────

// starlarkOutCSV writes data as CSV to a file.
//
//	out_csv(data, path, headers=None, bom=False, sep=",")
//
// data: list[dict] — each dict becomes a row.
// path: str — output file path.
// headers: optional dict[lang]str — language-keyed header row strings.
//
//	If given, env.lang selects the header row. Falls back to first available.
//
// bom: bool — if True, write UTF-8 BOM (0xEFBBBF) before header.
// sep: str — column separator (default ",").
func (env *StarlarkEnv) starlarkOutCSV(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data *starlark.List
	var path starlark.String
	var headersDict *starlark.Dict
	bom := false
	sep := starlark.String(",")

	if err := starlark.UnpackArgs("out_csv", args, kwargs,
		"data", &data,
		"path", &path,
		"headers?", &headersDict,
		"bom?", &bom,
		"sep?", &sep,
	); err != nil {
		return starlark.None, fmt.Errorf("out_csv: %w", err)
	}

	sepStr := string(sep)
	rows, allKeys, err := csvRows(data)
	if err != nil {
		return starlark.None, fmt.Errorf("out_csv: %w", err)
	}
	cols, headerLine := env.csvColumns(headersDict, allKeys, sepStr)
	payload, err := serializeCSV(rows, cols, headerLine, sepStr)
	if err != nil {
		return starlark.None, fmt.Errorf("out_csv: %w", err)
	}
	if err := env.writeFileWithRecord(string(path), payload, "csv", bom); err != nil {
		return starlark.None, fmt.Errorf("out_csv: %w", err)
	}
	return starlark.None, nil
}

// csvRows 把 starlark list[dict] 转成 []map[string]string，并收集全部列键（抽出复用）。
// 非 dict 行或非字符串键返回错误——静默跳过会产出缺行/空证据文件。
func csvRows(data *starlark.List) ([]map[string]string, map[string]bool, error) {
	rows := make([]map[string]string, data.Len())
	allKeys := make(map[string]bool)
	for i := 0; i < data.Len(); i++ {
		dict, ok := data.Index(i).(*starlark.Dict)
		if !ok {
			return nil, nil, fmt.Errorf("row %d: want dict, got %s", i, data.Index(i).Type())
		}
		row := make(map[string]string, dict.Len())
		for _, item := range dict.Items() {
			k, ok := item[0].(starlark.String)
			if !ok {
				return nil, nil, fmt.Errorf("row %d: dict key must be string, got %s", i, item[0].Type())
			}
			row[string(k)] = starlarkrt.ValueToString(item[1])
			allKeys[string(k)] = true
		}
		rows[i] = row
	}
	return rows, allKeys, nil
}

// csvColumns 确定列序与表头行（抽出复用）：
// headers dict 提供时，其 split 部分定义列顺序（不在 headers 的键被省略）；
// 否则按全部数据键字母序。
func (env *StarlarkEnv) csvColumns(headersDict *starlark.Dict, allKeys map[string]bool, sep string) ([]string, string) {
	if headersDict != nil {
		// Resolve language-specific header line via the single localization picker
		// (exact lang → en → zh → any) — centralizes selection in LocalizedText.PickLang.
		lt := common.LocalizedText{}
		for _, item := range headersDict.Items() {
			if k, ok := item[0].(starlark.String); ok {
				lt[string(k)] = starlarkrt.ValueToString(item[1])
			}
		}
		headerLine := lt.PickLang(env.lang)
		cols := strings.Split(headerLine, sep)
		return cols, headerLine
	}
	cols := make([]string, 0, len(allKeys))
	for k := range allKeys {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	return cols, ""
}

// ── out_csv_stdout（stdout CSV，run 现场查看/管道输出）────────────────

// starlarkOutCSVStdout 把 data 序列化为 CSV 写到 stdout（经 stdio 编码）。
//
//	out_csv_stdout(data, headers=None, sep=",")
//
// 不写文件、不记 manifest（stdout 非证据文件）。列确定逻辑与 out_csv 复用
// （csvRows/csvColumns）；行转换/表头/列序语义与 out_csv 一致。
func (env *StarlarkEnv) starlarkOutCSVStdout(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data *starlark.List
	var headersDict *starlark.Dict
	sep := starlark.String(",")
	if err := starlark.UnpackArgs("out_csv_stdout", args, kwargs,
		"data", &data,
		"headers?", &headersDict,
		"sep?", &sep,
	); err != nil {
		return starlark.None, fmt.Errorf("out_csv_stdout: %w", err)
	}
	sepStr := string(sep)
	rows, allKeys, err := csvRows(data)
	if err != nil {
		return starlark.None, fmt.Errorf("out_csv_stdout: %w", err)
	}
	cols, headerLine := env.csvColumns(headersDict, allKeys, sepStr)
	payload, err := serializeCSV(rows, cols, headerLine, sepStr)
	if err != nil {
		return starlark.None, fmt.Errorf("out_csv_stdout: %w", err)
	}
	if err := writeStdout(payload); err != nil {
		return starlark.None, fmt.Errorf("out_csv_stdout: write: %w", err)
	}
	return starlark.None, nil
}

// ── out_json_stdout（stdout JSON，run 现场查看/管道输出）──────────────

// starlarkOutJSONStdout 把 data 序列化为缩进 JSON 写到 stdout（经 stdio 编码）。
//
//	out_json_stdout(data, indent=2)
//
// 不写文件、不记 manifest（stdout 非证据文件）。
func (env *StarlarkEnv) starlarkOutJSONStdout(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Value
	indent := 2
	if err := starlark.UnpackArgs("out_json_stdout", args, kwargs,
		"data", &data,
		"indent?", &indent,
	); err != nil {
		return starlark.None, fmt.Errorf("out_json_stdout: %w", err)
	}
	if indent < 0 {
		return starlark.None, fmt.Errorf("out_json_stdout: indent must be >= 0, got %d", indent)
	}
	switch data.(type) {
	case *starlark.List, *starlark.Dict:
		// valid
	default:
		return starlark.None, fmt.Errorf("out_json_stdout: data must be list or dict, got %s", data.Type())
	}
	goData := starlarkrt.FromStarlark(data)
	payload, err := serializeJSON(goData, indent)
	if err != nil {
		return starlark.None, fmt.Errorf("out_json_stdout: marshal: %w", err)
	}
	if err := writeStdout(payload); err != nil {
		return starlark.None, fmt.Errorf("out_json_stdout: write: %w", err)
	}
	return starlark.None, nil
}

// ── out_json ────────────────────────────────────────────────────────────────

// starlarkOutJSON writes data as indented JSON to a file.
//
//	out_json(data, path, indent=2)
//
// data: list[dict] or dict — marshalled as JSON array or object.
// path: str — output file path.
// indent: int — indentation spaces (default 2).
func (env *StarlarkEnv) starlarkOutJSON(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Value
	var path starlark.String
	indent := 2

	if err := starlark.UnpackArgs("out_json", args, kwargs,
		"data", &data,
		"path", &path,
		"indent?", &indent,
	); err != nil {
		return starlark.None, fmt.Errorf("out_json: %w", err)
	}
	if indent < 0 {
		return starlark.None, fmt.Errorf("out_json: indent must be >= 0, got %d", indent)
	}

	// Ensure data is a list or dict for valid JSON output
	switch data.(type) {
	case *starlark.List, *starlark.Dict:
		// valid
	default:
		return starlark.None, fmt.Errorf("out_json: data must be list or dict, got %s", data.Type())
	}

	goData := starlarkrt.FromStarlark(data)
	payload, err := serializeJSON(goData, indent)
	if err != nil {
		return starlark.None, fmt.Errorf("out_json: marshal: %w", err)
	}
	if err := env.writeFileWithRecord(string(path), payload, "json", false); err != nil {
		return starlark.None, fmt.Errorf("out_json: %w", err)
	}
	return starlark.None, nil
}

// ── out_table（stdout 对齐表格，供 @std:cli 行动渲染）──────────────────────

// starlarkOutTable 渲染对齐表格到 stdout（经 stdio 编码）。
//
//	out_table(data)
//
// data: dict → 两列（键/值，按键排序）；list[dict] → 多列表格（首行表头）；
// 其他标量 → 原样打印。不记 manifest（stdout，非证据文件）。
func (env *StarlarkEnv) starlarkOutTable(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Value
	if err := starlark.UnpackArgs("out_table", args, kwargs, "data", &data); err != nil {
		return starlark.None, fmt.Errorf("out_table: %w", err)
	}
	if err := writeStdout(serializeTable(data)); err != nil {
		return starlark.None, fmt.Errorf("out_table: write: %w", err)
	}
	return starlark.None, nil
}

// renderTable 把 starlark 值渲染为对齐表格。
func renderTable(w io.Writer, data starlark.Value) {
	switch d := data.(type) {
	case *starlark.Dict:
		keys := make([]string, 0, d.Len())
		vals := make(map[string]string, d.Len())
		maxW := 0
		for _, item := range d.Items() {
			k := starlarkrt.ValueToString(item[0])
			v := starlarkrt.ValueToString(item[1])
			keys = append(keys, k)
			vals[k] = v
			if len(k) > maxW {
				maxW = len(k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(w, "%-*s  %s\n", maxW, k, vals[k])
		}
	case *starlark.List:
		if d.Len() == 0 {
			return
		}
		if _, ok := d.Index(0).(*starlark.Dict); !ok {
			for i := 0; i < d.Len(); i++ {
				fmt.Fprintln(w, starlarkrt.ValueToString(d.Index(i)))
			}
			return
		}
		// 收集全表列（各 dict 键的并集，排序）
		colSet := map[string]bool{}
		for i := 0; i < d.Len(); i++ {
			if row, ok := d.Index(i).(*starlark.Dict); ok {
				for _, item := range row.Items() {
					colSet[starlarkrt.ValueToString(item[0])] = true
				}
			}
		}
		cols := make([]string, 0, len(colSet))
		for c := range colSet {
			cols = append(cols, c)
		}
		sort.Strings(cols)
		widths := make([]int, len(cols))
		for i, c := range cols {
			widths[i] = len(c)
		}
		for r := 0; r < d.Len(); r++ {
			if row, ok := d.Index(r).(*starlark.Dict); ok {
				for i, c := range cols {
					if v, found, _ := row.Get(starlark.String(c)); found {
						if l := len(starlarkrt.ValueToString(v)); l > widths[i] {
							widths[i] = l
						}
					}
				}
			}
		}
		// 表头 + 分隔行
		for i, c := range cols {
			fmt.Fprintf(w, "%-*s", widths[i], c)
			if i < len(cols)-1 {
				fmt.Fprint(w, "  ")
			}
		}
		fmt.Fprintln(w)
		for i, c := range cols {
			fmt.Fprintf(w, "%s", strings.Repeat("-", len(c)))
			if i < len(cols)-1 {
				fmt.Fprint(w, "  ")
			}
		}
		fmt.Fprintln(w)
		// 数据行
		for r := 0; r < d.Len(); r++ {
			if row, ok := d.Index(r).(*starlark.Dict); ok {
				for i, c := range cols {
					s := ""
					if v, found, _ := row.Get(starlark.String(c)); found {
						s = starlarkrt.ValueToString(v)
					}
					fmt.Fprintf(w, "%-*s", widths[i], s)
					if i < len(cols)-1 {
						fmt.Fprint(w, "  ")
					}
				}
				fmt.Fprintln(w)
			}
		}
	default:
		fmt.Fprintln(w, starlarkrt.ValueToString(data))
	}
}

// ── out_text ────────────────────────────────────────────────────────────────

// starlarkOutText writes data as key:val text to a file.
//
//	out_text(data, path)
//
// data: list[dict] — each dict becomes a block of "key: val" lines.
//
//	Rows separated by "---".
//
// path: str — output file path.
func (env *StarlarkEnv) starlarkOutText(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data *starlark.List
	var path starlark.String

	if err := starlark.UnpackArgs("out_text", args, kwargs,
		"data", &data,
		"path", &path,
	); err != nil {
		return starlark.None, fmt.Errorf("out_text: %w", err)
	}

	payload, err := serializeText(data)
	if err != nil {
		return starlark.None, fmt.Errorf("out_text: %w", err)
	}
	if err := env.writeFileWithRecord(string(path), payload, "txt", false); err != nil {
		return starlark.None, fmt.Errorf("out_text: %w", err)
	}
	return starlark.None, nil
}
