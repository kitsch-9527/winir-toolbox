package drv

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	obj "github.com/kitsch-9527/wcorefx/kernel"
	"github.com/kitsch-9527/winir-toolbox/internal/common"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// procLoadStringW 用于解析驱动显示名称中的字符串资源。
var procLoadStringW = windows.NewLazySystemDLL("user32.dll").NewProc("LoadStringW")

// DriverEntry v2 数据模型。对应 中的驱动列表条目。
type DriverEntry struct {
	// ── 驱动标识 ──
	Name        string `json:"name" desc:"驱动对象名称"`
	ServiceName string `json:"service_name,omitempty" desc:"SCM 服务名"`
	DisplayName string `json:"display_name,omitempty" desc:"服务显示名"`

	// ── 内核 ──
	Base   string  `json:"base" desc:"内核基址"`
	Size   int64   `json:"size" desc:"镜像大小（字节）"`
	SizeKB float64 `json:"size_kb" desc:"镜像大小（KB）"`

	// ── SCM 状态 ──
	StartType      string `json:"start_type,omitempty" desc:"启动类型（Boot/System/Auto/Manual/Disabled）"`
	State          string `json:"state" desc:"运行状态（Running/Stopped）"`
	LoadOrderGroup string `json:"load_order_group,omitempty" desc:"加载顺序组"`

	// ── 文件信息（轻量版本资源摘要；@sha1 全文件哈希已砍——文件域归 @std:file） ──
	Path        string `json:"path,omitempty" desc:"驱动文件路径"`
	Description string `json:"description,omitempty" desc:"文件描述"`
	Company     string `json:"company,omitempty" desc:"公司名"`
	Version     string `json:"version,omitempty" desc:"文件版本"`
}

// GetDriversV2 获取所有驱动信息（v2 数据模型）。
// 从 EnumDeviceDrivers 枚举已加载驱动，轻量文件元数据（os.Stat + PE 版本资源，
// 不调 fileinfo.Get—— 减薄后驱动不内建完整 FileInfo 富化，见），
// 并通过 SCM 注册表查询服务元数据。
func GetDriversV2() ([]DriverEntry, error) {
	drivers, err := obj.DriverList()
	if err != nil {
		return nil, common.NewError(err)
	}

	result := make([]DriverEntry, 0, len(drivers))

	for _, d := range drivers {
		entry, err := buildDriverEntry(d)
		if err != nil {
			common.ErrLogF("buildDriverEntry(0x%x) 失败: %v", d, err)
			continue
		}
		result = append(result, entry)
	}

	return result, nil
}

// buildDriverEntry assembles a DriverEntry for a single driver base address.
func buildDriverEntry(driver uintptr) (DriverEntry, error) {
	var entry DriverEntry

	// 1. Driver object name (file name, e.g. "ntoskrnl.exe")
	name, err := obj.DriverName(driver)
	if err != nil {
		return entry, fmt.Errorf("DriverName failed: %w", err)
	}
	entry.Name = name
	entry.Base = fmt.Sprintf("0x%x", driver)

	// 2. File path
	path, err := obj.DriverPath(driver)
	if err != nil {
		return entry, fmt.Errorf("DriverPath failed: %w", err)
	}
	entry.Path = path

	// 3. Quick file metadata (os.Stat + lightweight PE parse, no full fileinfo.Get)
	if fi, err := os.Stat(path); err == nil {
		entry.Size = fi.Size()
		entry.SizeKB = float64(fi.Size()) / 1024
	}
	if fver, err := wcorefxfs.VersionInfo(path); err == nil {
		entry.Version = fver.String()
	}
	entry.Company, _ = wcorefxfs.Info(path, wcorefxfs.CompanyName, nil)
	entry.Description, _ = wcorefxfs.Info(path, wcorefxfs.FileDescription, nil)

	// 4. All entries from EnumDeviceDrivers are loaded (= Running)
	entry.State = "Running"

	// 5. SCM registry metadata (service name, start type, display name, group)
	fillSCMInfo(&entry)

	return entry, nil
}

// fillSCMInfo queries the SCM registry for service metadata.
// Derives service name from driver file name (strip extension).
func fillSCMInfo(entry *DriverEntry) {
	// Derive service name: "ntoskrnl.exe" → "ntoskrnl"
	svcName := strings.TrimSuffix(entry.Name, filepath.Ext(entry.Name))
	if svcName == "" {
		return
	}
	entry.ServiceName = svcName

	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Services\`+svcName,
		registry.QUERY_VALUE)
	if err != nil {
		// No SCM entry for this driver (some early-boot or special drivers)
		return
	}
	defer k.Close()

	// DisplayName (resolve @resource.dll,-101 format)
	if dn, _, err := k.GetStringValue("DisplayName"); err == nil {
		entry.DisplayName = formatDisplayName(dn)
	}

	// StartType
	if startVal, _, err := k.GetIntegerValue("Start"); err == nil {
		entry.StartType = formatStartType(uint32(startVal))
	}

	// LoadOrderGroup
	if grp, _, err := k.GetStringValue("Group"); err == nil {
		entry.LoadOrderGroup = grp
	}
}

// formatDisplayName 解析并解析驱动显示名称。
// 处理格式 "@<dllpath>,-<resid>"，通过 LoadLibraryEx(LOAD_LIBRARY_AS_DATAFILE)
// 和 LoadString 从 DLL 资源中加载显示字符串。
// 如果输入不以 "@" 开头，或解析失败，返回原始字符串。
func formatDisplayName(raw string) string {
	if !strings.HasPrefix(raw, "@") {
		return raw
	}

	// 格式: @<dllpath>,-<resid>
	// 例如: @%SystemRoot%\system32\drivers\tcpip.sys,-10001
	trimmed := raw[1:] // 去掉前导 @

	// 查找最后的 ",-" 分隔符
	idx := strings.LastIndex(trimmed, ",-")
	if idx < 0 {
		return raw
	}

	dllPath := trimmed[:idx]
	idStr := trimmed[idx+2:] // 跳过 ",-"

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return raw
	}
	// 资源 ID 使用绝对值（Windows 约定用负号表示 ID 而非名称）
	if id < 0 {
		id = -id
	}
	if id == 0 || id > 65535 {
		return raw
	}

	// 展开 Windows 环境变量 (%SystemRoot% 等)
	expandedPath := expandEnvWindows(dllPath)

	// 以数据文件方式加载（不执行代码）
	hMod, err := windows.LoadLibraryEx(expandedPath, 0, windows.LOAD_LIBRARY_AS_DATAFILE)
	if err != nil {
		return raw
	}
	defer windows.FreeLibrary(hMod)

	// 调用 LoadStringW (user32.dll) 获取字符串资源
	buf := make([]uint16, 1024)
	ret, _, _ := procLoadStringW.Call(
		uintptr(hMod),
		uintptr(uint16(id)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if ret == 0 {
		return raw
	}

	return syscall.UTF16ToString(buf[:ret])
}

// expandEnvWindows 展开 Windows 环境变量（%VAR% 格式）。
func expandEnvWindows(s string) string {
	src, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return s
	}
	// 第一次调用获取所需缓冲区大小
	n, err := windows.ExpandEnvironmentStrings(src, nil, 0)
	if n == 0 || err != nil {
		return s
	}
	buf := make([]uint16, n)
	_, err = windows.ExpandEnvironmentStrings(src, &buf[0], n)
	if err != nil {
		return s
	}
	return windows.UTF16ToString(buf)
}

func formatStartType(v uint32) string {
	switch v {
	case 0:
		return "Boot"
	case 1:
		return "System"
	case 2:
		return "Auto"
	case 3:
		return "Manual"
	case 4:
		return "Disabled"
	default:
		return fmt.Sprintf("Unknown(%d)", v)
	}
}
