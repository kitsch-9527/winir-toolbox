package engine

import (
	"fmt"
)

// RunScript 以 dev 模式执行入口脚本（.star 源码或 .starc 单模块字节码）。
// 入口 canonical、工程根与 source 均由 Runner planning 解析。
func (env *StarlarkEnv) RunScript(entryPath string, argv ...[]string) error {
	_, err := NewRunner().Run(env, RunRequest{EntryPath: entryPath, Argv: flattenArgv(argv)})
	if err != nil {
		return fmt.Errorf("exec entry %q: %w", entryPath, err)
	}
	return nil
}
