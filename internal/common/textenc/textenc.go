// Package textenc 提供全部文本编码的单一注册表与编解码辅助（core 侧）。
//
// 单一事实源：encodings 表（name → encoding.Encoding）在 internal/common/textenc
// 下沉，读侧（internal/engine/file_read_text 等）/ 写侧（internal/stdio 编码器）/
// 命令侧（internal/capabilities/command + @std:encoding）同表派生，不再手抄对齐。
// encoding.Encoding 同时提供 NewDecoder（读）与 NewEncoder（写）。
//
// 编码集：utf8 / utf8b / gbk / utf16 / cp437 / cp850 / cp852 / cp866 / cp1252。
// auto 检测方言（读/命令共用）：BOM（UTF-8 / UTF-16 LE/BE）→ 无 BOM 试 UTF-8 →
// GBK 兜底 + encoding_fallback 警告（显然义，事后可审计）。
//
// core 纪律：纯函数，返回 (T, error)，不做 stdout I/O。警告经返回值传给调用方，
// 由调用方决定是否 thread.Print（@std:encoding 打、写侧不打）。
package textenc

import (
	"bytes"
	"fmt"
	"sort"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

// encodings 是全部文本编码的唯一事实源：name → encoding.Encoding。
var encodings = map[string]encoding.Encoding{
	"utf8":   unicode.UTF8,
	"utf8b":  unicode.UTF8BOM,
	"gbk":    simplifiedchinese.GBK,
	"utf16":  unicode.UTF16(unicode.LittleEndian, unicode.UseBOM),
	"cp437":  charmap.CodePage437,
	"cp850":  charmap.CodePage850,
	"cp852":  charmap.CodePage852,
	"cp866":  charmap.CodePage866,
	"cp1252": charmap.Windows1252,
}

// Lookup 按编码名返回注册表项（读解码 + 写编码共用），未知名返回 nil。
func Lookup(name string) encoding.Encoding {
	return encodings[name]
}

// Names 返回注册表全部编码名（保序）——写侧编码器派生与对齐测试用。
func Names() []string {
	names := make([]string, 0, len(encodings))
	for name := range encodings {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Resolved 是一次编码决议（auto 或按名解析）的结果。
type Resolved struct {
	Enc      encoding.Encoding // 实际解码编码
	Name     string            // 编码名（strict 错误消息用）
	Warnings []string          // auto GBK 兜底 → ["encoding_fallback"]
}

// Resolve 解析编码名（auto 用 head 判定）。head 为待解码数据或 peek 头部
// （句柄层 peek 512B：边界切在多字节字符中间时不可凭截断判定非 UTF-8，见
// utf8ValidOrTruncated）。
func Resolve(encName string, head []byte) (*Resolved, error) {
	if encName == "auto" {
		return autoDecoding(head)
	}
	e := Lookup(encName)
	if e == nil {
		return nil, fmt.Errorf("unknown encoding %q", encName)
	}
	return &Resolved{Enc: e, Name: encName}, nil
}

// autoDecoding 按 head 检测：BOM（UTF-8 / UTF-16 LE/BE）→ 无 BOM 试 UTF-8 →
// GBK 兜底 + encoding_fallback 警告（不静默，事后可审计）。
func autoDecoding(head []byte) (*Resolved, error) {
	switch {
	case len(head) >= 3 && head[0] == 0xEF && head[1] == 0xBB && head[2] == 0xBF:
		return &Resolved{Enc: unicode.UTF8BOM, Name: "utf8"}, nil
	case len(head) >= 2 && head[0] == 0xFF && head[1] == 0xFE:
		return &Resolved{Enc: unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), Name: "utf16"}, nil
	case len(head) >= 2 && head[0] == 0xFE && head[1] == 0xFF:
		return &Resolved{Enc: unicode.UTF16(unicode.BigEndian, unicode.UseBOM), Name: "utf16"}, nil
	}
	if len(head) == 0 || utf8ValidOrTruncated(head) {
		return &Resolved{Enc: unicode.UTF8, Name: "utf8"}, nil
	}
	return &Resolved{Enc: simplifiedchinese.GBK, Name: "gbk",
		Warnings: []string{"encoding_fallback"}}, nil
}

// utf8ValidOrTruncated 报告 p 是合法 UTF-8，或去掉尾部被 peek 截断的多字节序列后
// 主体合法——句柄 auto 检测 peek 512B 边界可能切在字符中间，截断非编码信号，不能
// 因此把合法 UTF-8 误判为 GBK 兜底（read_text 快捷/decoder 整块传入无此问题）。
func utf8ValidOrTruncated(p []byte) bool {
	if utf8.Valid(p) {
		return true
	}
	// 尾部至多一个 rune 被截断（最长 4 字节）；逐字节去掉尾部，主体合法即视为 UTF-8。
	n := len(p)
	for trim := 1; trim <= 3 && n-trim > 0; trim++ {
		if utf8.Valid(p[:n-trim]) {
			return true
		}
	}
	return false
}

// Decode 整块解码到 UTF-8 字符串。
// errorsMode=replace（默认：坏字节→U+FFFD 不中断）/ strict（解码产物含 U+FFFD → 报错）。
// 已知限制：源里真含 U+FFFD 会误报 strict 错——现场编码检测的实用折衷，注释留痕。
func Decode(data []byte, encName, errorsMode string) (string, []string, error) {
	cfg, err := Resolve(encName, data)
	if err != nil {
		return "", nil, err
	}
	out, err := cfg.Enc.NewDecoder().Bytes(data)
	if err != nil {
		return "", cfg.Warnings, err
	}
	if errorsMode == "strict" && bytes.ContainsRune(out, utf8.RuneError) {
		return "", cfg.Warnings, fmt.Errorf("decode: invalid %s sequence (errors=strict)", cfg.Name)
	}
	return string(out), cfg.Warnings, nil
}

// Encode 把 UTF-8 字符串编码为指定编码的字节（写侧 helper）。
// 不支持字符经 encoding.ReplaceUnsupported → '?'，不硬失败（对齐 file_write_text 写编码）。
func Encode(text string, encName string) ([]byte, error) {
	e := Lookup(encName)
	if e == nil {
		return nil, fmt.Errorf("unknown encoding %q", encName)
	}
	out, err := encoding.ReplaceUnsupported(e.NewEncoder()).Bytes([]byte(text))
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return out, nil
}
