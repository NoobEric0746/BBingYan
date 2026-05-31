# Architecture

## Overall

项目采用前后端分离的单仓库结构：

```text
BBingYan/
├── frontend/                  # React 应用（用户端 + 管理端路由）
├── backend/                   # Go API 服务
├── docs/                      # 架构/接口/数据库文档
├── docker-compose.yml         # 本地 PostgreSQL + Redis
├── .gitignore
└── README.md
```

## Frontend Dependency Agreement

- `react` / `react-dom`：UI 渲染
- `vite`：构建与开发服务器
- `typescript`：类型系统
- `react-router-dom`：路由与 `/admin` 管理后台路由拆分
- `zustand`：轻量全局状态管理
- `@tanstack/react-query`：服务端状态缓存、分页、列表请求管理
- `axios`：HTTP 请求封装
- `react-hook-form` + `zod`：表单与校验
- `tailwindcss`：快速构建界面

## Backend Dependency Agreement

- `gin-gonic/gin`：HTTP 路由与中间件
- `gorm.io/gorm`：ORM
- `gorm.io/driver/postgres`：PostgreSQL 驱动
- `redis/go-redis`：Redis 客户端
- `golang-jwt/jwt/v5`：JWT 签发与校验
- `bcrypt`：密码哈希
- `uber-go/zap`：结构化日志
- `google/uuid`：业务主键或外部资源标识

## Layering

### Backend
- `cmd/server`：程序入口
- `internal/config`：配置
- `internal/models`：数据模型
- `internal/repository`：数据库访问
- `internal/services`：业务逻辑
- `internal/handlers`：HTTP 接口
- `internal/middleware`：JWT、RBAC、日志、恢复、限流
- `migrations`：数据库迁移 SQL

### Frontend
- `src/app`：应用初始化、路由、布局
- `src/features/auth`：登录、注册、当前用户
- `src/features/posts`：帖子与回复
- `src/features/admin`：审核与分类管理
- `src/shared`：通用组件、请求工具、类型、hooks

## Current Frontend Status

当前代码中的前端仍处于首版联调阶段：

- 已完成首页主界面与基础视觉样式
- 已完成注册、登录、发帖三个用户入口
- 已完成与后端最小接口的请求联调
- 当前界面逻辑主要集中在 `src/app/App.tsx`
- `src/features/auth`、`src/features/posts`、`src/features/admin`、`src/shared` 目录已预留，后续建议逐步拆分页面、状态与请求逻辑

后续建议：
- 引入 `react-router-dom` 拆分独立页面
- 抽离 API 请求层与 token 管理
- 将表单逻辑迁移到 `features` 目录
- 再接入管理后台与回复功能

## Search Strategy

首版使用 PostgreSQL 原生能力：
- 标题/内容 `ILIKE`
- 可升级为 PostgreSQL 全文检索 `tsvector`
- 暂不引入 Elasticsearch

## Upload Strategy

首版上传保存到本地磁盘：
- 用户头像
- 帖子附件/图片

数据库中保存文件路径、原始文件名、MIME、大小、上传人。
