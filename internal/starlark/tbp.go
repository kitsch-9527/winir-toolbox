package starlark

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/common/crypto"
)

// .tbp 容器封套格式：
//
//	"TBP2" + Bundle JSON 明文（默认）
//	"TBP2E" + AES-256-GCM 密文 --encrypt
//
// Bundle 值为 base64 的 .starc 字节码；版本门禁 == 2（放弃 v1）。
const (
	MagicPlaintext = "TBP2"
	MagicEncrypted = "TBP2E"
	BundleVersion  = 2
)

// Bundle 是自包含的 Starlark 模块容器：
// Files 装用户模块（键 "//helpers/x.star"）、Stdlib 装全量标准库
// （键 "@std//lib/reg.star"），值均为 base64 的 .starc 字节码。
type Bundle struct {
	Version   int               `json:"version"`
	Entry     string            `json:"entry"`
	Files     map[string]string `json:"files"`
	Stdlib    map[string]string `json:"stdlib"`
	CreatedAt string            `json:"created_at"`
	// Role/Needs：能力 profile（candidate-capability）。compile-star 打包时从
	// builtin 名册 + @lib 依赖图派生；空 = 未知（遗留 bundle）→ 运行时保守按 engage。
	// 纯增量字段（omitempty），BundleVersion 不变——旧容器无此字段仍可解析。
	Role  string   `json:"role,omitempty"`  // ActionRole：""(unknown) | "run" | "engage"
	Needs []string `json:"needs,omitempty"` // 触及的 EngageOnly builtin 名（诊断）
}

// CanonicalKey 构造容器模块键（repo + "//" + path）。
// 这是容器格式键约定的单一事实来源：pack（写入）与 provider/loader（读取）都经此
// 构造键——此前四处各自拼接（pack.go ×2 / provider.go / loader.go），改键格式会漂移。
// repo ""（用户工程）→ "//path"；repo "@std"（标准库）→ "@std//path"。
func CanonicalKey(repo, path string) string {
	return repo + "//" + path
}

// Encrypt 用 AES-256-GCM 加密整个 Bundle JSON（v1 遗留格式，无 magic 头）。
func (b *Bundle) Encrypt(key []byte) ([]byte, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return nil, fmt.Errorf("json.Marshal bundle: %w", err)
	}
	return crypto.EncryptWithKey(data, key)
}

// EncodeTBP 生成明文 .tbp：magic "TBP2" + Bundle JSON。
func EncodeTBP(b *Bundle) ([]byte, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return nil, fmt.Errorf("marshal bundle: %w", err)
	}
	out := make([]byte, 0, len(MagicPlaintext)+len(data))
	out = append(out, MagicPlaintext...)
	out = append(out, data...)
	return out, nil
}

// EncryptTBP 生成加密 .tbp：magic "TBP2E" + AES-GCM 密文。
func EncryptTBP(b *Bundle, key []byte) ([]byte, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return nil, fmt.Errorf("marshal bundle: %w", err)
	}
	ct, err := crypto.EncryptWithKey(data, key)
	if err != nil {
		return nil, fmt.Errorf("encrypt bundle: %w", err)
	}
	out := make([]byte, 0, len(MagicEncrypted)+len(ct))
	out = append(out, MagicEncrypted...)
	out = append(out, ct...)
	return out, nil
}

// DecodeTBP 解析 .tbp 封套。
// 明文 → (bundle, false, nil)；加密 → (nil, true, nil)（调用方需 key 再调 DecryptTBP）。
func DecodeTBP(data []byte) (*Bundle, bool, error) {
	switch {
	case bytes.HasPrefix(data, []byte(MagicEncrypted)):
		return nil, true, nil
	case bytes.HasPrefix(data, []byte(MagicPlaintext)):
		b, err := decodeBundleJSON(data[len(MagicPlaintext):])
		return b, false, err
	default:
		return nil, false, fmt.Errorf("invalid .tbp: missing magic (want %s or %s)", MagicPlaintext, MagicEncrypted)
	}
}

// DecryptTBP 解密密文载荷（"TBP2E" 头）→ Bundle。
func DecryptTBP(data, key []byte) (*Bundle, error) {
	if !bytes.HasPrefix(data, []byte(MagicEncrypted)) {
		return nil, fmt.Errorf("invalid .tbp: not encrypted (missing %s magic)", MagicEncrypted)
	}
	plain, err := crypto.DecryptWithKey(data[len(MagicEncrypted):], key)
	if err != nil {
		return nil, fmt.Errorf("decrypt bundle: %w", err)
	}
	return decodeBundleJSON(plain)
}

// decodeBundleJSON 解析 Bundle JSON + 版本门禁。
func decodeBundleJSON(data []byte) (*Bundle, error) {
	var b Bundle
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("unmarshal bundle: %w", err)
	}
	if b.Version != BundleVersion {
		return nil, fmt.Errorf("unsupported bundle version %d (want %d)", b.Version, BundleVersion)
	}
	return &b, nil
}
