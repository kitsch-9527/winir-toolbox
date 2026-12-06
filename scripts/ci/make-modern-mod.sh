#!/usr/bin/env bash
# Generate go.modern.mod / go.modern.sum for a modern Go build.
#
# The committed go.mod stays on Go 1.20 + the x/sys replace for the XP
# release. go.starlark.net requires Go 1.25, so a module-mode build with a
# modern toolchain needs a temporary module file. CI uses this script; the
# generated files are ignored by git.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

cp go.mod go.modern.mod
cp go.sum go.modern.sum

python3 - <<'PY'
from pathlib import Path
p = Path('go.modern.mod')
s = p.read_text()
s = s.replace('go 1.20\n', 'go 1.25.0\n', 1)
s = '\n'.join(line for line in s.splitlines() if not line.startswith('replace golang.org/x/sys')) + '\n'
p.write_text(s)
PY

GOSUMDB=off GOFLAGS=-mod=mod go mod download -modfile=go.modern.mod golang.org/x/sys@v0.42.0

echo "wrote go.modern.mod / go.modern.sum"
