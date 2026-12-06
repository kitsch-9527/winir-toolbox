# system_info — minimal collection product

[`main.star`](main.star) is the first example that produces evidence. It uses
`@lib:run` to assemble a minimal product:

- `@std:system.info()` reads system information;
- `@std:out.json()` writes `system_info.json`;
- `@lib:run` creates the session directory, writes `report.json`, and zips the
  result.

It demonstrates the three-part product shape (`CFG` / `product` / `WRITES`) and
`.tbp` packing. It is the runnable counterpart of
[`template/`](../../template/README.md).

| File | Purpose |
|---|---|
| [`main.star`](main.star) | Entry: `CFG` + `WRITES` + `product(ctx)` + `run(CFG, product)` |
| `README.md` | This file |

## 1. Prerequisites

- Windows 10/11 (`system.info()` uses Windows APIs).
- A completed build:

```powershell
.\scripts\build.ps1 -Engage
```

`toolbox-engage.exe` is required. `toolbox-run` cannot run this example:
`out_json` and `finalize_manifest` are engage-only builtins.
- No administrator is required (`CFG.admin = False`).
- Run from the repository root: the example writes to `base = "build"`.

## 2. Run

```powershell
build\toolbox-engage.exe collect examples\system_info\main.star --lang en
```

Expected (stderr):

```text
[info] Collection done: C:\repo\build\SystemInfoExample_20261206_171500.zip
[print] session: C:\repo\build\SystemInfoExample_20261206_171500
```

## 3. Output

```text
build\
  SystemInfoExample_<YYYYMMDD_HHMMSS>\
    system_info.json
    report.json
    manifest.json
  SystemInfoExample_<YYYYMMDD_HHMMSS>.zip
```

- Session name: `<CFG.name>_<timestamp>` (`20060102_150405`).
- Zip path: session directory + `.zip`.
- `remove_dir=True` (default) keeps only the zip; `False` keeps both.
- `report.json` records `config_name`, `summary`, `sources`, `variables` and
  `renderer_version`.

## 4. Code

### 4.1 `CFG`

```python
CFG = {
    "name": "SystemInfoExample",
    "kind": "system",
    "base": "build",
    "admin": False,
    "remove_dir": False,
}
```

| Key | Meaning |
|---|---|
| `name` | Session prefix and `report.json` `config_name` |
| `kind` | `system`: no install path/reg key; `ctx.pack()` defaults to the session root |
| `base` | Session root, relative to CWD; omit to use the exe directory |
| `admin` | `False` skips the elevation pre-check |
| `remove_dir` | `False` keeps the session directory after zipping |
| `pack` | Required only for `kind=installed` |

Unknown keys warn; they do not fail silently.

### 4.2 `WRITES`

```python
WRITES = [{"dir": "system_info.json", "mode": "exclusive"}]
```

`run` ignores `WRITES`; `run_plan` uses it to detect overlapping write sets.
Directory prefixes end with `/`; a root-level file uses its exact name.
`singleton` marks a session-wide merge point (for example `system/`).

### 4.3 `product(ctx)`

```python
def product(ctx):
    info = system.info().unwrap()
    out.json(info, path = path.join(ctx.workdir(), "system_info.json"))
    return [{
        "module": "system-info",
        "output": "system_info.json",
        "label": "system info",
    }]
```

- `ctx.workdir()` — session root; `ctx.pack()` — product pack directory;
  `ctx.prog()` — install path; `ctx.log()`, `ctx.kind()`, `ctx.is_old()`.
- `system.info()` returns a `Result`; `.unwrap()` raises a structured error
  (`code` / `kind` / `params`) on failure.
- Paths use `path.join`; never concatenate `"\\"`.
- Each descriptor requires `module`, `output` and `label`. `module` must be a
  registered collection point; `output` is relative to the session root.

### 4.4 `run`

```python
sess = run(CFG, product)
print("session:", sess)
```

Order: validate config → elevation check → create session → build ctx → run
product → write `report.json` → enrich → finalize VSS → write `manifest.json` +
zip → return the session path.

## 5. Pack a self-contained `.tbp`

```powershell
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.tbp --stdlib-root starlark

build\toolbox-engage.exe collect build\SystemInfoExample.tbp --lang en
```

Encrypted bundle:

```powershell
$key = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.enc.tbp --stdlib-root starlark --encrypt --key $key
build\toolbox-engage.exe collect build\SystemInfoExample.enc.tbp --lang en --key $key
```

The demonstration key is not secret; generate your own and keep it offline.

## 6. Extending

Add an event-log source:

```python
load("@std:event", "event")

def product(ctx):
    sources = []
    info = system.info().unwrap()
    out.json(info, path = path.join(ctx.workdir(), "system_info.json"))
    sources.append({"module": "system-info", "output": "system_info.json", "label": "system info"})

    evtx = "System.evtx"
    event.export(output = path.join(ctx.workdir(), evtx),
                 log_type = "System", days = 7).unwrap()
    sources.append({"module": "event-log", "output": evtx, "label": "System event log"})
    return sources
```

Set `CFG["admin"] = True` for event-log export.

Installed product:

```python
CFG = {
    "name": "MyProduct",
    "pack": "MyProduct",
    "kind": "installed",
    "reg_base": "HKLM\\SOFTWARE\\ExampleAV\\EndpointAgent",
    "admin": True,
}
```

`@lib:run` resolves the install path from the registry key's `installpath`
value. A missing key is a structured hard failure, not a partial session.

## 7. Verify

```powershell
go test .\internal\engine -run TestExamplesCompile -count=1
go test .\internal\engine -run TestExamplesRun -count=1
```

CI's delivery job also runs the source and `.tbp` paths and checks the encrypted
container.

## 8. Troubleshooting

| Symptom | Fix |
|---|---|
| `undefined: out_json` | Use `toolbox-engage collect` |
| Session directory not found | `base` is relative to CWD; run from the repo root |
| `system_info.json` missing | Check the `[error]` output and the session log |
| Zip missing | Finalize failed (disk full or folder locked); check stderr/log |
| Garbled Chinese | Terminal code page/font; read redirected logs as UTF-8 |
| Need non-elevated collection | `admin=False` already works for this example |

## 9. Next

- More actions: [`../../samples/`](../../samples/README.md).
- Product template: [`../../template/README.md`](../../template/README.md).
- Overview: [`../README.md`](../README.md).
