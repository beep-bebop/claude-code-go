# Build and Setup Script for Claude Code Go (Windows)

param(
    [switch]$InstallGo,
    [switch]$Build,
    [switch]$Test,
    [switch]$Clean
)

$ErrorActionPreference = "Stop"

function Test-GoInstalled {
    try {
        $goVersion = go version 2>&1
        Write-Host "✓ Go is installed: $goVersion" -ForegroundColor Green
        return $true
    }
    catch {
        Write-Host "✗ Go is not installed" -ForegroundColor Red
        return $false
    }
}

function Install-Go {
    Write-Host "`n=== Installing Go ===" -ForegroundColor Cyan
    
    $goVersion = "1.21.6"
    $goInstaller = "go$goVersion.windows-amd64.msi"
    $downloadUrl = "https://go.dev/dl/$goInstaller"
    
    Write-Host "Downloading Go $goVersion..." -ForegroundColor Yellow
    $installerPath = "$env:TEMP\$goInstaller"
    
    try {
        Invoke-WebRequest -Uri $downloadUrl -OutFile $installerPath -UseBasicParsing
        Write-Host "✓ Downloaded Go installer" -ForegroundColor Green
    }
    catch {
        Write-Host "✗ Failed to download Go: $_" -ForegroundColor Red
        Write-Host "Please download manually from: https://go.dev/dl/" -ForegroundColor Yellow
        return $false
    }
    
    Write-Host "Installing Go..." -ForegroundColor Yellow
    try {
        Start-Process msiexec.exe -ArgumentList "/i `"$installerPath`" /quiet /norestart" -Wait -NoNewWindow
        Write-Host "✓ Go installed successfully" -ForegroundColor Green
    }
    catch {
        Write-Host "✗ Failed to install Go: $_" -ForegroundColor Red
        return $false
    }
    
    # Update PATH
    $goPath = "$env:ProgramFiles\Go\bin"
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($userPath -notlike "*$goPath*") {
        [Environment]::SetEnvironmentVariable("Path", "$userPath;$goPath", "User")
        $env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")
        Write-Host "✓ Added Go to PATH" -ForegroundColor Green
    }
    
    return $true
}

function Build-Project {
    Write-Host "`n=== Building Project ===" -ForegroundColor Cyan
    
    # Check if Go is installed
    if (-not (Test-GoInstalled)) {
        Write-Host "Please install Go first or run: .\setup.ps1 -InstallGo" -ForegroundColor Red
        return $false
    }
    
    # Download dependencies
    Write-Host "`nDownloading dependencies..." -ForegroundColor Yellow
    go mod download
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ Failed to download dependencies" -ForegroundColor Red
        return $false
    }
    Write-Host "✓ Dependencies downloaded" -ForegroundColor Green
    
    # Tidy dependencies
    Write-Host "`nTidying dependencies..." -ForegroundColor Yellow
    go mod tidy
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ Failed to tidy dependencies" -ForegroundColor Red
        return $false
    }
    Write-Host "✓ Dependencies tidied" -ForegroundColor Green
    
    # Create bin directory
    if (-not (Test-Path "bin")) {
        New-Item -ItemType Directory -Path "bin" | Out-Null
    }
    
    # Build binary
    Write-Host "`nBuilding binary..." -ForegroundColor Yellow
    $version = "1.0.0"
    $buildTime = Get-Date -Format "yyyy-MM-dd_HH:mm:ss"
    $gitCommit = git rev-parse --short HEAD 2>$null
    if (-not $gitCommit) { $gitCommit = "unknown" }
    
    $ldflags = "-X main.Version=$version -X main.GitCommit=$gitCommit -X 'main.BuildDate=$buildTime'"
    go build -ldflags $ldflags -o bin\claude.exe .\cmd\claude
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ Build failed" -ForegroundColor Red
        return $false
    }
    
    Write-Host "✓ Build successful: bin\claude.exe" -ForegroundColor Green
    return $true
}

function Test-Project {
    Write-Host "`n=== Running Tests ===" -ForegroundColor Cyan
    
    if (-not (Test-GoInstalled)) {
        return $false
    }
    
    Write-Host "Running tests..." -ForegroundColor Yellow
    go test -v -race ./...
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ Tests failed" -ForegroundColor Red
        return $false
    }
    
    Write-Host "✓ All tests passed" -ForegroundColor Green
    return $true
}

function Clean-Project {
    Write-Host "`n=== Cleaning Project ===" -ForegroundColor Cyan
    
    # Remove bin directory
    if (Test-Path "bin") {
        Remove-Item -Path "bin" -Recurse -Force
        Write-Host "✓ Removed bin directory" -ForegroundColor Green
    }
    
    # Remove coverage files
    if (Test-Path "coverage.out") {
        Remove-Item -Path "coverage.out" -Force
    }
    
    # Go clean
    go clean
    Write-Host "✓ Cleaned Go cache" -ForegroundColor Green
}

# Main execution
Write-Host @"
╔════════════════════════════════════════╗
║   Claude Code Go - Setup Script       ║
╚════════════════════════════════════════╝
"@ -ForegroundColor Cyan

if ($Clean) {
    Clean-Project
    exit 0
}

if ($InstallGo) {
    Install-Go
    exit 0
}

if ($Test) {
    Test-Project
    exit 0
}

# Default: build the project
if ($Build -or (-not ($InstallGo -or $Test -or $Clean))) {
    if (Build-Project) {
        Write-Host @"

╔════════════════════════════════════════╗
║          Build Successful!            ║
╚════════════════════════════════════════╝

Next steps:
1. Get your Claude API key from: https://console.anthropic.com/
2. Run: .\bin\claude.exe auth login
3. Start using: .\bin\claude.exe

For help: .\bin\claude.exe --help
"@ -ForegroundColor Green
    }
    else {
        Write-Host "`nBuild failed. Please check the error messages above." -ForegroundColor Red
        exit 1
    }
}
