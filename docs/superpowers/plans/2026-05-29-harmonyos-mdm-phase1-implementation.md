# 鸿蒙MDM阶段1 MVP核心实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立设备管理和基础配置能力的MDM MVP核心系统

**Architecture:** 三层架构（表现层、业务层、数据层），微服务设计，从零开始构建

**Tech Stack:** 
- 后端：Go + PostgreSQL + Redis
- 前端：Vue.js 3 + Element Plus
- 移动端：鸿蒙ArkTS + HarmonyOS SDK
- 通信：MQTT + HTTPS
- 部署：Docker + Kubernetes

---

## 文件结构

### 后端服务结构
```
backend/
├── cmd/
│   ├── api-gateway/           # API网关服务
│   ├── device-service/        # 设备管理服务
│   ├── policy-service/        # 策略引擎服务
│   └── auth-service/          # 认证授权服务
├── internal/
│   ├── models/                # 数据模型
│   ├── repositories/          # 数据访问层
│   ├── services/              # 业务逻辑层
│   └── handlers/              # HTTP处理层
├── pkg/
│   ├── database/              # 数据库连接
│   ├── cache/                 # Redis缓存
│   ├── logger/                # 日志服务
│   └── utils/                 # 工具函数
├── migrations/                # 数据库迁移
├── configs/                   # 配置文件
├── docker-compose.yml         # 本地开发环境
└── go.mod                     # Go模块文件
```

### 前端管理台结构
```
frontend/
├── src/
│   ├── components/            # 公共组件
│   ├── views/                 # 页面视图
│   │   ├── dashboard/         # 仪表板
│   │   ├── devices/           # 设备管理
│   │   ├── policies/          # 策略管理
│   │   └── settings/          # 系统设置
│   ├── store/                 # Vuex状态管理
│   ├── router/                # Vue Router
│   ├── api/                   # API接口
│   ├── utils/                 # 工具函数
│   └── assets/                # 静态资源
├── public/                    # 公共文件
├── package.json               # 依赖配置
└── vite.config.js             # 构建配置
```

### 鸿蒙客户端结构
```
harmonyos/
├── entry/
│   ├── src/main/
│   │   ├── ets/
│   │   │   ├── ability/       # Ability生命周期
│   │   │   ├── components/    # UI组件
│   │   │   ├── services/      # 后台服务
│   │   │   ├── utils/         # 工具类
│   │   │   └── constants/     # 常量定义
│   │   ├── resources/         # 资源文件
│   │   └── module.json5       # 模块配置
│   └── build-profile.json5    # 构建配置
├── oh-package.json5           # 包管理配置
└── hvigorfile.ts              # 构建脚本
```

## 数据库设计

### 核心表结构
```sql
-- 设备表
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_sn VARCHAR(100) UNIQUE NOT NULL,  -- 设备序列号
    device_model VARCHAR(100),               -- 设备型号
    os_version VARCHAR(50),                  -- 系统版本
    manufacturer VARCHAR(100),               -- 制造商
    imei VARCHAR(20),                        -- IMEI
    mac_address VARCHAR(17),                 -- MAC地址
    status VARCHAR(20) DEFAULT 'offline',   -- 状态
    group_id UUID REFERENCES device_groups(id),
    last_seen_at TIMESTAMP,                 -- 最后在线时间
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备分组表
CREATE TABLE device_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES device_groups(id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- 策略表
CREATE TABLE policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,              -- wifi, vpn, security, system
    config JSONB NOT NULL,                  -- 策略配置
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备策略关联表
CREATE TABLE device_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID REFERENCES devices(id),
    policy_id UUID REFERENCES policies(id),
    status VARCHAR(20) DEFAULT 'pending',   -- pending, applied, failed
    applied_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);
```

### Task 1: 设置开发环境和项目结构

**Files:**
- Create: `backend/go.mod`
- Create: `backend/docker-compose.yml`
- Create: `frontend/package.json`
- Create: `harmonyos/oh-package.json5`

- [ ] **Step 1: 创建Go后端项目结构**

```bash
mkdir -p backend/{cmd,internal,pkg,migrations,configs}
cd backend
go mod init harmonyos-mdm
```

创建 `backend/go.mod`:
```go
module harmonyos-mdm

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/lib/pq v1.10.9
    github.com/redis/go-redis/v9 v9.3.0
    github.com/golang-jwt/jwt/v5 v5.2.0
)
```

- [ ] **Step 2: 创建Docker Compose开发环境**

创建 `backend/docker-compose.yml`:
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: mdm_db
      POSTGRES_USER: mdm_user
      POSTGRES_PASSWORD: mdm_password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

  mqtt:
    image: eclipse-mosquitto:2
    ports:
      - "1883:1883"
      - "9001:9001"
    volumes:
      - ./configs/mosquitto.conf:/mosquitto/config/mosquitto.conf

volumes:
  postgres_data:
  redis_data:
```

- [ ] **Step 3: 创建前端Vue项目**

```bash
npm create vite@latest frontend -- --template vue-ts
cd frontend
npm install element-plus @element-plus/icons-vue pinia vue-router axios
```

更新 `frontend/package.json`:
```json
{
  "name": "harmonyos-mdm-frontend",
  "version": "1.0.0",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  }
}
```

- [ ] **Step 4: 创建鸿蒙项目基础结构**

创建 `harmonyos/oh-package.json5`:
```json5
{
  "name": "harmonyos-mdm-client",
  "version": "1.0.0",
  "description": "HarmonyOS MDM Client",
  "main": "",
  "author": "",
  "license": "Apache-2.0",
  "dependencies": {
    "@ohos/axios": "^2.2.0",
    "@ohos/crypto-js": "^2.0.0"
  },
  "devDependencies": {}
}
```

- [ ] **Step 5: 启动开发环境**

```bash
cd backend
docker-compose up -d
```

验证服务运行：
```bash
docker-compose ps
# 应该显示 postgres, redis, mqtt 服务正在运行
```

- [ ] **Step 6: 初始化数据库**

```bash
# 连接到PostgreSQL容器
docker exec -it backend-postgres-1 psql -U mdm_user -d mdm_db

-- 创建扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

- [ ] **Step 7: 提交初始设置**

```bash
git add backend/ frontend/ harmonyos/
git commit -m "feat: 初始化项目结构和开发环境"
```

### Task 2: 实现设备数据模型和数据库访问层

**Files:**
- Create: `backend/internal/models/device.go`
- Create: `backend/internal/models/policy.go`
- Create: `backend/internal/repositories/device_repository.go`
- Create: `backend/migrations/001_initial_schema.sql`

- [ ] **Step 1: 编写数据库迁移脚本**

创建 `backend/migrations/001_initial_schema.sql`:
```sql
-- 启用UUID扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 设备分组表
CREATE TABLE device_groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES device_groups(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备表
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_sn VARCHAR(100) UNIQUE NOT NULL,
    device_model VARCHAR(100),
    os_version VARCHAR(50),
    manufacturer VARCHAR(100),
    imei VARCHAR(20),
    mac_address VARCHAR(17),
    status VARCHAR(20) DEFAULT 'offline',
    group_id UUID REFERENCES device_groups(id) ON DELETE SET NULL,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    INDEX idx_device_sn (device_sn),
    INDEX idx_device_status (status),
    INDEX idx_device_group (group_id)
);

-- 策略表
CREATE TABLE policies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备策略关联表
CREATE TABLE device_policies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id UUID REFERENCES devices(id) ON DELETE CASCADE,
    policy_id UUID REFERENCES policies(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'pending',
    applied_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    
    UNIQUE(device_id, policy_id)
);

-- 创建索引
CREATE INDEX idx_device_policies_device ON device_policies(device_id);
CREATE INDEX idx_device_policies_policy ON device_policies(policy_id);
```

- [ ] **Step 2: 创建数据模型**

创建 `backend/internal/models/device.go`:
```go
package models

import (
    "time"
)

type DeviceStatus string

const (
    DeviceStatusOnline  DeviceStatus = "online"
    DeviceStatusOffline DeviceStatus = "offline"
    DeviceStatusLost    DeviceStatus = "lost"
)

type Device struct {
    ID           string       `json:"id" db:"id"`
    DeviceSN     string       `json:"device_sn" db:"device_sn"`
    DeviceModel  string       `json:"device_model" db:"device_model"`
    OSVersion    string       `json:"os_version" db:"os_version"`
    Manufacturer string       `json:"manufacturer" db:"manufacturer"`
    IMEI         string       `json:"imei" db:"imei"`
    MacAddress   string       `json:"mac_address" db:"mac_address"`
    Status       DeviceStatus `json:"status" db:"status"`
    GroupID      *string      `json:"group_id" db:"group_id"`
    LastSeenAt   *time.Time   `json:"last_seen_at" db:"last_seen_at"`
    CreatedAt    time.Time    `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
}

type DeviceGroup struct {
    ID          string    `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Description string    `json:"description" db:"description"`
    ParentID    *string   `json:"parent_id" db:"parent_id"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
```

创建 `backend/internal/models/policy.go`:
```go
package models

import (
    "encoding/json"
    "time"
)

type PolicyType string

const (
    PolicyTypeWifi     PolicyType = "wifi"
    PolicyTypeVPN      PolicyType = "vpn"
    PolicyTypeSecurity PolicyType = "security"
    PolicyTypeSystem   PolicyType = "system"
)

type Policy struct {
    ID          string          `json:"id" db:"id"`
    Name        string          `json:"name" db:"name"`
    Description string          `json:"description" db:"description"`
    Type        PolicyType      `json:"type" db:"type"`
    Config      json.RawMessage `json:"config" db:"config"`
    IsActive    bool            `json:"is_active" db:"is_active"`
    CreatedAt   time.Time       `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type DevicePolicy struct {
    ID        string     `json:"id" db:"id"`
    DeviceID  string     `json:"device_id" db:"device_id"`
    PolicyID  string     `json:"policy_id" db:"policy_id"`
    Status    string     `json:"status" db:"status"`
    AppliedAt *time.Time `json:"applied_at" db:"applied_at"`
    CreatedAt time.Time  `json:"created_at" db:"created_at"`
}
```

- [ ] **Step 3: 实现设备仓储接口**

创建 `backend/internal/repositories/device_repository.go`:
```go
package repositories

import (
    "context"
    "database/sql"
    "harmonyos-mdm/internal/models"
    "time"
)

type DeviceRepository interface {
    Create(ctx context.Context, device *models.Device) error
    GetByID(ctx context.Context, id string) (*models.Device, error)
    GetByDeviceSN(ctx context.Context, deviceSN string) (*models.Device, error)
    Update(ctx context.Context, device *models.Device) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, offset, limit int) ([]*models.Device, error)
    GetByGroupID(ctx context.Context, groupID string) ([]*models.Device, error)
    UpdateStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error
}

type deviceRepository struct {
    db *sql.DB
}

func NewDeviceRepository(db *sql.DB) DeviceRepository {
    return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(ctx context.Context, device *models.Device) error {
    query := `
        INSERT INTO devices (device_sn, device_model, os_version, manufacturer, imei, mac_address, status, group_id)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id, created_at, updated_at
    `
    return r.db.QueryRowContext(ctx, query,
        device.DeviceSN,
        device.DeviceModel,
        device.OSVersion,
        device.Manufacturer,
        device.IMEI,
        device.MacAddress,
        device.Status,
        device.GroupID,
    ).Scan(&device.ID, &device.CreatedAt, &device.UpdatedAt)
}

func (r *deviceRepository) GetByID(ctx context.Context, id string) (*models.Device, error) {
    device := &models.Device{}
    query := `
        SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address, 
               status, group_id, last_seen_at, created_at, updated_at
        FROM devices
        WHERE id = $1
    `
    err := r.db.QueryRowContext(ctx, query, id).Scan(
        &device.ID,
        &device.DeviceSN,
        &device.DeviceModel,
        &device.OSVersion,
        &device.Manufacturer,
        &device.IMEI,
        &device.MacAddress,
        &device.Status,
        &device.GroupID,
        &device.LastSeenAt,
        &device.CreatedAt,
        &device.UpdatedAt,
    )
    if err != nil {
        return nil, err
    }
    return device, nil
}

func (r *deviceRepository) GetByDeviceSN(ctx context.Context, deviceSN string) (*models.Device, error) {
    device := &models.Device{}
    query := `
        SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address, 
               status, group_id, last_seen_at, created_at, updated_at
        FROM devices
        WHERE device_sn = $1
    `
    err := r.db.QueryRowContext(ctx, query, deviceSN).Scan(
        &device.ID,
        &device.DeviceSN,
        &device.DeviceModel,
        &device.OSVersion,
        &device.Manufacturer,
        &device.IMEI,
        &device.MacAddress,
        &device.Status,
        &device.GroupID,
        &device.LastSeenAt,
        &device.CreatedAt,
        &device.UpdatedAt,
    )
    if err != nil {
        return nil, err
    }
    return device, nil
}

func (r *deviceRepository) Update(ctx context.Context, device *models.Device) error {
    query := `
        UPDATE devices
        SET device_model = $1, os_version = $2, manufacturer = $3, imei = $4, 
            mac_address = $5, status = $6, group_id = $7, updated_at = $8
        WHERE id = $9
    `
    _, err := r.db.ExecContext(ctx, query,
        device.DeviceModel,
        device.OSVersion,
        device.Manufacturer,
        device.IMEI,
        device.MacAddress,
        device.Status,
        device.GroupID,
        time.Now(),
        device.ID,
    )
    return err
}

func (r *deviceRepository) Delete(ctx context.Context, id string) error {
    query := `DELETE FROM devices WHERE id = $1`
    _, err := r.db.ExecContext(ctx, query, id)
    return err
}

func (r *deviceRepository) List(ctx context.Context, offset, limit int) ([]*models.Device, error) {
    query := `
        SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address, 
               status, group_id, last_seen_at, created_at, updated_at
        FROM devices
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
    rows, err := r.db.QueryContext(ctx, query, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var devices []*models.Device
    for rows.Next() {
        device := &models.Device{}
        err := rows.Scan(
            &device.ID,
            &device.DeviceSN,
            &device.DeviceModel,
            &device.OSVersion,
            &device.Manufacturer,
            &device.IMEI,
            &device.MacAddress,
            &device.Status,
            &device.GroupID,
            &device.LastSeenAt,
            &device.CreatedAt,
            &device.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        devices = append(devices, device)
    }
    return devices, nil
}

func (r *deviceRepository) GetByGroupID(ctx context.Context, groupID string) ([]*models.Device, error) {
    query := `
        SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address, 
               status, group_id, last_seen_at, created_at, updated_at
        FROM devices
        WHERE group_id = $1
        ORDER BY created_at DESC
    `
    rows, err := r.db.QueryContext(ctx, query, groupID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var devices []*models.Device
    for rows.Next() {
        device := &models.Device{}
        err := rows.Scan(
            &device.ID,
            &device.DeviceSN,
            &device.DeviceModel,
            &device.OSVersion,
            &device.Manufacturer,
            &device.IMEI,
            &device.MacAddress,
            &device.Status,
            &device.GroupID,
            &device.LastSeenAt,
            &device.CreatedAt,
            &device.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        devices = append(devices, device)
    }
    return devices, nil
}

func (r *deviceRepository) UpdateStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error {
    query := `
        UPDATE devices
        SET status = $1, last_seen_at = $2, updated_at = $3
        WHERE id = $4
    `
    _, err := r.db.ExecContext(ctx, query, status, time.Now(), time.Now(), deviceID)
    return err
}
```

- [ ] **Step 4: 编写单元测试**

创建 `backend/internal/repositories/device_repository_test.go`:
```go
package repositories

import (
    "context"
    "database/sql"
    "harmonyos-mdm/internal/models"
    "testing"

    _ "github.com/lib/pq"
)

func TestDeviceRepository_Create(t *testing.T) {
    // 注意：需要实际的数据库连接进行测试
    // 这里只提供测试结构示例
    
    device := &models.Device{
        DeviceSN:     "HM-2024-001",
        DeviceModel:  "HarmonyOS Phone Pro",
        OSVersion:    "HarmonyOS 4.0",
        Manufacturer: "Huawei",
        IMEI:         "123456789012345",
        MacAddress:   "AA:BB:CC:DD:EE:FF",
        Status:       models.DeviceStatusOffline,
    }
    
    // repo.Create(context.Background(), device)
    // 验证 device.ID 已设置
    // 验证 device.CreatedAt 已设置
}

func TestDeviceRepository_GetByID(t *testing.T) {
    // 测试通过ID获取设备
}

func TestDeviceRepository_List(t *testing.T) {
    // 测试设备列表分页
}
```

- [ ] **Step 5: 运行测试并提交**

```bash
cd backend
go test ./internal/repositories/... -v
```

```bash
git add backend/internal/models/ backend/internal/repositories/ backend/migrations/
git commit -m "feat: 实现设备数据模型和数据库访问层"
```

### Task 3: 实现设备管理服务

**Files:**
- Create: `backend/internal/services/device_service.go`
- Create: `backend/internal/handlers/device_handler.go`
- Create: `backend/cmd/device-service/main.go`

- [ ] **Step 1: 实现设备服务业务逻辑**

创建 `backend/internal/services/device_service.go`:
```go
package services

import (
    "context"
    "fmt"
    "harmonyos-mdm/internal/models"
    "harmonyos-mdm/internal/repositories"
    "time"
)

type DeviceService interface {
    RegisterDevice(ctx context.Context, device *models.Device) error
    GetDevice(ctx context.Context, id string) (*models.Device, error)
    GetDeviceBySN(ctx context.Context, deviceSN string) (*models.Device, error)
    UpdateDevice(ctx context.Context, device *models.Device) error
    DeleteDevice(ctx context.Context, id string) error
    ListDevices(ctx context.Context, offset, limit int) ([]*models.Device, error)
    GetDevicesByGroup(ctx context.Context, groupID string) ([]*models.Device, error)
    UpdateDeviceStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error
    Heartbeat(ctx context.Context, deviceSN string) error
}

type deviceService struct {
    deviceRepo repositories.DeviceRepository
}

func NewDeviceService(deviceRepo repositories.DeviceRepository) DeviceService {
    return &deviceService{
        deviceRepo: deviceRepo,
    }
}

func (s *deviceService) RegisterDevice(ctx context.Context, device *models.Device) error {
    // 验证设备序列号唯一性
    existingDevice, err := s.deviceRepo.GetByDeviceSN(ctx, device.DeviceSN)
    if err != nil && err != sql.ErrNoRows {
        return fmt.Errorf("检查设备序列号失败: %w", err)
    }
    
    if existingDevice != nil {
        // 设备已存在，更新设备信息
        device.ID = existingDevice.ID
        device.CreatedAt = existingDevice.CreatedAt
        return s.deviceRepo.Update(ctx, device)
    }
    
    // 新设备注册
    device.Status = models.DeviceStatusOffline
    return s.deviceRepo.Create(ctx, device)
}

func (s *deviceService) GetDevice(ctx context.Context, id string) (*models.Device, error) {
    return s.deviceRepo.GetByID(ctx, id)
}

func (s *deviceService) GetDeviceBySN(ctx context.Context, deviceSN string) (*models.Device, error) {
    return s.deviceRepo.GetByDeviceSN(ctx, deviceSN)
}

func (s *deviceService) UpdateDevice(ctx context.Context, device *models.Device) error {
    return s.deviceRepo.Update(ctx, device)
}

func (s *deviceService) DeleteDevice(ctx context.Context, id string) error {
    return s.deviceRepo.Delete(ctx, id)
}

func (s *deviceService) ListDevices(ctx context.Context, offset, limit int) ([]*models.Device, error) {
    return s.deviceRepo.List(ctx, offset, limit)
}

func (s *deviceService) GetDevicesByGroup(ctx context.Context, groupID string) ([]*models.Device, error) {
    return s.deviceRepo.GetByGroupID(ctx, groupID)
}

func (s *deviceService) UpdateDeviceStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error {
    return s.deviceRepo.UpdateStatus(ctx, deviceID, status)
}

func (s *deviceService) Heartbeat(ctx context.Context, deviceSN string) error {
    device, err := s.deviceRepo.GetByDeviceSN(ctx, deviceSN)
    if err != nil {
        return fmt.Errorf("获取设备信息失败: %w", err)
    }
    
    // 更新设备状态为在线
    return s.deviceRepo.UpdateStatus(ctx, device.ID, models.DeviceStatusOnline)
}
```

- [ ] **Step 2: 创建HTTP处理程序**

创建 `backend/internal/handlers/device_handler.go`:
```go
package handlers

import (
    "net/http"
    "strconv"
    
    "harmonyos-mdm/internal/models"
    "harmonyos-mdm/internal/services"
    
    "github.com/gin-gonic/gin"
)

type DeviceHandler struct {
    deviceService services.DeviceService
}

func NewDeviceHandler(deviceService services.DeviceService) *DeviceHandler {
    return &DeviceHandler{
        deviceService: deviceService,
    }
}

func (h *DeviceHandler) RegisterRoutes(router *gin.RouterGroup) {
    devices := router.Group("/devices")
    {
        devices.POST("/", h.RegisterDevice)
        devices.GET("/", h.ListDevices)
        devices.GET("/:id", h.GetDevice)
        devices.PUT("/:id", h.UpdateDevice)
        devices.DELETE("/:id", h.DeleteDevice)
        devices.POST("/:id/status", h.UpdateDeviceStatus)
        devices.POST("/heartbeat", h.Heartbeat)
    }
}

func (h *DeviceHandler) RegisterDevice(c *gin.Context) {
    var device models.Device
    if err := c.ShouldBindJSON(&device); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    if err := h.deviceService.RegisterDevice(c.Request.Context(), &device); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, device)
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
    id := c.Param("id")
    device, err := h.deviceService.GetDevice(c.Request.Context(), id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
        return
    }
    
    c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) UpdateDevice(c *gin.Context) {
    id := c.Param("id")
    var device models.Device
    if err := c.ShouldBindJSON(&device); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    device.ID = id
    if err := h.deviceService.UpdateDevice(c.Request.Context(), &device); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
    id := c.Param("id")
    if err := h.deviceService.DeleteDevice(c.Request.Context(), id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "设备删除成功"})
}

func (h *DeviceHandler) ListDevices(c *gin.Context) {
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
    
    devices, err := h.deviceService.ListDevices(c.Request.Context(), offset, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "devices": devices,
        "offset":  offset,
        "limit":   limit,
    })
}

func (h *DeviceHandler) UpdateDeviceStatus(c *gin.Context) {
    id := c.Param("id")
    var request struct {
        Status models.DeviceStatus `json:"status" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    if err := h.deviceService.UpdateDeviceStatus(c.Request.Context(), id, request.Status); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "状态更新成功"})
}

func (h *DeviceHandler) Heartbeat(c *gin.Context) {
    var request struct {
        DeviceSN string `json:"device_sn" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    if err := h.deviceService.Heartbeat(c.Request.Context(), request.DeviceSN); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "心跳接收成功"})
}
```

- [ ] **Step 3: 创建设备服务主程序**

创建 `backend/cmd/device-service/main.go`:
```go
package main

import (
    "database/sql"
    "log"
    "os"
    
    "harmonyos-mdm/internal/handlers"
    "harmonyos-mdm/internal/repositories"
    "harmonyos-mdm/internal/services"
    
    "github.com/gin-gonic/gin"
    _ "github.com/lib/pq"
)

func main() {
    // 数据库连接
    dbHost := os.Getenv("DB_HOST")
    dbPort := os.Getenv("DB_PORT")
    dbUser := os.Getenv("DB_USER")
    dbPassword := os.Getenv("DB_PASSWORD")
    dbName := os.Getenv("DB_NAME")
    
    connStr := "host=" + dbHost + " port=" + dbPort + " user=" + dbUser + " password=" + dbPassword + " dbname=" + dbName + " sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("数据库连接失败:", err)
    }
    defer db.Close()
    
    // 初始化仓储
    deviceRepo := repositories.NewDeviceRepository(db)
    
    // 初始化服务
    deviceService := services.NewDeviceService(deviceRepo)
    
    // 初始化处理器
    deviceHandler := handlers.NewDeviceHandler(deviceService)
    
    // 设置路由
    router := gin.Default()
    
    // API版本分组
    v1 := router.Group("/api/v1")
    {
        deviceHandler.RegisterRoutes(v1)
    }
    
    // 启动服务
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("设备服务启动在端口 %s", port)
    if err := router.Run(":" + port); err != nil {
        log.Fatal("服务启动失败:", err)
    }
}
```

- [ ] **Step 4: 编写API测试**

创建 `backend/internal/handlers/device_handler_test.go`:
```go
package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "harmonyos-mdm/internal/models"
    "harmonyos-mdm/internal/services"
    
    "github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    return router
}

func TestDeviceHandler_RegisterDevice(t *testing.T) {
    // 创建测试设备
    device := models.Device{
        DeviceSN:     "TEST-001",
        DeviceModel:  "Test Model",
        OSVersion:    "HarmonyOS 4.0",
        Manufacturer: "Test Manufacturer",
    }
    
    jsonDevice, _ := json.Marshal(device)
    
    req, _ := http.NewRequest("POST", "/api/v1/devices/", bytes.NewBuffer(jsonDevice))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    // 注意：需要实际的mock服务进行测试
    // router.ServeHTTP(w, req)
    
    if w.Code != http.StatusCreated {
        t.Errorf("期望状态码 %d, 得到 %d", http.StatusCreated, w.Code)
    }
}
```

- [ ] **Step 5: 运行测试并提交**

```bash
cd backend
go test ./... -v
go build ./cmd/device-service/
```

```bash
git add backend/internal/services/ backend/internal/handlers/ backend/cmd/
git commit -m "feat: 实现设备管理服务和API接口"
```

### Task 4: 实现策略管理服务

**Files:**
- Create: `backend/internal/services/policy_service.go`
- Create: `backend/internal/handlers/policy_handler.go`
- Create: `backend/cmd/policy-service/main.go`

- [ ] **Step 1: 实现策略服务业务逻辑**

创建 `backend/internal/services/policy_service.go`:
```go
package services

import (
    "context"
    "encoding/json"
    "fmt"
    "harmonyos-mdm/internal/models"
    "time"
)

type PolicyService interface {
    CreatePolicy(ctx context.Context, policy *models.Policy) error
    GetPolicy(ctx context.Context, id string) (*models.Policy, error)
    UpdatePolicy(ctx context.Context, policy *models.Policy) error
    DeletePolicy(ctx context.Context, id string) error
    ListPolicies(ctx context.Context) ([]*models.Policy, error)
    ApplyPolicyToDevice(ctx context.Context, deviceID, policyID string) error
    RemovePolicyFromDevice(ctx context.Context, deviceID, policyID string) error
    GetDevicePolicies(ctx context.Context, deviceID string) ([]*models.Policy, error)
}

type policyService struct {
    // 这里需要策略仓储接口
}

func NewPolicyService() PolicyService {
    return &policyService{}
}

func (s *policyService) CreatePolicy(ctx context.Context, policy *models.Policy) error {
    // 验证策略配置
    if err := validatePolicyConfig(policy.Type, policy.Config); err != nil {
        return fmt.Errorf("策略配置无效: %w", err)
    }
    
    policy.IsActive = true
    policy.CreatedAt = time.Now()
    policy.UpdatedAt = time.Now()
    
    // 这里应该调用仓储层保存
    // return s.policyRepo.Create(ctx, policy)
    return nil
}

func (s *policyService) GetPolicy(ctx context.Context, id string) (*models.Policy, error) {
    // 从仓储获取策略
    // return s.policyRepo.GetByID(ctx, id)
    return nil, nil
}

func (s *policyService) UpdatePolicy(ctx context.Context, policy *models.Policy) error {
    // 验证策略配置
    if err := validatePolicyConfig(policy.Type, policy.Config); err != nil {
        return fmt.Errorf("策略配置无效: %w", err)
    }
    
    policy.UpdatedAt = time.Now()
    // return s.policyRepo.Update(ctx, policy)
    return nil
}

func (s *policyService) DeletePolicy(ctx context.Context, id string) error {
    // return s.policyRepo.Delete(ctx, id)
    return nil
}

func (s *policyService) ListPolicies(ctx context.Context) ([]*models.Policy, error) {
    // return s.policyRepo.List(ctx)
    return nil, nil
}

func (s *policyService) ApplyPolicyToDevice(ctx context.Context, deviceID, policyID string) error {
    // 创建设备策略关联
    devicePolicy := &models.DevicePolicy{
        DeviceID: deviceID,
        PolicyID: policyID,
        Status:   "pending",
    }
    
    // 保存到数据库
    // return s.devicePolicyRepo.Create(ctx, devicePolicy)
    return nil
}

func (s *policyService) RemovePolicyFromDevice(ctx context.Context, deviceID, policyID string) error {
    // 从数据库删除关联
    // return s.devicePolicyRepo.Delete(ctx, deviceID, policyID)
    return nil
}

func (s *policyService) GetDevicePolicies(ctx context.Context, deviceID string) ([]*models.Policy, error) {
    // 获取设备关联的所有策略
    // return s.devicePolicyRepo.GetPoliciesByDeviceID(ctx, deviceID)
    return nil, nil
}

func validatePolicyConfig(policyType models.PolicyType, config json.RawMessage) error {
    switch policyType {
    case models.PolicyTypeWifi:
        var wifiConfig map[string]interface{}
        if err := json.Unmarshal(config, &wifiConfig); err != nil {
            return err
        }
        if _, ok := wifiConfig["ssid"]; !ok {
            return fmt.Errorf("WiFi策略必须包含SSID")
        }
        
    case models.PolicyTypeVPN:
        var vpnConfig map[string]interface{}
        if err := json.Unmarshal(config, &vpnConfig); err != nil {
            return err
        }
        if _, ok := vpnConfig["server"]; !ok {
            return fmt.Errorf("VPN策略必须包含服务器地址")
        }
        
    case models.PolicyTypeSecurity:
        var securityConfig map[string]interface{}
        if err := json.Unmarshal(config, &securityConfig); err != nil {
            return err
        }
        // 验证安全策略配置
        
    case models.PolicyTypeSystem:
        var systemConfig map[string]interface{}
        if err := json.Unmarshal(config, &systemConfig); err != nil {
            return err
        }
        // 验证系统策略配置
        
    default:
        return fmt.Errorf("不支持的策略类型: %s", policyType)
    }
    
    return nil
}
```

- [ ] **Step 2: 实现策略处理器**

创建 `backend/internal/handlers/policy_handler.go`（类似设备处理器结构）

- [ ] **Step 3: 实现策略服务主程序**

创建 `backend/cmd/policy-service/main.go`（类似设备服务结构）

- [ ] **Step 4: 运行测试并提交**

```bash
git add backend/internal/services/policy_service.go backend/internal/handlers/policy_handler.go backend/cmd/policy-service/
git commit -m "feat: 实现策略管理服务"
```

### Task 5: 实现API网关和认证服务

**Files:**
- Create: `backend/cmd/api-gateway/main.go`
- Create: `backend/internal/services/auth_service.go`
- Create: `backend/internal/middleware/auth_middleware.go`

- [ ] **Step 1: 实现JWT认证服务**

创建 `backend/internal/services/auth_service.go`:
```go
package services

import (
    "context"
    "fmt"
    "time"
    
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID   string `json:"user_id"`
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

type AuthService interface {
    GenerateToken(userID, username, role string) (string, error)
    ValidateToken(tokenString string) (*Claims, error)
    RefreshToken(tokenString string) (string, error)
}

type authService struct {
    secretKey []byte
    expireDuration time.Duration
}

func NewAuthService(secretKey string, expireHours int) AuthService {
    return &authService{
        secretKey: []byte(secretKey),
        expireDuration: time.Duration(expireHours) * time.Hour,
    }
}

func (s *authService) GenerateToken(userID, username, role string) (string, error) {
    claims := Claims{
        UserID:   userID,
        Username: username,
        Role:     role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expireDuration)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(s.secretKey)
}

func (s *authService) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
        }
        return s.secretKey, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("无效的令牌")
}

func (s *authService) RefreshToken(tokenString string) (string, error) {
    claims, err := s.ValidateToken(tokenString)
    if err != nil {
        return "", err
    }
    
    // 重新生成令牌
    return s.GenerateToken(claims.UserID, claims.Username, claims.Role)
}
```

- [ ] **Step 2: 创建认证中间件**

创建 `backend/internal/middleware/auth_middleware.go`:
```go
package middleware

import (
    "net/http"
    "strings"
    
    "harmonyos-mdm/internal/services"
    
    "github.com/gin-gonic/gin"
)

func AuthMiddleware(authService services.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "缺少认证头"})
            return
        }
        
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的认证格式"})
            return
        }
        
        token := parts[1]
        claims, err := authService.ValidateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的令牌"})
            return
        }
        
        // 将用户信息存储到上下文
        c.Set("userID", claims.UserID)
        c.Set("username", claims.Username)
        c.Set("role", claims.Role)
        
        c.Next()
    }
}
```

- [ ] **Step 3: 实现API网关**

创建 `backend/cmd/api-gateway/main.go`:
```go
package main

import (
    "log"
    "os"
    
    "harmonyos-mdm/internal/middleware"
    "harmonyos-mdm/internal/services"
    
    "github.com/gin-gonic/gin"
)

func main() {
    // 初始化认证服务
    jwtSecret := os.Getenv("JWT_SECRET")
    authService := services.NewAuthService(jwtSecret, 24)
    
    // 设置路由
    router := gin.Default()
    
    // 公共路由
    public := router.Group("/api/v1")
    {
        public.POST("/auth/login", func(c *gin.Context) {
            // 登录逻辑
            c.JSON(200, gin.H{"token": "sample-token"})
        })
    }
    
    // 需要认证的路由
    protected := router.Group("/api/v1")
    protected.Use(middleware.AuthMiddleware(authService))
    {
        // 这里可以代理到其他微服务
        protected.Any("/devices/*proxyPath", func(c *gin.Context) {
            // 代理到设备服务
            c.JSON(200, gin.H{"message": "代理到设备服务"})
        })
        
        protected.Any("/policies/*proxyPath", func(c *gin.Context) {
            // 代理到策略服务
            c.JSON(200, gin.H{"message": "代理到策略服务"})
        })
    }
    
    port := os.Getenv("PORT")
    if port == "" {
        port = "8000"
    }
    
    log.Printf("API网关启动在端口 %s", port)
    if err := router.Run(":" + port); err != nil {
        log.Fatal("服务启动失败:", err)
    }
}
```

- [ ] **Step 4: 测试并提交**

```bash
git add backend/internal/services/auth_service.go backend/internal/middleware/ backend/cmd/api-gateway/
git commit -m "feat: 实现API网关和JWT认证服务"
```

### Task 6: 实现前端管理界面

**Files:**
- Create: `frontend/src/views/devices/DeviceList.vue`
- Create: `frontend/src/views/devices/DeviceDetail.vue`
- Create: `frontend/src/api/devices.js`

- [ ] **Step 1: 创建设备列表页面**

创建 `frontend/src/views/devices/DeviceList.vue`:
```vue
<template>
  <div class="device-list">
    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="设备状态">
          <el-select v-model="filterForm.status" placeholder="选择状态" clearable>
            <el-option label="在线" value="online" />
            <el-option label="离线" value="offline" />
            <el-option label="丢失" value="lost" />
          </el-select>
        </el-form-item>
        <el-form-item label="设备分组">
          <el-select v-model="filterForm.group_id" placeholder="选择分组" clearable>
            <el-option 
              v-for="group in groups" 
              :key="group.id" 
              :label="group.name" 
              :value="group.id" 
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchDevices">搜索</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="device-card">
      <template #header>
        <div class="card-header">
          <span>设备列表</span>
          <el-button type="primary" @click="showAddDialog">添加设备</el-button>
        </div>
      </template>

      <el-table :data="devices" style="width: 100%" v-loading="loading">
        <el-table-column prop="device_sn" label="设备序列号" width="180" />
        <el-table-column prop="device_model" label="设备型号" width="150" />
        <el-table-column prop="manufacturer" label="制造商" width="120" />
        <el-table-column prop="os_version" label="系统版本" width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最后在线" width="180">
          <template #default="{ row }">
            {{ formatDate(row.last_seen_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="viewDevice(row)">查看</el-button>
            <el-button size="small" type="primary" @click="editDevice(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="deleteDevice(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 添加/编辑设备对话框 -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="dialogTitle" 
      width="600px"
    >
      <el-form 
        ref="deviceFormRef" 
        :model="deviceForm" 
        :rules="deviceRules" 
        label-width="100px"
      >
        <el-form-item label="设备序列号" prop="device_sn">
          <el-input v-model="deviceForm.device_sn" placeholder="请输入设备序列号" />
        </el-form-item>
        <el-form-item label="设备型号" prop="device_model">
          <el-input v-model="deviceForm.device_model" placeholder="请输入设备型号" />
        </el-form-item>
        <el-form-item label="制造商" prop="manufacturer">
          <el-input v-model="deviceForm.manufacturer" placeholder="请输入制造商" />
        </el-form-item>
        <el-form-item label="系统版本" prop="os_version">
          <el-input v-model="deviceForm.os_version" placeholder="请输入系统版本" />
        </el-form-item>
        <el-form-item label="IMEI" prop="imei">
          <el-input v-model="deviceForm.imei" placeholder="请输入IMEI" />
        </el-form-item>
        <el-form-item label="MAC地址" prop="mac_address">
          <el-input v-model="deviceForm.mac_address" placeholder="请输入MAC地址" />
        </el-form-item>
        <el-form-item label="设备分组" prop="group_id">
          <el-select v-model="deviceForm.group_id" placeholder="选择分组" clearable>
            <el-option 
              v-for="group in groups" 
              :key="group.id" 
              :label="group.name" 
              :value="group.id" 
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitDeviceForm">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  getDevices, 
  createDevice, 
  updateDevice, 
  deleteDevice as apiDeleteDevice 
} from '@/api/devices'
import { getDeviceGroups } from '@/api/groups'

const loading = ref(false)
const devices = ref([])
const groups = ref([])
const dialogVisible = ref(false)
const dialogTitle = ref('')
const deviceFormRef = ref(null)

const filterForm = ref({
  status: '',
  group_id: ''
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

const deviceForm = ref({
  device_sn: '',
  device_model: '',
  manufacturer: '',
  os_version: '',
  imei: '',
  mac_address: '',
  group_id: ''
})

const deviceRules = {
  device_sn: [
    { required: true, message: '请输入设备序列号', trigger: 'blur' }
  ],
  device_model: [
    { required: true, message: '请输入设备型号', trigger: 'blur' }
  ]
}

const fetchDevices = async () => {
  loading.value = true
  try {
    const params = {
      offset: (pagination.value.page - 1) * pagination.value.pageSize,
      limit: pagination.value.pageSize,
      ...filterForm.value
    }
    
    const response = await getDevices(params)
    devices.value = response.data.devices
    pagination.value.total = response.data.total || response.data.devices.length
  } catch (error) {
    ElMessage.error('获取设备列表失败: ' + error.message)
  } finally {
    loading.value = false
  }
}

const fetchGroups = async () => {
  try {
    const response = await getDeviceGroups()
    groups.value = response.data
  } catch (error) {
    console.error('获取设备分组失败:', error)
  }
}

const resetFilter = () => {
  filterForm.value = {
    status: '',
    group_id: ''
  }
  fetchDevices()
}

const showAddDialog = () => {
  dialogTitle.value = '添加设备'
  deviceForm.value = {
    device_sn: '',
    device_model: '',
    manufacturer: '',
    os_version: '',
    imei: '',
    mac_address: '',
    group_id: ''
  }
  dialogVisible.value = true
}

const viewDevice = (device) => {
  // 跳转到设备详情页
  console.log('查看设备:', device)
}

const editDevice = (device) => {
  dialogTitle.value = '编辑设备'
  deviceForm.value = { ...device }
  dialogVisible.value = true
}

const deleteDevice = async (device) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除设备 ${device.device_sn} 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await apiDeleteDevice(device.id)
    ElMessage.success('删除成功')
    fetchDevices()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败: ' + error.message)
    }
  }
}

const submitDeviceForm = async () => {
  try {
    await deviceFormRef.value.validate()
    
    if (deviceForm.value.id) {
      // 更新设备
      await updateDevice(deviceForm.value.id, deviceForm.value)
      ElMessage.success('更新成功')
    } else {
      // 创建设备
      await createDevice(deviceForm.value)
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    fetchDevices()
  } catch (error) {
    console.error('提交表单失败:', error)
  }
}

const handleSizeChange = (val) => {
  pagination.value.pageSize = val
  fetchDevices()
}

const handlePageChange = (val) => {
  pagination.value.page = val
  fetchDevices()
}

const getStatusType = (status) => {
  const statusMap = {
    online: 'success',
    offline: 'info',
    lost: 'danger'
  }
  return statusMap[status] || 'info'
}

const getStatusText = (status) => {
  const statusMap = {
    online: '在线',
    offline: '离线',
    lost: '丢失'
  }
  return statusMap[status] || status
}

const formatDate = (dateString) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString()
}

onMounted(() => {
  fetchDevices()
  fetchGroups()
})
</script>

<style scoped>
.device-list {
  padding: 20px;
}

.filter-card {
  margin-bottom: 20px;
}

.device-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.el-pagination {
  margin-top: 20px;
  justify-content: flex-end;
}
</style>
```

- [ ] **Step 2: 创建API接口**

创建 `frontend/src/api/devices.js`:
```javascript
import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器 - 添加认证头
api.interceptors.request.use(
  config => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// 响应拦截器 - 处理错误
api.interceptors.response.use(
  response => response,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export const getDevices = (params) => {
  return api.get('/devices', { params })
}

export const getDevice = (id) => {
  return api.get(`/devices/${id}`)
}

export const createDevice = (data) => {
  return api.post('/devices', data)
}

export const updateDevice = (id, data) => {
  return api.put(`/devices/${id}`, data)
}

export const deleteDevice = (id) => {
  return api.delete(`/devices/${id}`)
}

export const updateDeviceStatus = (id, status) => {
  return api.post(`/devices/${id}/status`, { status })
}

export const sendHeartbeat = (deviceSN) => {
  return api.post('/devices/heartbeat', { device_sn: deviceSN })
}
```

- [ ] **Step 3: 配置路由和状态管理**

创建 `frontend/src/router/index.js`:
```javascript
import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/Login.vue')
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/dashboard/Dashboard.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/devices',
    name: 'Devices',
    component: () => import('@/views/devices/DeviceList.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/devices/:id',
    name: 'DeviceDetail',
    component: () => import('@/views/devices/DeviceDetail.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/policies',
    name: 'Policies',
    component: () => import('@/views/policies/PolicyList.vue'),
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  
  if (to.meta.requiresAuth && !token) {
    next('/login')
  } else {
    next()
  }
})

export default router
```

- [ ] **Step 4: 运行前端并提交**

```bash
cd frontend
npm run dev
```

```bash
git add frontend/src/
git commit -m "feat: 实现设备管理前端界面"
```

### Task 7: 实现鸿蒙设备客户端

**Files:**
- Create: `harmonyos/entry/src/main/ets/ability/MainAbility.ets`
- Create: `harmonyos/entry/src/main/ets/services/DeviceService.ets`
- Create: `harmonyos/entry/src/main/ets/components/DeviceRegistration.ets`

- [ ] **Step 1: 实现主Ability**

创建 `harmonyos/entry/src/main/ets/ability/MainAbility.ets`:
```typescript
import Ability from '@ohos.app.ability.UIAbility'
import window from '@ohos.window'

export default class MainAbility extends Ability {
    onCreate(want, launchParam) {
        console.info('MainAbility onCreate')
        globalThis.abilityContext = this.context
    }

    onDestroy() {
        console.info('MainAbility onDestroy')
    }

    onWindowStageCreate(windowStage: window.WindowStage) {
        console.info('MainAbility onWindowStageCreate')
        
        windowStage.loadContent('pages/Index', (err, data) => {
            if (err.code) {
                console.error('Failed to load content. Cause: %{public}s', JSON.stringify(err))
                return
            }
            console.info('Succeeded in loading content. Data: %{public}s', JSON.stringify(data))
        })
    }

    onWindowStageDestroy() {
        console.info('MainAbility onWindowStageDestroy')
    }

    onForeground() {
        console.info('MainAbility onForeground')
    }

    onBackground() {
        console.info('MainAbility onBackground')
    }
}
```

- [ ] **Step 2: 实现设备服务**

创建 `harmonyos/entry/src/main/ets/services/DeviceService.ets`:
```typescript
import deviceInfo from '@ohos.deviceInfo'
import cryptoFramework from '@ohos.security.cryptoFramework'
import http from '@ohos.net.http'
import { BusinessError } from '@ohos.base'

interface DeviceRegistration {
    deviceSn: string
    deviceModel: string
    osVersion: string
    manufacturer: string
    imei: string
    macAddress: string
}

interface ServerResponse {
    code: number
    message: string
    data: any
}

class DeviceService {
    private baseUrl: string = 'https://mdm-server.example.com/api/v1'
    private deviceSn: string = ''

    constructor() {
        this.deviceSn = this.generateDeviceSN()
    }

    generateDeviceSN(): string {
        // 基于设备信息生成唯一序列号
        const sn = `HM-${deviceInfo.productModel}-${deviceInfo.serialNumber}`
        return sn
    }

    getDeviceInfo(): DeviceRegistration {
        return {
            deviceSn: this.deviceSn,
            deviceModel: deviceInfo.productModel,
            osVersion: deviceInfo.osVersion,
            manufacturer: deviceInfo.manufacturer,
            imei: deviceInfo.imei,
            macAddress: deviceInfo.macAddress
        }
    }

    async registerDevice(): Promise<boolean> {
        try {
            const deviceInfo = this.getDeviceInfo()
            
            const httpRequest = http.createHttp()
            const response = await httpRequest.request(
                `${this.baseUrl}/devices/`,
                {
                    method: http.RequestMethod.POST,
                    header: {
                        'Content-Type': 'application/json'
                    },
                    extraData: JSON.stringify(deviceInfo),
                    connectTimeout: 10000,
                    readTimeout: 10000
                }
            )
            
            httpRequest.destroy()
            
            if (response.responseCode === 201 || response.responseCode === 200) {
                const result: ServerResponse = JSON.parse(response.result as string)
                console.info('设备注册成功:', result.message)
                return true
            } else {
                console.error('设备注册失败:', response.responseCode)
                return false
            }
        } catch (error) {
            const err = error as BusinessError
            console.error('设备注册异常:', err.message)
            return false
        }
    }

    async sendHeartbeat(): Promise<boolean> {
        try {
            const httpRequest = http.createHttp()
            const response = await httpRequest.request(
                `${this.baseUrl}/devices/heartbeat`,
                {
                    method: http.RequestMethod.POST,
                    header: {
                        'Content-Type': 'application/json'
                    },
                    extraData: JSON.stringify({ device_sn: this.deviceSn }),
                    connectTimeout: 5000,
                    readTimeout: 5000
                }
            )
            
            httpRequest.destroy()
            
            return response.responseCode === 200
        } catch (error) {
            console.error('心跳发送失败:', error)
            return false
        }
    }

    async getAppliedPolicies(): Promise<any[]> {
        try {
            const httpRequest = http.createHttp()
            const response = await httpRequest.request(
                `${this.baseUrl}/devices/${this.deviceSn}/policies`,
                {
                    method: http.RequestMethod.GET,
                    header: {
                        'Content-Type': 'application/json'
                    },
                    connectTimeout: 10000,
                    readTimeout: 10000
                }
            )
            
            httpRequest.destroy()
            
            if (response.responseCode === 200) {
                const result: ServerResponse = JSON.parse(response.result as string)
                return result.data || []
            }
            
            return []
        } catch (error) {
            console.error('获取策略失败:', error)
            return []
        }
    }

    async applyPolicy(policy: any): Promise<boolean> {
        try {
            // 根据策略类型应用不同的配置
            switch (policy.type) {
                case 'wifi':
                    return await this.applyWifiPolicy(policy.config)
                case 'vpn':
                    return await this.applyVpnPolicy(policy.config)
                case 'security':
                    return await this.applySecurityPolicy(policy.config)
                case 'system':
                    return await this.applySystemPolicy(policy.config)
                default:
                    console.warn('不支持的策略类型:', policy.type)
                    return false
            }
        } catch (error) {
            console.error('应用策略失败:', error)
            return false
        }
    }

    private async applyWifiPolicy(config: any): Promise<boolean> {
        // 应用WiFi配置
        console.info('应用WiFi策略:', config.ssid)
        // 这里需要调用鸿蒙系统API来配置WiFi
        return true
    }

    private async applyVpnPolicy(config: any): Promise<boolean> {
        // 应用VPN配置
        console.info('应用VPN策略:', config.server)
        return true
    }

    private async applySecurityPolicy(config: any): Promise<boolean> {
        // 应用安全策略
        console.info('应用安全策略')
        return true
    }

    private async applySystemPolicy(config: any): Promise<boolean> {
        // 应用系统设置策略
        console.info('应用系统策略')
        return true
    }
}

export default new DeviceService()
```

- [ ] **Step 3: 实现设备注册UI**

创建 `harmonyos/entry/src/main/ets/components/DeviceRegistration.ets`:
```typescript
import router from '@ohos.router'
import promptAction from '@ohos.promptAction'
import DeviceService from '../services/DeviceService'

@Component
struct DeviceRegistration {
    @State isLoading: boolean = false
    @State registrationStatus: string = '未注册'
    @State isRegistered: boolean = false

    async aboutToAppear() {
        // 检查设备是否已注册
        // 可以从本地存储读取注册状态
    }

    async registerDevice() {
        this.isLoading = true
        this.registrationStatus = '正在注册...'
        
        try {
            const success = await DeviceService.registerDevice()
            
            if (success) {
                this.registrationStatus = '注册成功'
                this.isRegistered = true
                
                // 保存注册状态到本地存储
                
                promptAction.showToast({
                    message: '设备注册成功',
                    duration: 2000
                })
                
                // 跳转到主页面
                router.replaceUrl({
                    url: 'pages/Main'
                })
            } else {
                this.registrationStatus = '注册失败'
                promptAction.showToast({
                    message: '设备注册失败，请检查网络连接',
                    duration: 3000
                })
            }
        } catch (error) {
            this.registrationStatus = '注册异常'
            console.error('设备注册异常:', error)
        } finally {
            this.isLoading = false
        }
    }

    build() {
        Column() {
            Text('鸿蒙MDM客户端')
                .fontSize(24)
                .fontWeight(FontWeight.Bold)
                .margin({ top: 50, bottom: 30 })
            
            Image($r('app.media.icon'))
                .width(100)
                .height(100)
                .margin({ bottom: 30 })
            
            Text('设备序列号:')
                .fontSize(16)
                .margin({ bottom: 10 })
            
            Text(DeviceService.generateDeviceSN())
                .fontSize(14)
                .fontColor(Color.Gray)
                .margin({ bottom: 30 })
            
            Text(this.registrationStatus)
                .fontSize(14)
                .fontColor(this.isRegistered ? Color.Green : Color.Red)
                .margin({ bottom: 30 })
            
            Button('注册设备')
                .width('80%')
                .height(50)
                .enabled(!this.isLoading && !this.isRegistered)
                .onClick(() => {
                    this.registerDevice()
                })
                .margin({ bottom: 20 })
            
            if (this.isLoading) {
                Progress({ type: ProgressType.Linear })
                    .width('80%')
                    .margin({ top: 20 })
            }
            
            if (this.isRegistered) {
                Button('进入管理')
                    .width('80%')
                    .height(50)
                    .onClick(() => {
                        router.replaceUrl({
                            url: 'pages/Main'
                        })
                    })
                    .margin({ top: 20 })
            }
        }
        .width('100%')
        .height('100%')
        .justifyContent(FlexAlign.Center)
        .alignItems(HorizontalAlign.Center)
    }
}
```

- [ ] **Step 4: 构建并测试鸿蒙应用**

```bash
cd harmonyos
# 使用DevEco Studio打开项目
# 或者使用命令行构建
hvigorw assembleHap
```

```bash
git add harmonyos/entry/src/main/ets/
git commit -m "feat: 实现鸿蒙设备客户端注册和通信"
```

### Task 8: 集成测试和部署配置

**Files:**
- Create: `backend/docker-compose.prod.yml`
- Create: `backend/Dockerfile`
- Create: `frontend/Dockerfile`
- Create: `scripts/deploy.sh`

- [ ] **Step 1: 创建生产环境Docker配置**

创建 `backend/Dockerfile`:
```dockerfile
# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/device-service ./cmd/device-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/policy-service ./cmd/policy-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api-gateway ./cmd/api-gateway

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装必要的包
RUN apk --no-cache add ca-certificates

# 从构建阶段复制二进制文件
COPY --from=builder /app/device-service .
COPY --from=builder /app/policy-service .
COPY --from=builder /app/api-gateway .

# 复制配置文件
COPY configs/ ./configs/

# 暴露端口
EXPOSE 8080 8081 8000

# 启动脚本
CMD ["./api-gateway"]
```

创建 `frontend/Dockerfile`:
```dockerfile
# 构建阶段
FROM node:18-alpine AS builder

WORKDIR /app

# 复制package.json
COPY package*.json ./

# 安装依赖
RUN npm ci --only=production

# 复制源代码
COPY . .

# 构建应用
RUN npm run build

# 运行阶段
FROM nginx:alpine

# 复制构建产物
COPY --from=builder /app/dist /usr/share/nginx/html

# 复制nginx配置
COPY nginx.conf /etc/nginx/nginx.conf

# 暴露端口
EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
```

- [ ] **Step 2: 创建生产环境Docker Compose**

创建 `backend/docker-compose.prod.yml`:
```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: mdm_db
      POSTGRES_USER: mdm_user
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    restart: always
    networks:
      - mdm-network

  redis:
    image: redis:7-alpine
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    restart: always
    networks:
      - mdm-network

  mqtt:
    image: eclipse-mosquitto:2
    ports:
      - "1883:1883"
      - "9001:9001"
    volumes:
      - ./configs/mosquitto.conf:/mosquitto/config/mosquitto.conf
      - mosquitto_data:/mosquitto/data
      - mosquitto_log:/mosquitto/log
    restart: always
    networks:
      - mdm-network

  device-service:
    build:
      context: .
      dockerfile: Dockerfile
    command: ["./device-service"]
    environment:
      DB_HOST: postgres
      DB_PORT: "5432"
      DB_USER: mdm_user
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: mdm_db
      REDIS_HOST: redis
      REDIS_PORT: "6379"
      MQTT_BROKER: mqtt:1883
    depends_on:
      - postgres
      - redis
      - mqtt
    restart: always
    networks:
      - mdm-network

  policy-service:
    build:
      context: .
      dockerfile: Dockerfile
    command: ["./policy-service"]
    environment:
      DB_HOST: postgres
      DB_PORT: "5432"
      DB_USER: mdm_user
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: mdm_db
      REDIS_HOST: redis
      REDIS_PORT: "6379"
    depends_on:
      - postgres
      - redis
    restart: always
    networks:
      - mdm-network

  api-gateway:
    build:
      context: .
      dockerfile: Dockerfile
    command: ["./api-gateway"]
    ports:
      - "80:8000"
    environment:
      JWT_SECRET: ${JWT_SECRET}
      DEVICE_SERVICE_URL: http://device-service:8080
      POLICY_SERVICE_URL: http://policy-service:8081
    depends_on:
      - device-service
      - policy-service
    restart: always
    networks:
      - mdm-network

  frontend:
    build:
      context: ../frontend
      dockerfile: Dockerfile
    ports:
      - "8080:80"
    depends_on:
      - api-gateway
    restart: always
    networks:
      - mdm-network

volumes:
  postgres_data:
  redis_data:
  mosquitto_data:
  mosquitto_log:

networks:
  mdm-network:
    driver: bridge
```

- [ ] **Step 3: 创建部署脚本**

创建 `scripts/deploy.sh`:
```bash
#!/bin/bash

set -e

echo "开始部署鸿蒙MDM系统..."

# 检查环境变量
if [ -z "$DB_PASSWORD" ] || [ -z "$JWT_SECRET" ]; then
    echo "错误: 请设置DB_PASSWORD和JWT_SECRET环境变量"
    exit 1
fi

# 创建.env文件
cat > .env << EOF
DB_PASSWORD=$DB_PASSWORD
JWT_SECRET=$JWT_SECRET
EOF

# 构建并启动服务
echo "构建Docker镜像..."
docker-compose -f backend/docker-compose.prod.yml build

echo "启动服务..."
docker-compose -f backend/docker-compose.prod.yml up -d

echo "等待服务启动..."
sleep 30

# 运行数据库迁移
echo "运行数据库迁移..."
docker-compose -f backend/docker-compose.prod.yml exec device-service \
    ./migrate -path ./migrations -database "postgres://mdm_user:$DB_PASSWORD@postgres:5432/mdm_db?sslmode=disable" up

echo "部署完成!"
echo "管理界面: http://localhost:8080"
echo "API网关: http://localhost:80"
echo "MQTT Broker: mqtt://localhost:1883"
```

给脚本添加执行权限:
```bash
chmod +x scripts/deploy.sh
```

- [ ] **Step 4: 编写集成测试**

创建 `backend/integration/integration_test.go`:
```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"
)

func TestDeviceRegistration(t *testing.T) {
    baseURL := "http://localhost:8000/api/v1"
    
    // 测试设备注册
    deviceData := map[string]interface{}{
        "device_sn":     "TEST-INTEGRATION-001",
        "device_model":  "HarmonyOS Test Device",
        "os_version":    "HarmonyOS 4.0",
        "manufacturer":  "Test Manufacturer",
        "imei":          "123456789012346",
        "mac_address":   "11:22:33:44:55:66",
    }
    
    jsonData, _ := json.Marshal(deviceData)
    
    resp, err := http.Post(
        baseURL+"/devices/",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    
    if err != nil {
        t.Fatalf("请求失败: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
        t.Errorf("期望状态码 201 或 200, 得到 %d", resp.StatusCode)
    }
    
    // 解析响应
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    
    t.Logf("设备注册响应: %+v", response)
}

func TestDeviceHeartbeat(t *testing.T) {
    baseURL := "http://localhost:8000/api/v1"
    
    // 测试心跳
    heartbeatData := map[string]interface{}{
        "device_sn": "TEST-INTEGRATION-001",
    }
    
    jsonData, _ := json.Marshal(heartbeatData)
    
    resp, err := http.Post(
        baseURL+"/devices/heartbeat",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    
    if err != nil {
        t.Fatalf("请求失败: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        t.Errorf("期望状态码 200, 得到 %d", resp.StatusCode)
    }
}
```

- [ ] **Step 5: 运行集成测试并提交**

```bash
cd backend
go test ./integration/... -v

# 部署到生产环境
./scripts/deploy.sh
```

```bash
git add backend/Dockerfile frontend/Dockerfile backend/docker-compose.prod.yml scripts/
git commit -m "feat: 添加生产环境部署配置和集成测试"
```

## 实施时间线

### 阶段1 MVP核心（12-16周）
- **第1-2周**：任务1 - 项目环境搭建
- **第3-4周**：任务2 - 数据模型和数据访问层
- **第5-8周**：任务3 - 设备管理服务
- **第9-10周**：任务4 - 策略管理服务
- **第11-12周**：任务5 - API网关和认证
- **第13-14周**：任务6 - 前端管理界面
- **第15-16周**：任务7-8 - 鸿蒙客户端和部署

## 资源需求

### 开发团队
- 后端开发工程师（2人）
- 前端开发工程师（1人）
- 鸿蒙开发工程师（1人）
- DevOps/测试工程师（1人）

### 基础设施
- 开发环境：Docker Desktop
- 测试环境：Kubernetes集群或Docker Swarm
- 生产环境：云服务器（华为云/阿里云）

### 预算估算
- 人力成本：5人 × 4个月
- 云服务费用：约5000-10000元/月
- 软件许可证：开源软件为主

## 风险管理

### 技术风险
1. **鸿蒙API兼容性**：使用兼容性测试矩阵，支持多个鸿蒙版本
2. **性能问题**：进行压力测试，优化数据库查询和缓存策略
3. **安全漏洞**：定期安全审计，使用OWASP安全编码实践

### 项目风险
1. **进度延迟**：采用敏捷开发，每两周进行迭代评审
2. **需求变更**：建立变更控制流程，评估影响后实施
3. **人员变动**：编写详细技术文档，进行代码审查

## 成功标准

### 功能性标准
- 设备注册成功率 > 99.5%
- 策略下发延迟 < 5秒
- 系统可用性 > 99.9%

### 非功能性标准
- 支持1000+并发设备连接
- 平均响应时间 < 500ms
- 数据备份恢复时间 < 4小时

## 下一步行动

1. **立即行动**：
   - 组建开发团队
   - 设置项目管理工具（Jira/Trello）
   - 搭建开发环境

2. **第一周**：
   - 完成技术选型确认
   - 创建项目仓库和CI/CD流水线
   - 开始任务1实施

3. **持续改进**：
   - 每日站会同步进度
   - 每周迭代评审和回顾
   - 持续集成和部署