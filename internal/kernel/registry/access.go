package reg

import (
	"golang.org/x/sys/windows"
)

// NeedWow64Key 检测当前是否为 32-bit 进程运行在 64-bit OS（WOW64 模式）。
//
// WOW64_64KEY (0x0100) 标志仅在 64-bit Windows 上有意义，用于让 32-bit 进程
// 访问 64-bit 注册表视图。在原生 32-bit Windows（如 XP 32-bit）上使用此标志
// 可能产生未定义行为，因此只在 WOW64 模式下附加。
//
// 精简 XP（pre-SP2）/Win2000 无 IsWow64Process 导出：x/sys 的 IsWow64Process
// 经 LazyProc.Addr() → mustFind() 会 panic（不是返回 error），导致调用链上
// 的整个采集进程闪退（reg.query / reg.export 每次都走这里）。用 recover 兜底，
// API 缺失时按「非 WOW64」处理（安全默认，不附加标志）。
func NeedWow64Key() (isWow64 bool) {
	defer func() {
		if r := recover(); r != nil {
			isWow64 = false
		}
	}()
	if err := windows.IsWow64Process(windows.CurrentProcess(), &isWow64); err != nil {
		return false // 默认安全假设：不附加 WOW64_64KEY
	}
	return
}
