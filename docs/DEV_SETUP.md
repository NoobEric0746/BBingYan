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

## Next Recommended Files

后续建议补齐：
- `backend/.env.example`
- `frontend/.env.example`
- `backend/migrations/001_init.sql`
- `backend/cmd/server/main.go`
