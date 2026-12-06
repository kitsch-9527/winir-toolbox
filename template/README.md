# Product template

A vendor-neutral product skeleton for `winir-toolbox`. It is not a standalone
engine: `cmd/`, `internal/`, `starlark/` and `scripts/` come from the main
repository. This directory only provides an `action/`, a `lib/` fragment and
synthetic fixtures.

All values are synthetic:

- Vendor: `ExampleAV`
- Products: `EndpointAgent` / `ConsoleServer` / `ManagedEndpoint`
- Path: `C:\Program Files\ExampleAV\EndpointAgent`
- Registry: `HKLM\SOFTWARE\ExampleAV\EndpointAgent`
- Host: `EXAMPLE-HOST`
- Domain: `example.local`
- Addresses: `10.0.0.10`, `198.51.100.20` (RFC 5737)

Never put real customer data, evidence, vendor logs or databases in the
template.

## Layout

```text
template/
  README.md
  samples/
    action/
      example_av/
        main.star              # thin entry: load product + run
        product.star           # exports {CFG, product, WRITES}
        tests/selftest.star    # runtime self-test
    lib/
      example_av/
        candidates.star        # path candidates (placeholder)
  testdata/
    fixtures/
      registry/ExampleAV_EndpointAgent.reg
      filetree/install-tree.json
      processes/process-list.json
  docs/desense-policy.md
```

## Copy into your project

1. Copy `samples/action/example_av/` to `samples/action/<your_product>/`.
2. Copy `samples/lib/example_av/` to `samples/lib/<your_product>/`.
3. Replace `ExampleAV`, `EndpointAgent` and `EXAMPLE-HOST`.
4. Edit `product.star` (`CFG`, `WRITES`, `product(ctx)`).
5. Build and test:

```powershell
.\scripts\build.ps1 -Engage
build\toolbox-engage.exe collect samples\action\<your_product>\tests\selftest.star --lang en
.\samples\scripts\compile.ps1 -Clean
```

## Product shape (do not change)

`main.star` has exactly three lines:

```python
load(":product.star", "product", "CFG")
load("@lib:run", "run")
run(CFG, product)
```

`product.star` exports:

- `CFG`: flat session config (`name` / `kind` / `pack` / `install_path` or
  `reg_base` / `admin`)
- `product`: `def product(ctx) -> list[descriptor]`
- `WRITES`: `list[{"dir": prefix, "mode": "exclusive"|"singleton"}]`
- `variables` (optional): `def variables(ctx) -> dict`

## File roles

| File | Role | Edit? |
|---|---|---|
| `samples/action/example_av/main.star` | Thin entry: two loads + `run` | No |
| `samples/action/example_av/product.star` | Session config + collection body | Yes |
| `samples/action/example_av/tests/selftest.star` | Runtime assertions | Yes |
| `samples/lib/example_av/candidates.star` | Install-path candidates | If needed |
| `testdata/fixtures/*` | Synthetic inputs | For parser tests |

### `CFG`

| Key | Required | Meaning |
|---|---|---|
| `name` | yes | Session prefix and `report.json` `config_name` |
| `kind` | no | `installed` (default) or `system` |
| `pack` | installed only | Product subdirectory under the session root |
| `install_path` / `reg_base` | installed, one of | Path or registry key with `installpath` |
| `admin` | no | Default `true`; `false` skips the elevation check |
| `base` | no | Session root; relative to CWD, default exe directory |
| `remove_dir` | no | Default `true`; `false` keeps the session directory |
| `variables` | no | `def variables(ctx) -> dict`, written to the report |

### `WRITES`

`WRITES` is consumed by `run_plan` for multi-plan collision checks. Directory
prefixes end with `/`; root-level files use the exact name. `singleton` marks a
session-wide merge point (for example `system/`).

### `product(ctx)`

Return a list of descriptors; each requires `module`, `output` and `label`.
`output` is relative to the session root; `module` must be a registered
collection point. A fragment has the shape
`fragment(ctx, ...) -> list[descriptor]` and is appended with
`sources += fragment(ctx)`.

The template calls `system(ctx)` by default, so it also works when the product
is not installed.

## Adding a fragment

```python
load("//lib/registry/reg_export.star", "reg_export")
load("//lib/file/file_tree.star", "file_tree")
load("//lib/event/event_logs.star", "event_logs")

def product(ctx):
    sources = system(ctx)
    sources += reg_export(ctx, key = "HKLM\\SOFTWARE\\ExampleAV\\EndpointAgent",
                          label = "ExampleAV install")
    sources += file_tree(ctx)
    sources += event_logs(ctx, logs = ["System", "Application"], days = 7)
    return sources
```

- `reg_export(ctx, key, label=None, output=None)`: export only if the key
  exists; default output is `pack/Software.reg`.
- `file_tree(ctx)`: scans `ctx.prog()` and writes `pack/fileTree.log` plus
  `fileList.log`.
- `event_logs(ctx, logs, days)`: writes `EventLogs/<channel>.evtx`; `days=0`
  means all.

Keep product-specific constants in the action or the product `lib/` directory;
do not change shared `@std` / `@lib`.

## `candidates.star`

`candidates()` is a placeholder and is not consumed by default. To probe an
install path:

```python
load("//lib/example_av/candidates.star", "candidates")
load("@std:file", "file")

def _detect_install_path():
    for p in candidates():
        if file.info(path = p).unwrap()[0]["exists"]:
            return p
    return ""
```

Write the result into `CFG["install_path"]` or use it as a condition in
`product(ctx)`. Keep candidate paths synthetic.

## Self-test

`tests/selftest.star` runs the product with `base="build"` and
`remove_dir=False`, then asserts the session and `report.json`. It loads
`//action/example_av/product.star`, so it must run after the template is copied
under `samples/`, not directly from `template/`.

```powershell
build\toolbox-engage.exe collect samples\action\<your_product>\tests\selftest.star --lang en
```

## Fixtures

`testdata/fixtures/{registry,filetree,processes}` are small synthetic inputs for
parser/format tests; the product does not read them by default.

## Tests

```powershell
go test .\internal\engine -run TestActionPlaybooksCompile -count=1
go test .\internal\engine -run TestActionSelftests -count=1
go test .\internal\engine -run TestTemplateSelftest -count=1
```

## Data policy

See [`../docs/desensitization.md`](../docs/desensitization.md). The public tree
must contain only `ExampleAV` synthetic data and RFC 5737 addresses.
