package stdio

import (
	"github.com/kitsch-9527/winir-toolbox/internal/common/textenc"
	"golang.org/x/text/encoding"
)

// ── 文本编码：值单源下沉 core ──────────────────────────────────────────────
//
// 单一事实源在 internal/common/textenc（encodings 表 name → encoding.Encoding，
// 读侧/写侧/命令侧共用）；internal/stdio 只保留公开的 Enc 类型与写侧编码器
// 派生（Enc)名字符串与其对齐由对齐测试锁）。encoding.Encoding 同时提供
// NewDecoder（读）与 NewEncoder（写）。

// LookupEncoding 按编码名返回注册表项（读解码 + 写编码共用），未知名返回 nil。
// 委托 internal/common/textenc，值单源。
func LookupEncoding(name string) encoding.Encoding {
	return textenc.Lookup(name)
}

// EncodingNames 返回单一注册表的全部编码名（保序）——写侧编码器派生用。
func EncodingNames() []string {
	return textenc.Names()
}
