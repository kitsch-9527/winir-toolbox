package engine

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// RepoProvider 提供某仓库根下的模块内容。
//
// 路径为标签路径形式（含 .star，如 "lib/reg.star"）。
// 实现两种：diskProvider（dev 磁盘）与 bundleProvider（delivery 归档虚拟 FS）。
// "StdlibProvider/ProjectProvider" 是概念命名，即同一实现服务不同 repo：
//
//	dev 标准库 = NewDiskProvider(<exe>/starlark)
//	dev 工程 = NewDiskProvider(<入口目录>)
//	delivery 标准库 = NewBundleProvider("@std", bundle.Stdlib)
//	delivery 工程 = NewBundleProvider("", bundle.Files)
type RepoProvider interface {
	// Read 返回标签路径对应的模块源码或字节码。
	// isBytecode=true 表示 .starc 字节码；未找到返回 wrapped os.ErrNotExist
	// （loader 据此尝试下一个候选路径）。
	Read(path string) ([]byte, bool, error)
}

// diskProvider 磁盘实现：root 为仓库根目录。
type diskProvider struct {
	root string
}

// NewDiskProvider 创建磁盘 provider（dev 模式）。
func NewDiskProvider(root string) RepoProvider {
	return &diskProvider{root: root}
}

// Read 先试 .starc（字节码，交付物）再试 .star（源码，dev）。
func (p *diskProvider) Read(path string) ([]byte, bool, error) {
	base := strings.TrimSuffix(path, ".star")
	for _, ext := range []string{".starc", ".star"} {
		full := filepath.Join(p.root, filepath.FromSlash(base+ext))
		data, err := os.ReadFile(full)
		if err == nil {
			return data, ext == ".starc", nil
		}
		if !os.IsNotExist(err) {
			return nil, false, fmt.Errorf("read %s: %w", full, err)
		}
	}
	return nil, false, os.ErrNotExist
}

// bundleProvider 归档实现：files 为 label → base64(.starc) 映射，prefix 为 repo 前缀。
type bundleProvider struct {
	prefix string // "@std" 或 ""（用户工程）
	files  map[string]string
}

// NewBundleProvider 创建归档 provider（delivery 模式，bundle.Files / bundle.Stdlib）。
func NewBundleProvider(prefix string, files map[string]string) RepoProvider {
	return &bundleProvider{prefix: prefix, files: files}
}

// Read 单次查找：键 = prefix + "//" + path；值恒为 base64 .starc 字节码。
func (p *bundleProvider) Read(path string) ([]byte, bool, error) {
	key := starlarkrt.CanonicalKey(p.prefix, path)
	b64, ok := p.files[key]
	if !ok {
		return nil, false, os.ErrNotExist
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, false, fmt.Errorf("decode %s: %w", key, err)
	}
	return data, true, nil
}
