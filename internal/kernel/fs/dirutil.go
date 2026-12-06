package fs

import (
	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
)

// ── 通用目录/路径 helper（io+copy 重设计 退役 CopyFile/DirCopy 后余下的
// 通用助手——copy 走 copyex.go 原语，旧 go-io.Copy 实现整删）──

// DirDel 删除指定路径的目录或文件，若路径不存在则返回nil。
func DirDel(path string) error {
	return wcorefxfs.DirDel(path)
}

// Exists 判断路径是否存在。
func Exists(path string) bool {
	return wcorefxfs.Exists(path)
}

// EnsureDir 确保目录存在。若不存在则创建（类似 mkdir -p）。
func EnsureDir(path string) error {
	return wcorefxfs.EnsureDir(path)
}

// ResetDir 删除并重新创建目录。
func ResetDir(path string) error {
	return wcorefxfs.ResetDir(path)
}
