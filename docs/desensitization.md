# Data and sample policy

This repository ships only synthetic, vendor-neutral data. The public tree must
never contain customer, vendor or host-specific material.

## Never commit

- Real vendor/product names, installer paths or registry keys
- Customer hostnames, usernames, domains, IPs, MAC addresses or email addresses
- Real logs, event-log exports, database files, CSV/JSON evidence
- File hashes of real samples
- Vendor BAT/CMD/EXE tools or scripts derived from them
- Private keys, tokens, passwords or `.env` files

## Allowed placeholders

| Item | Value |
|---|---|
| Vendor | `ExampleAV` |
| Products | `EndpointAgent`, `ConsoleServer`, `ManagedEndpoint` |
| Host | `EXAMPLE-HOST` |
| User | `EXAMPLE\analyst` |
| Domain | `example.local` |
| IPv4 | `10.0.0.10`, `198.51.100.20` (RFC 5737) |
| IPv6 | `2001:db8::10` |
| MAC | `00:00:5E:00:53:01` |

## Checks

Run before every release:

```bash
bash scripts/check-pii.sh
gitleaks detect --no-git --source .
```

For bundles and archives, also scan strings:

```bash
find . -type f \( -name '*.tbp' -o -name '*.zip' -o -name '*.exe' \) -print0 |
  while IFS= read -r -d '' f; do
    strings -a "$f" | grep -iE 'endpoint|agent|console' && echo "REVIEW: $f"
  done
```

Vendor-specific migration notes stay in the private archive and are not part
of this repository.

## Evidence handling

- Keep real evidence outside the repository, in an encrypted/controlled store.
- Record SHA-256 for every evidence archive.
- Do not “temporarily” commit real samples to make a test pass; generate
  synthetic fixtures instead.
