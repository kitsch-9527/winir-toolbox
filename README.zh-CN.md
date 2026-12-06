# winir-toolbox

**Starlark 驱动的 Windows 应急响应采集引擎。**

`winir-toolbox` 把声明式 `.star` 采集行动编译成自包含 `.tbp` 容器，在 Windows
终端上离线运行——覆盖 XP~Win11（含 32 位），无运行时依赖。

> 状态：**v0.1.0 alpha**。`v1.0` 前 action API 与 `.tbp` 格式可能变化，生产使用请固定版本。

[English](README.md)

## 二进制

| 二进制 | 用途 |
|---|---|
| `toolbox-engage` | 执行 `.star` / `.starc` / `.tbp` 采集行动，产出证据包 |
| `toolbox-run` | 执行行动（`run <entry> -- <argv>`）；双击 auto-mode 跑同级 `.tbp` |
| `compile-star` | `.star` → `.starc` / `.tbp` 编译器 |

## 特性

- **Starlark 行动**：采集逻辑是可审计的小脚本；Go 层只暴露原生能力（文件系统、进程、
  注册表、服务、事件日志、网络、WMI、驱动、DNS、PE/签名等）。
- **自包含容器**：`.tbp` 内含入口、helpers 与全量标准库；可选 AES-256-GCM 加密（`TBP2E`）。
- **确定性证据布局**：`report.json` + 各 source 目录 + 最终 `.zip`；支持 JSON/CSV/文本，
  UTF-8 / UTF-8 BOM / UTF-16 / GBK 编码。
- **旧系统支持**：发布物是 32 位 PE 二进制，覆盖 XP~Win11（需要 `nt51` 工具链，见
  [docs/xp-build.md](docs/xp-build.md)）。
- **离线设计**：无遥测、无外联；证据留在终端。
- **中英双语引擎**：`--lang en|zh`。

## 快速开始（Windows）

要求：Windows、Go 1.20、PowerShell 5+、Git。

```powershell
git clone https://github.com/kitsch-9527/winir-toolbox.git
cd winir-toolbox

# 构建 dev 二进制并编译标准库
.\scripts\build.ps1 -Engage

# 编译样例 action → samples\out\*.tbp
.\samples\scripts\compile.ps1 -Clean

# 跑一个采集行动
build\toolbox-engage.exe collect examples\system_info\main.star --lang zh
```

第一次使用按 [docs/getting-started.md](docs/getting-started.md) 走一遍：
`examples/hello`（只执行）与 `examples/system_info`（证据目录 + `report.json` + zip）。

运行已编译容器：

```powershell
build\toolbox-run.exe run samples\out\software_list.tbp
```

## 目录

```text
cmd/            toolbox-run、toolbox-engage、compile-star
internal/       引擎、Windows 原生能力与共享运行时
starlark/       标准库（@std）、官方库（@lib）、测试
samples/        合成、厂商中性的采集行动与可复用片段
examples/       最小可运行起点
template/       产品模板（ExampleAV），复制后改成自己的产品
docs/           用户与开发文档
scripts/        构建、打包、CI 与检查脚本
test/           XP/PE 回归检查
vendor/         固定依赖（不要直接 go mod vendor）
```

## 样例

公开仓只带合成样例：

- `samples/action/cli/` — 交互式命令树
- `samples/action/software_list/` — 已安装软件清单
- `samples/action/startup_items/` — 启动项/持久化清单
- `samples/action/services/` — 服务清单

要写自己的产品行动：复制
[`template/samples/action/example_av/`](template/samples/action/example_av/)，
按 [template/README.md](template/README.md) 替换占位符。**禁止**把厂商脚本、客户数据或
真机证据提交进仓库。

## 文档

- [docs/README.md](docs/README.md) — 文档索引
- [docs/getting-started.md](docs/getting-started.md) — 第一次构建与第一次采集
- [docs/architecture.md](docs/architecture.md) — 能力层 / 标准库 / action 分层
- [docs/authoring-actions.md](docs/authoring-actions.md) — 编写 action 与片段
- [docs/evidence-package.md](docs/evidence-package.md) — `report.json` 与 zip 布局
- [docs/cli-reference.md](docs/cli-reference.md) — 已发布命令与参数
- [docs/build-and-release.md](docs/build-and-release.md) — dev 构建与 XP 发布
- [docs/testing-and-ci.md](docs/testing-and-ci.md) — 测试分层与 CI
- [docs/desensitization.md](docs/desensitization.md) — 数据脱敏政策
- [docs/code-style.md](docs/code-style.md) — 格式、注释与命名
- [samples/README.md](samples/README.md) — 样例说明
- [CONTRIBUTING.md](CONTRIBUTING.md) — 开发环境与门禁
- [SECURITY.md](SECURITY.md) — 漏洞披露与授权使用

## 构建与测试

```powershell
# dev 构建（amd64）
.\scripts\build.ps1

# 交叉编译检查（Linux/macOS）
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

测试以 Windows 为主；`go test ./...` 在 Windows 上是标准跑法。CI 会交叉编译
386/amd64，并在 Windows runner 上跑全量测试。

## 发布构建与 XP 支持

`scripts/build.ps1 -XP` 产出 `build/xp/toolbox-run.exe`；加 `-Engage` 时同时产出
`toolbox-engage.exe`。XP 兼容产物需要单独发布的 `nt51` Go 1.20 工具链：

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"
.\scripts\package.ps1 -Version 0.1.0 -Engage
```

未设置 `NT51_GO` 时，XP 回归测试会带原因跳过。工具链不在本仓库内，详见
[docs/xp-build.md](docs/xp-build.md)。

## 安全与授权使用

本工具仅用于**获得授权**的应急响应、取证与系统管理。它会读取终端敏感数据，部分能力
需要管理员权限。不要在没有书面授权的情况下对他人系统运行。

- 引擎无遥测、无外联。
- 采集产物按敏感证据处理，遵守组织的留存与隐私政策。
- `.tbp` 是代码；不可信来源的容器按不可信可执行文件处理。
- 构建期加密用 `compile.ps1` / `package.ps1` 的 `WINIR_TOOLBOX_KEY`；运行期只有
  `toolbox-engage collect --key <64 hex>` 能解密 `TBP2E` 容器，`toolbox-run` 不接受密钥。
- 漏洞请按 [SECURITY.md](SECURITY.md) 私下报告，不要开公开 issue。

## 贡献

见 [CONTRIBUTING.md](CONTRIBUTING.md)。提交即表示同意
[Code of Conduct](CODE_OF_CONDUCT.md)。请使用 DCO sign-off（`git commit -s`）。

## 许可证

[MIT](LICENSE)。第三方声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
