# Shiori Server Startup Script for Windows PowerShell
# This script builds and starts Shiori server on a clean system

param(
    [int]$Port = $env:SHIORI_PORT ?? 8080,
    [switch]$Memory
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

# Check if user wants in-memory database (fully portable)
if ($Memory -or $env:SHIORI_MEMORY -eq "true") {
    Write-Host "🌐 Starting Shiori server in PORTABLE mode with in-memory database on port $Port..." -ForegroundColor Green
    Write-Host "⚠️  WARNING: All data will be lost when server stops!" -ForegroundColor Red
    Write-Host "🔗 Web interface will be available at: http://localhost:$Port" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Press Ctrl+C to stop the server" -ForegroundColor Yellow
    Write-Host ""

    # Start with in-memory database (fully portable)
    try {
        .\shiori.exe server -p $Port --database-url "sqlite://file::memory:?cache=shared"
    } catch {
        Write-Host "❌ Failed to start server: $_" -ForegroundColor Red
        Read-Host "Press Enter to exit"
        exit 1
    }
} else {
    Write-Host "🌐 Starting Shiori server in PORTABLE mode on port $Port..." -ForegroundColor Green
    Write-Host "📁 Data will be stored in: $(Get-Location)\shiori-data\" -ForegroundColor Cyan
    Write-Host "🔗 Web interface will be available at: http://localhost:$Port" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "💡 Tip: Use '-Memory' parameter for fully portable in-memory mode" -ForegroundColor Yellow
    Write-Host "Press Ctrl+C to stop the server" -ForegroundColor Yellow
    Write-Host ""

    # Start in portable mode (data stored alongside executable)
    try {
        .\shiori.exe server -p $Port --portable
    } catch {
        Write-Host "❌ Failed to start server: $_" -ForegroundColor Red
        Read-Host "Press Enter to exit"
        exit 1
    }
}
