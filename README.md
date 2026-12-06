# winir-toolbox

**Starlark-driven Windows incident-response collection engine.**

`winir-toolbox` turns declarative `.star` collection actions into self-contained
`.tbp` bundles and runs them on Windows endpoints — including legacy 32-bit
systems (XP–11) — with no runtime dependencies.

> Status: **v0.1.0 alpha**. The action API and `.tbp` format may change before
> v1.0. Pin a release for production use.

[中文说明](README.zh-CN.md)

## Binaries

| Binary | Purpose |
|---|---|
| `toolbox-engage` | Runs a `.star` / `.starc` / `.tbp` collection action and writes the evidence package |
| `toolbox-run` | Executes an action (`run <entry> -- <argv>`); double-click auto-mode runs a sibling `.tbp` |
| `compile-star` | Compiles `.star` sources into `.starc` bytecode or a self-contained `.tbp` bundle |

## Features

- **Starlark actions**: collection logic is a small, auditable script; the Go
  layer exposes native capabilities (filesystem, processes, registry, services,
  event logs, network, WMI, drivers, DNS, PE/signature, ...).
- **Self-contained bundles**: `.tbp` contains the entry action, its helpers and
  the full standard library. Optional AES-256-GCM encryption (`TBP2E`).
- **Deterministic evidence layout**: `report.json` plus per-source folders and a
  final `.zip`; JSON / CSV / text output with UTF-8, UTF-8 BOM, UTF-16 or GBK.
- **Legacy Windows support**: release builds are 32-bit PE binaries for XP
  through Windows 11 (requires the `nt51` Go toolchain; see
  [docs/xp-build.md](docs/xp-build.md)).
- **Offline by design**: no telemetry, no network calls; evidence stays on the
  endpoint.
- **Bilingual engine**: English / Chinese messages (`--lang en|zh`).

## Quick start (Windows)

Requirements: Windows, Go 1.20, PowerShell 5+, Git.

```powershell
git clone https://github.com/kitsch-9527/winir-toolbox.git
cd winir-toolbox

# Build the dev binaries and compile the standard library
.\scripts\build.ps1 -Engage

# Compile the sample actions to samples\out\*.tbp
.\samples\scripts\compile.ps1 -Clean

# Run a collection action
build\toolbox-engage.exe collect examples\system_info\main.star --lang en
```

The first walkthrough is [docs/getting-started.md](docs/getting-started.md).
It covers `examples/hello` (execution only) and `examples/system_info`
(evidence folder + `report.json` + zip).

To run a compiled bundle:

```powershell
build\toolbox-run.exe run samples\out\software_list.tbp
```

## Repository layout

```text
cmd/            toolbox-run, toolbox-engage, compile-star
internal/       engine, native capabilities and shared runtime
starlark/       standard library (@std), official library (@lib), tests
samples/        vendor-neutral collection actions and reusable fragments
examples/       minimal, runnable starting points
template/       copy-me product template (synthetic ExampleAV)
docs/           user and developer documentation
scripts/        build, package, CI and checks
test/           XP/PE regression checks
vendor/         pinned dependencies (do not run `go mod vendor`)
```

## Samples

The public repository ships only synthetic samples:

- `samples/action/cli/` — command tree for interactive queries
- `samples/action/software_list/` — installed software inventory
- `samples/action/startup_items/` — startup/persistence inventory
- `samples/action/services/` — service inventory

To build your own product action, copy
[`template/samples/action/example_av/`](template/samples/action/example_av/)
and follow [template/README.md](template/README.md). Do not commit vendor
scripts, customer data or real evidence.

## Documentation

- [docs/README.md](docs/README.md) — documentation index
- [docs/getting-started.md](docs/getting-started.md) — first build and first action
- [docs/architecture.md](docs/architecture.md) — capability / stdlib / action layers
- [docs/authoring-actions.md](docs/authoring-actions.md) — writing actions and fragments
- [docs/evidence-package.md](docs/evidence-package.md) — `report.json` and zip layout
- [docs/cli-reference.md](docs/cli-reference.md) — shipped commands and flags
- [docs/build-and-release.md](docs/build-and-release.md) — dev build vs XP release
- [docs/testing-and-ci.md](docs/testing-and-ci.md) — test layers and CI jobs
- [docs/desensitization.md](docs/desensitization.md) — data policy
- [docs/code-style.md](docs/code-style.md) — formatting, comments and naming
- [samples/README.md](samples/README.md) — sample action catalog
- [CONTRIBUTING.md](CONTRIBUTING.md) — development setup and gates
- [SECURITY.md](SECURITY.md) — vulnerability disclosure and authorized use

## Build and test

```powershell
# Dev build (amd64)
.\scripts\build.ps1

# Cross-compile check (Linux/macOS)
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

Tests are Windows-oriented; `go test ./...` on a Windows host is the canonical
run. CI cross-compiles both 386 and amd64 targets and runs the full suite on
Windows.

## Release builds and XP support

`scripts/build.ps1 -XP` produces `toolbox-run.exe` and, with `-Engage`,
`toolbox-engage.exe` under `build/xp/`. The XP-compatible artifact requires the
separately published `nt51` Go 1.20 toolchain:

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"
.\scripts\package.ps1 -Version 0.1.0 -Engage
```

Without `NT51_GO`, the XP regression test skips with a clear message. The
toolchain is not shipped in this repository; see
[docs/xp-build.md](docs/xp-build.md).

## Security and authorized use

This tool is intended **only** for authorized incident response, digital
forensics and system administration. It reads sensitive endpoint data and some
capabilities require administrator privileges. Do not run it on systems you do
not own or lack written authorization to examine.

- No telemetry or outbound network calls are made by the engine.
- Treat collected evidence as sensitive; follow your organization's retention
  and privacy policy.
- `.tbp` bundles are executable code; treat untrusted bundles like untrusted
  executables.
- Build-time encryption uses `WINIR_TOOLBOX_KEY` in `compile.ps1` /
  `package.ps1`; at runtime, only `toolbox-engage collect --key <64-hex>` can
  decrypt a `TBP2E` bundle. `toolbox-run` does not accept a key.
- Report vulnerabilities via [SECURITY.md](SECURITY.md), not public issues.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By contributing you agree to the
[Code of Conduct](CODE_OF_CONDUCT.md). Use DCO sign-off (`git commit -s`).

## License

[MIT](LICENSE). Third-party notices are in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
