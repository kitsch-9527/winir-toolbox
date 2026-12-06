package engage

import (
	"os"

	"github.com/kitsch-9527/winir-toolbox/internal/engine"
	"github.com/spf13/cobra"
)

var EngageRootCmd = &cobra.Command{
	Use:           "toolbox-engage",
	Short:         "Configuration-driven Windows incident-response collection engine",
	Version:       engine.Version,
	SilenceErrors: true,
	SilenceUsage:  true,
}

func init() {
	// 禁用 cobra mousetrap：右键/双击启动时 cobra 检测父进程为 explorer.exe 会打印
	// "This is a command line tool..." 并 os.Exit(1)——本工具为右键/双击编排而生，
	// 该提示错误且致命（cli_repl 首跑 Execute 即被杀）。
	cobra.MousetrapHelpText = ""
	EngageRootCmd.AddCommand(NewCollectCommand())
}

// ExecuteEngage 是采集引擎的入口包装器（非 auto-mode；auto-mode 归 toolbox-run）。
func ExecuteEngage() {
	if err := EngageRootCmd.Execute(); err != nil {
		os.Exit(engine.RenderError(err))
	}
}
