package main

import (
	"fmt"
	"os"

	"github.com/kitsch-9527/winir-toolbox/internal/common"
	"github.com/kitsch-9527/winir-toolbox/internal/engine"
	"github.com/spf13/cobra"
)

// langFlag 是 run 子命令的 Starlark 引擎语言（zh/en），默认按系统语言检测。
var langFlag string

func main() {
	// 右键修复：mousetrap 禁用——右键/双击启动时 cobra 不弹
	// "This is a command line tool..." 并 os.Exit(1)（本工具专为右键 auto-mode 设计）。
	cobra.MousetrapHelpText = ""
	engine.AutoOrExecute(runCLI)
}

// runCLI 是 toolbox-run 的 CLI（非 auto-mode 路径）：run <entry> -- <argv> 子命令。
func runCLI() {
	root := &cobra.Command{
		Use:           "toolbox-run",
		Short:         "Starlark field executor (double-click auto-mode + run subcommand)",
		Version:       engine.Version,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	// --no-auto 供双击快捷键附加使用；engine/auto.go 在 cobra 之前读 argv 判定，
	// 这里注册仅为让 cobra 接受该参数（auto-mode 判定发生在 cobra 之前）。
	root.PersistentFlags().Bool("no-auto", false, "Disable double-click auto-mode")
	_ = root.PersistentFlags().MarkHidden("no-auto")
	root.AddCommand(newRunCmd())
	if err := root.Execute(); err != nil {
		os.Exit(engine.RenderError(err))
	}
}

// newRunCmd 创建 run <entry> -- <argv> 子命令。
// entry 是 .star/.starc 源码或 .tbp 容器；argv 经 `--` 之后透传给入口。
func newRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <entry> -- <argv>...",
		Short: "Run a Starlark entry (.star/.starc source or .tbp container)",
		Args:  cobra.ArbitraryArgs, // entry + argv（-- 之后全部是位置参数）
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return fmt.Errorf("usage: toolbox-run run <entry> [-- <argv>...]")
			}
			return runEntry(args[0], args[1:])
		},
	}
	cmd.Flags().StringVar(&langFlag, "lang", common.DetectSystemLang(), "Engine language (zh/en)")
	return cmd
}

// runEntry 构建 SetRun 环境并直接经 Runner 分派执行（.tbp/.star/.starc 判型由 planning 承担）。
// argv 透传给入口 predeclared。
func runEntry(entry string, argv []string) error {
	env, err := engine.NewRunEnv(langFlag)
	if err != nil {
		return fmt.Errorf("创建 Starlark 环境: %w", err)
	}
	if _, err := engine.NewRunner().Run(env, engine.RunRequest{EntryPath: entry, Argv: argv}); err != nil {
		return fmt.Errorf("运行剧本 %q: %w", entry, err)
	}
	return nil
}
