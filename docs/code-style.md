# Code style

## Formatting

- Go: `gofmt`; the tree must be clean (`gofmt -l` empty).
- Starlark: 4 spaces, LF line endings, trailing newline.
- PowerShell/CMD: CRLF is enforced by `.gitattributes`.
- No trailing whitespace; one statement per line.

## Comments

- Package comments: English, one line, starting with `Package <name>`.
- Exported Go identifiers: a doc comment starting with the identifier name.
  English is preferred for new public API; existing Chinese implementation
  comments are acceptable in this bilingual codebase. The retrofit is
  incremental: add comments to exports you touch; CI does not enforce doc
  coverage.
- Do not include internal project codes (batch/task/decision IDs), private
  paths, archived document links or vendor names.
- Do not leave commented-out code. A retained `TODO` must state the condition
  for removal; do not point at private documents.
- Starlark module headers use the `# <file> — <purpose>` form and keep the
  public `Usage:` / contract lines accurate.
- User-visible CLI help and errors are English; engine messages use `--lang`.

## Naming

- Go: MixedCaps; initialisms uppercase (`ID`, `URL`, `HTTP`, `PID`, `WMI`).
- Packages: short lowercase nouns; private code lives under `internal/`.
- Files: lowercase with underscores (`builtin_copy.go`), tests end `_test.go`.
- Test names: `TestXxx`; do not use vendor prefixes or `_` separators for new
  tests.
- Starlark: `snake_case` functions/variables, `UPPER_CASE` constants, action
  directories in lowercase (`software_list`).
- CLI flags: kebab-case (`--max-steps`), long names, no cryptic abbreviations.
  This is a new project; do not preserve legacy flag spellings.

## Structure

- `cmd/` contains only `main` packages.
- `internal/` contains engine, capability and shared packages.
- One package owns one concern; avoid catch-all helpers in new code.
- Keep product-specific data in `samples/` or the action, never in `internal/`
  or `@std`.
- Prefer small exported surfaces; unexport unless another package needs it.

## Errors and logs

- Return wrapped errors with context (`fmt.Errorf("...: %w", err)`).
- Starlark actions use `Result` (`ok`/`err`) and `log.assert`; do not swallow
  failures with `unwrap_or` unless the absence is expected and documented.
- Keep error codes and `kind` stable; they are part of the action contract.

## Documentation

- Public docs are English; `README.zh-CN.md` is the Chinese entry point.
- One topic has one canonical document; link instead of copying.
- Update `README.md`, `docs/` and the relevant sample README in the same change
  as the behavior they describe.
