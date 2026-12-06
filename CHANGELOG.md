# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- `file_info` / process / driver metadata now report correct Unix timestamps:
  the FILETIME conversion subtracted the 1601→1970 epoch offset twice.
- Windows XP: a missing snapshot creation time is treated as unknown instead of
  PID reuse, so `process_token`, `process_modules`, `process_signature`,
  `process_fileinfo` and `process_connections` no longer fail for every PID.
- Evidence packaging propagates ZIP close errors before `remove_dir` deletes the
  evidence directory; ZIP entries use `/` separators for cross-platform tools.
- `file_read_text` / `file_read_bytes` reject oversized files before reading,
  avoiding 32-bit address-space exhaustion.
- `out_csv` / `out_text` reject non-dict rows and non-string keys instead of
  writing empty or incomplete evidence; `out_json` rejects negative indent;
  dict conversion no longer panics on non-string keys.
- `network_adapter_detail` reads the ANSI adapter GUID (restoring PnP ID,
  NetBIOS and DHCP lease fields) and is guarded to Vista+, where its structure
  layout applies.
- VSS: a snapshot created just before an output-parse failure is deleted instead
  of leaking; an incomplete cleanup is reported.
- `command_run` accepts an optional `timeout` (seconds, 0 = unlimited) and
  terminates the process tree on expiry.
- CLI: `required=True` flags are enforced, handlers can read inherited
  persistent flags, and the REPL restores every flag to its default between
  commands.
- `re_match` returns an error for invalid patterns instead of silently returning
  `False`; `log` / `time_format` / `re_match` return Starlark errors for
  non-string arguments instead of panicking.
- `.starc` modules are frozen after execution, matching `.star` source
  semantics (`@std:test` remains the documented mutable exception).
- Build scripts rebuild `compile-star` when `internal/` changes; encrypted
  sample bundles skip capability-role validation instead of failing.
- ETW tracing fails with a clear Vista+ message on XP instead of panicking; WMI
  COM calls are pinned to one OS thread; console writes handle partial writes.
- XP PE regression test reads the full 32-bit header offset and bounds-checks
  the DOS header.
- CI: PR runs no longer fail on the missing coverage profile, test logs are
  JSON so the skip report actually parses them, and the report step tolerates a
  missing log.
- Config validation rejects non-string `name`/`pack` and invalid `vss` values;
  `run_plan` applies the union of per-plan `admin` flags; `startup_links` is
  registered as a `copy-view` folder source with its member list.
- `re_match`-based tests and docs were aligned with the new error contract;
  evidence-package badge semantics, renderer version, `@std:ps` naming, XP 386
  build instructions and example log text were corrected.
- PII scan covers doubled Windows path separators, encrypted/DSA keys and
  case-insensitive password assignments.

## [0.1.0] - 2026-12-06

### Added

- Public, vendor-neutral release of the Starlark-driven Windows collection
  engine.
- `toolbox-run`, `toolbox-engage`, and `compile-star` binaries.
- Go capability layer under `internal/`, Starlark standard library under
  `starlark/lib/`, official composition library under `starlark/official/`.
- Self-contained `.tbp` bundles with optional AES-256-GCM encryption.
- Generic sample actions: `cli`, `software_list`, `startup_items`, `services`.
- Synthetic product template (`template/`, `ExampleAV`).
- Evidence layout with `report.json`, per-source folders, manifest and zip.
- CI for Windows 386/amd64 build, tests, formatting and PII checks.
- MIT license and third-party notices.
- English public documentation under `docs/`, with a Chinese README entry point.

### Changed

- Repository layout is `cmd/` (binaries) plus `internal/` (engine, capabilities,
  kernel, shared packages); library code no longer lives under `cmd/`.
- The `collect` package is now `internal/engage`; `cmd/common/stdio` moved to
  `internal/stdio`, and `core/kernel/common/fileinfo` to
  `internal/kernel/fileinfo`.
- User-visible CLI flags are kebab-case and English; the legacy `--dbug` flag is
  now `--debug`.
- Public samples are limited to `cli`, `software_list`, `startup_items` and
  `services`.

### Security

- Removed the embedded AES-256 key and the keyless `Encrypt` / `Decrypt` API;
  `.tbp` encryption requires an operator-supplied key.
- CI no longer receives write permissions or publishes logs to branches.

### Notes

- Pre-1.0: action APIs and bundle internals may change.
- The XP-compatible release build requires the separately published `nt51`
  toolchain (see `docs/xp-build.md`).
