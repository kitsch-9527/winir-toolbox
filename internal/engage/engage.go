package engage

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/engine"
	"github.com/spf13/cobra"
)

var (
	langFlag     string
	tbpKey       string // .tbp 加密密钥（64 hex）
	maxStepsFlag uint64 // Starlark 执行步数上限（0 = 默认 5M）
)

// NewCollectCommand 创建 collect 子命令。
func NewCollectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collect <script>",
		Short: "Run a Starlark action (.star, .starc or .tbp)",
		RunE:  runEngage,
	}

	cmd.Flags().StringVar(&langFlag, "lang", "zh", "Engine language (zh/en)")
	cmd.Flags().StringVar(&tbpKey, "key", "", "Decryption key for encrypted .tbp containers (64 hex chars)")
	cmd.Flags().Uint64Var(&maxStepsFlag, "max-steps", 0, "Starlark execution step limit (default 5000000)")

	return cmd
}

func runEngage(cmd *cobra.Command, args []string) error {
	// 唯一引擎就是 Starlark，无 --engine 选择（旧旗标假接缝已删）。
	return runStarlarkScript(args)
}

// runStarlarkScript 构建请求并经 Runner 统一执行（判型/解密/root 解析由 planning 承担）：
// - .tbp 归档容器（OpenTBP → 解密如需 → bundle source）
// - .star/.starc dev 模式（磁盘标准库 + 入口目录工程根，经 loader）
func runStarlarkScript(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("请指定 .star/.starc/.tbp 脚本路径")
	}

	scriptPath := args[0]
	// `collect <script> -- <tail>` 尾参 → 入口 predeclared argv
	cliArgv := args[1:]

	env, err := engine.NewStarlarkEnv(langFlag)
	if err != nil {
		return fmt.Errorf("创建 Starlark 环境: %w", err)
	}
	env.SetMaxSteps(maxStepsFlag)

	if _, err := engine.NewRunner().Run(env, engine.RunRequest{EntryPath: scriptPath, Argv: cliArgv, KeyHex: tbpKey}); err != nil {
		return fmt.Errorf("运行剧本 %q: %w", scriptPath, err)
	}
	return nil
}
