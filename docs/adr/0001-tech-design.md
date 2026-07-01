# ADR 0001: 技术选型决策

- **日期**: 2026-07-02
- **状态**: 已采纳

## 背景

需要构建一个内部使用的 Paste Dashboard，支持匿名创建、持久化存储、列表浏览和内容搜索。

## 决策

采用以下技术栈：

### 后端：Python + Flask + SQLite

- **Flask** — 轻量级 Web 框架，适合小型内部工具，快速开发。
- **SQLite** — 零配置嵌入式数据库，无需单独部署数据库服务，满足内部单机运行需求。
- **APScheduler** — 用于后台定时清理过期 paste。

### 前端：React

- 使用 Create React App / Vite 脚手架。
- 纯前端 SPA，通过 REST API 与后端通信。
- 单页应用体验，列表、详情、创建页面无刷新切换。

### 项目结构：Monorepo

同一 Git 仓库下以子目录隔离前后端：

```
/backend     — Flask + SQLite REST API
/frontend    — React SPA
```

不采用 monorepo 工具（如 Turborepo、Nx），保持简单。

## 备选方案

| 方案 | 理由被否 |
|------|----------|
| Node.js (Express) | 团队技术栈以 Python 为主 |
| PostgreSQL | 对于单机内部工具过于重量，SQLite 足够 |
| Next.js 全栈 | 引入不必要的复杂度 |
| Python + Django | 对于只有 3-4 个 API 的小应用，Django 过于重型 |

## 影响

- 需要处理 CORS（前后端分离开发时）。
- 需要 Python 3.9+ 和 Node.js 18+ 运行环境。
- SQLite 并发写入性能有限，但对于内部使用场景完全够用。
