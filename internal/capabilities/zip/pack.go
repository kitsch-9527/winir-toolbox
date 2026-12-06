// Package zip 提供压缩能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（zip_pack），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 zip_pack:。
// 移植自 legacy collectors/zip（丢弃 collector.Context/Extract/OutputSchema）。
package zip

import (
	"fmt"
	"os"

	corezip "github.com/kitsch-9527/winir-toolbox/internal/zip"
	"go.starlark.net/starlark"
)

// ZipPack 是 zip_pack builtin：source/target 必填（源目录/目标文件）；
// password 可选（AES-256 加密）；cleanup_source 可选（打包后删除源目录）。
// 返回目标文件路径字符串。错误统一前缀 zip_pack:。
func ZipPack(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var source string
	var target string
	var password string
	var cleanupSource bool
	if err := starlark.UnpackArgs("zip_pack", args, kwargs,
		"source", &source,
		"target", &target,
		"password?", &password,
		"cleanup_source?", &cleanupSource); err != nil {
		return nil, err
	}

	if err := corezip.CompressFolder(corezip.Compress{
		SrcDir:   source,
		DestZip:  target,
		Password: password,
	}); err != nil {
		return nil, fmt.Errorf("zip_pack: %w", err)
	}

	if cleanupSource {
		os.RemoveAll(source)
	}
	return starlark.String(target), nil
}
