# Architecture

`winir-toolbox` is a layered collection engine. The Go layer exposes native
Windows capabilities; Starlark actions compose them into auditable collection
plans. The same action can run from source during development or from a
self-contained `.tbp` bundle in the field.

## Repository layout

```text
cmd/                    main packages only
internal/engine/        Starlark runtime, loader, runner, builtins, CLI seam
internal/engage/        toolbox-engage command layer
internal/stdio/         encoded stdout/stderr
internal/capabilities/  Starlark-facing capability builtins
internal/kernel/        native Windows primitives (fs, registry, net, VSS, ...)
internal/common/        shared helpers (encoding, logging, crypto, format)
starlark/               @std, @lib and Starlark tests
samples/, examples/     synthetic actions and runnable examples
template/               copy-me product skeleton
```

```text
┌──────────────────────────────────────────────────────────────┐
│ actions           samples/action/<product>/main.star          │
│                   product.star: CFG + product(ctx) + WRITES   │
├──────────────────────────────────────────────────────────────┤
│ official library  @lib:run / @lib:ctx / @lib:copy / @lib:collect│
│                   @lib:session ...                            │
├──────────────────────────────────────────────────────────────┤
│ standard library  @std:fs / @std:ps / @std:reg / @std:... │
├──────────────────────────────────────────────────────────────┤
│ Go capability     internal/capabilities + internal/kernel      │
│                   (Windows API, no collection policy)          │
└──────────────────────────────────────────────────────────────┘
```

## 1. Go capability layer

`internal/capabilities` and `internal/kernel` expose small, typed primitives:

- filesystem, file metadata, PE/signature, hashing
- process list/detail/threads/handles/modules/token/memory
- registry query/export, services, tasks, drivers
- event log export, WMI, DNS cache, network endpoints/adapters/routes
- system information, windows, environment, zip

The Go layer does **not** decide what to collect, how to group it, or how to
format a report. Those are Starlark concerns. Capabilities are registered as
builtins and consumed through `@std` modules, never called directly from
actions.

## 2. Starlark standard library (`@std`)

`starlark/lib/` wraps each capability domain into a stable module. Modules
return `Result`-style values (`ok` / `err`) where failure is expected; actions
compose them with helpers such as `err.safe` / `unwrap_or`.

Examples: `@std:fs`, `@std:file`, `@std:ps`, `@std:reg`, `@std:svc`,
`@std:event`, `@std:net`, `@std:os`, `@std:wmi`, `@std:dns`, `@std:json`,
`@std:path`, `@std:log`, `@std:out`, `@std:report`, `@std:windows`.

## 3. Official library (`@lib`)

`starlark/official/` contains composition helpers that are still product-neutral:

- `@lib:run` — `run(CFG, product)` / `run_plan(base, plans)` session seam
- `@lib:ctx` — collection context (workdir, pack, logging, cache)
- `@lib:collect` — collect-table descriptors and rendering
- `@lib:copy` — file/directory copy with VSS fallback and filtering
- `@lib:session` — compound-session singleton/write-set registry

## 4. Actions

An action is a directory containing `main.star`:

```python
load(":product.star", "product", "CFG")
load("@lib:run", "run")
run(CFG, product)
```

`product.star` owns product-specific constants and fragments:

```python
CFG = {"name": "ExampleAV", "pack": "ExampleAV", "install_path": "..."}
WRITES = [{"dir": "ExampleAV/", "mode": "exclusive"}]

def product(ctx):
    return [ ... descriptors ... ]
```

A directory with `main.star` compiles to one `.tbp`. `compile-star --pack`
embeds the entry, its load closure, and the full standard library.

## 5. Bundles (`.tbp`)

- `TBP2` + JSON: plaintext bundle (default)
- `TBP2E` + AES-256-GCM ciphertext: encrypted bundle (`--encrypt` / `--key`)

The bundle contains `version`, `entry`, `files` (user modules), `stdlib`
(all standard-library modules) and an optional capability profile
(`role`, `needs`). Values are base64-encoded `.starc` bytecode.

## 6. Execution flow

1. `toolbox-run run <entry>` or `toolbox-engage collect <entry>` starts the
   runner.
2. The runner classifies the entry (`.star`, `.starc`, `.tbp`), decrypts if
   needed, and builds the module loader view.
3. The action executes; capabilities return data; `@std:report` registers
   sources and writes `report.json`.
4. The session finalizes into a timestamped folder and `.zip`.

## 7. Extension rules

- New native capability: add to `internal/capabilities/{domain}`, register it, and
  expose it through an `@std` module. Keep product policy out of Go.
- New reusable fragment: add to `samples/lib/` (or `starlark/official/` if it is
  a session seam) and keep it product-neutral.
- New product: copy `template/`, do not fork the engine.
- Do not load `action/` from `lib/`; dependency direction is
  `@std ← @lib ← lib/ ← action/`.

## 8. Security boundary

Actions and bundles are code. Treat a `.tbp` from an untrusted source like an
executable: verify its hash/signature, review the source when possible, and run
it only on systems you are authorized to examine.
