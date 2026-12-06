package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	wprocess "github.com/kitsch-9527/wcorefx/process"
	"github.com/kitsch-9527/winir-toolbox/internal/common"
	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"golang.org/x/sys/windows"
)

// AutoOrExecute 是执行器入口（toolbox-run main 调用）。
//
// 双击自动执行模式（auto-mode）：非终端启动（双击）且未传 --no-auto 时，
// 自动检测语言/编码 → 找同级 .tbp 剧本 → Runner.Run 执行 → 完成提示 → 等键退出。
// 否则走 fallback（非 auto 路径——toolbox-run 的 run 子命令 CLI）。
func AutoOrExecute(fallback func()) {
	launched, err := wprocess.IsConsoleLaunched()
	if shouldAutoMode(launched, err, hasNoAutoArg(os.Args[1:])) {
		runAutoMode()
		return
	}
	fallback()
}

// ErrNoPlaybook 表示 exe 目录没有 .tbp 剧本。
var ErrNoPlaybook = errors.New("未找到 .tbp 剧本")

// ErrAmbiguousPlaybook 表示目录有多个非固定名 .tbp，无法自动选择。
var ErrAmbiguousPlaybook = errors.New("发现多个 .tbp 剧本，请保留固定名 playbook.tbp 或仅一个剧本")

// findPlaybook 在 dir 顶层查找要自动运行的剧本（auto-mode：
//
// 1. 固定名 playbook.tbp 存在 → 用之（即使还有其他 tbp，固定名优先）
// 2. 否则恰好一个 *.tbp → 用之
// 3. 否则（0 个 / 多个非固定名）→ 返回 sentinel error
func findPlaybook(dir string) (string, error) {
	fixed := filepath.Join(dir, "playbook.tbp")
	if fi, err := os.Stat(fixed); err == nil && !fi.IsDir() {
		return fixed, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read dir %s: %w", dir, err)
	}
	var tbps []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".tbp") {
			tbps = append(tbps, filepath.Join(dir, e.Name()))
		}
	}
	switch len(tbps) {
	case 0:
		return "", ErrNoPlaybook
	case 1:
		return tbps[0], nil
	default:
		return "", ErrAmbiguousPlaybook
	}
}

// hasNoAutoArg 扫描 argv 是否含 --no-auto（auto-mode 判定前置）。
func hasNoAutoArg(args []string) bool {
	for _, arg := range args {
		if arg == "--no-auto" {
			return true
		}
	}
	return false
}

// shouldAutoMode 判断是否应进入双击自动执行模式：
// noAuto → false；启动检测失败 → false（保守走 CLI）；终端启动 → false；双击 → true。
func shouldAutoMode(launched bool, err error, noAuto bool) bool {
	if noAuto {
		return false
	}
	if err != nil {
		return false
	}
	return !launched
}

// runAutoMode 双击自动执行模式（auto-mode）：
// 检测语言/编码 → 找剧本 → 启动提示 → Runner.Run 执行 → 完成提示 → 等键退出。
// 所有消息单语（按 lang）且经编码感知 writer 输出，防止中文乱码。
func runAutoMode() {
	lang := common.DetectSystemLang()
	cp := common.DetectConsoleCP()
	enc := detectEncFromCP(cp)
	stdio.SetEncoding(string(enc))
	out := stdio.EncodingWriter(os.Stdout, enc)

	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(out, "! %s\n", autoMsg(lang, "无法定位程序目录", "cannot locate executable directory"))
		WaitAnyKey(lang)
		os.Exit(1)
	}

	playbook, err := findPlaybook(filepath.Dir(exe))
	if err != nil {
		switch {
		case errors.Is(err, ErrNoPlaybook):
			fmt.Fprintln(out, "\n  "+autoMsg(lang,
				"双击自动执行模式：未找到 .tbp 剧本\n\n请将 playbook.tbp 或唯一 .tbp 剧本放置于本程序同级目录。\n使用 --no-auto 跳过此模式。",
				"Auto-run mode (double-click): no .tbp playbook found\n\nPlace playbook.tbp or a single .tbp next to this program.\nUse --no-auto to skip auto-run mode."))
		case errors.Is(err, ErrAmbiguousPlaybook):
			fmt.Fprintln(out, "\n  "+autoMsg(lang,
				"发现多个 .tbp 剧本：请保留固定名 playbook.tbp 或仅一个剧本",
				"Multiple .tbp playbooks found: keep playbook.tbp or a single playbook"))
		default:
			fmt.Fprintf(out, "! %v\n", err)
		}
		WaitAnyKey(lang)
		os.Exit(1)
	}

	fmt.Fprintf(out, "\n[auto-run] %s\n\n", filepath.Base(playbook))

	// field 交付场景（auto-mode：剧本不限于执行器型（cli.tbp），现场交付
	// 物即采集剧本（services/software_list 写证据文件）——它们依赖
	// SetEngage 编排 builtin（out_csv/out_json/out_text/finalize_manifest）。auto-mode
	// 用全量 set：双击/右键可跑任意剧本；CLI run 子命令保持 SetRun 精简（run 砍编排层）。
	env, err := NewStarlarkEnv(lang)
	if err != nil {
		fmt.Fprintf(out, "! 创建执行环境失败: %v\n", err)
		WaitAnyKey(lang)
		os.Exit(1)
	}
	if _, err := NewRunner().Run(env, RunRequest{EntryPath: playbook}); err != nil {
		code := RenderError(err)
		WaitAnyKey(lang)
		os.Exit(code)
	}
	fmt.Fprintln(out, "\n  done")
	WaitAnyKey(lang)
	os.Exit(0)
}

// autoMsg 返回单语消息（按 lang，不输出双语——防另一语言乱码）。
// 委托 internal/common.LocalizedText.PickLang——选择链唯一，autoMsg 只是双语构造适配器。
func autoMsg(lang, zh, en string) string {
	return (common.LocalizedText{"zh": zh, "en": en}).PickLang(lang)
}

// WaitAnyKey 在 Windows 终端等待用户按任意键后退出。
// 单语消息（按 lang）且编码感知输出，防止中文乱码。
func WaitAnyKey(lang string) {
	stat, err := os.Stdin.Stat()
	if err != nil || (stat.Mode()&os.ModeCharDevice) == 0 {
		return
	}
	msg := (common.LocalizedText{"zh": "按任意键退出...", "en": "Press any key to exit..."}).PickLang(lang)
	fmt.Fprintf(stdio.EncodingWriter(os.Stdout, stdio.Enc(stdio.Encoding)), "\n  %s", msg)
	cmd := exec.Command("cmd", "/c", "pause >nul 2>&1")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

// cpToEnc maps Windows console output code pages to encoding names.
var cpToEnc = map[int]stdio.Enc{
	437: "cp437",
	850: "cp850",
	852: "cp852",
	858: "cp850",
	866: "cp866",
	936: "gbk",
	// 950 = Big5（zh-TW）。vendor 的 x/text 不含 traditionalchinese 包，
	// 无法注册 big5 编码器；控制台路径本就走 WriteConsoleW，重定向输出用 UTF-8
	// 比误用 GBK 更安全（不会把繁体字节替成 '?'）。
	950:   "utf8",
	1252:  "cp1252",
	65001: "utf8",
}

// isModernTerminal 检测终端是否支持原生 UTF-8。
var (
	isModernTerminalOnce sync.Once
	isModernTerminalVal  bool
)

func checkModernTerminal() {
	const win11Build = 22000
	dll := windows.NewLazySystemDLL("ntdll.dll")
	proc := dll.NewProc("RtlGetVersion")
	if proc.Find() != nil {
		return
	}
	var buf [276]byte
	*(*uint32)(unsafe.Pointer(&buf[0])) = uint32(len(buf))
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])))
	if ret != 0 {
		return
	}
	major := *(*uint32)(unsafe.Pointer(&buf[4]))
	build := *(*uint32)(unsafe.Pointer(&buf[12]))
	isModernTerminalVal = major >= 10 && build >= win11Build
}

func isModernTerminal() bool {
	isModernTerminalOnce.Do(checkModernTerminal)
	return isModernTerminalVal
}

func detectEncFromCP(cp int) stdio.Enc {
	if isModernTerminal() {
		return "utf8"
	}
	if enc, ok := cpToEnc[cp]; ok {
		return enc
	}
	return "utf8"
}
