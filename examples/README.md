# Examples

Runnable starting points for `winir-toolbox`. All commands run from the
repository root on Windows 10/11 with PowerShell.

| Example | Demonstrates | Details |
|---|---|---|
| [`hello/`](hello/) | `@std:log` + `print`; no evidence files | [hello/README.md](hello/README.md) |
| [`system_info/`](system_info/) | `@lib:run` product, session folder, `report.json`, zip, `.tbp` packing | [system_info/README.md](system_info/README.md) |
| [`../template/`](../template/) | Copy-me product skeleton (`ExampleAV`, synthetic) | [template/README.md](../template/README.md) |
| [`../samples/`](../samples/) | Larger collection actions | [samples/README.md](../samples/README.md) |

## 0. Environment

| Item | Requirement |
|---|---|
| OS | Windows 10/11 (collection uses Windows APIs) |
| Go | 1.20.x (release target; `go.mod` pins `go 1.20`) |
| Shell | PowerShell 5.1+ |
| Privileges | Build only needs a normal user; some capabilities need admin |

```powershell
git clone https://github.com/kitsch-9527/winir-toolbox.git
cd winir-toolbox
go version   # go1.20.x
```

## 1. Build once

```powershell
.\scripts\build.ps1 -Engage
```

Outputs:

```text
build\toolbox-run.exe        # SetRun: run .star/.starc/.tbp
build\toolbox-engage.exe     # SetEngage: evidence-writing collection
build\compile-star.exe       # .star -> .starc / .tbp
build\starlark\              # compiled @std/@lib for source execution
samples\out\                 # sample .starc/.tbp + manifest.json
```

`-Engage` is required for `toolbox-engage.exe`; `-Clean` removes `build/` first.
Do not run `go mod vendor`: the vendored Starlark tree carries a Go 1.20 patch.

## 2. Hello: prove the engine runs

```powershell
build\toolbox-run.exe run examples\hello\main.star --lang en
```

Expected (stderr; the engine adds `[print]` / `[info]`):

```text
[print] hello from winir-toolbox Starlark
[info] hello from winir-toolbox. Next: examples/system_info/main.star
```

This creates no evidence and does not need admin.

## 3. First collection: system_info

```powershell
build\toolbox-engage.exe collect examples\system_info\main.star --lang en
```

Output:

```text
build\SystemInfoExample_<timestamp>\
  system_info.json
  report.json
  manifest.json
build\SystemInfoExample_<timestamp>.zip
```

The product is the three-part shape:

```python
CFG = {...}                                                   # session config, single source
WRITES = [{"dir": "system_info.json", "mode": "exclusive"}]   # run_plan collision check
def product(ctx):                                             # -> list[descriptor]
    ...
```

`toolbox-engage` is required: `@std:out` and `@lib:run` are engage-only.

## 4. Pack a self-contained `.tbp`

```powershell
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.tbp --stdlib-root starlark

build\toolbox-engage.exe collect build\SystemInfoExample.tbp --lang en
```

Encrypted container (AES-256-GCM, 64-hex key):

```powershell
$key = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.enc.tbp --stdlib-root starlark --encrypt --key $key
build\toolbox-engage.exe collect build\SystemInfoExample.enc.tbp --lang en --key $key
```

## 5. Start your own product

```powershell
Copy-Item -Recurse template\samples\action\example_av samples\action\my_product
Copy-Item -Recurse template\samples\lib\example_av    samples\lib\my_product
```

Replace `ExampleAV`, `EndpointAgent`, `EXAMPLE-HOST`, then run:

```powershell
.\scripts\build.ps1 -Engage
build\toolbox-engage.exe collect samples\action\my_product\tests\selftest.star --lang en
.\samples\scripts\compile.ps1 -Clean
```

## 6. Minimal Starlark knowledge

| Concept | Meaning |
|---|---|
| `@std:x` | Standard library module (`starlark/lib`, `starlark/tools`) |
| `@lib:x` | Official composition library (`starlark/official`) |
| `//path` | Project-absolute label, resolved from the nearest `.collectroot` |
| `:file` | Same-directory relative load |
| `CFG` | `name`/`kind`/`pack`/`base`/`admin`/`remove_dir`; `install_path` or `reg_base` |
| `product(ctx)` | Returns `list[{"module","output","label",...}]` |
| `WRITES` | Write-set declaration; used by `run_plan` only |

User modules are compiled with a restricted predeclared set. Raw builtins are
not visible:

```python
# error: undefined: log_impl
log_impl("info", "hello")

# correct
load("@std:log", "log")
log.write("info", "hello")
```

Minimal product:

```python
load("@lib:run", "run")
load("@std:out", "out")
load("@std:path", "path")

CFG = {"name": "MyProduct", "kind": "system", "admin": False}

def product(ctx):
    out.json([{"hello": "world"}], path = path.join(ctx.workdir(), "hello.json"))
    return [{"module": "text-output", "output": "hello.json", "label": "hello"}]

run(CFG, product)
```

## 7. Verify

```powershell
# Full Go suite on Windows (writes build/)
go test -p 1 ./... -count=1 -timeout 5400s

# Examples only
go test .\internal\engine -run "TestExamplesCompile|TestExamplesRun" -count=1

# Delivery chain (build binaries first)
bash scripts/ci/starlark-delivery.sh
```

## 8. FAQ

| Symptom | Fix |
|---|---|
| `cannot load @std:...` | Run `.\scripts\build.ps1 -Engage`; `build\starlark\` is missing |
| `undefined: log_impl` / `registry_query` | Load the `@std` module instead of calling a raw builtin |
| `undefined: out_json` | Use `toolbox-engage collect`, not `toolbox-run` |
| No session folder | `base` is relative to CWD; run from the repo root |
| Empty event/service data | Rerun elevated |
| Modern Go breaks `go.mod` | Use Go 1.20 + vendor; modern Go uses `go.modern.mod` |
