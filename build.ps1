# Build script untuk ArduLite CLI dan Installer
param(
    [ValidateSet("all", "cli", "installer")]
    [string]$Target = "all"
)

$ErrorActionPreference = "Stop"

# Colors
$Green = [System.ConsoleColor]::Green
$Yellow = [System.ConsoleColor]::Yellow
$Red = [System.ConsoleColor]::Red

function Write-Success($message) {
    Write-Host "[✓] $message" -ForegroundColor $Green
}

function Write-Info($message) {
    Write-Host "[*] $message" -ForegroundColor $Yellow
}

function Write-Error-Custom($message) {
    Write-Host "[✗] $message" -ForegroundColor $Red
}

# Build CLI (ardulite)
function Build-CLI {
    Write-Info "Building ArduLite CLI..."
    
    $cliOutput = "$(Get-Location)\main.exe"
    
    # Build for Windows
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    
    go build -o $cliOutput -ldflags "-s -w" .
    
    if ($LASTEXITCODE -eq 0) {
        Write-Success "CLI built successfully: $cliOutput"
        $size = Get-Item $cliOutput | Select-Object -ExpandProperty Length
        Write-Host "  Size: $([math]::Round($size/1MB, 2)) MB"
    } else {
        Write-Error-Custom "Failed to build CLI"
        exit 1
    }
}

# Build Installer
function Build-Installer {
    Write-Info "Building ArduLite Installer..."
    
    # Make sure CLI is built first
    if (-not (Test-Path ".\main.exe")) {
        Write-Info "CLI not found, building it first..."
        Build-CLI
    }
    
    # Copy CLI binary to installer folder
    Write-Info "Copying CLI binary to installer folder..."
    Copy-Item ".\main.exe" ".\installer\lite.exe" -Force
    Write-Success "CLI binary copied to installer"
    
    Push-Location installer
    
    $installerOutput = "$(Get-Location)\ArduLite-CLI-Installer.exe"
    
    # Build installer with embedded binary
    Write-Info "Compiling installer executable..."
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    
    go build -o $installerOutput -ldflags "-s -w" .
    
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Installer built successfully: $installerOutput"
        $size = Get-Item $installerOutput | Select-Object -ExpandProperty Length
        Write-Host "  Size: $([math]::Round($size/1MB, 2)) MB"
    } else {
        Write-Error-Custom "Failed to build installer"
        Pop-Location
        exit 1
    }
    
    # Clean up embedded binary from installer folder
    Write-Info "Cleaning up temporary files..."
    Remove-Item "lite.exe" -Force
    
    Pop-Location
}

# Main build logic
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  ArduLite Build Script" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

switch ($Target) {
    "cli" {
        Build-CLI
    }
    "installer" {
        Build-Installer
    }
    "all" {
        Build-CLI
        Write-Host ""
        Build-Installer
    }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host "  Build Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
Write-Host ""

if ($Target -eq "all" -or $Target -eq "installer") {
    Write-Host "Next steps:" -ForegroundColor Green
    Write-Host "1. Run installer\ArduLite-CLI-Installer.exe as Administrator"
    Write-Host "2. Or distribute it to users" -ForegroundColor Green
    Write-Host ""
}
