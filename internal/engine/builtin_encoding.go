package engine

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/common/textenc"
	"go.starlark.net/starlark"
)

// ── @std:encoding 文本编码标准库（分名：bytes→str 的解码唯一普通话）─────────
//
// encoding_decode / encoding_encode 由 @std:encoding（starlark/lib/encoding.star）
// 经 err.wrap 声明为 Result 模块。值单源 internal/common/textenc（读/写/命令同表）。
//
// 定位与 file.read_text 的区别：read_text 是「文件 + 解码」合一快捷；encoding.decode
// 是「内存字节 → 文本」的独立原语（命令输出、旧 GBK 文件、网络抓包均可显式解码），
// command.text 即其 + command.run 的星层组合。

// starlarkEncodingDecode 解码字节到 UTF-8 字符串。
//
//	encoding_decode(data, encoding="auto") -> str
//
// auto GBK 兜底时经 thread.Print 输出 encoding_fallback 警告（与 file_read_text
// 同方言，不静默，可审计）。data 严格为 bytes（bytes→text 前必须显式跨类型）。

func (env *StarlarkEnv) starlarkEncodingDecode(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var data starlark.Bytes
	encName := starlark.String("auto")
	if err := starlark.UnpackArgs("encoding_decode", args, kwargs,
		"data", &data, "encoding?", &encName); err != nil {
		return starlark.None, err
	}
	s, warnings, err := textenc.Decode([]byte(data), string(encName), "replace")
	if err != nil {
		return starlark.None, fmt.Errorf("encoding_decode: %w", err)
	}
	for _, w := range warnings {
		thread.Print(thread, "warning: "+w+": guessed encoding (may garble)")
	}
	return starlark.String(s), nil
}

// starlarkEncodingEncode 编码字符串到指定编码的字节。
//
//	encoding_encode(text, encoding="utf8") -> bytes
//
// 写编码经 encoding.ReplaceUnsupported（不支持字符 → '?'，不硬失败，对齐
// file_write_text 写编码）。显式 GBK 落盘：
//
//	file.write_bytes(path, enc.encode(text, "gbk").unwrap())
func (env *StarlarkEnv) starlarkEncodingEncode(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var text starlark.String
	encName := starlark.String("utf8")
	if err := starlark.UnpackArgs("encoding_encode", args, kwargs,
		"text", &text, "encoding?", &encName); err != nil {
		return starlark.None, err
	}
	out, err := textenc.Encode(string(text), string(encName))
	if err != nil {
		return starlark.None, fmt.Errorf("encoding_encode: %w", err)
	}
	return starlark.Bytes(out), nil
}
