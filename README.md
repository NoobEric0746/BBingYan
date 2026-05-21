# BBingYan

简单论坛系统，采用前后端分离单仓库结构。

## Monorepo Structure

- `frontend/`：React + Vite + TypeScript 前端，包含用户前台与 `/admin` 管理后台路由
- `backend/`：Go + Gin + GORM 后端服务
- `docs/`：架构、接口、数据库与开发文档

## Tech Stack

### Frontend
- React 18+
- Vite 5+
- TypeScript 5+
- React Router
- Zustand
- Axios
- React Hook Form
- Zod
- Tailwind CSS
- TanStack Query

### Backend
- Go 1.23+
- Gin
- GORM
- PostgreSQL 16
- Redis 7
- golang-jwt/jwt
- golang-migrate 或 Atlas（二选一，推荐前期用 SQL 迁移文件）
- zap（日志）
- viper（配置管理，可选）

## First Phase Scope

1. 建立单仓库目录结构
2. 约定前后端技术依赖
3. 设计核心数据表
4. 规划 JWT 与角色权限
5. 准备本地 PostgreSQL + Redis 开发环境

详细设计见 `docs/`。
