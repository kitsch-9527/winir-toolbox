# Security policy

## Supported versions

| Version | Supported |
|---|---|
| `v0.1.x` | Yes (pre-1.0, best effort) |
| older | No |

`winir-toolbox` is a pre-1.0 project. Security fixes are provided on the latest
release and `main`.

## Reporting a vulnerability

**Do not open a public issue for a vulnerability.**

Preferred: use GitHub **Private vulnerability reporting** on this repository
(Security → Report a vulnerability). Include:

- affected version/tag and Windows version
- a minimal reproduction (action, bundle, command line)
- impact and whether evidence/data is exposed
- any suggested fix

If private reporting is unavailable, open a minimal public issue asking for a
private channel; do not include exploit details, customer data or evidence.

We will acknowledge within 7 days and aim to provide a remediation plan within
30 days. Please give us a reasonable window before public disclosure.

## Scope

In scope:

- the Go engine (`cmd/`, `internal/`)
- the Starlark standard library and official library (`starlark/`)
- bundle parsing and decryption (`.tbp` / `TBP2E`)
- build and release scripts

Out of scope:

- vulnerabilities in third-party dependencies that are already public and
  fixed upstream (report upstream, but tell us if the pinned version is
  affected)
- actions or `.tbp` bundles authored by third parties
- social engineering, physical access, or attacks requiring a compromised host

## Authorized use

This tool is for authorized incident response, digital forensics and system
administration only. It reads sensitive endpoint data and some capabilities
require administrator privileges. Do not run it on systems you do not own or
lack written authorization to examine.

## Security design notes

- The engine makes no telemetry or outbound network calls.
- `.tbp` bundles are executable code; treat untrusted bundles like untrusted
  executables.
- The optional `TBP2E` encryption key is supplied by the operator. At build
  time, `compile.ps1` / `package.ps1` read `WINIR_TOOLBOX_KEY`; at runtime,
  only `toolbox-engage collect --key <64-hex>` decrypts a bundle. `toolbox-run`
  has no key flag. The key is never embedded in the binary.
- Release artifacts should be verified against the published SHA-256 checksums.
