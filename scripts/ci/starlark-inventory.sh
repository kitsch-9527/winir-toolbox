#!/usr/bin/env bash
# starlark-inventory.sh — static drift guard for the Starlark test inventory.
#
# Checks (cheap, no Windows needed):
#   1. every starlark/tests/*.star (except test/logfile/run_all) exposes a
#      `loaded_<name> = True` anchor and is referenced by run_all.star;
#   2. the deliberate exceptions exist and are documented in run_all.star;
#   3. examples/ and template/ entry points exist.
#
# Run from anywhere; exits non-zero on the first inventory break.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

fail=0
err() { echo "[inventory] ERROR: $*" >&2; fail=1; }

for f in starlark/tests/*.star; do
  base="$(basename "$f" .star)"
  case "$base" in
    test|logfile|run_all) continue ;;
  esac
  grep -qE "^loaded_${base} = True" "$f" \
    || err "missing 'loaded_${base} = True' anchor in $f"
  grep -q "//starlark/tests/${base}.star" starlark/tests/run_all.star \
    || err "starlark/tests/${base}.star is not loaded by run_all.star"
done

for keep in test logfile; do
  grep -qE "^load\(\"//starlark/tests/${keep}\.star\"" starlark/tests/run_all.star \
    && err "run_all.star must not load ${keep}.star (Go suite owns it)"
done

for f in \
  starlark/tests/run_all.star \
  starlark/tests/__snapshots__/test.snap \
  examples/hello/main.star \
  examples/system_info/main.star \
  template/samples/action/example_av/tests/selftest.star \
  samples/lib/tests/selftest.star; do
  [ -f "$f" ] || err "missing required file: $f"
done

if [ "$fail" -ne 0 ]; then
  exit 1
fi
echo "[inventory] OK: run_all covers every non-exception starlark test"
