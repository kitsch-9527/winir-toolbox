package fileinfo

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"

	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	sec "github.com/kitsch-9527/wcorefx/security"
	"golang.org/x/sys/windows"
)

// ── Types ─────────────────────────────────────────────────────────────────────

// FileInfo 通用文件信息（v2 数据模型）。
// 所有涉及文件路径的采集器（process, driver, file）共享此结构体。
type FileInfo struct {
	ImageExists bool              `json:"exists" desc:"文件是否存在"`
	Size        int64             `json:"size" desc:"大小（字节）"`
	SizeKB      float64           `json:"size_kb" desc:"大小（KB）"`
	Path        string            `json:"path,omitempty" desc:"文件路径"`
	Company     string            `json:"company,omitempty" desc:"公司名"`
	Publisher   string            `json:"publisher,omitempty" desc:"发布者"`
	Version     string            `json:"version,omitempty" desc:"文件版本"`
	Description string            `json:"description,omitempty" desc:"文件描述"`
	SHA1        string            `json:"sha1,omitempty" desc:"文件 SHA1"`
	Signature   FileSignatureInfo `json:"signature" desc:"完整签名列表"`
	IconFile    string            `json:"icon_file,omitempty" desc:"图标文件名"`
	FileTimes   FileTimes         `json:"file_times" desc:"文件时间戳"`
}

// FileTimes 文件时间戳嵌套结构。
type FileTimes struct {
	Create int64 `json:"create" desc:"创建时间（Unix 时间戳）"`
	Modify int64 `json:"modify" desc:"最后修改时间（Unix 时间戳）"`
	Access int64 `json:"access" desc:"最后访问时间（Unix 时间戳）"`
}

// SignatureEntry 一条数字签名记录（v2 领域命名）。
type SignatureEntry struct {
	Signer          string `json:"signer" desc:"签名者姓名（CN）"`
	SignerOrg       string `json:"signer_org,omitempty" desc:"签名者组织（O）"`
	DigestAlgo      string `json:"digest_algo,omitempty" desc:"摘要算法（sha1/sha256）"`
	Timestamp       string `json:"timestamp,omitempty" desc:"签名时间戳"`
	TimestampSigner string `json:"timestamp_signer,omitempty" desc:"时间戳签名者 CN"`
	IsValid         bool   `json:"is_valid" desc:"该条签名是否有效"`
	StatusMsg       string `json:"status_msg,omitempty" desc:"验证状态描述"`
}

// FileSignatureInfo 完整签名列表。
type FileSignatureInfo struct {
	Signatures  []SignatureEntry `json:"signatures" desc:"全部签名列表"`
	SigningTime string           `json:"signing_time,omitempty" desc:"首次签名时间"`
}

// ── Public API ────────────────────────────────────────────────────────────────

// Options 控制 Get 的昂贵可选计算（钱学森/Unix：最小原语，显式 opt-in）。
//
//	SHA1 计算文件 SHA1 与 @sha1 短引用（读文件内容，贵）
//	Signature 校验数字签名（crypto，贵）
//
// exists/version/company/description/size/时间戳 恒算（便宜，不受选项影响）。
type Options struct {
	SHA1      bool
	Signature bool
}

// Get 获取文件元信息（v2 版本），无缓存裸组装。
// 返回 FileInfo、sha1Short（SHA1[:12]）、错误。
// sha1Short 在文件不存在、SHA1 未计算（opts.SHA1=false）或计算失败时为空字符串。
// 出错时部分字段可能为空，但不中断整体流程。
// 每次调用独立 stat/哈希/签名读取——无全局缓存（旧 cacheFull/cacheQuick 两级
// 缓存已退役，会话级缓存由 star 侧 @lib:cache 显式穿线）。
func Get(path string, opts Options) (FileInfo, string, error) {
	// Normalize 必须在最前（WoW64 重定向）
	normPath := wcorefxfs.NormalizePath(path)

	info := FileInfo{Path: normPath}

	fi, err := os.Stat(normPath)
	if err != nil {
		info.ImageExists = false
		return info, "", fmt.Errorf("访问文件 %s 失败: %w", normPath, err)
	}
	info.ImageExists = true
	info.Size = fi.Size()
	info.SizeKB = float64(fi.Size()) / 1024
	info.FileTimes = getFileTimes(fi)

	// Version info (non-critical, swallow errors) — 混合规则（对照样本逐列比对确定）：
	// version = 固定 FileVersion（dwFileVersionMS/LS）；若其 MS == 6.2（Windows 旧兼容
	// 桩值）→ 改用固定 ProductVersion（dwProductVersionMS/LS，10.0.x 真实版本）。
	// 理由：样本工具对 6.2.x 桩文件显示 ProductVersion（10.0.x），对其它文件显示
	// FileVersion（如 es.dll 2001.12.10941.16384、SMSvcHost 4.8.9221.0、vmware 20.10.0.0、
	// AgentDaemon 6.0.0.4）——单读任一字段都无法 100% 对齐，唯此混合规则匹配全量既有文件。
	fv, pv := fixedVersions(normPath)
	info.Version = fv
	if strings.HasPrefix(fv, "6.2.") {
		info.Version = pv
	}
	info.Company, _ = wcorefxfs.Info(normPath, wcorefxfs.CompanyName, nil)
	info.Description, _ = wcorefxfs.Info(normPath, wcorefxfs.FileDescription, nil)

	// SHA1 (non-critical, opt-in)
	if opts.SHA1 {
		sha1Str, _ := wcorefxfs.Sha1(normPath)
		info.SHA1 = sha1Str
	}

	// Signature (non-critical, opt-in)
	if opts.Signature {
		sig, _ := sec.VerifySignature(normPath)
		info.Signature = FileSignatureInfo{
			Signatures:  toSignatureEntries(sig),
			SigningTime: signingTimeString(sig.SigningTime),
		}
	}

	// Publisher = 第一个有效签名的 SubjectCN（回退到 Company；签名未校验时恒为公司）
	if len(info.Signature.Signatures) > 0 {
		info.Publisher = info.Signature.Signatures[0].Signer
	}
	if info.Publisher == "" {
		info.Publisher = info.Company
	}

	return info, sha1ShortFromInfo(info), nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// fixedVersions 读取固定文件版本与产品版本（VS_FIXEDFILEINFO.dwFileVersionMS/LS 与
// dwProductVersionMS/LS），各返回 "major.minor.build.revision"；无版本资源/失败 → ""。
// 见 Get 内注释的混合规则选型理由。
func fixedVersions(path string) (fileVer, productVer string) {
	buf, err := readVersionResource(path)
	if err != nil {
		return "", ""
	}
	var fixed *windows.VS_FIXEDFILEINFO
	var bufLen uint32
	if err := windows.VerQueryValue(
		unsafe.Pointer(&buf[0]), `\`, unsafe.Pointer(&fixed), &bufLen,
	); err != nil || fixed == nil {
		return "", ""
	}
	return fmt.Sprintf("%d.%d.%d.%d",
			fixed.FileVersionMS>>16, fixed.FileVersionMS&0xFFFF,
			fixed.FileVersionLS>>16, fixed.FileVersionLS&0xFFFF),
		fmt.Sprintf("%d.%d.%d.%d",
			fixed.ProductVersionMS>>16, fixed.ProductVersionMS&0xFFFF,
			fixed.ProductVersionLS>>16, fixed.ProductVersionLS&0xFFFF)
}

// readVersionResource 读取 PE 版本资源块（GetFileVersionInfoSize/GetFileVersionInfo）。
func readVersionResource(path string) ([]byte, error) {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return nil, fmt.Errorf("GetFileVersionInfoSize failed: %w", err)
	}
	buf := make([]byte, size)
	if err := windows.GetFileVersionInfo(path, 0, uint32(len(buf)), unsafe.Pointer(&buf[0])); err != nil {
		return nil, fmt.Errorf("GetFileVersionInfo failed: %w", err)
	}
	return buf, nil
}

// sha1ShortFromInfo extracts the 12-char sha1Short from a FileInfo.
// Returns empty string if SHA1 is not available.
func sha1ShortFromInfo(info FileInfo) string {
	if info.SHA1 != "" && len(info.SHA1) >= 12 {
		return info.SHA1[:12]
	}
	return ""
}

// toSignatureEntries 将 wcorefx/security.FileSignature 映射为 []SignatureEntry。
func toSignatureEntries(fs sec.FileSignature) []SignatureEntry {
	entries := make([]SignatureEntry, 0, len(fs.Signers))
	for _, s := range fs.Signers {
		entries = append(entries, SignatureEntry{
			Signer:          s.SubjectCommonName,
			SignerOrg:       s.SubjectOrganization,
			DigestAlgo:      s.HashAlgorithm,
			Timestamp:       signingTimeString(s.SigningTime),
			TimestampSigner: "",
			IsValid:         s.Valid,
			StatusMsg:       s.Status,
		})
	}
	return entries
}

// signingTimeString formats a signature time, or returns "" for the zero time.
func signingTimeString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// getFileTimes 从 os.FileInfo 中提取文件的三个时间戳（Unix 时间戳）。
func getFileTimes(fi os.FileInfo) FileTimes {
	if fi == nil {
		return FileTimes{}
	}
	if stat, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return FileTimes{
			Create: filetimeToUnix(stat.CreationTime),
			Modify: filetimeToUnix(stat.LastWriteTime),
			Access: filetimeToUnix(stat.LastAccessTime),
		}
	}
	return FileTimes{}
}

// filetimeToUnix 将 Windows FILETIME 转换为 Unix 时间戳（秒）。
// syscall.Filetime.Nanoseconds() 已返回自 Unix 纪元起的纳秒数（内部已减去
// 1601→1970 的偏移并换算成纳秒），这里只需按 1e9 除得秒数——不要再次减
// 1601 偏移，也不要按 100ns 间隔换算。
func filetimeToUnix(ft syscall.Filetime) int64 {
	return ft.Nanoseconds() / int64(time.Second)
}
