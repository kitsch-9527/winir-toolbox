# Contributing

Thanks for helping improve `winir-toolbox`.

## Development environment

- Windows 10/11 for the full test suite and Windows capability tests
- Go 1.20 (the release toolchain)
- PowerShell 5+ for the build/package scripts
- Optional: the `nt51` toolchain for XP release builds
  ([docs/xp-build.md](docs/xp-build.md))

```powershell
git clone https://github.com/kitsch-9527/winir-toolbox.git
cd winir-toolbox
.\scripts\build.ps1 -Engage
.\samples\scripts\compile.ps1 -Clean
go test -p 1 .\internal\... .\cmd\... .\test -count=1
```

## Repository layout

- `cmd/` — only `main` packages (`toolbox-run`, `toolbox-engage`,
  `compile-star`).
- `internal/` — engine, capabilities, kernel and shared packages.
- `starlark/` — `@std`, `@lib` and Starlark tests.
- `samples/`, `examples/`, `template/` — synthetic actions and fixtures.
- `docs/` — public documentation; the canonical layout is
  [docs/README.md](docs/README.md).

## Vendor policy

The repository ships a pinned `vendor/` tree:

- **Do not run `go mod vendor`.**
  `vendor/go.starlark.net` carries a Go 1.20 compatibility patch
  (`internal/slices`). Re-vendoring pulls the upstream module, which requires a
  newer Go and breaks the 386/XP build.
- `golang.org/x/sys` is intentionally `require v0.42.0` + `replace v0.30.0`
  (the last version accepted by Go 1.20).
- If you must change dependencies, update `go.mod`/`go.sum`, regenerate the
  vendor tree with the project's sync process, re-apply the Starlark patch, and
  document the change in the PR.

## Gates

Run before opening a PR:

```bash
gofmt -l $(git ls-files '*.go' | grep -v '^vendor/')   # must be empty
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
GOOS=windows GOARCH=386 go vet ./...
GOOS=windows GOARCH=386 go test -exec=/bin/true ./...
go run ./internal/tools/starcheck
bash scripts/ci/starlark-inventory.sh
bash scripts/ci/compat-check.sh
bash scripts/check-pii.sh
```

On Windows:

```powershell
go test -p 1 .\... -count=1 -timeout 5400s
```

Some tests require administrator rights, VSS, event logs or a real Windows
host; they may skip with a clear reason. Do not add a skip without documenting
the condition and updating `scripts/ci/skip-allowlist.txt`.

## Starlark changes

- Standard library: `starlark/lib/`, `starlark/tools/`, `starlark/official/`.
- Samples: `samples/action/` (each `main.star` directory is one `.tbp`).
- Product template: `template/`.
- After changing standard-library `.star` files, recompile the stdlib:

```powershell
.\scripts\build.ps1
```

- Add or update a self-test under `tests/selftest.star` when adding a collection
  action. Keep fixtures synthetic.

## Code style

Full rules: [docs/code-style.md](docs/code-style.md). In short:

- Go: `gofmt`, tabs, small exported surfaces, errors wrapped with context.
- Package comments are English; exported identifiers need a doc comment.
- Starlark: 4 spaces, no bare builtins in project actions, product constants in
  the action.
- CLI flags are kebab-case and use long names; this is a new project, so no
  legacy flag spellings need preserving.
- Comments may be Chinese or English; do not include internal project codes,
  private paths, archived document links or vendor names.
- Public docs and README are English (`README.zh-CN.md` is the Chinese entry).
- Do not add real vendor data, hostnames, IPs, logs or evidence. See
  [docs/desensitization.md](docs/desensitization.md).

## Commit and PR

- Use Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `ci:`).
- Sign off your commits (DCO): `git commit -s`.
- Keep PRs focused; describe the problem, the change and the tests run.
- Link an issue when one exists.
- By contributing you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting security issues

Do not open a public issue. Follow [SECURITY.md](SECURITY.md).
