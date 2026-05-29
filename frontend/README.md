# HarmonyOS MDM 管理控制台

HarmonyOS MDM 系统的 Web 管理控制台，基于 Vue 3 + TypeScript + Vite 构建，用于设备管理、策略配置与下发。

## 技术栈

- **Vue 3**（`<script setup>` SFC）
- **TypeScript**
- **Vite** — 构建与开发服务器
- **Element Plus** — UI 组件库
- **Pinia** — 状态管理
- **Vue Router** — 路由
- **Axios** — 与后端 API 网关通信

## 开发

```bash
npm install      # 安装依赖
npm run dev      # 启动开发服务器
npm run build    # 生产构建
```

后端 API 网关默认运行在 `:8000`，所有业务请求经 `/api/v1` 访问，详见项目根目录 `README.md`。
