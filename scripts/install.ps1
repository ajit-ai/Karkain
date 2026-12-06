# Karkain installer (Windows / PowerShell 5.1+)
#
# Builds the karkain CLI from source and installs it into a prefix directory.
# Today Karkain ships as a source build: pre-built binaries are not published
# yet (see docs/source/development/release.rst).
#
# Exit codes:
#   0  success
#   1  missing prerequisites (Go or a C compiler)
#   2  toolchain build failure
#   3  install smoke-test failure
#   4  invalid arguments

param(
    [string]$Prefix = "",
    [switch]$SkipSmoke
)

$ErrorActionPreference = "Stop"

function Fail([int]$Code, [string]$Msg) {
    Write-Host "install: $Msg" -ForegroundColor Red
    exit $Code
}

# Best-effort scratch-directory cleanup.
#
# A cleanup failure must NEVER fail the install: the install's contract is
# "install + verify", which the smoke test below has already established.
#
# [IO.Directory]::Delete is used rather than Remove-Item because on some hosts
# Remove-Item cannot delete a DIRECTORY under %TEMP% -- measured on this
# Windows host, where %TEMP% = C:\Windows\Temp: `Remove-Item -Recurse -Force`
# fails with "Access is denied" on an EMPTY directory while
# [IO.Directory]::Delete and `cmd /c rmdir` both succeed, and the same call
# inside the install used to fail the whole script after a successful install.
# The retry covers a handle briefly held on a freshly-built artifact.
function Remove-ScratchDir([string]$Path) {
    if ([string]::IsNullOrWhiteSpace($Path)) { return }
    if (-not (Test-Path -LiteralPath $Path)) { return }
    for ($i = 0; $i -lt 5; $i++) {
        try {
            [System.IO.Directory]::Delete($Path, $true)
            return
        } catch {
            Start-Sleep -Milliseconds 400
        }
    }
    try { cmd /c rmdir /s /q "$Path" 2>&1 | Out-Null } catch { }
}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir

# ---- resolve install prefix ----
if ([string]::IsNullOrWhiteSpace($Prefix)) {
    $Prefix = Join-Path $env:LOCALAPPDATA "Karkain"
}
$BinDir = Join-Path $Prefix "bin"
$Exe = Join-Path $BinDir "karkain.exe"
# v1.3.0 GA Slice 1: `kark` is the canonical public command. S1 installs the
# same binary under both names; the native-toolchain migration is Slice 2.
$KarkExe = Join-Path $BinDir "kark.exe"

Write-Host "Karkain installer (source build)" -ForegroundColor Cyan
Write-Host "Project root: $ProjectRoot" -ForegroundColor Yellow
Write-Host "Install prefix: $Prefix" -ForegroundColor Yellow

# ---- verify prerequisites ----
$haveGo = $false
if (Get-Command go -ErrorAction SilentlyContinue) {
    $haveGo = $true
    Write-Host "Go: $(go version)" -ForegroundColor Green
} else {
    Write-Host "Go: not found (required to compile Karkain)" -ForegroundColor Red
}

$haveC = $false
if ($env:CC) {
    if (Get-Command $env:CC -ErrorAction SilentlyContinue) {
        $haveC = $true
        Write-Host "C compiler: $env:CC (CC)" -ForegroundColor Green
    }
} else {
    foreach ($c in @("gcc", "clang")) {
        if (Get-Command $c -ErrorAction SilentlyContinue) {
            $haveC = $true
            Write-Host "C compiler: $c" -ForegroundColor Green
            break
        }
    }
}
if (-not $haveC) {
    Write-Host "C compiler: none of gcc/clang found (required at runtime)" -ForegroundColor Red
}

if (-not $haveGo) {
    Fail 1 "A Go toolchain (Go 1.21+) is required to build Karkain from source."
}
if (-not $haveC) {
    Fail 1 "A C compiler (GCC or Clang) is required on PATH for check/build/run."
}

# ---- build ----
Write-Host "Building karkain.exe from source..." -ForegroundColor Cyan
New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
$buildOut = & go build -o $Exe ./cmd/karkain 2>&1
if ($LASTEXITCODE -ne 0) {
    Fail 2 "go build failed:`n$buildOut"
}
Write-Host "Built: $Exe" -ForegroundColor Green
Copy-Item -LiteralPath $Exe -Destination $KarkExe -Force
Write-Host "Built public command: $KarkExe (temporary adapter; S1)" -ForegroundColor Green

# ---- install standard library next to the binary ----
# Module resolution is independent of the caller's working directory: it uses
# KARKAIN_STDLIB when set, then ancestors of the entry file, then a stdlib/
# tree beside the executable. Installing that tree here makes external projects
# work without requiring an environment variable.
$SrcStdlib = Join-Path $ProjectRoot "stdlib"
$DstStdlib = Join-Path $BinDir "stdlib"
if (Test-Path -LiteralPath $SrcStdlib) {
    New-Item -ItemType Directory -Path $DstStdlib -Force | Out-Null
    Copy-Item -Path (Join-Path $SrcStdlib '*') -Destination $DstStdlib -Recurse -Force
    Write-Host "Installed standard library: $DstStdlib" -ForegroundColor Green
}

# ---- write version fingerprint ----
$repoVersion = Get-Content (Join-Path $ProjectRoot "VERSION") -ErrorAction SilentlyContinue
if (-not $repoVersion) { $repoVersion = "1.2.0" }
$fp = "Karkain Compiler $repoVersion`r`nBuild: from source (Go `$(go version))`r`nInstall date: $(Get-Date -Format 'yyyy-MM-dd')"
Set-Content -Path (Join-Path $Prefix "VERSION") -Value $fp -Encoding ASCII

# ---- verify --version ----
$verOut = & $Exe --version 2>&1
if ($LASTEXITCODE -ne 0) {
    Fail 3 "installed binary failed --version:`n$verOut"
}
if ($verOut -notmatch "Stable Build") {
    Fail 3 "installed binary does not identify a 1.2.0 Stable build: $verOut"
}
Write-Host "Version: $verOut" -ForegroundColor Green

# ---- smoke test: first program ----
if (-not $SkipSmoke) {
    $oldEngine = $env:KARKAIN_ENGINE
    $env:KARKAIN_ENGINE = "go"
    try {
        $scratch = Join-Path $env:TEMP ("karkain-install-" + [guid]::NewGuid().ToString("N"))
        New-Item -ItemType Directory -Path $scratch -Force | Out-Null
        $hello = Join-Path $scratch "hello.kark"
        Set-Content -Path $hello -Value "func main() {`n    print(`"Hello, Karkain!`")`n}" -Encoding ASCII

        & $Exe check $hello 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Fail 3 "smoke: karkain check hello.kark failed (exit $LASTEXITCODE)"
        }
        $runOut = & $Exe run $hello 2>&1
        if ($LASTEXITCODE -ne 0) {
            Fail 3 "smoke: karkain run hello.kark failed (exit $LASTEXITCODE):`n$runOut"
        }
        if ($runOut -notmatch "Hello, Karkain!") {
            Fail 3 "smoke: unexpected output from hello.kark: $runOut"
        }
        Write-Host "Smoke test: check + run hello.kark PASS" -ForegroundColor Green
        Remove-ScratchDir $scratch
    }
    finally {
        $env:KARKAIN_ENGINE = $oldEngine
    }
}

# ---- next steps ----
Write-Host ""
Write-Host "Install complete." -ForegroundColor Cyan
Write-Host "Add the bin directory to your PATH to use karkain from anywhere:" -ForegroundColor Yellow
Write-Host "  `$env:PATH += `";$BinDir`"" -ForegroundColor Yellow
exit 0