<#
.SYNOPSIS
发布打包：委托 build.ps1 -XP 产 nt51 386 单版二进制 + compile.ps1 重编译 .tbp → dist/。

.DESCRIPTION
- exe 构建**委托 build.ps1 -XP -Release**（不再自持 go build）：nt51 386 单版，
  产物 build/xp/toolbox-run.exe / toolbox-engage.exe（去 -xp 后缀）。
  dev native（build/toolbox-run.exe）**永不进发布包**。
- 打包前触发 samples/scripts/compile.ps1 -Clean **重编译 .tbp**（杜绝过期 .tbp 静默进包）。
- 包内 **manifest.json** 列出每个 .tbp 的来源 action（compile.ps1 全链结束产出）。
- engage 缺省与 build.ps1 一致（-Engage opt-in）。
- **-EncryptKeyHex（加密接线）**：透传 compile.ps1——缺省明文 .tbp；
  启用时读 $env:WINIR_TOOLBOX_KEY（64 hex），**绝不硬编码**。
- 产物：dist/winir-toolbox_v<version>/（展开布局：toolbox-run.exe [+ toolbox-engage.exe] + tbp/ + manifest.json）
  + dist/winir-toolbox_v<version>.zip。

.EXAMPLE
.\scripts\package.ps1                            # 缺省：toolbox-run.exe + tbp/ + manifest → zip
.\scripts\package.ps1 -Version 0.1.0 -Engage     # 附带 toolbox-engage.exe（采集编排）
.\scripts\package.ps1 -EncryptKeyHex             # 加密 .tbp（需先设 $env:WINIR_TOOLBOX_KEY）
#>
param(
    [string]$Version = "0.1.0",
    [string]$OutputDir = "./dist",
    [switch]$Engage,           # 是否产 toolbox-engage.exe（缺省 opt-in，与 build.ps1 一致）
    [switch]$EncryptKeyHex     # .tbp 加密接线：读 $env:WINIR_TOOLBOX_KEY，缺省明文
)

$ErrorActionPreference = "Stop"
$env:GO111MODULE = "on"

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root
$buildDir   = Join-Path $root "build"
$xpBuildDir = Join-Path $buildDir "xp"
$null = New-Item $OutputDir -ItemType Directory -Force

# ── 1. exe 构建委托 build.ps1（-XP 单路径）───────────────────
# 用 hashtable 变量 splat（数组 splat 对 named switch 会错绑到位置参数）。
$buildArgs = @{ XP = $true; Release = $true; Version = $Version }
if ($Engage) { $buildArgs["Engage"] = $true }
Write-Host "[package] build.ps1 -XP -Release $(if ($Engage) { '-Engage' })" -ForegroundColor Cyan
& (Join-Path $root "scripts\build.ps1") @buildArgs
if ($LASTEXITCODE -ne 0) {
    Write-Host "[FAIL] build.ps1 -XP -Release" -ForegroundColor Red
    exit $LASTEXITCODE
}

# ── 2. 打包前重编译 .tbp（杜绝过期 .tbp 静默进包）───────────────────
$compileArgs = @{ Clean = $true }
if ($EncryptKeyHex) { $compileArgs["EncryptKeyHex"] = $true }
Write-Host "[package] compile.ps1 -Clean $(if ($EncryptKeyHex) { '-EncryptKeyHex' }) (重编译 .tbp)" -ForegroundColor Cyan
& (Join-Path $root "samples\scripts\compile.ps1") @compileArgs
if ($LASTEXITCODE -ne 0) {
    Write-Host "[FAIL] compile.ps1" -ForegroundColor Red
    exit $LASTEXITCODE
}

# ── 3. Assemble package ────────────────────────────────────────────────
$pkgName = "winir-toolbox_v$Version"
$pkgDir  = Join-Path $OutputDir $pkgName
if (Test-Path $pkgDir) { Remove-Item $pkgDir -Recurse -Force }
$null = New-Item $pkgDir -ItemType Directory -Force

Copy-Item (Join-Path $xpBuildDir "toolbox-run.exe") (Join-Path $pkgDir "toolbox-run.exe")
if ($Engage) {
    Copy-Item (Join-Path $xpBuildDir "toolbox-engage.exe") (Join-Path $pkgDir "toolbox-engage.exe")
}

# tbp/：镜像 samples/out/**/*.tbp（纯 delivery 容器，内嵌全量 stdlib）
$samplesOut = Join-Path $root "samples\out"
$tbpDir = Join-Path $pkgDir "tbp"
$null = New-Item $tbpDir -ItemType Directory -Force
Get-ChildItem $samplesOut -Filter "*.tbp" -Recurse | ForEach-Object {
    $rel  = $_.FullName.Substring($samplesOut.Length).TrimStart('\')
    $dest = Join-Path $tbpDir $rel
    $null = New-Item (Split-Path -Parent $dest) -ItemType Directory -Force
    Copy-Item $_.FullName $dest
}

# manifest.json：compile.ps1 全链结束产出（每个 .tbp 的来源 action）
$manifestSrc = Join-Path $samplesOut "manifest.json"
if (Test-Path $manifestSrc) {
    Copy-Item $manifestSrc (Join-Path $pkgDir "manifest.json")
} else {
    Write-Host "[warn] samples/out/manifest.json missing — 包内无 .tbp 来源清单" -ForegroundColor Yellow
}

# ── 4. ZIP ─────────────────────────────────────────────────────────────
$zipName = "$pkgName.zip"
Compress-Archive -Path "$pkgDir\*" -DestinationPath (Join-Path $OutputDir $zipName) -Force
Write-Host "[package] $zipName" -ForegroundColor Green
Write-Host "[done]   $OutputDir" -ForegroundColor Green
