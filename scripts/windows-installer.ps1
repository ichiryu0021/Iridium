# Builds Iridium's Windows setup from an already-built iridium.exe:
#
#   powershell -ExecutionPolicy Bypass -File scripts\windows-installer.ps1 -Exe dist\iridium-app-windows-amd64.exe -Version v0.3.1 -Arch amd64
#
# Build dependency only: Inno Setup 6.7+ (ISCC.exe). Pass -Iscc or set ISCC when it is not in the
# default per-user location. The installed program remains the single Iridium binary.
param(
    [Parameter(Mandatory = $true)][string]$Exe,
    [Parameter(Mandatory = $true)][string]$Version,
    [ValidateSet('amd64', 'arm64')][string]$Arch = 'amd64',
    [string]$OutputDir = 'dist',
    [string]$Iscc = $env:ISCC
)

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$script = Join-Path $root 'packaging\windows\iridium.iss'
$exeAbs = [IO.Path]::GetFullPath((Join-Path $root $Exe))
$outAbs = [IO.Path]::GetFullPath((Join-Path $root $OutputDir))
if (-not (Test-Path -LiteralPath $exeAbs -PathType Leaf)) {
    throw "iridium.exe not found: $exeAbs"
}

if (-not $Iscc) {
    $candidates = @(
        (Join-Path $env:LOCALAPPDATA 'Programs\Inno Setup 6\ISCC.exe'),
        (Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'),
        (Join-Path $env:ProgramFiles 'Inno Setup 6\ISCC.exe')
    )
    $Iscc = $candidates | Where-Object { $_ -and (Test-Path -LiteralPath $_ -PathType Leaf) } | Select-Object -First 1
}
if (-not $Iscc -or -not (Test-Path -LiteralPath $Iscc -PathType Leaf)) {
    throw 'Inno Setup 6 was not found. Install it (winget install --id JRSoftware.InnoSetup -e) or pass -Iscc.'
}

New-Item -ItemType Directory -Force -Path $outAbs | Out-Null
& $Iscc "/DAppExe=$exeAbs" "/DAppVersion=$Version" "/DAppArch=$Arch" "/O$outAbs" $script
if ($LASTEXITCODE -ne 0) {
    throw "Inno Setup compiler failed with exit code $LASTEXITCODE"
}

$setup = Join-Path $outAbs "Iridium-Setup-$Version-$Arch.exe"
if (-not (Test-Path -LiteralPath $setup -PathType Leaf)) {
    throw "Setup output missing: $setup"
}
Write-Host "Built $setup"
