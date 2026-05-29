# 策略管理服务

策略管理服务提供策略的CRUD操作和设备策略关联功能。

## 功能特性

- 策略创建、查询、更新、删除
- 策略配置验证（WiFi、VPN、安全、系统）
- 设备策略关联管理
- RESTful API接口

## API端点

- `POST /api/v1/policies/` - 创建策略
- `GET /api/v1/policies/` - 获取所有策略
- `GET /api/v1/policies/:id` - 获取单个策略
- `PUT /api/v1/policies/:id` - 更新策略
- `DELETE /api/v1/policies/:id` - 删除策略
- `POST /api/v1/policies/:id/devices/:device_id` - 应用策略到设备
- `DELETE /api/v1/policies/:id/devices/:device_id` - 从设备移除策略
- `GET /api/v1/policies/devices/:device_id` - 获取设备的所有策略

## 环境变量

- `DB_HOST` - 数据库主机
- `DB_PORT` - 数据库端口
- `DB_USER` - 数据库用户
- `DB_PASSWORD` - 数据库密码
- `DB_NAME` - 数据库名称
- `PORT` - 服务端口（默认8081）

## 运行服务

```bash
go run cmd/policy-service/main.go
```
