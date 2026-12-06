package engine

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	sec "github.com/kitsch-9527/wcorefx/security"
	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// ── @std:cli 薄 cobra 封装 ───────────────────────────────
//
// 6 builtin 包 cobra 最小子集：command / flag / arg / add / handler / execute。
// cobra 保留 flag 解析 / 帮助 / 分派；命令树 / 参数 / 渲染归 star。
// 句柄 = int id，Go 侧表驱动；cli_execute 结束后清句柄表（句柄不逃逸）。
// handler 收 ctx = struct(arg, flag, args, flags)——arg/flag 按名查值。

type cliArgDef struct {
	Name     string
	Required bool
	Desc     string
}

type cliFlagDef struct {
	Name       string
	Short      string
	Type       string // "string" / "bool" / "int"
	Default    starlark.Value
	Required   bool
	Desc       string
	Enum       []string
	Persistent bool // root 全局 flag（cobra persistent flags，子命令继承）
}

type cliState struct {
	cmds       map[int]*cobra.Command
	ids        map[*cobra.Command]int // 反向索引：ctx 构造时定位祖先 persistent flag
	args       map[int][]cliArgDef
	flags      map[int][]cliFlagDef
	handlers   map[int]starlark.Callable
	nextID     int
	lastResult starlark.Value
}

func newCLIState() *cliState {
	return &cliState{
		cmds:     map[int]*cobra.Command{},
		ids:      map[*cobra.Command]int{},
		args:     map[int][]cliArgDef{},
		flags:    map[int][]cliFlagDef{},
		handlers: map[int]starlark.Callable{},
	}
}

// cli_command(use, aliases=[], short="", long="") → int 句柄
func (env *StarlarkEnv) starlarkCLICommand(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var use starlark.String
	aliases := starlark.NewList(nil)
	short := starlark.String("")
	long := starlark.String("")
	if err := starlark.UnpackArgs("cli_command", args, kwargs,
		"use", &use, "aliases?", &aliases, "short?", &short, "long?", &long); err != nil {
		return starlark.None, fmt.Errorf("cli.command: %w", err)
	}
	cmd := &cobra.Command{Use: string(use), Short: string(short), Long: string(long)}
	for i := 0; i < aliases.Len(); i++ {
		if s, ok := aliases.Index(i).(starlark.String); ok {
			cmd.Aliases = append(cmd.Aliases, string(s))
		}
	}
	id := env.cli.nextID
	env.cli.nextID++
	env.cli.cmds[id] = cmd
	env.cli.ids[cmd] = id
	return starlark.MakeInt(id), nil
}

// cli_flag(cmd, name, short="", type="string", default=None, required=False, desc="", enum=None)
func (env *StarlarkEnv) starlarkCLIFlag(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var cmdID int64
	var name starlark.String
	short := starlark.String("")
	typ := starlark.String("string")
	def := starlark.Value(starlark.None)
	required := false
	desc := starlark.String("")
	enumList := starlark.NewList(nil)
	persistent := false
	if err := starlark.UnpackArgs("cli_flag", args, kwargs,
		"cmd", &cmdID, "name", &name,
		"short?", &short, "type?", &typ, "default?", &def, "required?", &required,
		"desc?", &desc, "enum?", &enumList, "persistent?", &persistent); err != nil {
		return starlark.None, fmt.Errorf("cli.flag: %w", err)
	}
	cmd, ok := env.cli.cmds[int(cmdID)]
	if !ok {
		return starlark.None, fmt.Errorf("cli.flag: unknown cmd %d", cmdID)
	}
	fd := cliFlagDef{
		Name: string(name), Short: string(short), Type: string(typ),
		Default: def, Required: required, Desc: string(desc), Persistent: persistent,
	}
	for i := 0; i < enumList.Len(); i++ {
		if s, ok := enumList.Index(i).(starlark.String); ok {
			fd.Enum = append(fd.Enum, string(s))
		}
	}
	if err := registerCLIFlag(cmd, fd); err != nil {
		return starlark.None, fmt.Errorf("cli.flag: %w", err)
	}
	env.cli.flags[int(cmdID)] = append(env.cli.flags[int(cmdID)], fd)
	return starlark.None, nil
}

// registerCLIFlag 在 cobra 命令上注册一个 flag（下划线 → 连字符，CLI 规范）。
// persistent=true → cmd.PersistentFlags()（root 全局 flag，子命令继承——
// main.star 的 encoding/debug 是 root persistent flag，argv 透传全参时子命令可解析）。
// required 标注必须在 flag 注册之后设置：pflag.SetAnnotation 对不存在的 flag 返回
// "no such flag"，提前调用会被静默丢弃（required 形同虚设）。
func registerCLIFlag(cmd *cobra.Command, fd cliFlagDef) error {
	flagName := strings.ReplaceAll(fd.Name, "_", "-")
	desc := fd.Desc
	if len(fd.Enum) > 0 {
		desc = desc + " (" + strings.Join(fd.Enum, "/") + ")"
	}
	flags := cmd.Flags()
	if fd.Persistent {
		flags = cmd.PersistentFlags()
	}
	switch fd.Type {
	case "bool":
		d := false
		if b, ok := fd.Default.(starlark.Bool); ok {
			d = bool(b)
		}
		if fd.Short != "" {
			flags.BoolP(flagName, fd.Short, d, desc)
		} else {
			flags.Bool(flagName, d, desc)
		}
	case "int":
		var d int64
		if n, ok := fd.Default.(starlark.Int); ok {
			d, _ = n.Int64()
		}
		if fd.Short != "" {
			flags.Int64P(flagName, fd.Short, d, desc)
		} else {
			flags.Int64(flagName, d, desc)
		}
	default: // string
		d := ""
		if s, ok := fd.Default.(starlark.String); ok {
			d = string(s)
		}
		if fd.Short != "" {
			flags.StringP(flagName, fd.Short, d, desc)
		} else {
			flags.String(flagName, d, desc)
		}
	}
	if len(fd.Enum) > 0 {
		enumVals := fd.Enum
		_ = cmd.RegisterFlagCompletionFunc(flagName,
			func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
				return enumVals, cobra.ShellCompDirectiveNoFileComp
			})
	}
	if fd.Required {
		if fd.Persistent {
			return cmd.MarkPersistentFlagRequired(flagName)
		}
		return cmd.MarkFlagRequired(flagName)
	}
	return nil
}

// cli_arg(cmd, name, required=False, desc="") —— 位置参数，按声明序映射
func (env *StarlarkEnv) starlarkCLIArg(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var cmdID int64
	var name starlark.String
	required := false
	desc := starlark.String("")
	if err := starlark.UnpackArgs("cli_arg", args, kwargs,
		"cmd", &cmdID, "name", &name, "required?", &required, "desc?", &desc); err != nil {
		return starlark.None, fmt.Errorf("cli.arg: %w", err)
	}
	if _, ok := env.cli.cmds[int(cmdID)]; !ok {
		return starlark.None, fmt.Errorf("cli.arg: unknown cmd %d", cmdID)
	}
	env.cli.args[int(cmdID)] = append(env.cli.args[int(cmdID)], cliArgDef{
		Name: string(name), Required: required, Desc: string(desc),
	})
	return starlark.None, nil
}

// cli_add(parent, child)
func (env *StarlarkEnv) starlarkCLIAdd(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var parentID, childID int64
	if err := starlark.UnpackArgs("cli_add", args, kwargs,
		"parent", &parentID, "child", &childID); err != nil {
		return starlark.None, fmt.Errorf("cli.add: %w", err)
	}
	parent, ok := env.cli.cmds[int(parentID)]
	child, ok2 := env.cli.cmds[int(childID)]
	if !ok || !ok2 {
		return starlark.None, fmt.Errorf("cli.add: unknown cmd")
	}
	parent.AddCommand(child)
	return starlark.None, nil
}

// cli_handler(cmd, fn) —— fn 是 star 函数值，存表，execute 时经 thread.Call 调
func (env *StarlarkEnv) starlarkCLIHandler(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var cmdID int64
	var fn starlark.Callable
	if err := starlark.UnpackArgs("cli_handler", args, kwargs,
		"cmd", &cmdID, "fn", &fn); err != nil {
		return starlark.None, fmt.Errorf("cli.handler: %w", err)
	}
	if _, ok := env.cli.cmds[int(cmdID)]; !ok {
		return starlark.None, fmt.Errorf("cli.handler: unknown cmd %d", cmdID)
	}
	env.cli.handlers[int(cmdID)] = fn
	return starlark.None, nil
}

// cli_execute(cmd, argv) —— 跑 cobra Execute，RunE 经 thread.Call 调 handler（传 ctx），
// 返回 handler 结果；结束后清句柄表。
func (env *StarlarkEnv) starlarkCLIExecute(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var rootID int64
	argvList := starlark.NewList(nil)
	encodingStr := starlark.String("")
	debugBool := false
	if err := starlark.UnpackArgs("cli_execute", args, kwargs,
		"cmd", &rootID, "argv", &argvList,
		"encoding?", &encodingStr, "debug?", &debugBool); err != nil {
		return starlark.None, fmt.Errorf("cli.execute: %w", err)
	}
	root, ok := env.cli.cmds[int(rootID)]
	if !ok {
		return starlark.None, fmt.Errorf("cli.execute: unknown cmd %d", rootID)
	}

	// 显式 encoding/debug 参数（main.star 透传 root 全局 flag）——
	// 在构建 out/err writer 与 Execute 之前应用，与 engage root 全局 flag 处理一致。
	if string(encodingStr) != "" {
		stdio.SetEncoding(string(encodingStr))
	}
	if debugBool {
		// SeDebugPrivilege 是 best-effort：非管理员会话不持有该特权时命令仍应执行。
		if err := sec.EnableDebugPrivilege(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: enable SeDebugPrivilege: %v\n", err)
		}
	}

	env.cliWireRunners()

	// 非 nil 空 slice：空 argv（右键自动运行场景）传给 cobra 时不回退 os.Args，
	// 否则 cobra 把 exe 命令行尾参（collect/--engine/...）当子命令 → "unknown command"。
	argv := []string{}
	for i := 0; i < argvList.Len(); i++ {
		if s, ok := argvList.Index(i).(starlark.String); ok {
			argv = append(argv, string(s))
		}
	}

	// 编码感知输出（右键场景 auto-mode 已检测控制台编码；cobra 默认裸 writer 中文会乱码）
	enc := stdio.Enc(stdio.Encoding)
	root.SetOut(stdio.EncodingWriter(os.Stdout, enc))
	root.SetErr(stdio.EncodingWriter(os.Stderr, enc))

	root.SetArgs(argv)
	env.cli.lastResult = starlark.None
	if err := root.Execute(); err != nil {
		env.cli = newCLIState() // 句柄不逃逸
		// 裸跑显示帮助（如空 argv）是干净退出，非错误
		if errors.Is(err, flag.ErrHelp) {
			return starlark.None, nil
		}
		return starlark.None, err
	}
	result := env.cli.lastResult
	env.cli = newCLIState() // 句柄不逃逸
	return result, nil
}

// cli_env(cmd, name, argv) —— 从 argv 中解析目标 flag 的值（不依赖 cobra 执行）。
// 从左到右扫 argv：遇到字面 "--" 即停（跳过尾参段）；命中目标 flag（同时匹配
// 原始名与 registerCLIFlag 连字符化名）：
//
//	--name=value 取等号后
//	string/int 取下一元素（若非 flag）
//	bool --name → True / --name=false → False
//
// 未命中 → 返回该 cmd 已注册 cliFlagDef 的 Default（string/int/bool 按 type 转
// starlark 值；bool 默认 false）。用于 main.star 在 cli.execute 前读取 root 全局
// flag（encoding/debug）——argv 透传全参，cobra 解析前需要值。
func (env *StarlarkEnv) starlarkCLIEnv(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var cmdID int64
	var name starlark.String
	argvList := starlark.NewList(nil)
	if err := starlark.UnpackArgs("cli_env", args, kwargs,
		"cmd", &cmdID, "name", &name, "argv", &argvList); err != nil {
		return starlark.None, fmt.Errorf("cli.env: %w", err)
	}
	if _, ok := env.cli.cmds[int(cmdID)]; !ok {
		return starlark.None, fmt.Errorf("cli.env: unknown cmd %d", cmdID)
	}

	// 定位 flag 定义（取默认值）；未注册的 flag 视为无默认（None）。
	var def *cliFlagDef
	for i := range env.cli.flags[int(cmdID)] {
		fd := &env.cli.flags[int(cmdID)][i]
		if fd.Name == string(name) {
			def = fd
			break
		}
	}

	argv := []string{}
	for i := 0; i < argvList.Len(); i++ {
		if s, ok := argvList.Index(i).(starlark.String); ok {
			argv = append(argv, string(s))
		}
	}

	flagName := strings.ReplaceAll(string(name), "_", "-")

scan:
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			break // 尾参段：其后全是位置参数，不再解析 flag
		}
		if len(a) < 2 || a[0] != '-' {
			continue
		}
		trimmed := strings.TrimLeft(a, "-")
		k, v := trimmed, ""
		hasEq := false
		if eq := strings.Index(trimmed, "="); eq >= 0 {
			k, v = trimmed[:eq], trimmed[eq+1:]
			hasEq = true
		}
		if k != flagName && k != string(name) {
			continue
		}
		if def == nil {
			return starlark.None, fmt.Errorf("cli.env: flag %q not registered", string(name))
		}
		switch def.Type {
		case "bool":
			if hasEq {
				bv, err := strconv.ParseBool(v)
				if err != nil {
					return starlark.None, fmt.Errorf("cli.env: --%s: invalid bool %q", flagName, v)
				}
				return starlark.Bool(bv), nil
			}
			return starlark.True, nil
		case "int":
			if hasEq {
				n, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return starlark.None, fmt.Errorf("cli.env: --%s: invalid int %q", flagName, v)
				}
				return starlark.MakeInt64(n), nil
			}
			if i+1 < len(argv) && !isFlagToken(argv[i+1]) {
				n, err := strconv.ParseInt(argv[i+1], 10, 64)
				if err != nil {
					return starlark.None, fmt.Errorf("cli.env: --%s: invalid int %q", flagName, argv[i+1])
				}
				return starlark.MakeInt64(n), nil
			}
		default: // string
			if hasEq {
				return starlark.String(v), nil
			}
			if i+1 < len(argv) && !isFlagToken(argv[i+1]) {
				return starlark.String(argv[i+1]), nil
			}
		}
		break scan // 命中但无值可取 → 落到默认值
	}

	// 未命中（或无值可取）→ 默认值
	if def == nil {
		return starlark.None, nil
	}
	switch def.Type {
	case "bool":
		if bv, ok := def.Default.(starlark.Bool); ok {
			return bv, nil
		}
		return starlark.False, nil
	case "int":
		if n, ok := def.Default.(starlark.Int); ok {
			return n, nil
		}
		return starlark.MakeInt64(0), nil
	default: // string
		if s, ok := def.Default.(starlark.String); ok {
			return s, nil
		}
		return starlark.String(""), nil
	}
}

// isFlagToken 判断 argv 元素是否为 flag token（"--" 由调用方单独处理，单个 "-" 是位置参数）。
func isFlagToken(s string) bool {
	return len(s) > 1 && s[0] == '-' && s != "--"
}

// cliWireRunners 给所有带 handler 的命令接 RunE + Args 校验器（execute/repl 共用）。
func (env *StarlarkEnv) cliWireRunners() {
	for id, cmd := range env.cli.cmds {
		handler, has := env.cli.handlers[id]
		if !has {
			continue
		}
		cmdID := id
		cmd.RunE = func(cmd *cobra.Command, cmdArgs []string) error {
			result, err := starlark.Call(env.thread, handler,
				starlark.Tuple{env.cliBuildCtx(cmdID, cmd, cmdArgs)}, nil)
			if err != nil {
				return err
			}
			env.cli.lastResult = result
			return nil
		}
		var required, total int
		for _, a := range env.cli.args[id] {
			total++
			if a.Required {
				required++
			}
		}
		switch {
		case total == 0:
		case required == total:
			cmd.Args = cobra.ExactArgs(total)
		default:
			cmd.Args = cobra.RangeArgs(required, total)
		}
	}
}

// cliResetFlags 把所有命令的 flag 恢复默认值（pflag 跨 Execute 不重置）。
// REPL 反复执行同一 cobra 树：上一次的 --format json / --drivers 等会残留，
// 让下一次缺省调用仍走旧值；help flag 残留还会渲染帮助而非执行 handler。
func (env *StarlarkEnv) cliResetFlags() {
	reset := func(fs *pflag.FlagSet) {
		fs.VisitAll(func(f *pflag.Flag) {
			if f.Changed || f.Value.String() != f.DefValue {
				_ = f.Value.Set(f.DefValue)
			}
			f.Changed = false
		})
	}
	for _, cmd := range env.cli.cmds {
		reset(cmd.Flags())
		reset(cmd.PersistentFlags())
	}
}

// cli_repl(cmd) —— 交互式 REPL（右键自动运行场景：显示帮助 → 等待操作 → exit/quit 退出）。
// 逐行读 stdin，引号感知解析后经同一 cobra 树执行；句柄表跨迭代存活（不清理）。
// 输出走编码感知 writer（auto-mode 已检测控制台编码）。
func (env *StarlarkEnv) starlarkCLIRepl(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var rootID int64
	if err := starlark.UnpackArgs("cli_repl", args, kwargs, "cmd", &rootID); err != nil {
		return starlark.None, fmt.Errorf("cli.repl: %w", err)
	}
	root, ok := env.cli.cmds[int(rootID)]
	if !ok {
		return starlark.None, fmt.Errorf("cli.repl: unknown cmd %d", rootID)
	}

	enc := stdio.Enc(stdio.Encoding)
	out := stdio.EncodingWriter(os.Stdout, enc)
	errW := stdio.EncodingWriter(os.Stderr, enc)
	root.SetOut(out)
	root.SetErr(errW)

	env.cliWireRunners()

	// 显示帮助：不经 cobra Execute（避免 pflag 的 help flag 残留影响后续命令执行）
	root.Help()
	fmt.Fprintln(out, "输入 exit/quit 退出")

	// 控制台输入：右键 elevated 场景 os.Stdin 可能是 NUL（stat 失败/空 mode），
	// 显式开 CONIN$ 回退；正常管道/控制台（有效 handle）仍用 os.Stdin，不破坏管道输入。
	in := os.Stdin
	if stat, err := os.Stdin.Stat(); err != nil || stat.Mode() == 0 {
		if f, cerr := os.Open("CONIN$"); cerr == nil {
			defer f.Close()
			in = f
		}
	}
	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprintf(out, "%s > ", root.Name())
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		// 剥 UTF-8 BOM：PowerShell 管道 / 重定向 UTF-8 文件给首行注入 BOM，
		// 不剥会让 cobra 认成 "startup" → unknown command。交互终端无此前缀。
		line = strings.TrimPrefix(line, "\ufeff")
		if line == "" {
			continue
		}
		cmdArgs := parseArgs(line)
		if len(cmdArgs) == 0 {
			continue
		}
		switch strings.ToLower(cmdArgs[0]) {
		case "exit", "quit":
			// 直接退出进程：右键场景窗口即关，无 auto-mode「按任意键退出」
			os.Exit(0)
		}
		// 防御：pflag 跨 Execute 不重置 flag，全部恢复默认值后再执行。
		env.cliResetFlags()
		root.SetArgs(cmdArgs)
		if err := root.Execute(); err != nil && !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(errW, "错误：%v\n", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return starlark.None, fmt.Errorf("cli.repl: 读取输入失败：%w", err)
	}
	return starlark.None, nil
}

// parseArgs 解析输入行，支持引号包裹的参数（跨包复制的独立实现）。
func parseArgs(input string) []string {
	var args []string
	var current strings.Builder
	inQuotes := false
	quoteChar := byte(0)

	for i := 0; i < len(input); i++ {
		c := input[i]
		switch {
		case c == '"' || c == '\'':
			if !inQuotes {
				inQuotes = true
				quoteChar = c
			} else if c == quoteChar {
				inQuotes = false
			} else {
				current.WriteByte(c)
			}
		case c == ' ' && !inQuotes:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(c)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args
}

// cliBuildCtx 构造 handler 的 ctx：arg/flag 按名查值（闭包表）+ args/flags dict。
func (env *StarlarkEnv) cliBuildCtx(id int, cmd *cobra.Command, posArgs []string) starlark.Value {
	argsDict := starlark.NewDict(len(env.cli.args[id]))
	argLookup := map[string]starlark.Value{}
	for i, a := range env.cli.args[id] {
		var v starlark.Value = starlark.None
		if i < len(posArgs) {
			v = starlark.String(posArgs[i])
		}
		argsDict.SetKey(starlark.String(a.Name), v)
		argLookup[a.Name] = v
	}

	// 本命令声明的 flag + 祖先命令的 persistent flag（cobra 已为子命令解析继承值，
	// ctx 也应能按名读取；子命令同名声明优先）。
	var flagDefs []cliFlagDef
	for p := cmd.Parent(); p != nil; p = p.Parent() {
		pid, ok := env.cli.ids[p]
		if !ok {
			continue
		}
		for _, f := range env.cli.flags[pid] {
			if f.Persistent {
				flagDefs = append(flagDefs, f)
			}
		}
	}
	flagDefs = append(flagDefs, env.cli.flags[id]...)

	flagsDict := starlark.NewDict(len(flagDefs))
	flagLookup := map[string]starlark.Value{}
	for _, f := range flagDefs {
		flagName := strings.ReplaceAll(f.Name, "_", "-")
		var v starlark.Value
		switch f.Type {
		case "bool":
			b, _ := cmd.Flags().GetBool(flagName)
			v = starlark.Bool(b)
		case "int":
			n, _ := cmd.Flags().GetInt64(flagName)
			v = starlark.MakeInt64(n)
		default:
			s, _ := cmd.Flags().GetString(flagName)
			v = starlark.String(s)
		}
		flagsDict.SetKey(starlark.String(f.Name), v)
		flagLookup[f.Name] = v
	}

	argFn := starlark.NewBuiltin("arg", func(
		thread *starlark.Thread, b *starlark.Builtin,
		a starlark.Tuple, k []starlark.Tuple,
	) (starlark.Value, error) {
		var name starlark.String
		if err := starlark.UnpackArgs("arg", a, k, "name", &name); err != nil {
			return starlark.None, err
		}
		if v, ok := argLookup[string(name)]; ok {
			return v, nil
		}
		return starlark.None, fmt.Errorf("cli: unknown arg %q", string(name))
	})
	flagFn := starlark.NewBuiltin("flag", func(
		thread *starlark.Thread, b *starlark.Builtin,
		a starlark.Tuple, k []starlark.Tuple,
	) (starlark.Value, error) {
		var name starlark.String
		if err := starlark.UnpackArgs("flag", a, k, "name", &name); err != nil {
			return starlark.None, err
		}
		if v, ok := flagLookup[string(name)]; ok {
			return v, nil
		}
		return starlark.None, fmt.Errorf("cli: unknown flag %q", string(name))
	})

	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"arg":   argFn,
		"flag":  flagFn,
		"args":  argsDict,
		"flags": flagsDict,
	})
}
