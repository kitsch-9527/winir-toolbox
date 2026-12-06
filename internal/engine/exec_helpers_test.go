package engine

import (
	"os"
	"strings"
)

// inMemoryProvider 测试专用 provider：镜像 diskProvider 契约
// （repo 相对键 + `.starc` 扩展名判字节码）。仅测试基建用，不进生产 seam 公开面。
type inMemoryProvider struct {
	files map[string]string
}

// NewInMemoryProvider 创建测试用内存 provider。
func NewInMemoryProvider(files map[string]string) RepoProvider {
	return &inMemoryProvider{files: files}
}

func (p *inMemoryProvider) Read(path string) ([]byte, bool, error) {
	data, ok := p.files[path]
	if !ok {
		return nil, false, os.ErrNotExist
	}
	return []byte(data), strings.HasSuffix(path, ".starc"), nil
}

// runSource 经 runEntry 执行内存源码：入口走真实 loader seam，标准库走磁盘 libRoot。
func runSource(env *StarlarkEnv, canon string, data []byte) error {
	proj := NewInMemoryProvider(map[string]string{canon: string(data)})
	return env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), proj, "//"+canon)
}
