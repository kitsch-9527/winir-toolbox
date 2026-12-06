package engine

import (
	"fmt"
	"os"
	"path/filepath"

	"go.starlark.net/starlark"
)

// ── exe_dir ───────────────────────────────────────────────────────────────────

// starlarkExeDir 返回 os.Executable() 所在目录（exe 同级）。
// playbook 用它定位输出根目录（对齐原 .cmd 的 %~dp0 语义）。
func (env *StarlarkEnv) starlarkExeDir(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	exe, err := os.Executable()
	if err != nil {
		return starlark.None, fmt.Errorf("exe_dir: %w", err)
	}
	return starlark.String(filepath.Dir(exe)), nil
}

// ── fs_move ───────────────────────────────────────────────────────────────────

// starlarkFSMove 移动/重命名文件（自动创建目标父目录）。
//
//	fs_move(source, dest)
//
// 用于 ExampleAV VERSION → ExampleAV_VERSION / ExampleAV_VERSION 重命名场景。
func (env *StarlarkEnv) starlarkFSMove(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var source, dest starlark.String
	if err := starlark.UnpackArgs("fs_move", args, kwargs,
		"source", &source,
		"dest", &dest,
	); err != nil {
		return starlark.None, err
	}

	s := string(source)
	d := string(dest)
	if err := os.MkdirAll(filepath.Dir(d), 0755); err != nil {
		return starlark.None, fmt.Errorf("fs_move: mkdir %s: %w", filepath.Dir(d), err)
	}
	if err := os.Rename(s, d); err != nil {
		return starlark.None, fmt.Errorf("fs_move: %s → %s: %w", s, d, err)
	}
	return starlark.None, nil
}

// ── fs_remove ─────────────────────────────────────────────────────────────────

// starlarkFSRemove 删除文件或目录（递归），对齐原脚本 rd /s /q 语义。
//
//	fs_remove(path)
func (env *StarlarkEnv) starlarkFSRemove(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path starlark.String
	if err := starlark.UnpackArgs("fs_remove", args, kwargs,
		"path", &path,
	); err != nil {
		return starlark.None, err
	}

	p := string(path)
	if err := os.RemoveAll(p); err != nil {
		return starlark.None, fmt.Errorf("fs_remove: %s: %w", p, err)
	}
	return starlark.None, nil
}
