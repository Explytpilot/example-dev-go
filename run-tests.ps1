# Shiori Test Runner Script for Windows PowerShell
# This script runs all tests on a clean system

Write-Host "🧪 Starting Shiori Test Suite..." -ForegroundColor Green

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

# Run static analysis
Write-Host "🔍 Running static analysis..." -ForegroundColor Blue
Write-Host "  - go vet..." -ForegroundColor Gray
go vet ./...
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Static analysis failed!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

Write-Host "  - go fmt check..." -ForegroundColor Gray
$fmtOutput = go fmt ./...
if ($fmtOutput) {
    Write-Host "❌ Code is not properly formatted. Run 'go fmt ./...' to fix." -ForegroundColor Red
    Write-Host $fmtOutput -ForegroundColor Yellow
    Read-Host "Press Enter to exit"
    exit 1
}

# Build check
Write-Host "🔨 Checking build..." -ForegroundColor Blue
$tempFile = Join-Path $env:TEMP "shiori-test.exe"
go build -o $tempFile main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build check failed!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}
Remove-Item $tempFile -ErrorAction SilentlyContinue

# Function to run tests with error handling
function Run-TestSuite {
    param(
        [string]$TestPath,
        [string]$Description,
        [string[]]$ExtraArgs = @()
    )
    
    Write-Host "  - $Description..." -ForegroundColor Gray
    $args = @("test", $TestPath, "-v") + $ExtraArgs
    & go @args
    if ($LASTEXITCODE -ne 0) {
        Write-Host "❌ $Description failed!" -ForegroundColor Red
        Read-Host "Press Enter to exit"
        exit 1
    }
}

# Run tests
Write-Host "🧪 Running tests..." -ForegroundColor Blue

Run-TestSuite "./internal/core" "Testing core functionality" @("-short")
Run-TestSuite "./internal/database" "Testing database (SQLite)"
Run-TestSuite "./internal/cmd" "Testing commands" @("-short")
Run-TestSuite "./internal/webserver" "Testing web server"
Run-TestSuite "./internal/config" "Testing configuration"
Run-TestSuite "./internal/model" "Testing models"
Run-TestSuite "./internal/domains" "Testing domains" @("-short")

Write-Host "  - Running remaining tests..." -ForegroundColor Gray
go test ./internal/... -short
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Some tests failed!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit 1
}

Write-Host ""
Write-Host "✅ All tests passed successfully!" -ForegroundColor Green
Write-Host "🎉 Shiori is ready for use!" -ForegroundColor Green

# Optional: Build final binary
Write-Host ""
$buildBinary = Read-Host "🔨 Build optimized binary? (y/N)"
if ($buildBinary -eq "y" -or $buildBinary -eq "Y") {
    Write-Host "🔨 Building optimized binary..." -ForegroundColor Blue
    $buildDate = Get-Date -Format "yyyyMMdd.HHmmss"
    $ldflags = "-s -w -X main.version=simplified -X main.date=$buildDate"
    
    go build -ldflags="$ldflags" -o shiori.exe main.go
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Binary built: shiori.exe" -ForegroundColor Green
        $size = (Get-Item "shiori.exe").Length
        $sizeFormatted = if ($size -gt 1MB) { "{0:N2} MB" -f ($size / 1MB) } else { "{0:N2} KB" -f ($size / 1KB) }
        Write-Host "📏 Size: $sizeFormatted" -ForegroundColor Cyan
    } else {
        Write-Host "❌ Build failed!" -ForegroundColor Red
    }
}

Read-Host "Press Enter to exit"