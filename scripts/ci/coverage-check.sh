#!/usr/bin/env bash
# coverage-check.sh — summarize a Go coverage profile and optionally enforce a floor.
#
# Usage:
#   bash scripts/ci/coverage-check.sh coverage.out            # report only
#   bash scripts/ci/coverage-check.sh coverage.out --strict   # enforce coverage-floor.txt
#
# The floor is a single total percentage (see coverage-floor.txt). Phase 2 runs
# report-only; after the first green Windows run, set the floor to the measured
# total minus 2 points and switch CI to --strict.
set -euo pipefail

profile="${1:?usage: coverage-check.sh <coverage.out> [--report|--strict]}"
mode="${2:---report}"

[ -f "$profile" ] || { echo "coverage-check: missing $profile" >&2; exit 2; }

out="$(go tool cover -func="$profile")"
printf '%s\n' "$out" > coverage-func.txt
total="$(printf '%s\n' "$out" | awk '/^total:/ {gsub("%","",$3); print $3}')"
if [ -z "$total" ]; then
  echo "coverage-check: profile has no total line" >&2
  exit 2
fi

printf 'coverage total: %s%%\n' "$total"

if [ "$mode" = "--strict" ]; then
  floor_file="scripts/ci/coverage-floor.txt"
  [ -f "$floor_file" ] || { echo "coverage-check: missing $floor_file" >&2; exit 2; }
  floor="$(grep -vE '^[[:space:]]*(#|$)' "$floor_file" | head -1)"
  [ -n "$floor" ] || { echo "coverage-check: empty $floor_file" >&2; exit 2; }
  awk -v t="$total" -v f="$floor" 'BEGIN {
    if (t + 0 < f + 0) {
      printf "coverage %.1f%% < floor %.1f%%\n", t, f
      exit 1
    }
  }'
  echo "coverage floor OK: ${total}% >= ${floor}%"
fi
