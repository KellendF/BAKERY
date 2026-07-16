#!/usr/bin/env bash
# 交叉编译打包 Windows 版本：前端构建 + 后端 windows/amd64 二进制 + 部署脚本。
# 适用：在 macOS / Linux 开发机上生成可分发到 Windows 的 dist-win 目录。
# 用法：bash deploy/build.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/dist-win"
WEB_OUT="$OUT/web/dist"

echo "==> [1/4] 构建前端 (web/dist)"
cd "$ROOT/web"
npm ci
npm run build

echo "==> [2/4] 交叉编译后端 (windows/amd64)"
cd "$ROOT"
mkdir -p "$OUT"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "$OUT/bakery-server.exe" ./cmd/server

echo "==> [3/4] 拷贝前端静态资源"
mkdir -p "$WEB_OUT"
cp -r "$ROOT/web/dist/." "$WEB_OUT/"

echo "==> [4/4] 拷贝部署脚本与示例配置"
mkdir -p "$OUT/windows"
cp "$ROOT/deploy/windows/"* "$OUT/windows/" 2>/dev/null || true
cp "$ROOT/.env.example" "$OUT/.env.example"

echo ""
echo "✅ 打包完成: $OUT"
echo "   目录结构:"
echo "   dist-win/"
echo "   ├─ bakery-server.exe   # 后端服务（同时托管前端页面）"
echo "   ├─ web/dist/            # 前端静态资源"
echo "   ├─ windows/             # Windows 启动 / 自启脚本"
echo "   └─ .env.example        # 配置样例（复制为 .env 后修改）"
echo ""
echo "   部署步骤："
echo "   1) 把 dist-win 整个目录拷到 Windows 目标机（建议 C:\\Bakery）"
echo "   2) 复制 .env.example 为 .env，修改 JWT_SECRET（生产必改）"
echo "   3) 双击 windows/start.bat 启动，或运行 windows/install-autostart.bat 设为开机自启"
echo "   4) 浏览器访问 http://localhost:8080"
