# HarmonyOS MDM 系统

基于鸿蒙系统（HarmonyOS）的移动设备管理（Mobile Device Management）平台，面向企业/政府级场景，支持设备注册、分组管理、策略下发与远程管控。采用微服务后端 + Web 管理控制台 + 鸿蒙客户端的三层架构。

## 架构概览

```
┌─────────────────────┐     ┌──────────────────────┐
│   Web 管理控制台      │     │   HarmonyOS 客户端    │
│  (Vue 3 + Element+)  │     │      (ArkTS)          │
└──────────┬──────────┘     └───────────┬──────────┘
           │                            │
           └────────────┬───────────────┘
                        │ HTTP / JWT
              ┌─────────▼─────────┐
              │   API 网关         │  :8000
              │  (鉴权 + 路由代理)  │
              └─────────┬─────────┘
              ┌─────────┴─────────┐
        ┌─────▼─────┐       ┌─────▼─────┐
        │ 设备服务   │ :8080 │ 策略服务   │
        │device-svc │       │policy-svc │
        └─────┬─────┘       └─────┬─────┘
              └────────┬──────────┘
         ┌────────┬────┴─────┬─────────┐
    ┌────▼───┐ ┌──▼──┐  ┌────▼────┐
    │Postgres│ │Redis│  │  MQTT   │
    └────────┘ └─────┘  └─────────┘
```

## 项目结构

```
harmonyos-mdm-system/
├── backend/                    # Go 微服务后端 (module: harmonyos-mdm)
│   ├── cmd/
│   │   ├── api-gateway/        # API 网关：JWT 鉴权 + 请求代理
│   │   ├── device-service/     # 设备服务：注册、分组、心跳、状态
│   │   └── policy-service/     # 策略服务：策略管理、下发到设备
│   ├── internal/
│   │   ├── handlers/           # HTTP 处理器与 DTO
│   │   ├── services/           # 业务逻辑（设备、策略、认证）
│   │   ├── repositories/       # 数据访问层
│   │   ├── models/             # 领域模型（Device / Policy 等）
│   │   └── middleware/         # 中间件（JWT 鉴权等）
│   ├── migrations/             # 数据库迁移（PostgreSQL）
│   ├── configs/                # 服务配置（mosquitto 等）
│   └── docker-compose.yml      # Postgres / Redis / MQTT 基础设施
├── frontend/                   # Web 管理控制台 (harmonyos-mdm-frontend)
│   └── src/                    # Vue 3 + TypeScript + Element Plus + Pinia
├── harmonyos/                  # HarmonyOS 客户端 (harmonyos-mdm-client)
└── docs/                       # 设计方案与实施计划
```

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.21、Gin、PostgreSQL（lib/pq）、Redis、JWT（golang-jwt v5） |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、Pinia、Vue Router、Axios |
| 客户端 | HarmonyOS（ArkTS）、@ohos/axios、@ohos/crypto-js |
| 基础设施 | Docker Compose、PostgreSQL 15、Redis 7、Eclipse Mosquitto（MQTT） |

## 核心功能

- **设备管理**：设备注册、列表、详情、更新、删除、状态变更、心跳上报、按分组查询
- **设备分组**：支持父子层级的设备分组
- **策略管理**：Wi-Fi / VPN / 安全 / 系统类策略的增删改查
- **策略下发**：将策略应用到设备 / 解除，查询设备已应用的策略
- **认证授权**：基于 JWT 的登录与接口鉴权（API 网关统一拦截）

## 数据模型

- `device_groups` — 设备分组（支持层级）
- `devices` — 设备（SN、型号、系统版本、IMEI、MAC、状态、所属分组、最近在线时间）
- `policies` — 策略（类型、JSONB 配置、是否启用）
- `device_policies` — 设备与策略的关联（下发状态、应用时间）

## 快速开始

### 1. 启动基础设施

```bash
cd backend
docker-compose up -d        # 启动 PostgreSQL / Redis / MQTT
```

迁移脚本 `migrations/` 会在 PostgreSQL 容器首次启动时自动初始化表结构。

### 2. 启动后端服务

```bash
cd backend

# 设备服务（默认端口 8080）
DB_HOST=localhost DB_PORT=5432 DB_USER=mdm_user DB_PASSWORD=mdm_password DB_NAME=mdm_db \
  go run ./cmd/device-service

# 策略服务
DB_HOST=localhost DB_PORT=5432 DB_USER=mdm_user DB_PASSWORD=mdm_password DB_NAME=mdm_db \
  go run ./cmd/policy-service

# API 网关（默认端口 8000）
JWT_SECRET=your-secret PORT=8000 go run ./cmd/api-gateway
```

### 3. 启动前端管理控制台

```bash
cd frontend
npm install
npm run dev
```

## API 概览

所有业务接口经 API 网关（`/api/v1`）暴露，受 JWT 鉴权保护。

### 认证

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/login` | 登录获取 Token |

### 设备服务

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/devices/` | 注册设备 |
| GET | `/api/v1/devices/` | 设备列表 |
| GET | `/api/v1/devices/:id` | 设备详情 |
| PUT | `/api/v1/devices/:id` | 更新设备 |
| DELETE | `/api/v1/devices/:id` | 删除设备 |
| POST | `/api/v1/devices/:id/status` | 更新设备状态 |
| POST | `/api/v1/devices/heartbeat` | 设备心跳上报 |
| GET | `/api/v1/devices/group/:group_id` | 按分组查询设备 |

### 策略服务

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/policies/` | 创建策略 |
| GET | `/api/v1/policies/` | 策略列表 |
| GET | `/api/v1/policies/:id` | 策略详情 |
| PUT | `/api/v1/policies/:id` | 更新策略 |
| DELETE | `/api/v1/policies/:id` | 删除策略 |
| POST | `/api/v1/policies/:id/devices/:device_id` | 下发策略到设备 |
| DELETE | `/api/v1/policies/:id/devices/:device_id` | 从设备解除策略 |
| GET | `/api/v1/policies/devices/:device_id` | 查询设备已应用的策略 |

## 文档

- 分层设计方案：`docs/superpowers/specs/2026-05-29-harmonyos-mdm-layered-design.md`
- Phase 1 实施计划：`docs/superpowers/plans/2026-05-29-harmonyos-mdm-phase1-implementation.md`
- 分支管理策略：`BRANCHING.md`
- 版本管理：`VERSION.md`

## 贡献

欢迎提交问题与改进建议。提交前请确保后端通过 `go build ./...` 与相关测试。
