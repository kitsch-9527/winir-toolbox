# Command-line reference

Three binaries are shipped. All are Windows executables.

## `toolbox-engage`

Runs a collection action with the full engage builtin set (evidence files,
`report.json`, zip).

```text
toolbox-engage collect <script> [--lang zh|en] [--key <64-hex>] [--max-steps N] [-- <argv>...]
```

| Flag | Default | Meaning |
|---|---|---|
| `--lang` | `zh` | Engine message language |
| `--key` | empty | Decryption key for an encrypted `TBP2E` bundle |
| `--max-steps` | `5000000` | Starlark execution step limit |
| `--` | — | Everything after is passed to the entry as `argv` |

The entry may be `.star` source, `.starc` bytecode or a `.tbp` bundle.

## `toolbox-run`

A lighter executor with the run builtin set (no evidence-writing `@std:out`).
It also supports double-click auto-mode: when started by Explorer, it runs a
sibling `.tbp`.

```text
toolbox-run run <entry> [--lang zh|en] [-- <argv>...]
```

| Flag | Default | Meaning |
|---|---|---|
| `--lang` | system language | Engine message language |
| `--no-auto` | — | Disable double-click auto-mode (hidden compatibility flag) |

`toolbox-run` does not accept `--key`; it cannot decrypt `TBP2E` bundles.

## `compile-star`

Compiles `.star` to `.starc` or packs a self-contained `.tbp`.

```text
compile-star -i <input.star> -o <output.starc> [-stdlib]
compile-star --pack -i <input.star> -o <output.tbp> [--stdlib-root starlark]
             [--encrypt --key <64-hex>]
```

| Flag | Meaning |
|---|---|
| `-i` | Input `.star` file |
| `-o` | Output `.starc` or `.tbp` |
| `--pack` | Pack the entry, its load graph and the full stdlib |
| `--stdlib-root` | Stdlib root containing `lib/`, `tools/`, `official/` |
| `--encrypt` | Encrypt the bundle with AES-256-GCM |
| `--key` | 32-byte key as 64 hex characters |
| `--stdlib` | Compile with the full predeclared set (stdlib modules only) |

## `cli` sample action

The sample `samples/action/cli` provides an interactive command tree
(`fs`, `ps`, `net`, `svc`, `dns`, `os`, `sys`, `util`, `startup`):

```powershell
build\toolbox-run.exe run samples\action\cli\main.star -- fs list C:\
build\toolbox-run.exe run samples\out\cli\cli.tbp -- os info
```

Global flags for the command tree: `--encoding <utf8|utf8b|utf16|gbk>` and
`--debug`. Run any subcommand with `--help` for its flags.
