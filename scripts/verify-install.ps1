# Karkain install verifier (Windows / PowerShell 5.1+)
#
# Validates an installed karkain binary without rebuilding it. Used after
# scripts\install.ps1 and by scripts\verify-rc-journey.ps1.
#
# Usage:
#   .\scripts\verify-install.ps1 [-Prefix <install prefix>]
#
# Exit codes:
#   0  installed binary verified
#   1  binary missing or --version/--help contract failed
#   2  first-program smoke (check/build/run) failed
#   3  invalid arguments

param(
    [string]$Prefix = ""
)

$ErrorActionPreference = "Stop"

function Fail([int]$Code, [string]$Msg) {
    Write-Host "verify-install: $Msg" -ForegroundColor Red
    exit $Code
}

# Best-effort scratch-directory cleanup. See scripts\install.ps1 for why this
# is not `Remove-Item`: on some hosts Remove-Item cannot delete a DIRECTORY
# under %TEMP% (measured here: %TEMP% = C:\Windows\Temp, "Access is denied" on
# an empty directory), and a cleanup failure must not fail a verified install.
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

if ([string]::IsNullOrWhiteSpace($Prefix)) {
    $Prefix = Join-Path $env:LOCALAPPDATA "Karkain"
}
$Exe = Join-Path (Join-Path $Prefix "bin") "karkain.exe"

if (-not (Test-Path -LiteralPath $Exe)) {
    Fail 1 "no karkain binary at $Exe"
}

Write-Host "Verifying installed Karkain at $Exe" -ForegroundColor Cyan

# --- version identity ---
$verOut = (& $Exe --version 2>&1) -join "`n"
if ($LASTEXITCODE -ne 0) {
    Fail 1 "karkain --version failed (exit $LASTEXITCODE):`n$verOut"
}
if ($verOut -notmatch "Karkain Compiler v1\.2\.0" -or $verOut -notmatch "Stable Build") {
    Fail 1 "unexpected --version output: $verOut"
}
Write-Host "OK --version: $verOut" -ForegroundColor Green

# --- canonical public command (S1 temporary adapter) ---
$KarkExe = Join-Path (Join-Path $Prefix "bin") "kark.exe"
if (-not (Test-Path -LiteralPath $KarkExe)) {
    Fail 1 "no kark binary at $KarkExe"
}
$karkOut = (& $KarkExe --version 2>&1) -join "`n"
if ($LASTEXITCODE -ne 0 -or $karkOut -notmatch "Karkain Compiler v1\.2\.0") {
    Fail 1 "kark --version failed or reported the wrong identity: $karkOut"
}
Write-Host "OK kark --version: $karkOut" -ForegroundColor Green

# --- help contract ---
$helpOut = (& $Exe --help 2>&1) -join "`n"
if ($LASTEXITCODE -ne 0) {
    Fail 1 "karkain --help failed (exit $LASTEXITCODE)"
}
foreach ($cmd in @("run", "build", "check", "test", "prof", "explain", "target", "workspace", "init")) {
    if ($helpOut -notmatch "\b$cmd\b") {
        Fail 1 "--help does not mention required command: $cmd"
    }
}
Write-Host "OK --help command coverage" -ForegroundColor Green

# --- first-program smoke ---
$oldEngine = $env:KARKAIN_ENGINE
$env:KARKAIN_ENGINE = "go"
try {
    $scratch = Join-Path $env:TEMP ("karkain-verify-" + [guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $scratch -Force | Out-Null
    $hello = Join-Path $scratch "hello.kark"
    Set-Content -Path $hello -Value "func main() {`n    print(`"Hello, Karkain!`")`n}" -Encoding ASCII

    & $Exe check $hello 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Fail 2 "karkain check hello.kark failed (exit $LASTEXITCODE)"
    }
    & $Exe build $hello 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Fail 2 "karkain build hello.kark failed (exit $LASTEXITCODE)"
    }
    $runOut = (& $Exe run $hello 2>&1) -join "`n"
    if ($LASTEXITCODE -ne 0) {
        Fail 2 "karkain run hello.kark failed (exit $LASTEXITCODE):`n$runOut"
    }
    if ($runOut -notmatch "Hello, Karkain!") {
        Fail 2 "unexpected run output: $runOut"
    }
    Write-Host "OK check + build + run hello.kark" -ForegroundColor Green
    Remove-ScratchDir $scratch
}
finally {
    $env:KARKAIN_ENGINE = $oldEngine
}

Write-Host "Install verified: PASS" -ForegroundColor Green
exit 0