# Authoring actions

An action is a directory containing `main.star`. A thin `main.star` loads a
product module and calls the session seam:

```python
load(":product.star", "product", "CFG")
load("@lib:run", "run")
run(CFG, product)
```

One directory with `main.star` compiles to one `.tbp`.

## Product module

`product.star` exports:

| Export | Required | Purpose |
|---|---|---|
| `CFG` | yes | Session configuration (single source for direct runs and `run_plan`) |
| `product(ctx)` | yes | Returns a list of source descriptors |
| `WRITES` | no | Write-set declaration used by `run_plan` collision checks |
| `variables(ctx)` | no | Extra values written to `report.json` |

### `CFG`

| Key | Required | Meaning |
|---|---|---|
| `name` | yes | Session directory prefix and `report.json` `config_name` |
| `kind` | no | `installed` (default) or `system` |
| `pack` | installed only | Product subdirectory under the session root |
| `install_path` / `reg_base` | installed, one of | Direct path or registry key containing `installpath` |
| `admin` | no | Default `true`; `false` skips the elevation pre-check |
| `base` | no | Session root; relative to CWD, default is the exe directory |
| `remove_dir` | no | Default `true`; `false` keeps the session directory |
| `vss` | no | `off` (default), `fallback` or `always` |

Unknown keys warn instead of failing silently.

### `product(ctx)`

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

Each descriptor requires `module`, `output` and `label`. `output` is relative
to the session root. `module` must be a value registered by `@std:report`.
Optional fields: `render`, `group`, `files`.

`ctx` is a method set owned by `@lib:ctx`: `workdir()`, `pack()`, `prog()`,
`log()`, `kind()`, `is_old()`, `is_system()`, `is_installed()`, `cache()`,
`session()`.

## Load rules

| Form | Meaning |
|---|---|
| `@std:name` | Standard library module (`starlark/lib`, `starlark/tools`) |
| `@lib:name` | Official composition library (`starlark/official`) |
| `//path` | Project-absolute label, resolved from the nearest `.collectroot` |
| `:file` | Same-directory relative load |

User modules are compiled with a restricted predeclared set: raw builtins
(`reg_query`, `out_json`, ...) are not visible. Always go through `@std`:

```python
load("@std:reg", "reg")
reg.query(key = "HKLM\\SOFTWARE\\ExampleAV")
```

Dependency direction: `@std <- @lib <- lib/ <- action/`. `lib/` must not load
`action/`.

## Paths and output

- Build every path with `path.join`; never concatenate `"\\"` by hand.
- Write evidence under `ctx.workdir()`.
- Use `@std:out` for JSON/CSV/text files; `@lib:run` writes `report.json`,
  `manifest.json` and the zip.
- Keep product-specific constants (paths, registry roots, process names) in the
  action; shared fragments take parameters.

## Compound sessions

`run_plan(base, plans)` runs several products in one session (one `report.json`,
one zip). Each plan carries its own `CFG`, `product` and optional `writes`.
Overlapping `exclusive` write sets fail before the session is created with
`CONFIG_WRITE_COLLISION`; `singleton` writes are merged and executed once.

## Minimal checklist

1. Copy `template/samples/action/example_av/` and replace `ExampleAV`.
2. Keep `main.star` to the two loads and `run(CFG, product)`.
3. Add runtime assertions in `tests/selftest.star`.
4. Compile with `samples/scripts/compile.ps1` and run the self-test.
5. Run the Go gates from [testing-and-ci.md](testing-and-ci.md).
