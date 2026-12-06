package engine

import (
	"go.starlark.net/starlark"
)

// 版本信息，实际使用时可通过编译参数注入（-ldflags -X 覆盖引擎 Version 变量）。
var (
	Version   = "0.1.0-dev"
	BuildTime = "unknown"
	Commit    = "unknown"
)

// starlarkVersion 是 version builtin：返回 {version, build_time, commit} dict。
// @std:cli 的 util.star version handler消费并渲染；engage 编排同样可用。
// build 注入：toolbox-run 构建时经 -ldflags "-X github.com/kitsch-9527/winir-toolbox/internal/engine.Version=..." 覆盖。
func (env *StarlarkEnv) starlarkVersion(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(b.Name(), args, kwargs); err != nil {
		return nil, err
	}
	d := starlark.NewDict(3)
	d.SetKey(starlark.String("version"), starlark.String(Version))
	d.SetKey(starlark.String("build_time"), starlark.String(BuildTime))
	d.SetKey(starlark.String("commit"), starlark.String(Commit))
	return d, nil
}
