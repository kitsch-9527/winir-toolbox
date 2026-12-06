// Package command 提供命令执行能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（command_run），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 command_run:。
// 移植自 legacy collectors/command（丢弃 collector.Context/Extract/OutputSchema）。
package command

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"

	"go.starlark.net/starlark"
)

// lockedBuffer 让 stdout/stderr 共用一个缓冲区时也线程安全（os/exec 在二者相同
// 时通常单管道写入，这里仍加锁防御不同写入路径）。
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Bytes()
}

// CommandRun 是 command_run builtin：cmd 必填（命令字符串）；args 可选
// （参数列表）；timeout 可选（秒，0 = 不限制）。返回命令合并输出**原始字节**
// （starlark.Bytes，零字符集处理——zh 系统 cmd 输出为 GBK/OEM 字节，原样保真）。
// 取文本请用 @std:encoding.decode 显式解码（encoding.decode(bytes)），或
// @std:command 的 command.text 星层组合。错误统一前缀 command_run:。
// 经 cmd.exe /c 执行（Windows）；用 SysProcAttr.CmdLine 绕开 Go 的
// arg 引号处理（其会破坏嵌入引号的参数传给 cmd.exe /c 的行为）。
// timeout>0 时超时后用 taskkill /T 终止整棵进程树（仅杀 cmd.exe 会让子进程
// 持有输出管道，Wait 仍挂起）。
func CommandRun(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var cmd string
	var argsList *starlark.List
	var timeout int64
	if err := starlark.UnpackArgs("command_run", args, kwargs,
		"cmd", &cmd,
		"args?", &argsList,
		"timeout?", &timeout); err != nil {
		return nil, err
	}
	var cmdArgs []string
	if argsList != nil {
		for i := 0; i < argsList.Len(); i++ {
			if s, ok := starlark.AsString(argsList.Index(i)); ok {
				cmdArgs = append(cmdArgs, s)
			}
		}
	}

	c := exec.Command("cmd.exe")
	cmdLine := "/c " + cmd
	for _, a := range cmdArgs {
		cmdLine += " " + a
	}
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdLine}

	if timeout <= 0 {
		output, err := c.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("command_run: %w", err)
		}
		return starlark.Bytes(output), nil
	}

	// 有超时：Start + 等待 goroutine + 计时器；超时按进程树终止。
	out := &lockedBuffer{}
	c.Stdout = out
	c.Stderr = out
	if err := c.Start(); err != nil {
		return nil, fmt.Errorf("command_run: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	timer := time.NewTimer(time.Duration(timeout) * time.Second)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			return nil, fmt.Errorf("command_run: %w", err)
		}
		return starlark.Bytes(out.Bytes()), nil
	case <-timer.C:
		if c.Process != nil {
			_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid)).Run()
		}
		// taskkill 后给 Wait 一个短宽限；极端情况下（子进程仍持有管道）也不能
		// 让采集永久挂起——放弃回收，返回超时错误（最坏是一个 goroutine 泄漏）。
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
		return nil, fmt.Errorf("command_run: timed out after %d seconds", timeout)
	}
}
