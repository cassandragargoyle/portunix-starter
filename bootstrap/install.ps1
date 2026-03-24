# Portunix Starter bootstrap script for Windows
# Usage: iwr -useb https://get.portunix.dev/install.ps1 | iex
$ErrorActionPreference = "Stop"

$Version = if ($env:PTX_STARTER_VERSION) { $env:PTX_STARTER_VERSION } else { "latest" }
$InstallDir = if ($env:PTX_STARTER_DIR) { $env:PTX_STARTER_DIR } else { "$env:LOCALAPPDATA\Portunix\bin" }
$BaseUrl = "https://get.portunix.dev/releases"

# Detect architecture
$Arch = if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
} else {
    Write-Error "32-bit systems are not supported"
    exit 1
}

$Binary = "ptx-starter-windows-${Arch}.exe"
$Url = "${BaseUrl}/${Version}/${Binary}"
$ChecksumUrl = "${Url}.sha256"

Write-Host "Portunix Starter installer"
Write-Host "Platform: windows $Arch"
Write-Host ""

# Create install directory
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

# Download binary
Write-Host "Downloading ptx-starter..."
$DestPath = Join-Path $InstallDir "ptx-starter.exe"
Invoke-WebRequest -Uri $Url -OutFile $DestPath -UseBasicParsing

# Download and verify checksum
$ChecksumFile = Join-Path $env:TEMP "ptx-starter.sha256"
Invoke-WebRequest -Uri $ChecksumUrl -OutFile $ChecksumFile -UseBasicParsing

$Expected = (Get-Content $ChecksumFile).Split(" ")[0]
$Actual = (Get-FileHash -Path $DestPath -Algorithm SHA256).Hash.ToLower()
Remove-Item $ChecksumFile -Force

if ($Expected -ne $Actual) {
    Remove-Item $DestPath -Force
    Write-Error "Checksum mismatch"
    exit 1
}

Write-Host "ptx-starter installed to $DestPath"
Write-Host ""
Write-Host "Running ptx-starter init..."
Write-Host ""

# Run starter
& $DestPath init @args
