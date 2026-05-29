# 版本管理

## 当前版本信息

- **当前版本**: v1.0.0
- **版本标签**: v1.0.0
- **分支**: main

## 版本历史

### v1.0.0 (2026-05-29)
**初始版本：HarmonyOS MDM 系统**
- 初始化项目仓库（干净初始提交）
- backend：Go 微服务（api-gateway / device-service / policy-service）
- 设备管理：注册、分组、心跳、状态、按分组查询
- 策略管理：策略增删改查与下发到设备
- 认证授权：基于 JWT 的登录与接口鉴权
- frontend：Vue 3 + Element Plus 管理控制台
- harmonyos：鸿蒙客户端骨架
- docs：分层设计方案与 Phase 1 实施计划

## 版本标签

```bash
# 查看所有标签
git tag -l

# 查看特定标签信息
git show v1.0.0
```

## 版本升级流程

### 1. 准备新版本
```bash
# 确保所有更改已提交
git status

# 创建新的版本分支（如果需要）
git checkout -b release/v1.1.0
```

### 2. 测试和验证
```bash
# 运行测试（如果有）
# 验证功能
# 检查文档
```

### 3. 合并和发布
```bash
# 合并到主分支
git checkout main
git merge release/v1.1.0

# 创建版本标签
git tag -a v1.1.0 -m "版本1.1.0：描述"

# 删除发布分支
git branch -d release/v1.1.0
```

### 4. 推送到远程
```bash
# 如果有远程仓库
git push origin main
git push origin v1.1.0
```

## 版本命名规范

遵循语义化版本 (SemVer):
- **主版本号** (vX.0.0): 重大变更，不兼容更新
- **次版本号** (v1.X.0): 新功能，向后兼容
- **修订号** (v1.0.X): Bug修复，向后兼容

## 版本检查

### 查看当前版本
```bash
git describe --tags --always
```

### 查看版本差异
```bash
# 比较两个版本
git diff v1.0.0 v1.1.0

# 查看版本间的提交
git log v1.0.0..v1.1.0 --oneline
```

## 回滚版本

### 回滚到特定版本
```bash
# 创建回滚分支
git checkout -b rollback/v1.0.0

# 重置到特定版本
git reset --hard v1.0.0

# 或者使用revert（更安全）
git revert v1.1.0
```

### 删除版本标签
```bash
# 删除本地标签
git tag -d v1.1.0

# 删除远程标签
git push origin :refs/tags/v1.1.0
```

## 版本备份

### 创建备份分支
```bash
# 备份当前状态
git branch backup/$(date +%Y%m%d)
```

### 导出版本
```bash
# 导出为压缩包
git archive --format=zip --output=backup-v1.0.0.zip v1.0.0
```

## 常用版本命令

```bash
# 查看所有版本
git tag -l

# 查看版本详细信息
git show v1.0.0

# 查看版本间的差异
git diff v1.0.0 HEAD --stat

# 查看版本文件列表
git ls-tree -r --name-only v1.0.0
```