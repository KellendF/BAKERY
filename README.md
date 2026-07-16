# 小石面包店管理系统

面包店经营管理系统：生产计划、库存管理、配方管理、POS 数据导入。
本仓库同时是团队的**工程基线**——所有代码都遵循统一的分层架构与编码规范，新人照着写即可保持一致质量。

> 角色说明：本项目由资深开发工程师（高级开发工程师）搭建基线并做代码质量把控。团队在基线之上迭代功能。

---

## 一、技术栈

| 层 | 技术 | 说明 |
|----|------|------|
| 后端 | Go 1.22 + Gin | HTTP 框架 |
| ORM | GORM | 数据库访问 |
| 数据库 | SQLite 3（文件数据库，默认 `bakery.db`） | 单文件、零依赖、纯 Go 驱动，便于打包进 Windows 安装包 |
| 鉴权 | JWT (HS256) + bcrypt | 无状态登录，密码哈希存储 |
| 前端 | React 18 + TypeScript + Vite | SPA |
| UI | Ant Design 5 | 中后台组件库 |
| 导入 | CSV（`encoding/csv`）+ Excel（`excelize`） | 支持双格式 |

---

## 二、目录结构

```
bakery/
├── cmd/server/main.go        # 程序入口：加载配置、连库、AutoMigrate、种子账号、启动
├── internal/
│   ├── config/               # 配置加载（环境变量，12-factor）
│   ├── database/             # 数据库连接 + AutoMigrate
│   ├── middleware/           # 鉴权(JWT)、CORS
│   ├── models/               # GORM 模型 = 数据库单一事实来源
│   ├── dto/                  # 服务层与前端之间的数据契约
│   ├── repository/           # 数据访问层（只做 CRUD/查询，不含业务规则）
│   ├── service/              # 业务逻辑层（事务、算法、成本核算都在这）
│   └── handler/              # HTTP 层（收参、鉴权上下文、调 service、统一响应）
│   └── router/               # 组合根：依赖装配 + 路由注册
├── pkg/
│   ├── response/             # 统一 API 返回结构
│   └── jwt/                  # JWT 签发/校验
├── web/                      # 前端 React 工程
└── migrations/init.sql       # 生产用 SQL 建表脚本
```

---

## 三、分层架构与职责（团队必须遵循）

```
请求 → handler(收参/鉴权) → service(业务规则) → repository(数据访问) → DB
                                   ↑
                           统一响应 / 统一错误码
```

**铁律：**
1. **handler 不写业务**：只做参数绑定、取当前用户、调用 service、返回 `response.OK/Fail`。
2. **service 不碰 HTTP**：不 import gin，只处理业务；跨表一致性用 `db.Transaction`。
3. **repository 不含规则**：只做 CRUD 与查询，便于替换与单测。
4. **model 是数据库契约**：字段改动先改 model，再让 AutoMigrate 或 SQL 迁移跟上。
5. **事务边界在 service**：库存出入库等一致性操作，必须在 service 内用事务包裹。

---

## 四、编码规范（团队约定）

- **统一响应**：所有接口返回 `{ code, message, data }`，`code==0` 为成功；业务错误用 `response.Fail(c, code, err)`。
- **错误码与 HTTP 解耦**：`CodeBadRequest=40000` 等，便于前端精细化提示。
- **配置走环境变量**：禁止把密码/密钥写进代码；本地用 `.env`（已给 `.env.example`）。
- **软删除**：所有表继承 `BaseModel`，`DeletedAt` 默认过滤，误删可恢复。
- **分页**：列表统一 `page`/`pageSize`，由 `repository.Paginate` scope 处理。
- **命名**：Go 用驼峰；前端 TS 接口字段保持与后端 JSON 一致（小驼峰）。
- **不要忽略错误**：`err != nil` 必须处理或显式返回，禁止 `_ = xxx()` 吞错（除非刻意）。

---

## 五、如何运行

### 后端
```bash
# 1. 配置（可选；不配则默认使用当前目录下的 bakery.db）
cp .env.example .env
# 编辑 .env 指定 SQLITE_PATH（.db 文件路径）与 JWT_SECRET

# 2. 启动（首次会自动建表并创建 admin/admin123）
cd bakery
go run ./cmd/server
# 健康检查
curl http://localhost:8080/health
```
> 数据库是单个 SQLite 文件（默认 `./bakery.db`），零依赖、可随程序一起分发。
> 生产环境如需受控建库，可执行 `sqlite3 bakery.db < migrations/init.sql`；日常开发用 AutoMigrate 即可。

### 前端
```bash
cd web
npm install
npm run dev        # 开发，访问 http://localhost:5173（/api 已代理到 8080）
# 或构建
npm run build      # 产物在 web/dist
```
> 部署：把 `web/dist` 交给 Nginx 托管，或用 Go 反向代理 `/api`；也可把静态文件挂到 Go 服务下。

### 默认账号
`admin / admin123`（首次启动自动创建，上线前务必改密码或删除）。

---

## 六、API 一览

| 模块 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 认证 | POST | `/api/auth/login` | 登录换 token |
| 认证 | POST | `/api/auth/register` | 注册（需 admin） |
| 库存 | POST | `/api/inventory/inbound` | 入库（生成批次） |
| 库存 | POST | `/api/inventory/outbound` | 出库（FIFO 扣减） |
| 库存 | POST | `/api/inventory/check` | 盘点（校正库存） |
| 库存 | GET | `/api/inventory` | 库存一览（含预警标记） |
| 库存 | GET | `/api/inventory/alerts/safety` | 安全库存预警 |
| 库存 | GET | `/api/inventory/alerts/expiry?days=7` | 保质期提醒 |
| 原料 | GET/POST/PUT | `/api/materials` | 原料管理 |
| 成品 | GET/POST/PUT | `/api/products` | 成品管理 |
| 配方 | GET/POST/PUT | `/api/recipes` | 配方管理 |
| 配方 | GET | `/api/recipes/:id/cost` | 成本核算 |
| 生产 | GET/POST | `/api/production` | 生产计划 |
| 生产 | PUT | `/api/production/:id/status` | 推进状态 |
| 导入 | GET | `/api/import/template` | 下载模板 |
| 导入 | POST | `/api/import/preview` | 预览 + 自动字段映射 |
| 导入 | POST | `/api/import/execute` | 按映射执行导入 |
| 概览 | GET | `/api/dashboard/overview` | 首页聚合 |
| 系统配置 | GET | `/api/notifications` | 通知渠道列表（登录可见） |
| 系统配置 | POST | `/api/notifications` | 新增渠道（需 admin） |
| 系统配置 | PUT | `/api/notifications/:id` | 更新渠道（需 admin） |
| 系统配置 | DELETE | `/api/notifications/:id` | 删除渠道（需 admin） |
| 系统配置 | POST | `/api/notifications/test/:id` | 发送测试消息（需 admin） |
| 系统配置 | POST | `/api/notifications/push-alerts` | 一键推送当前预警（需 admin） |
| 系统配置 | GET | `/api/system/settings` | 读取系统设置（自动推送开关/时间点，登录可见） |
| 系统配置 | PUT | `/api/system/settings` | 更新系统设置（自动推送，需 admin） |

---

## 七、业务要点（带团队理解的实现）

1. **FIFO 先到期先出**：出库时按 `expiry_date` 升序遍历批次逐个扣减 `remaining`，保证先消耗临近过期的原料，使「保质期提醒」精确可靠。代码见 `service/inventory_service.go` 的 `Outbound`。
2. **安全库存预警**：`materials.safety_stock > 0` 且 `inventories.quantity < safety_stock` 即触发，接口返回缺口 `gap`。
3. **保质期提醒**：扫描 `remaining>0` 且 `expiry_date` 在 N 天内的批次（默认 7 天），含已过期（负数天数）。
4. **成本核算**：`总成本 = Σ(原料单价 × 用量)`，`单位成本 = 总成本 / 产量`。见 `service/recipe_service.go` 的 `GetRecipeCost`。
5. **导入自动字段映射**：上传后按同义词表（`fieldAliases`）自动建议「目标字段→源列」映射，用户可手动调整，再执行入库；缺必填/格式错的行跳过并记录，保证部分成功也能落地。
6. **预警通知（系统配置）**：在「系统配置」页可配置钉钉群机器人 / 微信方糖(Server酱) 两种推送渠道，并分别开关「安全库存预警」与「保质期提醒」。点击「一键推送当前预警」会聚合当前两类预警、按各渠道开关分别推送，返回每个渠道的成功/失败明细。钉钉支持「加签」安全设置（填写 `secret` 自动追加 `timestamp+sign`）；方糖按 `https://sctapi.ftqq.com/{sendkey}.send` 推送。逻辑见 `service/notification_service.go`。
7. **自动定时推送**：在「系统配置 → 自动预警推送」卡片可开关、并设置每日多个推送时间点（如 `09:00`、`18:00`）。后端以**进程内调度器**（`internal/scheduler`）按配置时间点自动调用 `PushAlerts`，**不依赖操作系统 crontab**（契合打包成 Windows 程序、单机自包含的目标）。调度器每次心跳重新读取配置（改时间无需重启），并以「日期+时分」去重防止同分钟重复触发。设置存储于 `system_settings` 表（K/V）。

---

## 八、团队协作与质量流程建议

1. **分支**：`main` 受保护；功能走 `feature/xxx`， bug 走 `fix/xxx`。
2. **提交流程**：本地自测 → `go vet ./...`（后端）、`npm run typecheck`（前端）→ PR → **资深开发 Code Review** 通过后合并。
3. **新增功能模板**：先在 `models` 加模型 → `repository` 加查询 → `service` 写业务（必要时事务）→ `handler` 接参数 → `router` 注册 → 前端加页面/接口。
4. **测试**：service 层是单测重点（FIFO、成本核算可用表驱动测试覆盖）。
5. **不要重复造轮子**：分页用 `Paginate`、响应用 `response`、鉴权用 `middleware.NewAuth`，统一走基线。

---

## 九、后续演进（路线图）

- [ ] 生产计划联动原料出库（按配方自动扣料）
- [ ] 销售与配方成本对比（毛利分析）
- [ ] 操作审计日志
- [ ] 前端按角色隐藏菜单
- [ ] 导出 Excel 报表
- [ ] 单元测试覆盖 service 层
- [x] 预警自动定时推送（进程内调度器，已在「系统配置」页可配置时间点）
