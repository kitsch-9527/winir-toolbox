<#
.SYNOPSIS
编译 samples/action/**/main.star → samples/out/（.starc 单模块字节码 + .tbp 自包含容器）。

.DESCRIPTION
- 脚本开头**一次性构建 compile-star.exe**（build/compile-star.exe，仅源码更新时重编），
  之后全链调二进制（无 go run 热编译——交付链提速，全链毫秒级）。
- 遍历 action/ 下每个含 main.star 的目录 = 一个 .tbp（compile-star --pack 自包含容器，
  load 图嵌入 @lib + lib/ + 同目录私有 product/config/route）。
- 除 cli 外，入口同时编 .starc（受限谓词，编译期验证裸 builtin）；cli 是目录工程，
  仅 --pack 单包（walkProject 自动收集 load 图内 9 域模块 → cli.tbp）。
- out/ 镜像 action/ 相对路径（统一规则）：产物基名 = 入口目录名，落 out/<父目录相对 action>。
  根层单交付 flatten 到 out 根（action/software_list → out/software_list.{starc,tbp}）；
  cli 例外保留目录 out/cli/cli.tbp（目录工程单包）。
- lib/ / _fixtures/ / reference/ 不产独立产物（load 图嵌入消费者 .tbp）；
  route.star / common.star 等非入口天然不产独立产物。
- 全链结束写 **samples/out/manifest.json**：列出每个 .tbp 的来源 action
  （package.ps1 打包时收录为包内 manifest.json）。
- **-EncryptKeyHex（加密接线）**：.tbp 加密——缺省明文；启用时读
  $env:WINIR_TOOLBOX_KEY（64 hex = 32 字节 AES-256-GCM 密钥），**绝不硬编码**。

.EXAMPLE
.\samples\scripts\compile.ps1            # 全量重编
.\samples\scripts\compile.ps1 -Clean     # 清空 out/ 下 .starc/.tbp 后全量重编
.\samples\scripts\compile.ps1 -EncryptKeyHex   # 加密 .tbp（需先设 $env:WINIR_TOOLBOX_KEY）
#>
param(
    [switch]$Clean,          # 先清空 samples/out/ 下 .starc/.tbp（递归），再全量重编
    [switch]$EncryptKeyHex   # .tbp 加密：读 $env:WINIR_TOOLBOX_KEY，缺省明文
)

$ErrorActionPreference = "Stop"
$env:GO111MODULE = "on"

$samplesRoot = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$repoRoot    = Split-Path -Parent $samplesRoot
$actionRoot  = Join-Path $samplesRoot "action"
$outDir      = Join-Path $samplesRoot "out"
$compileStar = Join-Path $repoRoot "build\compile-star.exe"

# -- 加密接线 -------------------------------------------------------
# .tbp 打包加密（--pack 路径）；.starc 单模块编译不支持加密（受限谓词验证产物，非交付）。
$packArgs = @()
if ($EncryptKeyHex) {
    $key = $env:WINIR_TOOLBOX_KEY
    if (-not $key) {
        Write-Host "[FAIL] -EncryptKeyHex 需要环境变量 `$env:WINIR_TOOLBOX_KEY（64 hex = 32 字节密钥），未设置" -ForegroundColor Red
        exit 1
    }
    $packArgs = @("--encrypt", "--key", $key)
    Write-Host "[samples] .tbp 加密模式（AES-256-GCM，密钥来自环境变量）" -ForegroundColor Yellow
}

# -- Ensure compile-star.exe --------------------------------------------
# 一次性构建编译器二进制（无 go run 热编译）；编译器的 Go 依赖图
# （cmd/compile-star + internal + go.mod/go.sum）变更时重编。
function Ensure-CompileStar {
    $null = New-Item (Split-Path -Parent $compileStar) -ItemType Directory -Force
    $stale = -not (Test-Path $compileStar)
    if (-not $stale) {
        $exeTime = (Get-Item $compileStar).LastWriteTimeUtc
        foreach ($r in @((Join-Path $repoRoot "cmd\compile-star"), (Join-Path $repoRoot "internal"))) {
            if (-not (Test-Path $r)) { continue }
            $top = Get-ChildItem $r -Recurse -File | Sort-Object LastWriteTimeUtc -Descending | Select-Object -First 1
            if ($top -and $top.LastWriteTimeUtc -gt $exeTime) { $stale = $true; break }
        }
        if (-not $stale) {
            foreach ($f in @("go.mod", "go.sum")) {
                $p = Join-Path $repoRoot $f
                if ((Test-Path $p) -and (Get-Item $p).LastWriteTimeUtc -gt $exeTime) { $stale = $true; break }
            }
        }
    }
    if ($stale) {
        Write-Host "[samples] building compile-star.exe (once)..." -ForegroundColor Cyan
        go build -ldflags="-s -w" -o $compileStar ./cmd/compile-star/
        if ($LASTEXITCODE -ne 0) {
            Write-Host "[FAIL] build compile-star" -ForegroundColor Red
            exit $LASTEXITCODE
        }
    }
}

# -- Clean ----------------------------------------------------------
# 清空后继续全量重编；纯清理语义由调用方（build.ps1 默认不带 -Clean）达成。
if ($Clean) {
    Get-ChildItem $outDir -Filter *.starc -Recurse -ErrorAction SilentlyContinue | Remove-Item -Force
    Get-ChildItem $outDir -Filter *.tbp -Recurse -ErrorAction SilentlyContinue | Remove-Item -Force
    Get-ChildItem $outDir -Filter manifest.json -Recurse -ErrorAction SilentlyContinue | Remove-Item -Force
    Write-Host "[samples] cleaned $outDir" -ForegroundColor Green
}

$null = New-Item $outDir -ItemType Directory -Force

# -- 收集入口 --------------------------------------------------------
# action/ 下每个含 main.star 的目录 = 一个 .tbp；cli/ 是目录工程（walkProject 单包）。
$entries = @(Get-ChildItem $actionRoot -Filter "main.star" -Recurse -File | Sort-Object FullName)
if (-not $entries) {
    Write-Host "[samples] no main.star found under $actionRoot" -ForegroundColor Red
    exit 1
}
Write-Host "[samples] compiling $($entries.Count) action(s) -> $outDir" -ForegroundColor Cyan

$sw = [System.Diagnostics.Stopwatch]::StartNew()
Ensure-CompileStar
Push-Location $repoRoot
try {
    foreach ($entry in $entries) {
        $entryDir = Split-Path -Parent $entry.FullName
        $name     = Split-Path -Leaf $entryDir   # 产物基名 = 入口目录名

        if ($name -eq "cli") {
            # 目录工程：入口随容器打包，不独立分发 .starc；仅 --pack → out/cli/cli.tbp
            # （walkProject 自动收集 load 图内 9 域模块）
            $outSub = Join-Path $outDir $name
            $null = New-Item $outSub -ItemType Directory -Force
            $tbp = Join-Path $outSub "cli.tbp"
            & $compileStar --pack -i $entry.FullName -o $tbp --stdlib-root starlark @packArgs
            if ($LASTEXITCODE -ne 0) {
                Write-Host "[FAIL] pack cli (目录工程)" -ForegroundColor Red
                exit $LASTEXITCODE
            }
            Write-Host "  -> cli/cli.tbp (目录工程)" -ForegroundColor DarkGray
        } else {
            # 统一镜像规则：落 out/<父目录相对 action>，基名 = 入口目录名
            #   根层单交付：action/software_list → out/software_list.{starc,tbp}
            #   目录工程：action/cli → out/cli/cli.tbp
            $parentDir = Split-Path -Parent $entryDir
            $relParent = $parentDir.Substring($actionRoot.Length).TrimStart('\', '/')
            $outSub = Join-Path $outDir $relParent
            $null = New-Item $outSub -ItemType Directory -Force
            $starc = Join-Path $outSub "$name.starc"
            $tbp   = Join-Path $outSub "$name.tbp"

            & $compileStar -i $entry.FullName -o $starc
            if ($LASTEXITCODE -ne 0) {
                Write-Host "[FAIL] compile $($entry.FullName)" -ForegroundColor Red
                exit $LASTEXITCODE
            }
            & $compileStar --pack -i $entry.FullName -o $tbp --stdlib-root starlark @packArgs
            if ($LASTEXITCODE -ne 0) {
                Write-Host "[FAIL] pack $($entry.FullName)" -ForegroundColor Red
                exit $LASTEXITCODE
            }
            Write-Host "  -> $relParent/$name.{starc,tbp}" -ForegroundColor DarkGray
        }
    }
} finally {
    Pop-Location
}
$sw.Stop()

# -- Manifest-----------------------------------------------------
# 列出每个 .tbp 的来源 action + 能力角色（package.ps1 打包时收录为包内 manifest.json）。
# 反推规则：out/<rel>/<name>.tbp ← action/<rel>/<name>/main.star；cli 例外 ← action/cli/main.star。
# role/needs 从明文 .tbp 封套（TBP2 + JSON）读回——能力 profile 单一事实来源是 Bundle
# （compile-star 打包时派生）；加密包（TBP2E）payload 不可读，role 留空（manifest 是唯一索引）。
$tbps = @(Get-ChildItem $outDir -Filter *.tbp -Recurse | Sort-Object FullName)
$manifestEntries = foreach ($t in $tbps) {
    $rel  = ($t.FullName.Substring($outDir.Length).TrimStart('\', '/')) -replace '\\', '/'   # 正斜杠：software_list.tbp / cli/cli.tbp
    $name = [System.IO.Path]::GetFileNameWithoutExtension($t.Name)
    if ($rel -like "cli/*") {
        $action = "action/cli/main.star"
    } else {
        $dir = Split-Path -Parent $rel
        if ($dir) { $action = "action/$dir/$name/main.star" } else { $action = "action/$name/main.star" }
    }
    # 读回能力 profile（明文封套才可读；加密/损坏 → 空）
    $role = ""; $needs = @()
    $bytes = [System.IO.File]::ReadAllBytes($t.FullName)
    $utf8  = [System.Text.Encoding]::UTF8.GetString($bytes)
    if ($utf8.StartsWith("TBP2") -and -not $utf8.StartsWith("TBP2E")) {
        try {
            $bundle = $utf8.Substring(4) | ConvertFrom-Json
            $role  = [string]$bundle.role
            # 过滤 null：JSON 无 needs 字段时 $bundle.needs 为 $null，@($null) 会含一个 null 元素
            $needs = @($bundle.needs | Where-Object { $_ -ne $null })
        } catch {
            $role = ""; $needs = @()   # 非 JSON / 损坏 → 未知角色
        }
    }
    [ordered]@{ action = $action; tbp = $rel; role = $role; needs = $needs }
}
$manifest = [ordered]@{
    generated = (Get-Date).ToString("o")
    encrypted = [bool]$EncryptKeyHex
    tbps      = @($manifestEntries)
}
$manifest | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $outDir "manifest.json") -Encoding UTF8

# -- 交付校验（validate at delivery）：能力角色断言 --------------
# cli 是唯一的 run 级交付物；其余复合行动（services/software_list/startup_items）
# 都是 engage 级。交付前校验不符即 fail，防误打包。
# 加密交付（TBP2E）载荷不可读 → manifest.role 留空，无法断言角色：跳过校验并告警。
if ($EncryptKeyHex) {
    Write-Host "[warn] 加密交付：.tbp 载荷不可读，跳过能力角色校验（manifest.role 留空）" -ForegroundColor Yellow
} else {
    $checked = 0
    foreach ($e in $manifestEntries) {
        if ($e.action -eq "action/cli/main.star") {
            $checked++
            if ($e.role -ne "run") {
                Write-Host "[FAIL] cli 能力角色应为 run，实际 '$($e.role)'" -ForegroundColor Red; exit 1
            }
        } elseif ($e.action -match '^action/(services|software_list|startup_items)/') {
            $checked++
            if ($e.role -ne "engage") {
                Write-Host "[FAIL] $($e.action) 能力角色应为 engage，实际 '$($e.role)'" -ForegroundColor Red; exit 1
            }
        }
    }
    if ($checked -lt 4) {
        Write-Host "[WARN] 能力角色校验覆盖 $checked 个 action（期望 >=4）；请检查 manifest 条目完整性" -ForegroundColor Yellow
    }
}

$starcCount = @(Get-ChildItem $outDir -Filter *.starc -Recurse -ErrorAction SilentlyContinue).Count
$tbpCount   = @(Get-ChildItem $outDir -Filter *.tbp -Recurse -ErrorAction SilentlyContinue).Count
Write-Host "[samples] done ($starcCount .starc, $tbpCount .tbp, manifest.json) in $([math]::Round($sw.Elapsed.TotalSeconds, 2))s" -ForegroundColor Green
