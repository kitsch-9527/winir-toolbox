# nt51 toolchain

`nt51` is a patched Go 1.20 toolchain used only for the XP-compatible 32-bit
release binary (`SubsystemVersion` 5.1).

The toolchain contains a full Go distribution, so it is published as a release
asset rather than committed here. Download `nt51-go1.20-<date>.zip` from the
repository Releases page, extract it, and set:

```powershell
$env:NT51_GO = "C:\tools\go1.20-nt51\go"
```

Release notes must include the toolchain archive SHA-256. See
[docs/xp-build.md](../../docs/xp-build.md) for build and verification steps.
