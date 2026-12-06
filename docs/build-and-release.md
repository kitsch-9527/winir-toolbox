# Build and release

## Dev build

```powershell
.\scripts\build.ps1              # dev amd64: toolbox-run.exe + compile-star + stdlib + samples
.\scripts\build.ps1 -Engage      # + toolbox-engage.exe
.\scripts\build.ps1 -Clean       # remove build/ first
```

`scripts/build.ps1` compiles `starlark/{lib,tools,official}` to
`build/starlark/*.starc` and delegates sample compilation to
`samples/scripts/compile.ps1`.

## Release artifacts

The shipping target is a 32-bit PE binary compatible with Windows XP through
Windows 11. A stock Go 1.20 `windows/386` binary requests subsystem 6.1 and is
rejected by XP; the release build uses the patched `nt51` Go 1.20 toolchain.

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"
.\scripts\build.ps1 -XP -Release -Engage
```

Outputs:

```text
build\xp\toolbox-run.exe
build\xp\toolbox-engage.exe
```

`compile-star` is a development tool and is not part of the release package.

## Package

```powershell
.\scripts\package.ps1 -Version 0.1.0 -Engage
```

Creates:

```text
dist\winir-toolbox_v0.1.0\
  toolbox-run.exe
  toolbox-engage.exe
  tbp\...
  manifest.json
dist\winir-toolbox_v0.1.0.zip
```

The package script rebuilds samples with `compile.ps1 -Clean` so stale `.tbp`
containers cannot enter a release. `manifest.json` records each bundle's source
action and capability role.

## Encryption

- Build time: set `WINIR_TOOLBOX_KEY` (64 hex) and pass `-EncryptKeyHex` to
  `compile.ps1` or `package.ps1`.
- Runtime: `toolbox-engage collect <bundle> --key <64-hex>`.
- `toolbox-run` has no key flag and cannot run encrypted bundles.
- The key is never embedded in a binary. Keep it offline and use the same key
  for packing and running.

## Versioning

`internal/engine` exposes `Version`, `BuildTime` and `Commit`; `build.ps1` injects
them with `-ldflags -X`. The default version is `0.1.0-dev`. Releases follow
SemVer and update `CHANGELOG.md` (Keep a Changelog).

## Reproducibility

- `go.mod` / `go.sum` pin the module graph; `vendor/` is the release source of
  truth.
- Do not run `go mod vendor`: `vendor/go.starlark.net` carries a Go 1.20
  compatibility patch and `golang.org/x/sys` is pinned to the last Go 1.20
  release (`v0.30.0`).
- Record the `nt51` toolchain version and SHA-256 in the release notes.
- Publish SHA-256 checksums for every release archive.

## Publishing a clean history

The pre-public repository history contains material that is not part of this
tree (vendor-specific samples, internal design notes, old binaries). Do not push
that history to a public remote. Publish a fresh history from the sanitized
working tree, for example:

```bash
git checkout --orphan public
git add -A
git commit -m "Initial public release"
git remote add origin https://github.com/kitsch-9527/winir-toolbox.git
git push -u origin public:main
```

Keep the original repository private as an archive.

## Release checklist

1. `gofmt -l` is empty; `go vet` and cross-builds pass.
2. `bash scripts/check-pii.sh` is clean.
3. Windows full test suite is green.
4. `CHANGELOG.md` has an entry for the version.
5. Build with `nt51`, package, verify PE headers (`go test ./test`).
6. Hash the archive, sign/tag the commit, publish release notes and checksums.
7. Verify the XP binary on a real XP/2003 VM when possible.
