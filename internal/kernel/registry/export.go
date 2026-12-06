package reg

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
	"golang.org/x/text/encoding/unicode"
)

// rootName converts a registry root key to its .reg file display name.
func rootName(root registry.Key) string {
	switch root {
	case registry.LOCAL_MACHINE:
		return "HKEY_LOCAL_MACHINE"
	case registry.CLASSES_ROOT:
		return "HKEY_CLASSES_ROOT"
	case registry.CURRENT_USER:
		return "HKEY_CURRENT_USER"
	case registry.USERS:
		return "HKEY_USERS"
	case registry.CURRENT_CONFIG:
		return "HKEY_CURRENT_CONFIG"
	default:
		return fmt.Sprintf("UNKNOWN(0x%X)", uint32(root))
	}
}

// regStringEscaper handles .reg string escaping: \, ", \r, \n.
var regStringEscaper = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	"\r", `\r`,
	"\n", `\n`,
)

// escapeRegString escapes special characters for .reg string values.
func escapeRegString(s string) string {
	return regStringEscaper.Replace(s)
}

// decodeUTF16LE converts raw UTF-16LE bytes (from the registry) to a Go string,
// stripping any trailing null characters.
func decodeUTF16LE(data []byte) string {
	dec := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
	out, err := dec.Bytes(data)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\x00")
}

// encodeUTF16LE converts a Go (UTF-8) string to UTF-16LE bytes, without BOM.
func encodeUTF16LE(s string) ([]byte, error) {
	enc := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewEncoder()
	return enc.Bytes([]byte(s))
}

// writeHexBytes writes raw bytes as comma-separated uppercase hex to buf.
func writeHexBytes(buf *strings.Builder, data []byte) {
	for i, b := range data {
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(buf, "%02X", b)
	}
}

// readRawValue reads the raw bytes and type of a registry value.
//
// In x/sys/windows/registry@v0.13+, GetValue returns (n int, valtype uint32, err error)
// rather than (data []byte, ...). This helper wraps the query with buffer management.
func readRawValue(k registry.Key, name string) (data []byte, valtype uint32, err error) {
	// Try with a generous initial buffer first.
	buf := make([]byte, 4096)
	n, valtype, err := k.GetValue(name, buf)
	if err == nil {
		return buf[:n], valtype, nil
	}
	if err != registry.ErrShortBuffer {
		return nil, 0, err
	}
	// n is the required buffer size; allocate and retry.
	buf = make([]byte, n)
	n, _, err = k.GetValue(name, buf)
	if err != nil {
		return nil, 0, err
	}
	return buf[:n], valtype, nil
}

// writeValue writes a single registry value in .reg format to buf.
func writeValue(buf *strings.Builder, k registry.Key, name string) error {
	data, valType, err := readRawValue(k, name)
	if err != nil {
		return fmt.Errorf("read value %q: %w", name, err)
	}

	// Value name
	if name == "" {
		buf.WriteString("@=")
	} else {
		buf.WriteByte('"')
		buf.WriteString(escapeRegString(name))
		buf.WriteByte('"')
		buf.WriteByte('=')
	}

	switch valType {
	case registry.SZ:
		str := decodeUTF16LE(data)
		buf.WriteByte('"')
		buf.WriteString(escapeRegString(str))
		buf.WriteByte('"')

	case registry.EXPAND_SZ:
		buf.WriteString("hex(2):")
		writeHexBytes(buf, data)

	case registry.BINARY:
		buf.WriteString("hex:")
		writeHexBytes(buf, data)

	case registry.DWORD:
		if len(data) >= 4 {
			dw := binary.LittleEndian.Uint32(data[:4])
			fmt.Fprintf(buf, "dword:%08X", dw)
		} else {
			buf.WriteString("dword:00000000")
		}

	case registry.MULTI_SZ:
		buf.WriteString("hex(7):")
		writeHexBytes(buf, data)

	case registry.QWORD:
		buf.WriteString("hex(b):")
		writeHexBytes(buf, data)

	default:
		buf.WriteString("hex:")
		writeHexBytes(buf, data)
	}

	buf.WriteString("\r\n")
	return nil
}

// exportKey recursively exports a registry key and its subkeys into .reg content.
//
// skipErrors 控制是否跳过无法打开的子键（如 ACL 拒绝访问）。为 true 时继续导出
// 其余子键；为 false 时返回第一个错误（原行为）。
func exportKey(buf *strings.Builder, k registry.Key, root registry.Key, subKey string, visited map[string]bool, skipErrors bool) error {
	fullPath := rootName(root) + "\\" + subKey
	if visited[fullPath] {
		return nil
	}
	visited[fullPath] = true

	// Blank line before each key section
	buf.WriteString("\r\n")

	// Key header
	fmt.Fprintf(buf, "[%s]\r\n", fullPath)

	// Write values belonging to this key
	ki, err := k.Stat()
	if err != nil {
		return fmt.Errorf("stat key: %w", err)
	}

	if ki.ValueCount > 0 {
		valNames, err := k.ReadValueNames(int(ki.ValueCount))
		if err != nil {
			return fmt.Errorf("read value names: %w", err)
		}
		for _, vn := range valNames {
			if err := writeValue(buf, k, vn); err != nil {
				return err
			}
		}
	}

	// Recursively export subkeys
	subNames, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return fmt.Errorf("read subkey names: %w", err)
	}

	for _, skName := range subNames {
		sk, err := registry.OpenKey(k, skName, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
		if err != nil {
			if !skipErrors {
				return fmt.Errorf("open subkey %s: %w", skName, err)
			}
			continue
		}
		skSubKey := subKey + "\\" + skName
		err = exportKey(buf, sk, root, skSubKey, visited, skipErrors)
		sk.Close()
		if err != nil {
			if !skipErrors {
				return err
			}
			continue
		}
	}

	return nil
}

// Export 将注册表键递归导出为 .reg 格式文件。
//
// root 是根键（如 registry.LOCAL_MACHINE），subKey 是子键路径。
// outPath 是输出 .reg 文件路径。
// skipErrors 控制是否跳过无法访问的子键继续导出。
// 文件编码为 UTF-16LE with BOM，符合 .reg 文件格式规范。
//
// 在 WoW64 模式下自动附加 WOW64_64KEY 标志以访问 64-bit 注册表视图。
// 需要精确控制访问标志和 skipErrors 时使用 ExportWithAccess。
func Export(root registry.Key, subKey string, outPath string, skipErrors bool) error {
	extra := uint32(0)
	if NeedWow64Key() {
		extra |= registry.WOW64_64KEY
	}
	return ExportWithAccess(root, subKey, outPath, extra, skipErrors)
}

// ExportWithAccess 将注册表键递归导出为 .reg 格式文件，支持额外访问标志和错误跳过。
//
// extraAccess 可以是 0（默认视图）、registry.WOW64_64KEY（64-bit 视图）或
// registry.WOW64_32KEY（32-bit 视图）。在原生 32-bit Windows 上这些标志无意义。
//
// skipErrors 为 true 时跳过无法打开的子键（如 ACL 拒绝访问）继续导出，
// 为 false 时遇到第一个错误即返回。
func ExportWithAccess(root registry.Key, subKey string, outPath string, extraAccess uint32, skipErrors bool) error {
	// Ensure output directory exists
	dir := filepath.Dir(outPath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create output dir: %w", err)
		}
	}

	// Open the registry key with enumeration access
	access := uint32(registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE) | extraAccess
	k, err := registry.OpenKey(root, subKey, access)
	if err != nil {
		return fmt.Errorf("open key %s\\%s: %w", rootName(root), subKey, err)
	}
	defer k.Close()

	// Build .reg content as UTF-8 string
	var content strings.Builder

	// Version header
	content.WriteString("Windows Registry Editor Version 5.00")

	// Recursively export key tree
	visited := make(map[string]bool)
	if err := exportKey(&content, k, root, subKey, visited, skipErrors); err != nil {
		return err
	}

	// Encode entire content to UTF-16LE
	encoded, err := encodeUTF16LE(content.String())
	if err != nil {
		return fmt.Errorf("encode UTF-16LE: %w", err)
	}

	// Write BOM + encoded content
	var out bytes.Buffer
	out.Write([]byte{0xFF, 0xFE}) // UTF-16LE BOM
	out.Write(encoded)

	return os.WriteFile(outPath, out.Bytes(), 0644)
}
