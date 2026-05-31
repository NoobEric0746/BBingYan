# Local Development Setup

## Services

本地开发依赖：
- PostgreSQL 16
- Redis 7

## Docker Compose

根目录已提供 `docker-compose.yml`。

### 默认连接信息

#### PostgreSQL
- Host: `127.0.0.1`
- Port: `5432`
- Database: `bbingyan`
- Username: `bbingyan`
- Password: `bbingyan_dev_password`

#### Redis
- Host: `127.0.0.1`
- Port: `6379`

## Environment Variables Suggestion

### Backend
```env
APP_ENV=development
APP_PORT=8080
APP_BASE_URL=http://localhost:8080

POSTGRES_HOST=127.0.0.1
POSTGRES_PORT=5432
POSTGRES_DB=bbingyan
POSTGRES_USER=bbingyan
POSTGRES_PASSWORD=bbingyan_dev_password
POSTGRES_SSLMODE=disable

REDIS_ADDR=127.0.0.1:6379
REDIS_PASSWORD=
REDIS_DB=0

JWT_ISSUER=bbingyan
JWT_ACCESS_SECRET=change-me-access
JWT_REFRESH_SECRET=change-me-refresh
JWT_ACCESS_TTL=2h
JWT_REFRESH_TTL=168h

UPLOAD_DIR=./storage
MAX_UPLOAD_SIZE_MB=5
```

### Frontend
```env
VITE_API_BASE_URL=http://127.0.0.1:8081/api/v1
```

说明：
- 当前本地开发默认使用 `8081`，因为 `8080` 可能仍被旧版后端占用
- 若新版后端已切回 `8080`，可同步修改该地址

## Recommended Startup Order

1. 启动 PostgreSQL 和 Redis
2. 执行数据库迁移
3. 启动后端服务
4. 启动前端服务

## Suggested Commands

### Start infrastructure
```bash
docker compose up -d
```

### Stop infrastructure
```bash
docker compose down
```

## Current Local Debug Status

当前仓库已完成一套最小联调链路：

- 前端可执行注册
- 前端可执行登录
- 登录后可获取当前用户
- 登录后可执行发帖
- 前端可读取帖子列表

当前限制：
- 后端仍为内存存储，重启即清空数据
- 尚未接入 PostgreSQL 持久化
- 尚未接入 Redis refresh token
- 尚未实现真正的 JWT 与 RBAC 中间件

## Next Recommended Files

后续建议补齐：
- `backend/.env.example`
- `frontend/.env.example`
- `backend/migrations/001_init.sql`
- `backend/internal/handlers/*.go`
- `backend/internal/services/*.go`
- `backend/internal/repository/*.go`
