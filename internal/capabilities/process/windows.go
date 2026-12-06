package process

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

var (
	user32Mod         = windows.NewLazySystemDLL("user32.dll")
	procGetWindowText = user32Mod.NewProc("GetWindowTextW")
	procGetWindowRect = user32Mod.NewProc("GetWindowRect")
)

type rect struct {
	Left, Top, Right, Bottom int32
}

// 枚举结果走包级汇（回调经锁写入）：EnumWindows 的 lparam 只传 0，
// 避免 uintptr→unsafe.Pointer 回转（go vet 禁止形态；经典回调-汇模式）。
// 锁是卫生性的——star 引擎保证单线程，无并发调用者。
var (
	enumMu   sync.Mutex
	enumRows []coreps.WindowEntry
)

// enumCallback 是 EnumWindows 回调（包级单例：syscall.NewCallback 有进程级上限，
// builtin 会被会话内反复调用，不得每次注册）。
var enumCallback = syscall.NewCallback(func(hwnd windows.HWND, lparam uintptr) uintptr {
	enumMu.Lock()
	enumRows = append(enumRows, enrichWindow(hwnd))
	enumMu.Unlock()
	return 1
})

// ProcessWindows 是 process_windows builtin：无参，返回
// dict{windows:list, err?}——全局顶层窗口表（标题/类名/可见/PID/TID/矩形）。
// 单遍 EnumWindows 自采全部字段；单窗查询失败降级为空字段不中断。
func ProcessWindows(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("process_windows", args, kwargs); err != nil {
		return nil, err
	}
	info := collectWindows()
	return starlarkrt.MarshalValue(info), nil
}

// collectWindows 是 process.windows 的 Collect 逻辑体。
func collectWindows() coreps.WindowTableInfo {
	enumMu.Lock()
	enumRows = nil
	enumMu.Unlock()
	if err := windows.EnumWindows(enumCallback, nil); err != nil {
		return coreps.WindowTableInfo{Err: err.Error()}
	}
	enumMu.Lock()
	rows := enumRows
	enumRows = nil
	enumMu.Unlock()
	return coreps.WindowTableInfo{Windows: rows}
}

// enrichWindow 单窗口采集：标题/类名/可见/PID/TID/矩形一次查全。
func enrichWindow(hwnd windows.HWND) coreps.WindowEntry {
	var title [512]uint16
	var class [256]uint16
	procGetWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	windows.GetClassName(hwnd, &class[0], int32(len(class)))
	visible := windows.IsWindowVisible(hwnd)
	var pid, tid uint32
	tid, _ = windows.GetWindowThreadProcessId(hwnd, &pid)
	var rc rect
	procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	return coreps.WindowEntry{
		Hwnd:      fmt.Sprintf("0x%X", uintptr(hwnd)),
		Title:     windows.UTF16ToString(title[:]),
		ClassName: windows.UTF16ToString(class[:]),
		Visible:   visible,
		Pid:       pid,
		Tid:       tid,
		Rect:      fmt.Sprintf("%d,%d,%d,%d", rc.Left, rc.Top, rc.Right, rc.Bottom),
	}
}
