# Go Installation Script for Windows

Write-Host "Installing Go 1.21..." -ForegroundColor Cyan

# Go download URL
$goVersion = "1.21.6"
$goInstaller = "go$goVersion.windows-amd64.msi"
$downloadUrl = "https://go.dev/dl/$goInstaller"

# Download Go installer
Write-Host "Downloading Go $goVersion..." -ForegroundColor Yellow
$installerPath = "$env:TEMP\$goInstaller"
Invoke-WebRequest -Uri $downloadUrl -OutFile $installerPath

# Install Go
Write-Host "Installing Go..." -ForegroundColor Yellow
Start-Process msiexec.exe -ArgumentList "/i `"$installerPath`" /quiet /norestart" -Wait

# Add Go to PATH
$goPath = "$env:ProgramFiles\Go\bin"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$goPath*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$goPath", "User")
    Write-Host "Added Go to PATH" -ForegroundColor Green
}

# Verify installation
Write-Host "`nVerifying installation..." -ForegroundColor Yellow
$env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")
& "$env:ProgramFiles\Go\bin\go.exe" version

Write-Host "`nGo installation complete!" -ForegroundColor Green
Write-Host "Please close and reopen your terminal to use Go." -ForegroundColor Cyan
Write-Host "Then run: go version" -ForegroundColor Cyan
