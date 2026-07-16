# 在 Windows 本机构建打包：前端构建 + 后端二进制 + 部署脚本。
# 用法（仓库根目录执行）：powershell -ExecutionPolicy Bypass -File deploy/build.ps1
$ErrorActionPreference = "Stop"

$ROOT    = Resolve-Path (Join-Path $PSScriptRoot "..")
$OUT     = Join-Path $ROOT "dist-win"
$WEB_OUT = Join-Path $OUT "web/dist"

Write-Host "==> [1/4] 构建前端 (web/dist)"
Set-Location (Join-Path $ROOT "web")
npm ci
npm run build

Write-Host "==> [2/4] 构建后端 (windows/amd64)"
Set-Location $ROOT
New-Item -ItemType Directory -Force -Path $OUT | Out-Null
$env:CGO_ENABLED = "0"
$env:GOOS        = "windows"
$env:GOARCH      = "amd64"
go build -ldflags="-s -w" -o (Join-Path $OUT "bakery-server.exe") ./cmd/server

Write-Host "==> [3/4] 拷贝前端静态资源"
New-Item -ItemType Directory -Force -Path $WEB_OUT | Out-Null
Copy-Item (Join-Path $ROOT "web/dist/*") $WEB_OUT -Recurse -Force

Write-Host "==> [4/4] 拷贝部署脚本与示例配置"
New-Item -ItemType Directory -Force -Path (Join-Path $OUT "windows") | Out-Null
Copy-Item (Join-Path $ROOT "deploy/windows/*") (Join-Path $OUT "windows") -Force
Copy-Item (Join-Path $ROOT ".env.example") $OUT -Force

Write-Host ""
Write-Host "✅ 打包完成: $OUT"
