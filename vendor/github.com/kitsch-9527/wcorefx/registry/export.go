//go:build windows

package registry

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf16"

	winreg "golang.org/x/sys/windows/registry"
)

// rootKeyFullName maps winreg.Key back to the full root key name for .reg format
var rootKeyFullName = map[winreg.Key]string{
	winreg.CLASSES_ROOT:   "HKEY_CLASSES_ROOT",
	winreg.CURRENT_USER:   "HKEY_CURRENT_USER",
	winreg.LOCAL_MACHINE:  "HKEY_LOCAL_MACHINE",
	winreg.USERS:          "HKEY_USERS",
	winreg.CURRENT_CONFIG: "HKEY_CURRENT_CONFIG",
}

// ExportToReg writes the key at path and its subkeys to w in the format of
// a .reg file, with the UTF-16 little-endian byte order mark that reg.exe
// export writes.
func ExportToReg(p string, w io.Writer) error {
	// The path can name a root key or a key below one.
	parts := strings.SplitN(p, "\\", 2)
	rootKeyStr := strings.ToUpper(parts[0])
	rootKey, ok := rootKeyMap[rootKeyStr]
	if !ok {
		return fmt.Errorf("unknown root key: %s", parts[0])
	}
	var subPath string
	if len(parts) >= 2 {
		subPath = parts[1]
	}

	// The format names the key by its full path.
	fullPath := rootKeyFullName[rootKey]
	if subPath != "" {
		fullPath += "\\" + subPath
	}

	// The root key must exist.
	k, err := winreg.OpenKey(rootKey, subPath, winreg.QUERY_VALUE|winreg.ENUMERATE_SUB_KEYS)
	if err != nil {
		return fmt.Errorf("open key failed: %w", err)
	}
	k.Close()

	// The byte order mark of UTF-16 little-endian.
	if _, err := w.Write([]byte{0xFF, 0xFE}); err != nil {
		return err
	}
	// The version line of the format.
	if err := writeUTF16(w, "Windows Registry Editor Version 5.00\r\n"); err != nil {
		return err
	}

	return exportKey(w, rootKey, subPath, fullPath)
}

// exportKey writes a key and its subkeys.
func exportKey(w io.Writer, rootKey winreg.Key, subPath, fullPath string) error {
	k, err := winreg.OpenKey(rootKey, subPath, winreg.QUERY_VALUE|winreg.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil // a key that the caller may not read
	}
	defer k.Close()

	// The line that names the key.
	if err := writeUTF16(w, "\r\n["+fullPath+"]\r\n"); err != nil {
		return err
	}

	// The values of the key.
	names, err := k.ReadValueNames(0)
	if err == nil {
		for _, name := range names {
			if err := writeValue(w, k, name); err != nil {
				continue
			}
		}
	}

	// The subkeys, each with its own values.
	subKeys, err := k.ReadSubKeyNames(0)
	if err == nil {
		for _, sk := range subKeys {
			skFullPath := fullPath + "\\" + sk
			var skSubPath string
			if subPath != "" {
				skSubPath = subPath + "\\" + sk
			} else {
				skSubPath = sk
			}
			if err := exportKey(w, rootKey, skSubPath, skFullPath); err != nil {
				continue
			}
		}
	}
	return nil
}

// writeValue writes one value of a key.
func writeValue(w io.Writer, k winreg.Key, name string) error {
	bufSize, valType, err := k.GetValue(name, nil)
	if err != nil {
		return err
	}

	buf := make([]byte, bufSize)
	read, _, err := k.GetValue(name, buf)
	if err != nil {
		return err
	}
	buf = buf[:read]

	// The default value is written as @, and any other by its name.
	var valueName string
	if name == "" {
		valueName = "@"
	} else {
		valueName = `"` + escapeRegString(name) + `"`
	}

	var line string
	switch valType {
	case winreg.SZ:
		// The data is UTF-16 little-endian, and the format wants text.
		s := decodeUTF16(buf)
		line = fmt.Sprintf(`%s="%s"`+"\r\n", valueName, escapeRegString(s))

	case winreg.EXPAND_SZ:
		// hex(2) writes the bytes themselves, in UTF-16 little-endian.
		line = fmt.Sprintf("%s=hex(2):%s\r\n", valueName, hexEncode(buf))

	case winreg.DWORD:
		var v uint32
		if len(buf) >= 4 {
			v = uint32(buf[0]) | uint32(buf[1])<<8 | uint32(buf[2])<<16 | uint32(buf[3])<<24
		}
		line = fmt.Sprintf("%s=dword:%08X\r\n", valueName, v)

	case winreg.DWORD_BIG_ENDIAN:
		line = fmt.Sprintf("%s=hex(5):%s\r\n", valueName, hexEncode(buf))

	case winreg.QWORD:
		line = fmt.Sprintf("%s=hex(b):%s\r\n", valueName, hexEncode(buf))

	case winreg.MULTI_SZ:
		line = fmt.Sprintf("%s=hex(7):%s\r\n", valueName, hexEncode(buf))

	case winreg.BINARY:
		line = fmt.Sprintf("%s=hex:%s\r\n", valueName, hexEncode(buf))

	case winreg.NONE:
		line = fmt.Sprintf("%s=hex(0):%s\r\n", valueName, hexEncode(buf))

	case winreg.LINK:
		line = fmt.Sprintf("%s=hex(6):%s\r\n", valueName, hexEncode(buf))

	default:
		// A type that the format does not name is written as hex.
		line = fmt.Sprintf("%s=hex:%s\r\n", valueName, hexEncode(buf))
	}

	return writeUTF16(w, line)
}

// hexEncode writes data as the hexadecimal list of the format, such as
// 01,00,02,ab,ff.
func hexEncode(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(data) * 3)
	for i, v := range data {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%02x", v)
	}
	return b.String()
}

// escapeRegString escapes the characters that a string of the format
// reserves.
func escapeRegString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return s
}

// writeUTF16 writes text in UTF-16 little-endian.
func writeUTF16(w io.Writer, s string) error {
	runes := []rune(s)
	encoded := utf16.Encode(runes)
	buf := make([]byte, len(encoded)*2)
	for i, r := range encoded {
		buf[i*2] = byte(r)
		buf[i*2+1] = byte(r >> 8)
	}
	_, err := w.Write(buf)
	return err
}

// decodeUTF16 reads text in UTF-16 little-endian.
func decodeUTF16(data []byte) string {
	if len(data) < 2 {
		return ""
	}
	// The byte order mark comes first where the data has one.
	offset := 0
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		offset = 2
	}
	// The data ends with the null character of the string.
	trimmed := data[offset:]
	for len(trimmed) >= 2 && trimmed[len(trimmed)-1] == 0 && trimmed[len(trimmed)-2] == 0 {
		trimmed = trimmed[:len(trimmed)-2]
	}
	if len(trimmed)%2 != 0 {
		trimmed = trimmed[:len(trimmed)-1]
	}

	u := make([]uint16, len(trimmed)/2)
	for i := range u {
		u[i] = uint16(trimmed[i*2]) | uint16(trimmed[i*2+1])<<8
	}

	runes := make([]rune, 0, len(u))
	for i := 0; i < len(u); i++ {
		r := rune(u[i])
		if r >= 0xD800 && r <= 0xDBFF && i+1 < len(u) {
			low := rune(u[i+1])
			if low >= 0xDC00 && low <= 0xDFFF {
				r = (r-0xD800)<<10 + (low - 0xDC00) + 0x10000
				i++
			}
		}
		runes = append(runes, r)
	}
	return string(runes)
}
