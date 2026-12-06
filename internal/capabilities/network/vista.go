// vista.go —— network 域 Vista+ only 原语（wfp/route）的共享守卫。
// 守卫内联进 builtin 内部（capabilities 层不能 import cmd，消息内联）。
package network

import (
	"errors"

	wxos "github.com/kitsch-9527/wcorefx/sysinfo"
)

// requireWinVistaMsg 是 XP 前置守卫的友好提示。
const requireWinVistaMsg = "此命令在 Windows Vista/Server 2008 及以上版本可用"

// majorVersionFn 是 OS 主版本号的注入点（测试模拟 XP）。
var majorVersionFn = func() uint32 {
	v, err := wxos.OSVersion()
	if err != nil {
		return 0
	}
	return v.Major
}

// requireWinVista 在 XP（MajorVersion < 6）上返回友好错误，Win7+ 上无操作。
func requireWinVista() error {
	if majorVersionFn() < 6 {
		return errors.New(requireWinVistaMsg)
	}
	return nil
}
