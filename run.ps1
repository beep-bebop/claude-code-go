# Claude Code Go - 启动脚本

Write-Host "╔════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║   Claude Code Go - DeepSeek Version   ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# 更新PATH
$env:Path = [System.Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path","User")

# 进入项目目录
cd c:\Users\Faye\WorkBuddy\20260331230254\claude-code-go

# 运行交互式程序
Write-Host "🚀 Starting Claude Code Go..." -ForegroundColor Green
Write-Host ""

try {
    go run interactive.go
}
catch {
    Write-Host "❌ Error: $_" -ForegroundColor Red
    Write-Host ""
    Write-Host "Troubleshooting:" -ForegroundColor Yellow
    Write-Host "1. Make sure Go is installed: go version" -ForegroundColor Yellow
    Write-Host "2. Check API key in: $env:USERPROFILE\.claude\auth.json" -ForegroundColor Yellow
    Write-Host "3. Run: go mod download" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Press any key to exit..." -ForegroundColor Gray
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
