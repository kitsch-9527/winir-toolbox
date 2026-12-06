#!/usr/bin/env bash
# Generic PII / secret check for the public repository.
#
# This is intentionally not a vendor denylist: the public tree must be clean by
# construction. Run it locally and in CI.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

fail=0

scan() {
	local name="$1" pattern="$2" ci="${3:-}"
	local -a extra=()
	[ -n "$ci" ] && extra=(-i)
	local hits
	hits="$(grep -RIn "${extra[@]}" -E "$pattern" \
		--exclude-dir=.git --exclude-dir=vendor --exclude-dir=build \
		--exclude-dir=dist --exclude-dir=out --exclude-dir=.claude \
		--exclude='*.exe' --exclude='*.dll' --exclude='*.zip' --exclude='*.tbp' \
		--exclude='check-pii.sh' \
		. 2>/dev/null || true)"
	if [ -n "$hits" ]; then
		echo "== $name ==" >&2
		printf '%s\n' "$hits" >&2
		fail=1
	fi
}

scan "absolute user paths" 'C:\\+Users\\+[^\\]+'
scan "private keys" 'BEGIN [A-Z ]*PRIVATE KEY'
scan "common token prefixes" '(AKIA[0-9A-Z]{16}|ghp_[A-Za-z0-9]{20,}|github_pat_|xox[baprs]-)'
scan "password assignments" 'password[[:space:]]*=[[:space:]]*["'"'"'][^"'"'"']+["'"'"']' -i

# Emails: allow the synthetic example domains, flag everything else.
emails="$(grep -RInE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' \
	--exclude-dir=.git --exclude-dir=vendor --exclude-dir=build \
	--exclude-dir=dist --exclude-dir=out --exclude-dir=.claude \
	--exclude='*.exe' --exclude='*.dll' --exclude='*.zip' --exclude='*.tbp' \
	--exclude='check-pii.sh' \
	. 2>/dev/null | grep -vE '@example\.(com|local)' || true)"
if [ -n "$emails" ]; then
	echo "== non-example email ==" >&2
	printf '%s\n' "$emails" >&2
	fail=1
fi

if [ "$fail" -ne 0 ]; then
	echo "check-pii: FAILED" >&2
	exit 1
fi

echo "check-pii: OK"
