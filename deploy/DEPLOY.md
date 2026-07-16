# 面包店管理系统 — 部署文档

> 本文档说明如何把「侯倩面包店管理系统」打包成可分发到 Windows 的程序，并完成启动与开机自启配置。
> 适用对象：需要把系统部署到门店 Windows 电脑的运维/实施人员。

---

## 1. 架构与运行方式

本系统是前后端一体部署：

- **后端**：Go (Gin) 编译为单个二进制 `bakery-server.exe`，提供 `/api` 接口与 SQLite 文件数据库。
- **前端**：React 构建产物 `web/dist`，由后端在**同一端口（默认 8080）**直接托管（SPA 静态资源）。
- **数据库**：单文件 `bakery.db`（SQLite），零依赖、便于备份与迁移。

因此部署后**只需运行一个 `bakery-server.exe`**，浏览器访问 `http://localhost:8080` 即可使用，无需额外 Nginx / Node。

```
浏览器 ──http://localhost:8080──▶ bakery-server.exe
                                     ├─ /api/*    → Gin 接口 + SQLite
                                     └─ /*        → web/dist 前端页面（SPA 回退）
```

---

## 2. 打包后的目录结构

运行 `deploy/build.sh`（或 Windows 下 `deploy/build.bat`）后，生成 `dist-win/`：

```
dist-win/
├─ bakery-server.exe     # 后端服务（同时托管前端）
├─ web/
│   └─ dist/             # 前端静态资源（由构建脚本拷贝）
├─ windows/              # Windows 启动 / 自启脚本
│   ├─ start.bat                  # 手动启动
│   ├─ install-autostart.bat      # 设为开机自启（任务计划程序，管理员）
│   ├─ uninstall-autostart.bat    # 移除开机自启
│   ├─ enable-login-autostart.bat # 设为「登录时启动」（注册表，无需管理员）
│   └─ disable-login-autostart.bat# 移除登录启动
└─ .env.example          # 配置样例
```

> 首次运行会在 `dist-win/` 下自动创建 `bakery.db` 与默认管理员账号。

---

## 3. 环境要求

| 场景 | 要求 |
|------|------|
| 构建机器（开发机） | Go 1.22+ 、Node.js 18+ 、npm 9+ |
| 运行机器（门店 Windows） | Windows 10/11 64 位；无需安装 Go/Node；建议放到非系统盘如 `C:\Bakery` 或 `D:\Bakery` |

> 注意：不要放到 `C:\Program Files\` 等受保护目录，否则 SQLite 写库会因权限失败。建议用普通目录（如 `C:\Bakery`）。

---

## 4. 从源码构建

### 方式 A：在 macOS / Linux 交叉编译（生成 Windows 包）

```bash
bash deploy/build.sh
```

脚本会依次：构建前端 → 交叉编译 windows/amd64 后端 → 拷贝 `web/dist` → 拷贝脚本与 `.env.example` 到 `dist-win/`。

### 方式 B：在 Windows 本机构建

```bat
deploy\build.bat
```

（内部调用 `deploy/build.ps1`，要求本机已安装 Go 与 Node.js）

构建产物均在 `dist-win/`。

---

## 5. 部署到 Windows

1. **拷贝目录**：把 `dist-win/` 整个目录复制到目标机，例如 `C:\Bakery`。
2. **配置环境变量（可选但推荐）**：
   复制 `C:\Bakery\.env.example` 为 `C:\Bakery\.env`，至少修改：
   ```ini
   JWT_SECRET=请改成一段随机长字符串
   APP_PORT=8080
   SQLITE_PATH=bakery.db
   APP_MODE=release
   ```
   > 不创建 `.env` 也能运行（使用内置默认值），但**生产务必改 `JWT_SECRET`**，否则有安全风险。
3. **放行防火墙**（若需局域网其他电脑访问）：
   在「Windows Defender 防火墙 → 高级设置」中，允许 `bakery-server.exe` 的入站 TCP 8080 端口。
   若仅本机访问则无需配置。

---

## 6. 启动与开机自启

### 6.1 手动启动（调试 / 临时）

双击 `C:\Bakery\windows\start.bat`：
- 前台运行，日志直接打印在窗口；
- 关闭窗口即停止服务。

适合初次验证或排错。

### 6.2 开机自启（系统启动即运行，无需登录）⭐ 推荐门店使用

以**管理员身份**运行 `C:\Bakery\windows\install-autostart.bat`：

- 通过「任务计划程序」创建名为 `BakeryServer` 的任务；
- 触发器：`ONSTART`（系统启动）；
- 运行身份：`SYSTEM`，最高权限；
- 重启电脑后自动在后台运行，**即便无人登录也会启动**。

管理 / 排错：
- 查看状态：`任务计划程序 → 任务 → BakeryServer`；
- 停止任务：在任务计划程序里「结束」或禁用；
- 移除自启：运行 `uninstall-autostart.bat`。

> 原理：任务动作指向 `start.bat`，该脚本先 `cd` 到安装目录再启动 exe，保证相对路径（`web/dist`、`bakery.db`）正确解析。

### 6.3 登录时自启（备选，无需管理员）

若没有管理员权限，可运行 `enable-login-autostart.bat`：
- 向注册表 `HKCU\...\Run` 写入启动项；
- **需要该用户登录后**才会启动（关机/注销后不运行）。

移除：运行 `disable-login-autostart.bat`。

| 方式 | 需要管理员 | 无人登录也运行 | 适用 |
|------|-----------|----------------|------|
| 开机自启（任务计划程序） | 是 | ✅ | 门店常开服务器 |
| 登录自启（注册表 Run） | 否 | ❌ | 个人办公机 |

---

## 7. 访问与验证

1. 启动后，浏览器打开 `http://localhost:8080`。
2. 默认管理员账号：`admin` / `admin123`。
3. 首次登录后**立即修改管理员密码**（系统设置 / 用户）。
4. 验证接口健康：`curl http://localhost:8080/health` 应返回 `{"status":"ok"}`。
5. 验证前端托管：直接访问 `http://localhost:8080/settings` 等子路由并刷新，应正常加载（SPA 回退生效）。

---

## 8. 更新与维护

- **更新程序**：停止服务 → 用新 `dist-win/` 覆盖 `bakery-server.exe` 与 `web/dist/` → 重启。
  > 保留 `bakery.db` 与 `.env`，不要覆盖，否则数据/配置丢失。
- **备份数据**：定期复制 `bakery.db` 文件即可（SQLite 单文件，停止写入时复制最安全）。
- **日志**：手动启动时日志在控制台窗口；开机自启任务运行时，可在任务计划程序的「历史记录 / 输出」查看，或自行将输出重定向到文件（见 FAQ）。

---

## 9. 常见问题（FAQ）

**Q1：启动后浏览器打不开？**
- 确认 `bakery-server.exe` 正在运行；
- 确认端口未被占用（`netstat -ano | findstr 8080`）；
- 若改了 `APP_PORT`，访问对应端口。

**Q2：提示数据库无权限 / 无法写库？**
- 安装目录在 `C:\Program Files\` 等受保护路径 → 移到 `C:\Bakery` 等普通目录；
- 确认 `SQLITE_PATH` 指向的目录有写入权限。

**Q3：前端页面空白 / 资源 404？**
- 确认 `web/dist/` 目录与 `bakery-server.exe` 同级（打包脚本已自动拷贝）；
- 确认 `WEB_ROOT` 未被错误覆盖（默认 `web/dist`）。

**Q4：想把运行日志写文件？**
- 修改 `start.bat` 末行为：`bakery-server.exe >> bakery.log 2>&1`，日志将写入 `bakery.log`。

**Q5：局域网其他电脑无法访问？**
- 默认 `APP_HOST=0.0.0.0` 已监听所有网卡；检查 Windows 防火墙是否放行 8080。

---

## 10. 安全提示

- **改默认密码**：上线前修改 `admin` 密码，或删除后重建管理员。
- **改 JWT_SECRET**：生产环境务必设置随机长字符串（见 `.env`）。
- **不要公网暴露**：门店内网使用即可；如需远程访问，请走 VPN / 反向代理并加 HTTPS。
- **定期备份 `bakery.db`**：这是唯一的数据源。

---

## 附：关键环境变量一览

| 变量 | 默认 | 说明 |
|------|------|------|
| `APP_HOST` | `0.0.0.0` | 监听地址 |
| `APP_PORT` | `8080` | 监听端口（前端与 API 同源） |
| `APP_MODE` | `debug` | 生产改为 `release` |
| `SQLITE_PATH` | `bakery.db` | SQLite 数据库文件路径（相对安装目录） |
| `JWT_SECRET` | `change-me-in-production` | JWT 签名密钥（生产必改） |
| `JWT_EXPIRE_HOURS` | `72` | Token 有效期（小时） |
| `WEB_ROOT` | `web/dist` | 前端静态资源目录；为空则不托管前端 |
