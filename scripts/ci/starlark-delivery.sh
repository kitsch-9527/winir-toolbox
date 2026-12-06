#!/usr/bin/env bash
# starlark-delivery.sh — prove the Starlark delivery chain end to end.
#
# Prerequisite (run on Windows): scripts/build.ps1 -Engage [-Clean] has produced
#   build/compile-star.exe
#   build/toolbox-engage.exe
#   build/toolbox-run.exe
#   build/starlark/{lib,tools,official}/*.starc
#   samples/out/**/*.starc|*.tbp + manifest.json
#
# Covered here (things `go test ./...` does not execute):
#   1. every starlark/tests/*.star through the real binary + compiled stdlib
#      (logfile.star / test.star / run_all.star have dedicated paths below/Go tests)
#   2. packed aggregate run_all.star -> run_all.tbp -> collect
#   3. encrypted run_all.tbp -> collect --key
#   4. samples/out/software_list.tbp -> collect (real delivery artifact)
#   5. staged template samples/action/example_av/tests/selftest.star -> collect
#   6. examples/hello + examples/system_info (source and packed .tbp)
#
# test.star is skipped on purpose: its snapshot path needs __test_file__ injection,
# which the production CLI does not provide (see internal/engine/run_entry.go); it is
# covered by TestStdlibSelfTest in the Go suite.
# logfile.star is skipped on purpose: it writes ./_logfile_selftest into CWD;
# TestLogfileSelfTest owns that directory and its cleanup.
#
# Exit non-zero on the first failing step. Everything is read-only except build/_test.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

lang="${STARLARK_DELIVERY_LANG:-en}"
engage="build/toolbox-engage.exe"
compile_star="build/compile-star.exe"
run_exe="build/toolbox-run.exe"

fail() { echo "[delivery] ERROR: $*" >&2; exit 1; }
step() { echo; echo "== $* =="; }

[ -f "$engage" ] || fail "missing $engage (run scripts/build.ps1 -Engage)"
[ -f "$compile_star" ] || fail "missing $compile_star (run scripts/build.ps1)"
[ -f "$run_exe" ] || fail "missing $run_exe (run scripts/build.ps1)"
[ -f "samples/out/manifest.json" ] || fail "missing samples/out/manifest.json (samples compile)"
mkdir -p build/_test

# ── 1. per-file source execution through the real binary ─────────────────────
step "per-file starlark/tests via toolbox-engage collect"
count=0
for f in starlark/tests/*.star; do
  base="$(basename "$f")"
  case "$base" in
    logfile.star|test.star|run_all.star) continue ;;
  esac
  echo "-- $base"
  "$engage" collect "$f" --lang "$lang"
  count=$((count + 1))
done
[ "$count" -eq 36 ] || fail "expected 36 per-file test scripts, ran $count"

# ── 2. packed aggregate (.tbp provider, all stdlib embedded) ─────────────────
step "packed run_all.star -> run_all.tbp"
"$compile_star" --pack -i starlark/tests/run_all.star \
  -o build/_test/run_all.tbp --stdlib-root starlark
"$engage" collect build/_test/run_all.tbp --lang "$lang"

# ── 3. encrypted aggregate (TBP2E + AES-256-GCM) ────────────────────────────
step "encrypted run_all.tbp"
key="000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
"$compile_star" --pack -i starlark/tests/run_all.star \
  -o build/_test/run_all_enc.tbp --stdlib-root starlark --encrypt --key "$key"
"$engage" collect build/_test/run_all_enc.tbp --lang "$lang" --key "$key"

# ── 4. real sample delivery artifact ─────────────────────────────────────────
step "sample delivery tbp: software_list"
[ -f samples/out/software_list.tbp ] || fail "missing samples/out/software_list.tbp"
"$engage" collect samples/out/software_list.tbp --lang "$lang"

# ── 5. staged template (CI copies template/samples/action/example_av first) ──
step "template example_av selftest"
[ -f samples/action/example_av/tests/selftest.star ] \
  || fail "template not staged (samples/action/example_av/tests/selftest.star missing)"
"$engage" collect samples/action/example_av/tests/selftest.star --lang "$lang"

# ── 6. examples from zero (README walkthrough, kept executable) ──────────────
step "examples: hello (toolbox-run)"
"$run_exe" run examples/hello/main.star --lang "$lang"

step "examples: system_info (toolbox-engage + packed .tbp)"
"$engage" collect examples/system_info/main.star --lang "$lang"
"$compile_star" --pack -i examples/system_info/main.star \
  -o build/_test/system_info_example.tbp --stdlib-root starlark
"$engage" collect build/_test/system_info_example.tbp --lang "$lang"

# ── cleanup generated sessions (runner is ephemeral; keep the log readable) ──
find build -maxdepth 1 -type d \
  \( -name 'example_av_selftest_*' -o -name 'selftest_*' \
     -o -name 'SystemInfoExample_*' \) \
  -exec rm -rf {} + 2>/dev/null || true

echo
echo "[delivery] OK: per-file=$count packed=run_all encrypted=run_all sample=software_list template=example_av examples=2"
