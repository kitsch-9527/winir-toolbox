# Samples

Vendor-neutral Starlark collection actions for `winir-toolbox`. Every sample is
synthetic: no real customer hostnames, users, paths, logs, databases or
evidence.

## Layout

| Path | Purpose |
|---|---|
| `action/cli/` | Command tree: `fs`, `ps`, `net`, `svc`, `dns`, `os`, `sys`, `util`, `startup` → `cli.tbp` |
| `action/services/` | Service inventory (SCM + registry, 14-column table) |
| `action/software_list/` | Installed-software inventory (Uninstall keys + `.reg` evidence + CSV) |
| `action/startup_items/` | Startup inventory (Run keys, Winlogon, Startup folders) |
| `lib/` | Reusable collection fragments and helpers |
| `_fixtures/` | Engine fixtures; `_` prefix means "not a deliverable" |
| `scripts/` | `compile.ps1` — compiles `action/**/main.star` into `out/**/*.tbp` |
| `out/` | Build output (gitignored) |

The product template lives in [`../template/`](../template/README.md); copy it
for a new product instead of forking an existing action.

## Structure rules

- A directory containing `main.star` is one `.tbp` action.
- A thin `main.star` loads `:product.star` and calls `run(CFG, product)`.
- `product.star` exports `CFG`, `product(ctx)`, and optional `WRITES` /
  `variables(ctx)`.
- `lib/` must not load `action/`.
- Product-specific constants (paths, process names, registry roots) stay in the
  action, never in `lib/`.
- User modules cannot call raw builtins; load `@std` / `@lib` modules.

## Build and run

```powershell
# Requires .\scripts\build.ps1 -Engage first
.\samples\scripts\compile.ps1 -Clean

build\toolbox-engage.exe collect samples\action\software_list\main.star --lang en
build\toolbox-engage.exe collect samples\out\software_list.tbp --lang en
build\toolbox-run.exe run samples\action\cli\main.star -- fs list C:\
```

`--lang zh` switches engine messages to Chinese.

## Sample actions

| Action | Runner | Contents |
|---|---|---|
| `software_list` | `toolbox-engage` | Four Uninstall keys, `.reg` evidence, 6-column CSV |
| `startup_items` | `toolbox-engage` | 13 registry sources + 2 startup folders, CSV/JSON |
| `services` | `toolbox-engage` | Full service table; state/PID need elevation |
| `cli` | `toolbox-run` | Interactive command tree; no evidence files |

## Adding a sample

1. Copy `template/samples/action/example_av/` to
   `samples/action/<your_product>/`.
2. Replace the `ExampleAV` placeholders and edit `CFG` / `product(ctx)`.
3. Add runtime assertions in `tests/selftest.star`.
4. Add the action to `samples/scripts/compile.ps1` role checks if it is a
   delivery artifact.
5. Run `samples/scripts/compile.ps1 -Clean` and the Go gates.

Do not commit vendor scripts, customer data, real logs or evidence. See
[`docs/desensitization.md`](../docs/desensitization.md).
