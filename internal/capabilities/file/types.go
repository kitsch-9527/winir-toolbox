// Package file 提供文件能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（file_info/file_hash/
// file_signature/file_icon；file_read 已退役——语义并入 @std:file.read_text），
// 不再走 Collector/CommandSpec 声明机制。
// 错误统一前缀 file_*:。移植自 legacy collectors/file
// （丢弃 collector.Context/Extract/OutputSchema/DataFieldsFrom）。
package file

import (
	sec "github.com/kitsch-9527/wcorefx/security"
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fileinfo"
)

// fileInfoRow 是 file.info 的一行输出：内嵌 FileInfo（字段平铺，经 structToDict
// 内联）+ @sha1 短引用。
type fileInfoRow struct {
	fileinfo.FileInfo
	SHA1Short string `json:"@sha1,omitempty"`
}

// fileSignatureRow 是 file.signature 的一行输出：
// 路径 + 首个签名摘要（signer/is_valid/timestamp）+ 完整签名列表。
type fileSignatureRow struct {
	Path      string                     `json:"path"`
	Signer    string                     `json:"signer,omitempty"`
	IsValid   bool                       `json:"is_valid"`
	TimeStamp string                     `json:"timestamp,omitempty"`
	Signature fileinfo.FileSignatureInfo `json:"signature"`
	Err       string                     `json:"err,omitempty"`
}

// signatureEntries 将 wcorefx/security.FileSignature 映射为 []fileinfo.SignatureEntry。
// 与 internal/kernel/common/fileinfo.toSignatureEntries 相同的字段映射（v2 领域命名）。
func signatureEntries(sig sec.FileSignature) []fileinfo.SignatureEntry {
	entries := make([]fileinfo.SignatureEntry, 0, len(sig.Signers))
	for _, s := range sig.Signers {
		timestamp := ""
		if !s.SigningTime.IsZero() {
			timestamp = s.SigningTime.Format("2006-01-02 15:04:05")
		}
		entries = append(entries, fileinfo.SignatureEntry{
			Signer:          s.SubjectCommonName,
			SignerOrg:       s.SubjectOrganization,
			DigestAlgo:      s.HashAlgorithm,
			Timestamp:       timestamp,
			TimestampSigner: "",
			IsValid:         s.Valid,
			StatusMsg:       s.Status,
		})
	}
	return entries
}
