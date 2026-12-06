package fs

import (
	"path/filepath"
	"strings"
)

// LongPath 幂等加 \\?\ 前缀，使 CopyFileExW 跨 MAX_PATH 260。
// 已带 \\?\ / \\?\UNC\ / \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopyN\ 前缀的
// 路径不重复加前缀——VSS 快照路径重复前缀会坏路径。
// 分隔符先规整（/ → \）：\\?\ 前缀下 / 不是合法分隔符，不规整会坏路径。
// 相对路径先绝对化（filepath.Abs）——直接拼 `\\?\build\a` 是无效路径（\\?\ 前缀
// 只对绝对路径有效），CopyFileExW 会报 src_not_found 误导调试。测试/相对 workdir
// 传入 copy 引擎是现实场景（starlark/tests/copy.star 用相对 build 目录）。
func LongPath(path string) string {
	path = strings.ReplaceAll(path, "/", `\`)
	if strings.HasPrefix(path, `\\?\`) {
		return path
	}
	if strings.HasPrefix(path, `\\`) {
		return `\\?\UNC\` + strings.TrimPrefix(path, `\\`)
	}
	if !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	return `\\?\` + path
}
