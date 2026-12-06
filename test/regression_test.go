// Package regression_test 对 winir-toolbox 的 XP 32 位分发进行黑盒回归测试。
//
// 用补丁过的 nt51 工具链（go1.20-nt51）构建，并验证 PE 头必须满足：
// - Machine == i386（0x014c）
// - OptionalHeader Magic == PE32（0x10b）
// - SubsystemVersion == 5.1（Windows XP）
//
// 任一不满足 XP（NT 5.1）加载器都会拒绝运行该二进制：
// 用 stock Go 工具链编出的 386 二进制 SubsystemVersion 是 6.1（Win7），
// 这正是在 XP 上"无法运行"的根因。
package regression_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// nt51GoPath resolves the patched Go 1.20 toolchain:
// - $NT51_GO may point at the Go root or bin/go.exe
// - otherwise use the repo-relative third_party/nt51/go fallback
func nt51GoPath() string {
	if v := os.Getenv("NT51_GO"); v != "" {
		if strings.HasSuffix(strings.ToLower(v), ".exe") {
			return v
		}
		return filepath.Join(v, "bin", "go.exe")
	}
	return filepath.Join("..", "third_party", "nt51", "go", "bin", "go.exe")
}

func TestRegressionXpBuild(t *testing.T) {
	nt51Go := nt51GoPath()
	if _, err := os.Stat(nt51Go); err != nil {
		t.Skipf("nt51 toolchain not found at %s (set NT51_GO), skipping XP build test", nt51Go)
	}

	// 确保 build 目录存在
	buildDir := filepath.Join("..", "build")
	os.MkdirAll(buildDir, 0755)

	// 先清理旧的产物，确保验证的是本次构建结果
	// XP 分发物去 -xp 后缀，落 build/xp/（dev native 在 build/，不进发布包）
	xpDir := filepath.Join(buildDir, "xp")
	os.Remove(filepath.Join(xpDir, "toolbox-run.exe"))
	os.Remove(filepath.Join(xpDir, "toolbox-engage.exe"))

	// 运行 build.ps1 -XP -Engage -Release（nt51 + 386 + stripped）
	script := filepath.Join("..", "scripts", "build.ps1")
	cmd := exec.Command("powershell",
		"-ExecutionPolicy", "Bypass",
		"-NoProfile",
		"-File", script,
		"-XP", "-Engage", "-Release")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build.ps1 -XP -Engage -Release failed: %v\noutput:\n%s", err, out)
	}
	t.Logf("build output:\n%s", out)

	// 两个 XP 分发物都必须满足：i386 / PE32 / Subsystem 5.1
	for _, name := range []string{"toolbox-run.exe", "toolbox-engage.exe"} {
		bin := filepath.Join(xpDir, name)
		fi, err := os.Stat(bin)
		if err != nil {
			t.Fatalf("%s not found after build: %v", name, err)
		}
		if fi.Size() == 0 {
			t.Fatalf("%s is empty", name)
		}

		data, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}

		// MZ header
		if len(data) < 0x40 {
			t.Fatalf("%s: file too short for a DOS header (%d bytes)", name, len(data))
		}
		if data[0] != 'M' || data[1] != 'Z' {
			t.Fatalf("%s: not a valid PE file (no MZ header)", name)
		}

		// PE signature offset at 0x3C (4-byte little-endian e_lfanew)
		peOff := int(data[0x3C]) | int(data[0x3D])<<8 | int(data[0x3E])<<16 | int(data[0x3F])<<24
		if peOff < 0 || peOff+24+52 > len(data) {
			t.Fatalf("%s: PE offset %d out of range", name, peOff)
		}

		// PE\0\0 signature
		if string(data[peOff:peOff+4]) != "PE\000\000" {
			t.Fatalf("%s: PE signature not found", name)
		}

		// Machine field（COFF 头偏移 +4）— IMAGE_FILE_MACHINE_I386
		machine := int(data[peOff+4]) | int(data[peOff+5])<<8
		if machine != 0x14c {
			t.Fatalf("%s: expected i386 machine (0x014c), got 0x%04x", name, machine)
		}

		// OptionalHeader Magic（偏移 +24）— IMAGE_NT_OPTIONAL_HDR32_MAGIC
		magic := int(data[peOff+24]) | int(data[peOff+25])<<8
		if magic != 0x10b {
			t.Fatalf("%s: expected PE32 (0x10b), got 0x%04x", name, magic)
		}

		// SubsystemVersion：OptionalHeader 偏移 +48/+50（PE32 与 PE32+ 相同）
		// 5.1 = Windows XP / 2003。XP 加载器要求二进制请求的子系统版本 ≤ OS 版本。
		subMaj := int(data[peOff+24+48]) | int(data[peOff+24+49])<<8
		subMin := int(data[peOff+24+50]) | int(data[peOff+24+51])<<8
		if subMaj != 5 || subMin != 1 {
			t.Fatalf("%s: expected SubsystemVersion 5.1 (XP), got %d.%d", name, subMaj, subMin)
		}

		t.Logf("%s: %d bytes, PE32 i386 Subsystem 5.1 — OK", name, fi.Size())
	}
}
