package software

import (
	"golang.org/x/sys/windows/registry"

	kernelreg "github.com/kitsch-9527/winir-toolbox/internal/kernel/registry"
)

const (
	uninstallPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
)

// ScanRegistryView 扫描一个注册表视图下的子键，返回软件条目列表。
func ScanRegistryView(root registry.Key, subKey string, access uint32, arch string) ([]SoftwareEntry, error) {
	k, err := registry.OpenKey(root, subKey, registry.ENUMERATE_SUB_KEYS|access)
	if err != nil {
		return nil, err
	}
	defer k.Close()

	subNames, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}

	entries := make([]SoftwareEntry, 0, len(subNames))
	for _, name := range subNames {
		entry := readSubKey(k, name, arch)
		if entry != nil {
			entries = append(entries, *entry)
		}
	}

	return entries, nil
}

// readSubKey 读取一个子键下的所有软件信息值。
func readSubKey(parent registry.Key, subKeyName string, arch string) *SoftwareEntry {
	sk, err := registry.OpenKey(parent, subKeyName, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer sk.Close()

	e := &SoftwareEntry{
		SubKey: subKeyName,
		Arch:   arch,
	}

	e.Name = readString(sk, "DisplayName")
	e.Version = readString(sk, "DisplayVersion")
	e.Publisher = readString(sk, "Publisher")
	e.InstallSource = readString(sk, "InstallSource")
	e.UninstallString = readString(sk, "UninstallString")
	e.ReleaseType = readString(sk, "ReleaseType")
	e.ParentKeyName = readString(sk, "ParentKeyName")
	e.ParentDisplayName = readString(sk, "ParentDisplayName")

	if rawDate := readString(sk, "InstallDate"); rawDate != "" {
		e.Installed = FormatInstallDate(rawDate)
	}

	e.SizeKB = readDWord(sk, "EstimatedSize")
	e.SystemComponent = readDWord(sk, "SystemComponent") == 1
	e.IsMinorUpdate = readDWord(sk, "IsMinorUpdate") == 1

	return e
}

// readString 读取注册表字符串值，不存在的值返回空串。
func readString(k registry.Key, name string) string {
	s, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return s
}

// readDWord 读取注册表 DWORD 值，不存在的值返回 0。
func readDWord(k registry.Key, name string) uint32 {
	v, _, err := k.GetIntegerValue(name)
	if err != nil {
		return 0
	}
	return uint32(v)
}

// ListInstalled 扫描所有注册表视图，返回已安装软件列表。
func ListInstalled(all bool) ([]SoftwareEntry, error) {
	entries := make([]SoftwareEntry, 0)

	// HKLM 32-bit（在 WoW64 下是重定向视图）
	list, err := ScanRegistryView(registry.LOCAL_MACHINE, uninstallPath, registry.QUERY_VALUE, "32-bit")
	if err == nil {
		entries = append(entries, list...)
	}

	// HKLM 64-bit（仅 WoW64 模式）
	if kernelreg.NeedWow64Key() {
		list, err = ScanRegistryView(registry.LOCAL_MACHINE, uninstallPath, registry.QUERY_VALUE|registry.WOW64_64KEY, "64-bit")
		if err == nil {
			entries = append(entries, list...)
		}
	}

	// HKCU 用户级
	list, err = ScanRegistryView(registry.CURRENT_USER, uninstallPath, registry.QUERY_VALUE, "32-bit")
	if err == nil {
		entries = append(entries, list...)
	}

	// HKCU 64-bit（仅 WoW64 模式）
	if kernelreg.NeedWow64Key() {
		list, err = ScanRegistryView(registry.CURRENT_USER, uninstallPath, registry.QUERY_VALUE|registry.WOW64_64KEY, "64-bit")
		if err == nil {
			entries = append(entries, list...)
		}
	}

	// 过滤 + 空值替换
	filtered := make([]SoftwareEntry, 0, len(entries))
	for _, e := range entries {
		if FilterEntry(&e, all) {
			entry := e
			entry.Name = emptyToDash(entry.Name)
			entry.Version = emptyToDash(entry.Version)
			entry.Publisher = emptyToDash(entry.Publisher)
			entry.Installed = emptyToDash(entry.Installed)
			entry.InstallSource = emptyToDash(entry.InstallSource)
			entry.UninstallString = emptyToDash(entry.UninstallString)
			filtered = append(filtered, entry)
		}
	}

	if filtered == nil {
		filtered = []SoftwareEntry{}
	}

	return filtered, nil
}

func emptyToDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
