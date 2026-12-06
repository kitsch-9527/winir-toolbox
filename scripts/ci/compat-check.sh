#!/usr/bin/env bash
# wcorefx v1.1.0 + release-toolchain compatibility gate.
#
# The release target is Go 1.20 / nt51 386 (XP–Win11) with the patched
# vendor tree. This script checks the pins, the rename migration, and the
# vendored dependency versions, then cross-builds both Windows targets.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

fail=0
say() { printf '%s\n' "$*"; }
err() { printf 'ERROR: %s\n' "$*" >&2; fail=1; }

say "== module pins =="
grep -Eq '^[[:space:]]*github\.com/kitsch-9527/wcorefx[[:space:]]+v1\.1\.0' go.mod \
	|| err "go.mod must require github.com/kitsch-9527/wcorefx v1.1.0"
if grep -Eq '^[[:space:]]*replace[[:space:]]+github\.com/kitsch-9527/wcorefx' go.mod; then
	err "go.mod must not replace wcorefx with a local path"
fi
grep -Eq '^go 1\.20$' go.mod \
	|| err "go directive must stay 1.20 for the nt51/XP release target"
grep -Eq '^[[:space:]]*golang\.org/x/sys[[:space:]]+v0\.42\.0' go.mod \
	|| err "go.mod must require x/sys v0.42.0 (the version starlark asks for)"
grep -Eq '^[[:space:]]*replace[[:space:]]+golang\.org/x/sys[[:space:]]+=>[[:space:]]+golang\.org/x/sys[[:space:]]+v0\.30\.0' go.mod \
	|| err "go.mod must replace x/sys with v0.30.0 (last Go 1.20-compatible version)"
grep -Eq '^[[:space:]]*golang\.org/x/text[[:space:]]+v0\.22\.0' go.mod \
	|| err "go.mod must require x/text v0.22.0 (Go 1.20-compatible)"

say "== deprecated wcorefx imports =="
deprecated='github\.com/kitsch-9527/wcorefx/(os|ps|fs|sec|reg|svc|netapi|pe|obj)("|/)'
if grep -R -n -E "\"${deprecated}" --include='*.go' . 2>/dev/null | grep -v '^./vendor/'; then
	err "source still imports a wcorefx package that v1.1.0 renamed or removed"
fi

say "== vendored dependency versions =="
grep -Eq '^# github\.com/kitsch-9527/wcorefx v1\.1\.0$' vendor/modules.txt \
	|| err "vendor/modules.txt must record wcorefx v1.1.0"
grep -Eq '^# golang\.org/x/sys v0\.42\.0 => golang\.org/x/sys v0\.30\.0$' vendor/modules.txt \
	|| err "vendor/modules.txt must record the x/sys v0.42.0 => v0.30.0 replacement"
grep -Eq '^# golang\.org/x/text v0\.22\.0$' vendor/modules.txt \
	|| err "vendor/modules.txt must record x/text v0.22.0"
grep -A2 '^# go\.starlark\.net ' vendor/modules.txt | grep -q '^## explicit; go 1\.20$' \
	|| err "vendor/modules.txt must mark the patched starlark module as go 1.20"
test -d vendor/go.starlark.net/internal/slices \
	|| err "vendor/go.starlark.net/internal/slices is missing (patched copy lost)"
test -f vendor/github.com/kitsch-9527/wcorefx/process/list.go \
	|| err "vendor wcorefx tree is not v1.1.0 (process/list.go missing)"

say "== module resolution =="
GOFLAGS=-mod=readonly go mod verify
version="$(GOFLAGS=-mod=readonly go list -m -f '{{.Version}}' github.com/kitsch-9527/wcorefx)"
[ "$version" = "v1.1.0" ] || err "resolved wcorefx version is $version, want v1.1.0"

say "== windows cross-build (386, amd64, vendor) =="
GOOS=windows GOARCH=386 GOFLAGS=-mod=vendor go build ./...
GOOS=windows GOARCH=amd64 GOFLAGS=-mod=vendor go build ./...

if [ "$fail" -ne 0 ]; then
	exit 1
fi
say "compat-check: OK"
