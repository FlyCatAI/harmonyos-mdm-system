# Git 分支管理策略

## 当前状态

- **主分支**: `main`
- **当前版本**: `v1.0.0`
- **初始版本标签**: `v1.0.0` - 初始化 HarmonyOS MDM 系统仓库

## 分支策略

### 主要分支
- **main** - 稳定版本分支，用于生产环境
- **develop** - 开发分支，用于集成新功能

### 功能分支
- **feature/device-management** - 设备管理相关功能
- **feature/policy-management** - 策略管理与下发
- **feature/auth** - 认证与权限
- **feature/harmonyos-client** - 鸿蒙客户端
- **feature/web-console** - Web 管理控制台

### 修复分支
- **hotfix/urgent-fix** - 生产环境紧急修复
- **bugfix/<描述>** - 常规缺陷修复

## 工作流程

### 1. 开发新功能
```bash
# 创建功能分支
git checkout -b feature/device-management main

# 开发完成后合并
git checkout main
git merge feature/device-management
git branch -d feature/device-management
```

### 2. 修复 bug
```bash
# 创建修复分支
git checkout -b bugfix/heartbeat-timeout main

# 修复完成后合并
git checkout main
git merge bugfix/heartbeat-timeout
git branch -d bugfix/heartbeat-timeout
```

### 3. 发布新版本
```bash
# 创建发布分支
git checkout -b release/v1.1.0 main

# 测试和修复
git checkout main
git merge release/v1.1.0
git branch -d release/v1.1.0

# 打标签
git tag -a v1.1.0 -m "版本1.1.0：策略下发能力增强"
```

## 版本管理

### 语义化版本 (SemVer)
- **主版本号** (vX.0.0): 不兼容的 API 更改
- **次版本号** (v1.X.0): 向后兼容的新功能
- **修订号** (v1.0.X): 向后兼容的问题修复

### 标签
- `v1.0.0` - 初始版本：设备管理、策略管理、JWT 认证骨架
- `v1.1.0` - 计划：策略下发与合规上报完善
- `v1.2.0` - 计划：鸿蒙客户端深度集成（应用管理、远程操作）
- `v2.0.0` - 计划：微服务架构演进与 MQTT 实时通道

## 常用命令

### 查看状态
```bash
git status          # 查看工作区状态
git log --oneline   # 查看提交历史
git tag -l          # 查看所有标签
```

### 分支操作
```bash
git branch                  # 查看本地分支
git branch -a               # 查看所有分支
git checkout -b <branch>    # 创建并切换分支
git branch -d <branch>      # 删除分支
```

### 合并操作
```bash
git merge <branch>          # 合并分支
git rebase <branch>         # 变基操作
```

### 标签操作
```bash
git tag -a <tag> -m "message"   # 创建标签
git push origin <tag>           # 推送标签
git tag -d <tag>                # 删除标签
```

## 提交规范

### 提交消息格式
```
<类型>(<范围>): <描述>

[可选的正文]

[可选的脚注]
```

### 类型
- **feat**: 新功能
- **fix**: 修复 bug
- **docs**: 文档更新
- **style**: 代码格式（不影响功能）
- **refactor**: 重构
- **test**: 添加测试
- **chore**: 构建/工具链更改

### 示例
```
feat(device): 支持按分组查询设备

- 新增 GET /api/v1/devices/group/:group_id 接口
- repository 层补充分组查询
- 增加处理器单元测试

Closes #12
```

## 当前任务

### 近期目标
1. **v1.1.0** - 策略下发与合规
   - 完善策略到设备的下发状态机
   - 设备合规状态上报
   - 策略变更审计日志

2. **v1.2.0** - 鸿蒙客户端集成
   - 应用管理（安装/卸载/黑白名单）
   - 远程操作（锁定、清除、定位）
   - 鸿蒙系统特性深度对接

3. **v2.0.0** - 架构演进
   - API 网关真实反向代理
   - 基于 MQTT 的实时指令通道
   - 服务可观测性（日志、指标、追踪）

## 最佳实践

1. **频繁提交**: 小步提交，便于回滚
2. **清晰提交**: 编写清晰的提交消息
3. **定期合并**: 定期将 develop 分支合并到 main
4. **代码审查**: 重要更改需要审查
5. **测试验证**: 提交前确保 `go build ./...` 与相关测试通过

## 备份策略

- **本地备份**: Git 仓库在本地
- **远程备份**: 建议推送到 GitHub/Gitee/GitLab
- **定期备份**: 使用 `git push` 定期同步
