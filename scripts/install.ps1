# CTXbank 1-Click Installer for Windows
# Usage: irm https://raw.githubusercontent.com/hamziCodes/CTXbank/main/scripts/install.ps1 | iex

$ErrorActionPreference = "Stop"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  CTXbank Fast Installer (Windows)" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# 1. Detect Architecture
$arch = "amd64"
if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $arch = "arm64"
}
Write-Host "[1/4] Detected architecture: $arch" -ForegroundColor Gray

# 2. Resolve the latest release (no API call, so no rate limit)
$repo = "hamziCodes/CTXbank"
$base = "https://github.com/$repo/releases/latest/download"
$assetName = "ctx-windows-$arch.zip"

# 3. Download, verify, extract
$installDir = Join-Path $HOME ".ctxbank\bin"
$tempDir = Join-Path $env:TEMP ("ctxbank-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tempDir -Force | Out-Null
New-Item -ItemType Directory -Path $installDir -Force | Out-Null
$tempZip = Join-Path $tempDir $assetName
$sums = Join-Path $tempDir "checksums.txt"

Write-Host "[2/4] Downloading $assetName..." -ForegroundColor Gray
Invoke-WebRequest -Uri "$base/$assetName" -OutFile $tempZip -UseBasicParsing
Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile $sums -UseBasicParsing

Write-Host "[3/4] Verifying SHA-256 checksum..." -ForegroundColor Gray
$line = Get-Content $sums | Where-Object { $_ -match "\s\*?$([regex]::Escape($assetName))$" } | Select-Object -First 1
if (-not $line) { throw "No checksum published for $assetName. Nothing was installed." }
$expected = ($line -split "\s+")[0]
$actual = (Get-FileHash -Algorithm SHA256 -Path $tempZip).Hash
if ($actual -ne $expected) { throw "Checksum mismatch for $assetName. Nothing was installed." }

Expand-Archive -Path $tempZip -DestinationPath $installDir -Force
Remove-Item $tempDir -Recurse -Force -ErrorAction SilentlyContinue

# 4. Add to User PATH
$userPath = [Environment]::GetEnvironmentVariable("Path", [EnvironmentVariableTarget]::User)
if ($userPath -notlike "*$installDir*") {
    Write-Host "[4/4] Adding $installDir to User PATH..." -ForegroundColor Gray
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", [EnvironmentVariableTarget]::User)
    $env:Path = "$env:Path;$installDir"
} else {
    Write-Host "[4/4] $installDir is already in User PATH." -ForegroundColor Gray
}

Write-Host "`n+-------------------------------------------------------------+" -ForegroundColor Green
Write-Host "|  CTXbank installed successfully!                            |" -ForegroundColor Green
Write-Host "+-------------------------------------------------------------+" -ForegroundColor Green
Write-Host "`nRun 'ctx --help' in a new terminal window to get started." -ForegroundColor White
Write-Host "Location: $installDir\ctx.exe`n" -ForegroundColor Gray
