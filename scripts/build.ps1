param(
    [switch]$Test,
    [switch]$Clean,
    [switch]$Release,
    [string]$Output = "toolbox-run.exe",
    [switch]$Engage,
    [switch]$XP,
    [switch]$EncryptKeyHex,
    [string]$Version = "0.1.0"
)

$ErrorActionPreference = "Stop"

# 确保 Module 模式（项目有 go.mod，依赖在 mod cache 不在 GOPATH src）
$env:GO111MODULE = "on"

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

# -- Version metadata (injected via -ldflags) --------------------------
$BuildTime = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$Commit = "unknown"
if (Test-Path (Join-Path $root ".git")) {
    $c = git rev-parse --short HEAD 2>$null
    if ($LASTEXITCODE -eq 0 -and $c) { $Commit = $c.Trim() }
}
$Ldflags = "-s -w -X github.com/kitsch-9527/winir-toolbox/internal/engine.Version=$Version -X github.com/kitsch-9527/winir-toolbox/internal/engine.BuildTime=$BuildTime -X github.com/kitsch-9527/winir-toolbox/internal/engine.Commit=$Commit"

# -- nt51 sdk 路径：$env:NT51_GO 优先；否则用仓库内 third_party\nt51\go ----
$KnownNt51Root = Join-Path $root "third_party\nt51\go"

# -- Build output directory ---------------------------------------------
$buildDir = Join-Path $root "build"
$null = New-Item $buildDir -ItemType Directory -Force

# -- Helper: 定位 nt51（XP 兼容）工具链 ---------------------------------
# 探测链：$env:NT51_GO（优先，可指向 go 根目录或 bin\go.exe）→ 已知 sdk 路径
# → PATH 上 `go version` 含 windows/386（nt51 fork 是 386 编译的 go1.20，
#   报告 "go1.20 windows/386"；官方 amd64 分发报 "windows/amd64"）。
# 返回 @{ Root; Exe }；找不到返回 $null。
function Get-Nt51Go {
    $candidates = New-Object System.Collections.ArrayList

    if ($env:NT51_GO) {
        $c = $env:NT51_GO
        if (Test-Path $c) {
            $item = Get-Item $c
            if ($item.PSIsContainer) {
                $null = $candidates.Add((Join-Path $c "bin\go.exe"))
            } else {
                $null = $candidates.Add($c)
            }
        }
    }

    # 已知 sdk 路径（本机默认；其他机器经 $env:NT51_GO 覆盖）
    $null = $candidates.Add((Join-Path $KnownNt51Root "bin\go.exe"))

    foreach ($goExe in $candidates) {
        if ($goExe -and (Test-Path $goExe)) {
            $r = Split-Path -Parent (Split-Path -Parent $goExe)
            return @{ Root = $r; Exe = $goExe }
        }
    }

    # 兜底：PATH 上 go version 含 386 标记（nt51 fork 报告 windows/386）
    $pathGo = (Get-Command go -ErrorAction SilentlyContinue).Source
    if ($pathGo) {
        $ver = & $pathGo version 2>$null
        if ($LASTEXITCODE -eq 0 -and $ver -match "windows/386") {
            $r = Split-Path -Parent (Split-Path -Parent $pathGo)
            return @{ Root = $r; Exe = $pathGo }
        }
    }
    return $null
}

# -- Helper: 确保 compile-star.exe 就绪（无 go run 热编译）---------------
# dev 模式 stdlib 编译需要；一次性构建到 build/compile-star.exe。
# 编译器的 Go 依赖图（cmd/compile-star + internal + go.mod/go.sum）变更时重编。
function Ensure-CompileStar {
    $compileStar = Join-Path $buildDir "compile-star.exe"
    $stale = -not (Test-Path $compileStar)
    if (-not $stale) {
        $exeTime = (Get-Item $compileStar).LastWriteTimeUtc
        foreach ($r in @((Join-Path $root "cmd\compile-star"), (Join-Path $root "internal"))) {
            if (-not (Test-Path $r)) { continue }
            $top = Get-ChildItem $r -Recurse -File | Sort-Object LastWriteTimeUtc -Descending | Select-Object -First 1
            if ($top -and $top.LastWriteTimeUtc -gt $exeTime) { $stale = $true; break }
        }
        if (-not $stale) {
            foreach ($f in @("go.mod", "go.sum")) {
                $p = Join-Path $root $f
                if ((Test-Path $p) -and (Get-Item $p).LastWriteTimeUtc -gt $exeTime) { $stale = $true; break }
            }
        }
    }
    if ($stale) {
        Write-Host "[build] building compile-star.exe (once)..." -ForegroundColor Cyan
        go build -ldflags="-s -w" -o $compileStar ./cmd/compile-star/
        if ($LASTEXITCODE -ne 0) {
            Write-Host "[FAIL] build compile-star" -ForegroundColor Red
            exit $LASTEXITCODE
        }
    }
}

# -- Helper: compile stdlib source → .starc next to the exe (dev mode) ---
# dev 模式（collect entry.star）需要 exe 旁 starlark/{lib,tools,official}/*.starc。

function Compile-Stdlib {
    $stdlibSrc = Join-Path $root "starlark"
    $stdlibOut = Join-Path $buildDir "starlark"
    if (-not (Test-Path $stdlibSrc)) {
        Write-Host "[warn] no starlark/ source at $stdlibSrc — skipping stdlib compile" -ForegroundColor Yellow
        return
    }
    Write-Host "[stdlib] compiling standard library -> $stdlibOut" -ForegroundColor Cyan
    # 清理过期产物：已删除/迁移模块的 .starc 一并清除（编译循环会重建目录）
    Remove-Item "$stdlibOut\lib" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item "$stdlibOut\tools" -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item "$stdlibOut\official" -Recurse -Force -ErrorAction SilentlyContinue
    Ensure-CompileStar
    $compileStar = Join-Path $buildDir "compile-star.exe"
    # lib/tools = full predeclared (--stdlib); official/@lib = restricted (pure star discipline)
    foreach ($sub in @("lib", "tools", "official")) {
        $srcDir = Join-Path $stdlibSrc $sub
        $outDir = Join-Path $stdlibOut $sub
        if (-not (Test-Path $srcDir)) { continue }
        $null = New-Item $outDir -ItemType Directory -Force
        $stdlibFlags = @("--stdlib")
        if ($sub -eq "official") { $stdlibFlags = @() }
        foreach ($f in Get-ChildItem $srcDir -Filter "*.star" -File) {
            $name = [System.IO.Path]::GetFileNameWithoutExtension($f.Name)
            $out = Join-Path $outDir "$name.starc"
            & $compileStar -i $f.FullName -o $out @stdlibFlags
            if ($LASTEXITCODE -ne 0) {
                Write-Host "[FAIL] stdlib compile $($f.Name)" -ForegroundColor Red
                exit $LASTEXITCODE
            }
        }
    }
    Write-Host "[stdlib] done ($((Get-ChildItem $stdlibOut -Recurse -Filter *.starc).Count) modules)" -ForegroundColor Green
}

# -- Helper: compile samples → out/ (.starc + .tbp) ---------------------
# 逻辑抽到 samples/scripts/compile.ps1（样本工具归样本）；
# 这里仅委托调用（-EncryptKeyHex 透传加密接线）。

function Compile-Samples {
    $samplesScript = Join-Path $root "samples\scripts\compile.ps1"
    if (-not (Test-Path $samplesScript)) {
        Write-Host "[warn] samples/scripts/compile.ps1 not found — skipping samples compile" -ForegroundColor Yellow
        return
    }
    Write-Host "[samples] compiling samples -> $root\samples\out" -ForegroundColor Cyan
    # hashtable 变量 splat（数组 splat 对 named switch 会错绑）
    $compileArgs = @{}
    if ($EncryptKeyHex) { $compileArgs["EncryptKeyHex"] = $true }
    & $samplesScript @compileArgs
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[FAIL] samples compile" -ForegroundColor Red
        exit $LASTEXITCODE
    }
}

# -- Clean ----------------------------------------------------------

if ($Clean) {
    if (Test-Path $buildDir) {
        Remove-Item $buildDir -Recurse -Force
        Write-Host "[clean] $buildDir" -ForegroundColor DarkGray
    }
}

# -- Test -----------------------------------------------------------

if ($Test) {
    Write-Host "[test] running tests..." -ForegroundColor Cyan
    go test ./... -count=1
    if ($LASTEXITCODE -ne 0) { Write-Host "[FAIL] tests failed" -ForegroundColor Red; exit $LASTEXITCODE }
    Write-Host "[PASS] all tests passed" -ForegroundColor Green
    return
}

# -- XP build (nt51 toolchain, 386, XP compatible) -----------------
# 分发唯一目标：nt51 386 单版；发布物去 -xp 后缀。
# 中间产物写 build/xp/（与 dev native 的 build/ 错开）；dev native 永不进发布包。

if ($XP) {
    $nt51 = Get-Nt51Go
    if (-not $nt51) {
        Write-Host "[FAIL] nt51 toolchain not found. Set `$env:NT51_GO` to the go root (or bin\go.exe), or install the known sdk path ($KnownNt51Root)" -ForegroundColor Red
        exit 1
    }
    $nt51Root = $nt51.Root
    $nt51Go   = $nt51.Exe

    $xpBuildDir = Join-Path $buildDir "xp"
    $null = New-Item $xpBuildDir -ItemType Directory -Force

    # Switch to nt51 toolchain, keep original PATH for safety
    $savedPath = $env:Path
    $env:Path = "$nt51Root\bin;$env:Path"
    $env:GOARCH = "386"
    $env:CGO_ENABLED = "0"

    # Ensure go.exe from nt51 is in PATH
    $activeGo = (Get-Command go -ErrorAction SilentlyContinue).Source
    if ($activeGo -ne $nt51Go) {
        Write-Host "[warn] active go is $activeGo, expected $nt51Go" -ForegroundColor Yellow
    }

    $env:GO111MODULE = "on"

    function Build-XpExe {
        param([string]$Target, [string]$Out)
        if ($Release) {
            Write-Host "[build] XP mode (nt51, 386, stripped): $Out" -ForegroundColor Cyan
            go build -ldflags="$Ldflags" -o "$Out" $Target
        } else {
            Write-Host "[build] XP mode (nt51, 386): $Out" -ForegroundColor Cyan
            go build -o "$Out" $Target
        }
        if ($LASTEXITCODE -ne 0) {
            Write-Host "[FAIL] XP build failed: $Target" -ForegroundColor Red
            exit $LASTEXITCODE
        }
    }

    Build-XpExe -Target "./cmd/toolbox-run/" -Out (Join-Path $xpBuildDir "toolbox-run.exe")

    if ($Engage) {
        Build-XpExe -Target "./cmd/toolbox-engage/" -Out (Join-Path $xpBuildDir "toolbox-engage.exe")
    }

    # Restore PATH
    $env:Path = $savedPath
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue

    $runSize = [math]::Round((Get-Item (Join-Path $xpBuildDir 'toolbox-run.exe')).Length / 1KB)
    Write-Host "[done] XP build ok (build\xp\toolbox-run.exe, $runSize KB)" -ForegroundColor Green

    # XP 分发走 .tbp（自包含容器，无需 exe 旁 stdlib）；dev 源码 collect 用 native build。
    return
}

# -- Build EXE (default, dev native amd64) ---------------------------
# dev 产物，永不进发布包。

$outExe = Join-Path $buildDir $Output
if ($Release) {
    Write-Host "[build] release mode (stripped)..."
    $env:GO111MODULE = "on"; go build -ldflags="$Ldflags" -o "$outExe" ./cmd/toolbox-run/
} else {
    Write-Host "[build] debug mode..."
    $env:GO111MODULE = "on"; go build -o "$outExe" ./cmd/toolbox-run/
}
if ($LASTEXITCODE -eq 0) { Write-Host "[done] $outExe ($((Get-Item $outExe).Length / 1KB) KB)" -ForegroundColor Green }
else { Write-Host "[FAIL] build failed" -ForegroundColor Red; exit $LASTEXITCODE }

# -- Build toolbox-engage.exe (采集引擎, standalone) ----------------
# engage 缺省 opt-in（与 package.ps1 一致）。

if ($Engage) {
    $outExe = Join-Path $buildDir "toolbox-engage.exe"
    if ($Release) {
        Write-Host "[build] toolbox-engage release mode (stripped)..."
        $env:GO111MODULE = "on"; go build -ldflags="$Ldflags" -o "$outExe" ./cmd/toolbox-engage/
    } else {
        Write-Host "[build] toolbox-engage debug mode..."
        $env:GO111MODULE = "on"; go build -o "$outExe" ./cmd/toolbox-engage/
    }
    if ($LASTEXITCODE -eq 0) { Write-Host "[done] $outExe ($((Get-Item $outExe).Length / 1KB) KB)" -ForegroundColor Green }
    else { Write-Host "[FAIL] toolbox-engage build failed" -ForegroundColor Red; exit $LASTEXITCODE }
}

# -- Compile standard library to .starc (dev mode, exe 旁) --------------
# 标准库磁盘产物 + samples 编译产物；compile-star 为预构建二进制（无 go run 热编译）。
Compile-Stdlib
Compile-Samples
