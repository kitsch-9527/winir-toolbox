package common

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// isWow64 判断当前进程是否运行在 WoW64 下（32 位进程在 64 位 Windows 上）。
// PROCESSOR_ARCHITEW6432 仅在 WoW64 环境中设置，值是 "AMD64" 或 "IA64"。
func isWow64() bool {
	if runtime.GOARCH != "386" {
		return false
	}
	// 32 位进程在 64 位系统上此变量会被设为 "AMD64"
	return os.Getenv("PROCESSOR_ARCHITEW6432") != ""
}

// Win32SystemPath 将路径中的 %SystemRoot%\System32 替换为 Sysnative，
// 使 32 位进程能绕过 WoW64 文件系统重定向，访问真实的 System32 目录。
//
// 如果当前进程不是运行在 WoW64 下，返回原路径不变。
//
// 使用示例：
//
//	path := common.Win32SystemPath(`C:\Windows\System32\Tasks\MyTask`)
//	// 在 32 位进程上 → C:\Windows\Sysnative\Tasks\MyTask
//	// 在 64 位进程上 → C:\Windows\System32\Tasks\MyTask
func Win32SystemPath(path string) string {
	if !isWow64() {
		return path
	}

	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}

	// 替换预期的几种写法
	sys32Variants := []string{
		filepath.Join(root, "System32"),
		filepath.Join(root, "system32"),
		filepath.Join(root, "SYSTEM32"),
	}
	sysnative := filepath.Join(root, "Sysnative")

	for _, variant := range sys32Variants {
		if strings.HasPrefix(path, variant) {
			return sysnative + path[len(variant):]
		}
	}
	return path
}
