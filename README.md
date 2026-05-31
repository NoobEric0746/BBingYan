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

## Current Development Progress

### Frontend
- 已完成用户端首页界面
- 已完成注册、登录、发帖三块基础交互界面
- 已接入真实后端请求：注册、登录、获取当前用户、发帖、帖子列表
- 已支持本地 token 保存与刷新后登录态恢复
- 当前前端通过 `VITE_API_BASE_URL` 配置后端地址，本地开发默认使用 `http://127.0.0.1:8081/api/v1`

### Backend
- 已提供最小联调版接口：`/auth/register`、`/auth/login`、`/me`、`/posts`
- 当前后端数据仍为内存存储，重启服务后会丢失
- 当前认证为本地简化 token 方案，用于前后端联调
- PostgreSQL、Redis、JWT、RBAC、审核流仍按 `docs/` 方案继续落地

## Design Documents

- `docs/ARCHITECTURE.md`：整体架构与分层说明
- `docs/DATABASE_SCHEMA.md`：核心数据表设计
- `docs/AUTH_RBAC.md`：认证与权限模型
- `docs/DEV_SETUP.md`：本地开发环境与配置建议
- `docs/API_DESIGN.md`：接口设计、请求响应约定与首版 API 清单
