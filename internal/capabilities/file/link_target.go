package file

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"

	"github.com/kitsch-9527/winir-toolbox/internal/common/textenc"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// FileLinkTarget 是 file_link_target builtin：path 必填，解析 .lnk 快捷方式返回目标路径。
// 非 .lnk / 无可用目标 → 返回空字符串（nil error，调用方降级用 .lnk 本身）；读文件失败
// 才抛错（错误统一前缀 file_link_target:）。
// 实现 = 手写 MS-SHLLINK 解析（不依赖 COM，XP nt51 386 原生可用）：
//
//	ShellLinkHeader 魔数校验 → LinkInfo.LocalBasePath（ANSI/Unicode）→ 回退 StringData.RelativePath。
//
// 纯原语、无缓存（会话缓存走 star 侧 @lib:cache）。
func FileLinkTarget(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	if err := starlark.UnpackArgs("file_link_target", args, kwargs, "path", &path); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("file_link_target: %w", err)
	}
	return starlark.String(parseShellLink(data, filepath.Dir(path))), nil
}

// ── MS-SHLLINK 结构常量 ───────────────────────────────────────────────

const (
	linkHeaderSize  = 76
	linkHeaderMagic = 0x4C
)

// linkCLSID 是 ShellLink 的类标识 {00021401-0000-0000--000000000046}（LE 字节序）。
var linkCLSID = [16]byte{0x01, 0x14, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00,
	0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}

// ShellLinkHeader.LinkFlags 相关位。
const (
	lfHasLinkTargetIDList = 1 << 0
	lfHasLinkInfo         = 1 << 1
	lfHasName             = 1 << 2
	lfHasRelativePath     = 1 << 3
	lfIsUnicode           = 1 << 7
)

// ── 解析 ─────────────────────────────────────────────────────────────

// parseShellLink 解析 .lnk 字节。非 .lnk（长度/魔数/CLSID 不符）→ ""。
// 有效 .lnk 但无可解析目标 → ""（调用方降级）；有目标 → 目标路径字符串。
func parseShellLink(data []byte, baseDir string) string {
	if len(data) < linkHeaderSize {
		return ""
	}
	if binary.LittleEndian.Uint32(data[0:4]) != linkHeaderMagic {
		return ""
	}
	if !bytes.Equal(data[4:20], linkCLSID[:]) {
		return ""
	}
	flags := binary.LittleEndian.Uint32(data[20:24])
	pos := linkHeaderSize

	// LinkTargetIDList：跳过（shell item ID 解析复杂，LocalBasePath 已够用）
	if flags&lfHasLinkTargetIDList != 0 {
		if pos+2 > len(data) {
			return ""
		}
		idSize := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+idSize > len(data) {
			return ""
		}
		pos += idSize
	}

	// LinkInfo：首选 LocalBasePath（ANSI 或 Unicode）
	if flags&lfHasLinkInfo != 0 {
		if pos+4 > len(data) {
			return ""
		}
		infoSize := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
		if pos+infoSize > len(data) {
			return ""
		}
		linkInfo := data[pos : pos+infoSize]
		if target := linkInfoLocalBasePath(linkInfo); target != "" {
			return target
		}
		pos += infoSize
	}

	// StringData 回退：HasRelativePath（相对 .lnk 所在目录）
	if flags&lfHasRelativePath != 0 {
		if rel := walkStringData(data, pos, flags); rel != "" {
			return filepath.Join(baseDir, rel)
		}
	}
	return ""
}

// linkInfoLocalBasePath 从 LinkInfo 块提取 LocalBasePath。
// 优先 Unicode 变体（LocalBasePathOffsetUnicode，headerSize>=0x24 时存在），否则 ANSI。
func linkInfoLocalBasePath(info []byte) string {
	if len(info) < 0x1C {
		return ""
	}
	headerSize := int(binary.LittleEndian.Uint32(info[4:8]))
	localBasePathOffset := int(binary.LittleEndian.Uint32(info[16:20]))
	if headerSize >= 0x24 && len(info) >= 0x24 {
		if uniOff := int(binary.LittleEndian.Uint32(info[0x1C:0x20])); uniOff > 0 && uniOff < len(info) {
			if s := cstrUTF16(info[uniOff:]); s != "" {
				return s
			}
		}
	}
	if localBasePathOffset > 0 && localBasePathOffset < len(info) {
		return cstrANSI(info[localBasePathOffset:])
	}
	return ""
}

// walkStringData 从 StringData 起点取出 RelativePath 字符串。字段序：NameString →
// RelativePath → WorkingDir → Arguments → IconLocation（IsUnicode 决定每字符字节数）。
func walkStringData(data []byte, pos int, flags uint32) string {
	unicode := flags&lfIsUnicode != 0
	if flags&lfHasName != 0 {
		_, pos, _ = readCountedString(data, pos, unicode)
	}
	if flags&lfHasRelativePath != 0 {
		rel, _, _ := readCountedString(data, pos, unicode)
		return rel
	}
	return ""
}

// readCountedString 读取 CountCharacters(2) + String 计数串，返回 (字符串, 下一位置, 是否成功)。
func readCountedString(data []byte, pos int, unicode bool) (string, int, bool) {
	if pos+2 > len(data) {
		return "", pos, false
	}
	n := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
	pos += 2
	charBytes := 1
	if unicode {
		charBytes = 2
	}
	byteLen := n * charBytes
	if pos+byteLen > len(data) {
		return "", pos, false
	}
	var s string
	if unicode {
		u := make([]uint16, n)
		for i := 0; i < n; i++ {
			u[i] = binary.LittleEndian.Uint16(data[pos+i*2 : pos+i*2+2])
		}
		s = string(utf16.Decode(u))
	} else {
		s = decodeANSI(data[pos : pos+byteLen])
	}
	return s, pos + byteLen, true
}

// decodeANSI 按系统 ANSI 代码页解码 .lnk 的 ANSI 字段（XP 时代快捷方式常见）。
// 直接 string() 会把 GBK/CP 字节当 UTF-8，JSON 序列化时替换成 U+FFFD，目标路径丢失。
func decodeANSI(b []byte) string {
	name := ""
	switch windows.GetACP() {
	case 936:
		name = "gbk"
	case 437:
		name = "cp437"
	case 850:
		name = "cp850"
	case 852:
		name = "cp852"
	case 866:
		name = "cp866"
	case 1252:
		name = "cp1252"
	}
	if name != "" {
		if s, _, err := textenc.Decode(b, name, "replace"); err == nil {
			return s
		}
	}
	return string(b)
}

// cstrANSI 读 null 结尾单字节串（按系统 ANSI 代码页解码）。
func cstrANSI(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		return decodeANSI(b[:i])
	}
	return decodeANSI(b)
}

// cstrUTF16 读 null 结尾 UTF-16LE 串。
func cstrUTF16(b []byte) string {
	n := len(b) / 2
	u := make([]uint16, n)
	for i := 0; i < n; i++ {
		u[i] = binary.LittleEndian.Uint16(b[i*2 : i*2+2])
	}
	for i, v := range u {
		if v == 0 {
			u = u[:i]
			break
		}
	}
	return string(utf16.Decode(u))
}
