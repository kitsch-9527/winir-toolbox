# hello — minimal runnable Starlark script

[`main.star`](main.star) is the first example. It collects nothing, writes no
evidence and needs no administrator. It proves three things:

1. `toolbox-run.exe` starts;
2. the Starlark engine loads and executes a `.star` file;
3. `@std` can be loaded with `load()`.

| File | Purpose |
|---|---|
| [`main.star`](main.star) | Entry: `load("@std:log")` + `print` + `log.write` |
| `README.md` | This file |

## 1. Prerequisite

From the repository root:

```powershell
.\scripts\build.ps1 -Engage
```

The example needs `build\toolbox-run.exe` and `build\starlark\`. `-Engage` also
builds `toolbox-engage.exe` and `compile-star.exe` for the next example.

If only `toolbox-run.exe` exists, rebuild so `build\starlark\` is present;
otherwise `@std:log` cannot be loaded.

## 2. Run

```powershell
build\toolbox-run.exe run examples\hello\main.star --lang en
```

- `run <entry>`: entry is `.star` source (development) or `.starc` / `.tbp`
  (delivery).
- `--lang en|zh`: selects the message language; `toolbox-run` defaults to the
  system language.
- Everything after `--` is passed to the script as `argv`; this example does not
  read it.

The engage engine can run the same script (no engage-only builtin is used):

```powershell
build\toolbox-engage.exe collect examples\hello\main.star --lang en
```

## 3. Expected output

Both lines go to stderr; `[print]` and `[info]` are engine prefixes:

```text
[print] hello from winir-toolbox Starlark
[info] hello from winir-toolbox. Next: examples/system_info/main.star
```

- The first line comes from Starlark `print`, routed through the engine.
- The second comes from `log.write("info", {...})`.
- No session directory, zip or evidence file is created; exit code is `0`.

## 4. Line by line

```python
load("@std:log", "log")
```

`@std:log` maps to [`starlark/tools/log.star`](../../starlark/tools/log.star).
The second argument is the local binding; user scripts cannot call raw builtins
(`log_impl`, ...) directly.

```python
print("hello from winir-toolbox Starlark")
```

A Starlark primitive used for the shortest possible engine check. Do not use it
to write evidence; use `@std:out` / `@lib:run`.

```python
log.write("info", {
    "zh": "你好，winir-toolbox。下一步：examples/system_info/main.star",
    "en": "hello from winir-toolbox. Next: examples/system_info/main.star",
})
```

`msg` may be a plain string or a `{"zh": ..., "en": ...}` dict; the engine picks
by `--lang` with a fallback to `en`, then `zh`. Logs go to stderr and do not
enter `report.json`.

## 5. Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `cannot load @std:log` | `.\scripts\build.ps1 -Engage` was not run, or `build\starlark\` is missing |
| `undefined: log_impl` | A raw builtin was called; load `@std:log` and use `log.write` |
| Chinese text is garbled | The terminal code page does not support it; redirect and read as UTF-8 |
| Only one line | Check `--lang` is `zh`/`en` and the script was not interrupted |

## 6. Next

- A real collection product: [`../system_info`](../system_info/README.md).
- More actions: [`../../samples/`](../../samples/README.md).
- Product skeleton: [`../../template/`](../../template/README.md).
- Overview: [`../README.md`](../README.md).
