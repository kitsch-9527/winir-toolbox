# Getting started

This walkthrough builds the dev binaries and runs two minimal actions:

- `examples/hello` — proves the binary, Starlark engine and `@std` are working;
- `examples/system_info` — produces an evidence folder with `report.json` and a
  zip archive.

## Requirements

| Item | Requirement |
|---|---|
| OS | Windows 10/11 for collection (the engine uses Windows APIs) |
| Go | 1.20.x for the release toolchain; modern Go via `go.modern.mod` |
| Shell | PowerShell 5.1+ |
| Git | Any recent version |
| Privileges | Not required for these examples; some capabilities need admin |

## 1. Build

From the repository root:

```powershell
.\scripts\build.ps1 -Engage
```

Outputs:

```text
build\toolbox-run.exe
build\toolbox-engage.exe
build\compile-star.exe
build\starlark\           # compiled @std / @lib for source execution
```

Do **not** run `go mod vendor`: `vendor/go.starlark.net` carries a Go 1.20
compatibility patch.

## 2. Run the hello example

```powershell
build\toolbox-run.exe run examples\hello\main.star --lang en
```

Expected output (stderr, with engine prefixes):

```text
[print] hello from winir-toolbox Starlark
[info] hello from winir-toolbox. Next: examples/system_info/main.star
```

This does not create evidence files.

## 3. Run the first collection

```powershell
build\toolbox-engage.exe collect examples\system_info\main.star --lang en
```

Output:

```text
build\
  SystemInfoExample_<YYYYMMDD_HHMMSS>\
    system_info.json
    report.json
    manifest.json
  SystemInfoExample_<YYYYMMDD_HHMMSS>.zip
```

`toolbox-run` cannot run this example: `@std:out` and `@lib:run` require the
engage-only builtin set.

## 4. Pack a self-contained bundle

```powershell
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.tbp --stdlib-root starlark

build\toolbox-engage.exe collect build\SystemInfoExample.tbp --lang en
```

Encrypted bundle (AES-256-GCM; 32-byte hex key):

```powershell
$key = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
build\compile-star.exe --pack -i examples\system_info\main.star `
  -o build\SystemInfoExample.enc.tbp --stdlib-root starlark `
  --encrypt --key $key

build\toolbox-engage.exe collect build\SystemInfoExample.enc.tbp --lang en --key $key
```

The example key is for demonstration only. Generate your own key and keep it
offline; packing and running must use the same key.

## 5. Create your own product

```powershell
Copy-Item -Recurse template\samples\action\example_av samples\action\my_product
Copy-Item -Recurse template\samples\lib\example_av    samples\lib\my_product
```

Replace the `ExampleAV` placeholders, edit `CFG` / `WRITES` / `product(ctx)`, then
rebuild and run the self-test:

```powershell
.\scripts\build.ps1 -Engage
build\toolbox-engage.exe collect samples\action\my_product\tests\selftest.star --lang en
.\samples\scripts\compile.ps1 -Clean
```

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `cannot load @std:...` | Run `.\scripts\build.ps1 -Engage`; `build\starlark\` is missing |
| `undefined: out_json` | Use `toolbox-engage collect`, not `toolbox-run` |
| Session not found | `base` is relative to the current directory; run from the repo root |
| Empty event/service data | The session is not elevated; rerun as administrator |
| XP test skipped | `NT51_GO` is not set; see [xp-build.md](xp-build.md) |

Next: [authoring-actions.md](authoring-actions.md) and
[evidence-package.md](evidence-package.md).
