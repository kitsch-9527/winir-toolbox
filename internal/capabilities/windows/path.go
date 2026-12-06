// Package windows 提供 Windows 路径能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（windows_path），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 windows_path:。
// 移植自 legacy collectors/windows（丢弃 collector.Context/Extract/OutputSchema）。
package windows

import (
	"fmt"
	"sync"
	"unsafe"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// WindowsPath 是 windows_path builtin：folder 必填（已知文件夹友好名，
// 不区分大小写），返回绝对路径字符串。错误统一前缀 windows_path:。
func WindowsPath(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var folder string
	if err := starlark.UnpackArgs("windows_path", args, kwargs, "folder", &folder); err != nil {
		return nil, err
	}

	guid, ok := knownFolders[folder]
	if !ok {
		return nil, fmt.Errorf("windows_path: unknown folder %q", folder)
	}
	path, err := resolveKnownFolder(folder, guid)
	if err != nil {
		return nil, fmt.Errorf("windows_path: resolve folder %q: %w", folder, err)
	}
	return starlark.String(path), nil
}

// ── XP 兼容：SHGetKnownFolderPath（Vista+）缺失时回退 SHGetFolderPathW ──────
// SHGetKnownFolderPath 在 XP 的 shell32 不存在（Vista 引入）；x/sys 的
// KnownFolderPath 走 LazyProc.Addr() 直接 mustFind panic。这里先 Find() 探测
// （不 panic），缺失时用 XP 就有的 SHGetFolderPathW（CSIDL）解析——panic 在源头
// 消除，不再依赖 star 层 attempt 的 recover 控制流。

var (
	procSHGetKnownFolderPath = windows.NewLazySystemDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
	procSHGetFolderPathW     = windows.NewLazySystemDLL("shell32.dll").NewProc("SHGetFolderPathW")

	knownFolderPathAvail     bool
	knownFolderPathAvailOnce sync.Once
)

// knownFolderPathAvailable 报告当前系统是否导出 SHGetKnownFolderPath（Vista+）。
// Find() 不 panic（对比 Addr()），探测结果进程级缓存。
func knownFolderPathAvailable() bool {
	knownFolderPathAvailOnce.Do(func() {
		knownFolderPathAvail = procSHGetKnownFolderPath.Find() == nil
	})
	return knownFolderPathAvail
}

// CSIDL 常量（shellapi SHGetFolderPath）：仅列有 XP 对应值的文件夹。
// Downloads/Public 是 Vista+ 概念、无 CSIDL → resolveViaCSIDL 返回明确错误。
const (
	csidlDesktopDirectory = 0x0010
	csidlPersonal         = 0x0005
	csidlAppData          = 0x001a
	csidlLocalAppData     = 0x001c
	csidlCommonAppData    = 0x0023
	csidlSystem           = 0x0025
	csidlSystemX86        = 0x0029
	csidlWindows          = 0x0024
	csidlProfile          = 0x0028
	csidlProgramFiles     = 0x0026
	csidlProgramFilesX86  = 0x002a
	csidlCommonDesktop    = 0x0019
	csidlCommonDocuments  = 0x002e
	csidlStartup          = 0x0007
)

// folderCSIDL 是 knownFolders 友好名 → XP CSIDL 的并行索引（同一概念、按版本分派
// 的第二取值表）。缺条目 = 无 XP 等价（Vista+ 文件夹）。
var folderCSIDL = map[string]int{
	"Desktop":         csidlDesktopDirectory,
	"Documents":       csidlPersonal,
	"AppData":         csidlAppData,
	"LocalAppData":    csidlLocalAppData,
	"ProgramData":     csidlCommonAppData,
	"System":          csidlSystem,
	"SystemX86":       csidlSystemX86,
	"Windows":         csidlWindows,
	"Profile":         csidlProfile,
	"ProgramFiles":    csidlProgramFiles,
	"ProgramFilesX86": csidlProgramFilesX86,
	"CommonDesktop":   csidlCommonDesktop,
	"CommonDocuments": csidlCommonDocuments,
	"Startup":         csidlStartup,
}

// maxPathLen 是 SHGetFolderPathW 输出缓冲（MAX_PATH）。
const maxPathLen = 260

// resolveViaCSIDL 在 XP 上用 SHGetFolderPathW 解析已知文件夹。
// folder 无 CSIDL 等价（Downloads/Public）→ 明确错误，不 panic、不静默。
func resolveViaCSIDL(folder string) (string, error) {
	csidl, ok := folderCSIDL[folder]
	if !ok {
		return "", fmt.Errorf("folder %q has no XP (CSIDL) equivalent", folder)
	}
	if err := procSHGetFolderPathW.Find(); err != nil {
		return "", fmt.Errorf("SHGetFolderPathW unavailable: %v", err)
	}
	var buf [maxPathLen]uint16
	// SHGetFolderPathW(hwnd=0, csidl, hToken=0, dwFlags=SHGFP_TYPE_CURRENT=0, pszPath)。
	r1, _, _ := procSHGetFolderPathW.Call(
		0, uintptr(csidl), 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if r1 != 0 {
		return "", fmt.Errorf("SHGetFolderPathW(%s) failed: HRESULT 0x%08x", folder, uint32(r1))
	}
	return windows.UTF16ToString(buf[:]), nil
}

// resolveKnownFolder 分派：Vista+ 走 KnownFolderPath；XP（无 SHGetKnownFolderPath）
// 走 SHGetFolderPathW CSIDL 回退。
func resolveKnownFolder(folder string, guid *windows.KNOWNFOLDERID) (string, error) {
	if knownFolderPathAvailable() {
		return windows.KnownFolderPath(guid, 0)
	}
	return resolveViaCSIDL(folder)
}

// 部分 KNOWNFOLDERID 在 golang.org/x/sys/windows 中未预定义，手动补充。
var (
	folderidSystemX86       = &windows.KNOWNFOLDERID{Data1: 0xd65231b0, Data2: 0xb2f1, Data3: 0x4857, Data4: [8]byte{0xa4, 0xce, 0xa8, 0xe4, 0x4c, 0xea, 0xe9, 0x2f}}
	folderidCommonDesktop   = &windows.KNOWNFOLDERID{Data1: 0xc4aa340d, Data2: 0xf20f, Data3: 0x4863, Data4: [8]byte{0xaf, 0xef, 0xf8, 0x7e, 0xf2, 0xe6, 0xba, 0x25}}
	folderidCommonDocuments = &windows.KNOWNFOLDERID{Data1: 0xed4824af, Data2: 0xdce4, Data3: 0x45a8, Data4: [8]byte{0x81, 0xe2, 0xfc, 0x79, 0x65, 0x08, 0x36, 0x34}}
)

// knownFolders 将友好名称映射到 KNOWNFOLDERID。
// 优先使用 windows.FOLDERID_* 预定义常量，手动补充缺失项。
var knownFolders = map[string]*windows.KNOWNFOLDERID{
	"Desktop":         windows.FOLDERID_Desktop,
	"Documents":       windows.FOLDERID_Documents,
	"Downloads":       windows.FOLDERID_Downloads,
	"AppData":         windows.FOLDERID_RoamingAppData,
	"LocalAppData":    windows.FOLDERID_LocalAppData,
	"ProgramData":     windows.FOLDERID_ProgramData,
	"System":          windows.FOLDERID_System,
	"SystemX86":       folderidSystemX86,
	"Windows":         windows.FOLDERID_Windows,
	"Profile":         windows.FOLDERID_Profile,
	"ProgramFiles":    windows.FOLDERID_ProgramFiles,
	"ProgramFilesX86": windows.FOLDERID_ProgramFilesX86,
	"CommonDesktop":   folderidCommonDesktop,
	"CommonDocuments": folderidCommonDocuments,
	"Startup":         windows.FOLDERID_Startup,
	"Public":          windows.FOLDERID_Public,
}
