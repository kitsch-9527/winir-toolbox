//go:build windows

//lint:file-ignore ST1003 the names of the Windows API keep their spelling

// Package registry reads and writes the registry of Windows.
package registry

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
	winreg "golang.org/x/sys/windows/registry"
)

// KEY_WOW64_64KEY selects the native view of the registry in a 32-bit
// process on 64-bit Windows.
//
// When a 32-bit process accesses HKLM\SOFTWARE on 64-bit Windows, the
// registry redirector transparently maps it to
// HKLM\SOFTWARE\Wow6432Node (the 32-bit view). To access the native
// 64-bit view, OR KEY_WOW64_64KEY into the desired access mask.
//
//	// A 32-bit process opens the 64-bit SOFTWARE key
//	k, err := registry.OpenKeyWithFlags(path, registry.QUERY_VALUE|registry.KEY_WOW64_64KEY)
//
// On native 32-bit Windows these flags are ignored.
const KEY_WOW64_64KEY = windows.KEY_WOW64_64KEY

// QUERY_VALUE is the right to read the values of a key, for the callers of
// OpenKeyWithFlags that select the view of the registry.
const QUERY_VALUE = winreg.QUERY_VALUE

// ValueInfo is a value of the registry.
type ValueInfo struct {
	// Name is the name of the value.
	Name string
	// Type is the type of the value, such as REG_SZ, REG_DWORD or REG_EXPAND_SZ.
	Type string
	// Value holds the data of the value: a string, a uint64, a []byte or a
	// []string, as the type of the value requires.
	Value any
}

var rootKeyMap = map[string]winreg.Key{
	"HKEY_CLASSES_ROOT":   winreg.CLASSES_ROOT,
	"HKCR":                winreg.CLASSES_ROOT,
	"HKEY_CURRENT_USER":   winreg.CURRENT_USER,
	"HKCU":                winreg.CURRENT_USER,
	"HKEY_LOCAL_MACHINE":  winreg.LOCAL_MACHINE,
	"HKLM":                winreg.LOCAL_MACHINE,
	"HKEY_USERS":          winreg.USERS,
	"HKU":                 winreg.USERS,
	"HKEY_CURRENT_CONFIG": winreg.CURRENT_CONFIG,
	"HKCC":                winreg.CURRENT_CONFIG,
}

// ParsePath splits a registry path into the root key and the subkey, such
// as "HKLM\Software\Foo" into LOCAL_MACHINE and "Software\Foo".
func ParsePath(path string) (winreg.Key, string, error) {
	return parsePath(path)
}

// parsePath splits the path into the root key and the subkey.
func parsePath(path string) (winreg.Key, string, error) {
	parts := strings.SplitN(path, "\\", 2)
	if len(parts) < 2 {
		return 0, "", fmt.Errorf("invalid registry path: %s", path)
	}
	rootKeyStr := strings.ToUpper(parts[0])
	rootKey, exists := rootKeyMap[rootKeyStr]
	if !exists {
		return 0, "", fmt.Errorf("unknown root key: %s", parts[0])
	}
	return rootKey, parts[1], nil
}

// OpenKeyWithFlags opens the key at path with the access rights of the
// caller, which the other functions of the package do not allow: it passes
// the mask through, so that the caller can select the 64-bit or the 32-bit
// view of the registry. The caller closes the key.
//
//	k, err := registry.OpenKeyWithFlags(`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run`,
//		registry.QUERY_VALUE|registry.KEY_WOW64_64KEY)
func OpenKeyWithFlags(p string, desiredAccess uint32) (winreg.Key, error) {
	rootKey, subPath, err := parsePath(p)
	if err != nil {
		return 0, err
	}
	k, err := winreg.OpenKey(rootKey, subPath, desiredAccess)
	if err != nil {
		return 0, fmt.Errorf("open key failed: %w", err)
	}
	return k, nil
}

// CheckPath reports whether the registry path exists.
func CheckPath(p string) bool {
	rootKey, subPath, err := parsePath(p)
	if err != nil {
		return false
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

// Value returns the string value name of the key at path.
func Value(p string, key string) (string, error) {
	rootKey, subPath, err := parsePath(p)
	if err != nil {
		return "", err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	s, _, err := k.GetStringValue(key)
	if err != nil {
		return "", err
	}
	return s, nil
}

// EnumValues returns the values of the key at path.
func EnumValues(p string) ([]ValueInfo, error) {
	rootKey, subPath, err := parsePath(p)
	if err != nil {
		return nil, err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.QUERY_VALUE)
	if err != nil {
		return nil, fmt.Errorf("open key failed: %w", err)
	}
	defer k.Close()

	names, err := k.ReadValueNames(0)
	if err != nil {
		return nil, fmt.Errorf("read value names failed: %w", err)
	}

	values := make([]ValueInfo, 0, len(names))
	for _, name := range names {
		vi := ValueInfo{Name: name}

		bufSize, valType, err := k.GetValue(name, nil)
		if err != nil {
			continue
		}
		vi.Type = typeName(valType)

		switch valType {
		case winreg.SZ, winreg.EXPAND_SZ:
			s, _, err := k.GetStringValue(name)
			if err == nil {
				vi.Value = s
			}
		case winreg.MULTI_SZ:
			strs, _, err := k.GetStringsValue(name)
			if err == nil {
				vi.Value = strings.Join(strs, ", ")
			}
		case winreg.DWORD, winreg.QWORD:
			n, _, err := k.GetIntegerValue(name)
			if err == nil {
				vi.Value = fmt.Sprintf("%d (0x%X)", n, n)
			}
		case winreg.BINARY:
			buf := make([]byte, bufSize)
			n, _, err := k.GetValue(name, buf)
			if err == nil {
				vi.Value = fmt.Sprintf("%X", buf[:n])
			}
		default:
			buf := make([]byte, bufSize)
			n, _, err := k.GetValue(name, buf)
			if err == nil {
				vi.Value = string(buf[:n])
			}
		}
		values = append(values, vi)
	}
	return values, nil
}

// EnumSubKeys returns the names of the subkeys of the key at path.
func EnumSubKeys(p string) ([]string, error) {
	rootKey, subPath, err := parsePath(p)
	if err != nil {
		return nil, err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil, fmt.Errorf("open key failed: %w", err)
	}
	defer k.Close()

	names, err := k.ReadSubKeyNames(0)
	if err != nil {
		return nil, fmt.Errorf("read subkey names failed: %w", err)
	}
	return names, nil
}

// SetString sets the string value name of the key at path, as REG_SZ.
func SetString(path, key, value string) error {
	rootKey, subPath, err := parsePath(path)
	if err != nil {
		return err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open key failed: %w", err)
	}
	defer k.Close()
	return k.SetStringValue(key, value)
}

// SetDWORD sets the 32-bit value name of the key at path, as REG_DWORD.
func SetDWORD(path, key string, value uint32) error {
	rootKey, subPath, err := parsePath(path)
	if err != nil {
		return err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open key failed: %w", err)
	}
	defer k.Close()
	return k.SetDWordValue(key, value)
}

// CreateKey creates the key at path, and the keys above it.
func CreateKey(path string) error {
	rootKey, subPath, err := parsePath(path)
	if err != nil {
		return err
	}
	k, _, err := winreg.CreateKey(rootKey, subPath, winreg.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create key failed: %w", err)
	}
	k.Close()
	return nil
}

// DeleteKey removes the key at path with its subkeys.
func DeleteKey(path string) error {
	rootKey, subPath, err := parsePath(path)
	if err != nil {
		return err
	}
	err = winreg.DeleteKey(rootKey, subPath)
	if err != nil {
		return fmt.Errorf("delete key failed: %w", err)
	}
	return nil
}

// DeleteValue removes the value name of the key at path.
func DeleteValue(path, key string) error {
	rootKey, subPath, err := parsePath(path)
	if err != nil {
		return err
	}
	k, err := winreg.OpenKey(rootKey, subPath, winreg.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open key failed: %w", err)
	}
	defer k.Close()
	return k.DeleteValue(key)
}

// typeName returns the name of a type of registry value.
func typeName(t uint32) string {
	switch t {
	case winreg.NONE:
		return "REG_NONE"
	case winreg.SZ:
		return "REG_SZ"
	case winreg.EXPAND_SZ:
		return "REG_EXPAND_SZ"
	case winreg.BINARY:
		return "REG_BINARY"
	case winreg.DWORD:
		return "REG_DWORD"
	case winreg.DWORD_BIG_ENDIAN:
		return "REG_DWORD_BIG_ENDIAN"
	case winreg.LINK:
		return "REG_LINK"
	case winreg.MULTI_SZ:
		return "REG_MULTI_SZ"
	case winreg.QWORD:
		return "REG_QWORD"
	default:
		return fmt.Sprintf("REG_0x%X", t)
	}
}
