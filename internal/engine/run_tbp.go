package engine

import (
	"encoding/hex"
	"fmt"
	"os"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// Bundle 别名：v2 容器类型定义在 internal/starlark（compile-star 与运行期共享）。
type Bundle = starlarkrt.Bundle

// defaultMaxSteps 是默认执行步数上限，--max-steps 可覆盖。
// 1M → 5M（2026-08-16）：全量枚举类行动（如 services 采集：800+ 注册表项 + enrich
// 重扫 JSON）合法需要 ~1.15M 步，1M 低估了大行动；5M 仍拦真死循环（秒级即上亿步）。
const defaultMaxSteps uint64 = 5_000_000

// RunTBP 执行 v2 .tbp 容器：
//
// - 标准库模块从 bundle.Stdlib 载入，用完整内部 predeclared
// - 入口与用户模块从 bundle.Files 载入，用受限 predeclared
// （修复旧 UseBundle 给入口完整 predeclared 的漏洞）
// - 容器独裁：`@std` 只从容器读，不触 exe 旁磁盘
// - 入口 globals 并入 env.globals（结果存储，永不回注入 predeclared）
func (env *StarlarkEnv) RunTBP(b *Bundle, argv ...[]string) error {
	plan := RunPlan{
		EntryKind:      RunEntryKindTBP,
		CanonicalEntry: b.Entry,
		StdlibSource:   RunSource{Kind: RunSourceBundle, Files: b.Stdlib},
		OfficialSource: RunSource{Kind: RunSourceBundle, Files: b.Stdlib},
		ProjectSource:  RunSource{Kind: RunSourceBundle, Files: b.Files},
		Argv:           flattenArgv(argv),
		Role:           b.Role,
		Needs:          b.Needs,
	}
	// bundle 已解码，天然是 resolved plan —— 直接走默认 executor，不再经过 planning。
	_, err := defaultExecutor{}.Execute(env, plan)
	return err
}

// OpenTBP 读取并解析 .tbp 容器，统一「读 + 解密决策」：
// - 明文 → 返回 Bundle（keyHex 忽略——明文容器传 --key 无副作用）
// - 加密 → keyHex 空报错；非空则 hex 解析 32 字节后 DecryptTBP
func OpenTBP(path string, keyHex string) (*Bundle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 %q: %w", path, err)
	}
	bundle, encrypted, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		return nil, err
	}
	if !encrypted {
		return bundle, nil
	}
	if keyHex == "" {
		return nil, fmt.Errorf("%q 是加密 .tbp 容器（解密需 --key，属 engage 域）", path)
	}
	key, err := decodeTBPKey(keyHex)
	if err != nil {
		return nil, err
	}
	return starlarkrt.DecryptTBP(data, key)
}

// decodeTBPKey 解析容器解密密钥（32 字节 hex；自 collect 迁入，消息原样）。
func decodeTBPKey(hexStr string) ([]byte, error) {
	key, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("解码 --key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("--key 必须是 32 字节 (64 hex)，实际 %d 字节", len(key))
	}
	return key, nil
}

// RunTBPFile 读取并执行 .tbp 容器文件（toolbox-run 的 run 命令与 auto-mode 剧本加载共用）：
// 通过 Runner planning 读取容器；空 key 保持 run 不解密容器的角色约束。
func (env *StarlarkEnv) RunTBPFile(path string, argv ...[]string) error {
	_, err := NewRunner().Run(env, RunRequest{EntryPath: path, Argv: flattenArgv(argv)})
	return err
}
