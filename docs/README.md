# Documentation

Start here.

| Topic | Document |
|---|---|
| First build and first collection | [getting-started.md](getting-started.md) |
| Architecture: capability, standard library, actions, bundles | [architecture.md](architecture.md) |
| Writing actions and reusable fragments | [authoring-actions.md](authoring-actions.md) |
| Evidence package: `report.json`, folders, zip | [evidence-package.md](evidence-package.md) |
| Shipped commands and flags | [cli-reference.md](cli-reference.md) |
| Dev build vs XP/32-bit release | [build-and-release.md](build-and-release.md) |
| XP toolchain and PE checks | [xp-build.md](xp-build.md) |
| Test layers, gates and CI jobs | [testing-and-ci.md](testing-and-ci.md) |
| Data and sample policy | [desensitization.md](desensitization.md) |
| Formatting, comments and naming | [code-style.md](code-style.md) |
| Product template | [../template/README.md](../template/README.md) |
| Sample actions | [../samples/README.md](../samples/README.md) |
| Contributing and gates | [../CONTRIBUTING.md](../CONTRIBUTING.md) |

## Documentation rules

- One topic has one canonical document. Link to it instead of copying rules.
- User-facing behavior belongs in `README.md` / `docs/`.
- Internal plans, delivery logs and vendor-specific notes do not belong in this
  repository; keep them in the private archive.
- Public docs are English. `README.zh-CN.md` is the Chinese entry point; code
  comments may be Chinese or English.
