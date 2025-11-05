# Shiori Server Startup Script for Windows PowerShell
# This script builds and starts Shiori server on a clean system

param(
    [int]$Port = $env:SHIORI_PORT ?? 8080
)

Write-Host "🚀 Starting Shiori Server Setup..." -ForegroundColor Green

# Check if Go is installed
try {
    $goVersion = go version 2>$null
    if ($LASTEXITCODE -ne 0) {
        throw "Go not found"
    }
    $version = ($goVersion -split " ")[2] -replace "go", ""
    Write-Host "✅ Go version $version detected" -ForegroundColor Green
} catch {
    Write-Host "❌ Go is not installed. Please install Go 1.25+ first." -ForegroundColor Red
    Write-Host "   Visit: https://golang.org/dl/" -ForegroundColor Yellow
    Read-Host "Press Enter to exit"
    exit 1
}

# Clean up any existing builds
Write-Host "🧹 Cleaning up previous builds..." -ForegroundColor Blue
Remove-Item -Path "shiori.exe", "shiori-simplified.exe" -ErrorAction SilentlyContinue

# Download dependencies
Write-Host "📦 Downloading dependencies..." -ForegroundColor Blue
go mod download
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Failed to download dependencies!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

go mod tidy
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Failed to tidy modules!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

# Build the application
Write-Host "🔨 Building Shiori..." -ForegroundColor Blue
$buildDate = Get-Date -Format "yyyyMMdd.HHmmss"
$ldflags = "-s -w -X main.version=simplified -X main.date=$buildDate"

go build -ldflags="$ldflags" -o shiori.exe main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build failed!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

Write-Host "✅ Build successful!" -ForegroundColor Green

# Create data directory if it doesn't exist
if (!(Test-Path "data")) {
    New-Item -ItemType Directory -Path "data" | Out-Null
}

Write-Host "🌐 Starting Shiori server on port $Port..." -ForegroundColor Green
Write-Host "📁 Data will be stored in: $(Get-Location)\data\" -ForegroundColor Cyan
Write-Host "🔗 Web interface will be available at: http://localhost:$Port" -ForegroundColor Cyan
Write-Host ""
Write-Host "Press Ctrl+C to stop the server" -ForegroundColor Yellow
Write-Host ""

# Start the server
$env:SHIORI_STORAGE_DIR = "$(Get-Location)\data"
try {
    .\shiori.exe server -p $Port
} catch {
    Write-Host "❌ Failed to start server: $_" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}