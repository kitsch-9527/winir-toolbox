// Package format 提供输出格式常量和序列化能力（核心序列化层）。
// internal/ 只引用此包，不引用 cmd/。
package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// FormatType 表示输出格式。
type FormatType string

const (
	CSV   FormatType = "csv"
	JSON  FormatType = "json"
	JSONF FormatType = "jsonf"
)

// InferFromExt 从 output 路径扩展名推断格式。
// .csv → CSV；.json → JSON；其他 → ("", false)。
func InferFromExt(path string) (FormatType, bool) {
	if strings.HasSuffix(path, ".csv") {
		return CSV, true
	}
	if strings.HasSuffix(path, ".json") {
		return JSON, true
	}
	return "", false
}

// Serialize 按指定格式序列化数据。
// 支持 CSV / JSON（紧凑）/ JSONF（美化）。
// 不识别的格式兜底为 JSONF。
func Serialize(data any, format FormatType) ([]byte, error) {
	switch format {
	case CSV:
		return serializeCSV(data)
	case JSON:
		return json.Marshal(data)
	case JSONF:
		return json.MarshalIndent(data, "", "  ")
	default:
		return json.MarshalIndent(data, "", "  ")
	}
}

// ── CSV 序列化 ─────────────────────────────────────────────────────

func serializeCSV(data any) ([]byte, error) {
	header, rows, err := parseInput(data)
	if err != nil {
		return nil, err
	}
	if len(header) == 0 || len(rows) == 0 {
		return nil, nil
	}

	var buf bytes.Buffer
	// UTF-8 BOM（Excel 中文字符兼容）
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	buf.WriteString(encodeCSVRow(header))
	buf.WriteString("\r\n")
	for _, row := range rows {
		buf.WriteString(encodeCSVRow(row))
		buf.WriteString("\r\n")
	}
	return buf.Bytes(), nil
}

// encodeCSVRow 将一行字段编码为 CSV（RFC 4180）。
func encodeCSVRow(fields []string) string {
	escaped := make([]string, len(fields))
	for i, f := range fields {
		needsQuote := strings.ContainsAny(f, ",\"\n\r")
		f = strings.ReplaceAll(f, "\"", "\"\"")
		f = strings.ReplaceAll(f, "\r\n", "\\n")
		f = strings.ReplaceAll(f, "\r", "\\n")
		f = strings.ReplaceAll(f, "\n", "\\n")
		if needsQuote {
			f = "\"" + f + "\""
		}
		escaped[i] = f
	}
	return strings.Join(escaped, ",")
}

// ── ParseInput（简化版） ────────────────────────────────────────────
// 将 struct / []struct 解析为 header + rows。

func parseInput(input any) (header []string, rows [][]string, err error) {
	val := reflect.ValueOf(input)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return nil, nil, fmt.Errorf("nil pointer")
		}
		val = val.Elem()
	}

	switch val.Kind() {
	case reflect.Slice:
		if val.Len() == 0 {
			return nil, nil, nil
		}
		return parseSlice(val)
	case reflect.Struct:
		return parseStruct(val)
	default:
		return nil, nil, fmt.Errorf("unsupported type %s", val.Kind())
	}
}

func parseStruct(val reflect.Value) (header []string, rows [][]string, err error) {
	typ := val.Type()
	n := typ.NumField()
	header = make([]string, 0, n)
	row := make([]string, 0, n)
	for i := 0; i < n; i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		// 优先使用 json tag 作为 CSV 列名，回退到 Go 字段名
		colName := f.Name
		if tag := f.Tag.Get("json"); tag != "" && tag != "-" {
			if idx := strings.IndexByte(tag, ','); idx >= 0 {
				colName = tag[:idx]
			} else {
				colName = tag
			}
		}
		if colName == "-" {
			continue
		}
		header = append(header, colName)
		row = append(row, fmt.Sprintf("%v", val.Field(i).Interface()))
	}
	return header, [][]string{row}, nil
}

func parseSlice(val reflect.Value) (header []string, rows [][]string, err error) {
	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		for elem.Kind() == reflect.Ptr {
			if elem.IsNil() {
				continue
			}
			elem = elem.Elem()
		}
		if elem.Kind() != reflect.Struct {
			return nil, nil, fmt.Errorf("slice element %d is not a struct", i)
		}

		h, r, err := parseStruct(elem)
		if err != nil {
			return nil, nil, err
		}
		if header == nil {
			header = h
		}
		if len(r) > 0 {
			rows = append(rows, r[0])
		}
	}
	if header == nil {
		return nil, nil, nil
	}
	return header, rows, nil
}
