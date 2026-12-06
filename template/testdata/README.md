# testdata — synthetic fixtures

This directory contains synthetic inputs for parser/format tests. Never put
real customer data, evidence, vendor paths or hashes here.

## 1. `fixtures/registry/ExampleAV_EndpointAgent.reg`

A Windows registry export in the shape produced by `reg.export`:

```text
HKEY_LOCAL_MACHINE\SOFTWARE\ExampleAV\EndpointAgent
  installpath = C:\Program Files\ExampleAV\EndpointAgent
  version     = 1.0.0-example
  channel     = template
HKEY_LOCAL_MACHINE\SOFTWARE\ExampleAV\EndpointAgent\Config
  telemetry   = disabled
  log_dir     = C:\ProgramData\ExampleAV\EndpointAgent\log
```

Use it to test `.reg` parsing/export, `reg_view` rendering or field extraction.

## 2. `fixtures/filetree/install-tree.json`

Install-tree snapshot:

| Field | Type | Meaning |
|---|---|---|
| `root` | string | Synthetic install root |
| `generated_by` | string | Fixed "synthetic data" marker |
| `entries` | list | `{path, size, mtime}`; `path` relative to `root` |

`mtime` is an RFC 3339 UTC string so tests do not depend on the local timezone.

## 3. `fixtures/processes/process-list.json`

Process-list snapshot:

| Field | Type | Meaning |
|---|---|---|
| `generated_by` | string | Fixed "synthetic data" marker |
| `processes` | list | `{pid, ppid, name, session_id, create_time, path, user_name}` |

`create_time` uses `YYYY-MM-DD HH:MM:SS`, matching collector output. Do not use
the current time.

## Rules

1. Keep field names consistent with collector output; do not invent fields for
   test convenience.
2. Keep files small (< 100 lines). Generate large inputs under `build/_test`.
3. Use synthetic paths (`C:\Program Files\ExampleAV\...`,
   `C:\ProgramData\ExampleAV\...`), host `EXAMPLE-HOST`, user
   `EXAMPLE\analyst`.
4. The template product does not read these fixtures; they are for tests only.
5. Go tests use paths relative to the repository root. Starlark tests require
   the template to be staged under a `.collectroot` project root (see
   `template/README.md`).
6. Run `bash scripts/check-pii.sh` before submitting. The full policy is in
   [`../../docs/desensitization.md`](../../docs/desensitization.md).
