package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	wxos "github.com/kitsch-9527/wcorefx/sysinfo"
	"github.com/kitsch-9527/winir-toolbox/internal/common"
)

// Entry 目录条目，包含 ls 所需的全部字段
type Entry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	SizeHuman   string `json:"size_human,omitempty"`
	IsDir       bool   `json:"is_dir"`
	ModTime     string `json:"mod_time"`
	Permissions string `json:"permissions,omitempty"`
	Owner       string `json:"owner,omitempty"`
}

// ListDir 列出目录内容，返回结构化条目列表。
// calcSubDirSize 控制是否递归计算子目录总大小（可能较慢）。
func ListDir(path string, calcSubDirSize bool) ([]Entry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("读取目录 %s 失败: %w", path, err)
	}

	result := make([]Entry, 0, len(entries))

	var dirSizes map[string]int64
	if calcSubDirSize {
		dirSizes = make(map[string]int64)
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8) // 限制并发数

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			wg.Add(1)
			go func(name string) {
				sem <- struct{}{}
				defer wg.Done()
				defer func() { <-sem }()
				size, _ := calculateDirSizeConcurrent(filepath.Join(path, name))
				mu.Lock()
				dirSizes[name] = size
				mu.Unlock()
			}(e.Name())
		}
		wg.Wait()
	}

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		entry := Entry{
			Name:        e.Name(),
			Path:        filepath.Join(path, e.Name()),
			IsDir:       e.IsDir(),
			ModTime:     info.ModTime().Format("2006-01-02 15:04:05"),
			Permissions: getPermissions(info),
			Owner:       getOwner(),
		}
		if e.IsDir() && calcSubDirSize {
			entry.Size = dirSizes[e.Name()]
		} else {
			entry.Size = info.Size()
		}
		entry.SizeHuman = common.FormatBytesSize(entry.Size)
		result = append(result, entry)
	}
	return result, nil
}

// calculateDirSizeConcurrent 递归统计目录总大小。
// 单线程 Walk：这是 I/O 密集遍历，并发度由 ListDir 的顶层 8 路提供；旧实现
// 为每个子目录起 goroutine，C:\Windows 这类树会同时创建数万 goroutine，
// 386 地址空间下可 OOM。
func calculateDirSizeConcurrent(path string) (int64, error) {
	var totalSize int64
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			if p == path {
				return err // 根目录不可读：传播（与旧 os.ReadDir 行为一致）
			}
			return nil // 子项不可读：跳过（旧行为）
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})
	return totalSize, err
}

// 模拟Unix风格的权限字符串
func getPermissions(info os.FileInfo) string {
	if info.IsDir() {
		return "drwxr-xr-x"
	}
	perm := "-r"
	if info.Mode()&0200 != 0 {
		perm += "w"
	} else {
		perm += "-"
	}
	perm += "xr-xr-x"
	return perm
}

// 获取文件所有者（Windows）
func getOwner() string {
	owner, err := wxos.UserName()
	if err != nil {
		return ""
	}
	return owner
}
