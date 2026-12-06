package stdio

import (
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/common/textenc"
)

// TestEnc_TextencAligned 锁 G4 单源：stdio 公开的 Enc 字符串常量与
// internal/common/textenc 单一注册表逐项同源，杜绝两表漂移。
// 两个方向：
// - 每个 stdio.Enc 常量都能在 textenc.Lookup 命中（值单源，无缺名）；
// - textenc 注册表每个名字都存在对应常量（值单源，无孤儿名）。
func TestEnc_TextencAligned(t *testing.T) {
	constants := []Enc{utf8, utf8b, gbk, utf16, cp437, cp850, cp852, cp866, cp1252}
	seen := make(map[string]bool, len(constants))

	for _, c := range constants {
		name := string(c)
		seen[name] = true
		if textenc.Lookup(name) == nil {
			t.Errorf("stdio 常量 %q 在 textenc 单一注册表无对应项", name)
		}
	}
	for _, name := range textenc.Names() {
		if !seen[name] {
			t.Errorf("textenc 注册表含 %q，但 stdio 无对应 Enc 常量（孤儿名）", name)
		}
	}
}
