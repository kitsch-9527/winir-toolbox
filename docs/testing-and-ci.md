# Testing and CI

## Layers

| Layer | Scope | Entry point |
|---|---|---|
| L0 static | `.star` parse, test inventory, required files | `internal/tools/starcheck`, `scripts/ci/starlark-inventory.sh` |
| L1 Go unit/integration | loader, runner, manifest, output, builtins, TBP, CLI | `go test ./...` |
| L2 Starlark source | `starlark/tests/*.star`, sample and template self-tests | engine tests + `toolbox-engage collect` |
| L3 delivery chain | real binaries, packed/encrypted bundles, examples | `scripts/ci/starlark-delivery.sh` |
| L4 evidence | coverage profile, skip report | `scripts/ci/coverage-check.sh`, `internal/tools/skipcheck` |
| Manual | XP/nt51 build and VM smoke | `docs/xp-build.md` |

## Local gates

```powershell
# Windows, full suite (internal/engine and test write build/)
go test -p 1 ./... -count=1 -timeout 5400s

# Fast Starlark subset
go test .\internal\engine -run "TestStdlibSelfTest|TestActionSelftests|TestFragmentsSelftest|TestTemplateSelftest|TestExamples" -count=1
```

```bash
# Linux/macOS: compile only
GOOS=windows GOARCH=386 go test -exec=/bin/true ./...
GOOS=windows GOARCH=amd64 go build ./...

# Static Starlark checks
go run ./internal/tools/starcheck
bash scripts/ci/starlark-inventory.sh

# Vendor/toolchain gate
bash scripts/ci/compat-check.sh

# PII and secret scan
bash scripts/check-pii.sh
```

## CI jobs

| Job | Runner | Purpose |
|---|---|---|
| `fmt` | Ubuntu | `gofmt -l` must be empty |
| `preflight` | Ubuntu | required files, `.collectroot`, vendor patch |
| `compat` | Ubuntu | Go 1.20 pins, vendor/modules.txt, 386+amd64 cross-build |
| `build` | Ubuntu | 386/amd64 build, vet, compile tests |
| `windows` | Windows | PR smoke; full suite on `main` |
| `pii` | Ubuntu | `check-pii.sh` + gitleaks |
| `modern` | Ubuntu | Go 1.25 with `go.modern.mod` build/vet |
| `delivery` | Windows | build binaries + `starlark-delivery.sh` |

## Skips

Tests may skip only for environment reasons (no nt51, non-elevated VSS/event
log access, missing network adapter or free drive letter). Every new
`t.Skip` must be added to `scripts/ci/skip-allowlist.txt` with a reason; the
allowlist must not hide real failures.

## Coverage

`windows` (amd64) produces `coverage.out`. `coverage-floor.txt` is `0`
until the suite is fully green on a real Windows host; raise the floor and switch
`coverage-check.sh` to `--strict` afterwards.
