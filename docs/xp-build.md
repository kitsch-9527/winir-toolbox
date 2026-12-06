# XP / 32-bit release builds

The release target is a pair of 32-bit Windows binaries that load on Windows XP
through Windows 11:

- PE machine `i386` (`0x014c`)
- PE32 optional header (`0x10b`)
- `SubsystemVersion` `5.1` (Windows XP / NT 5.1)

A stock Go 1.20 `windows/386` binary has `SubsystemVersion` `6.1`, so Windows XP
rejects it. Release builds therefore use a patched Go 1.20 toolchain, referred
to here as **nt51**.

## Using the nt51 toolchain

The toolchain contains a full Go distribution and is published as a release
asset (`nt51-go1.20-<date>.zip`), not as source in this repository. Extract it
and point the build at it:

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"   # root, or ...\bin\go.exe
.\scripts\build.ps1 -XP -Release
```

`build.ps1` accepts either the Go root or `bin\go.exe`. The lookup order is
`$env:NT51_GO`, then `third_party/nt51/go`, then a `PATH` toolchain whose
`go version` reports `windows/386`. If none is found, the XP build fails with a
clear error.

## Verifying a release binary

`test/regression_test.go` checks the PE header:

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"
go test .\test -run TestRegressionXpBuild -v
```

It asserts:

- `MZ` header and `PE\0\0` signature
- machine `i386`
- PE32 optional header magic
- subsystem version `5.1`

You can also inspect the binary with `dumpbin /headers` or a PE viewer.

## Reproducibility notes

- The release toolchain version and SHA-256 are recorded in the release notes.
- The Go module graph is pinned in `go.mod` / `go.sum`; the vendor tree is the
  source of truth for release builds.
- Do **not** run `go mod vendor`: `vendor/go.starlark.net` carries a Go 1.20
  compatibility patch (`internal/slices`). Re-vendoring pulls the upstream
  module, which requires Go 1.25 and breaks the 386 build.
- `golang.org/x/sys` is `require v0.42.0` + `replace v0.30.0`; v0.30.0 is the
  last release accepted by Go 1.20.

## If you do not need XP

For Windows 7+ only, a stock Go 1.20 `windows/386` build works without the nt51
toolchain. `scripts/build.ps1` builds for the host architecture by default; set
`$env:GOARCH = "386"` before running it, or cross-compile directly:

```powershell
$env:GOOS = "windows"; $env:GOARCH = "386"
go build -o build\toolbox-run-386.exe .\cmd\toolbox-run\
```

The nt51 toolchain is required only for the XP-compatible release artifact.
