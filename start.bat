@echo off
setlocal EnableExtensions EnableDelayedExpansion
chcp 65001 >nul

cd /d "%~dp0"

set "ROOT_DIR=%cd%"
set "BACKEND_DIR=%ROOT_DIR%\backend"
set "FRONTEND_DIR=%ROOT_DIR%\frontend"
set "BACKEND_ENTRY=%BACKEND_DIR%\cmd\server\main.go"
set "FRONTEND_PACKAGE=%FRONTEND_DIR%\package.json"
set "BACKEND_LOG=%ROOT_DIR%\backend.log"
set "BACKEND_ERR_LOG=%ROOT_DIR%\backend.err.log"
set "FRONTEND_LOG=%ROOT_DIR%\frontend.log"
set "FRONTEND_ERR_LOG=%ROOT_DIR%\frontend.err.log"
set "INFRA_OK=0"

echo [INFO] 工作目录: %cd%

if not exist "%BACKEND_ENTRY%" (
    echo [ERROR] 未找到后端启动入口: %BACKEND_ENTRY%
    echo [ERROR] 当前仓库还不能启动后端服务。
    exit /b 1
)

if not exist "%FRONTEND_PACKAGE%" (
    echo [ERROR] 未找到前端 package.json: %FRONTEND_PACKAGE%
    echo [ERROR] 当前仓库还不能启动前端服务。
    exit /b 1
)

where docker >nul 2>nul
if errorlevel 1 (
    echo [WARN] 未找到 Docker，跳过 PostgreSQL 和 Redis 启动。
    goto :skip_infra
)

where docker-compose >nul 2>nul
if errorlevel 1 (
    docker compose version >nul 2>nul
    if errorlevel 1 (
        echo [ERROR] 未找到 docker compose，请确认 Docker Desktop 已正确安装。
        exit /b 1
    )
    set "COMPOSE_CMD=docker compose"
) else (
    set "COMPOSE_CMD=docker-compose"
)

echo [INFO] 使用 Compose 命令: !COMPOSE_CMD!

if not exist "docker-compose.yml" (
    echo [ERROR] 当前目录下未找到 docker-compose.yml
    exit /b 1
)

echo [STEP] 启动 PostgreSQL 和 Redis...
call !COMPOSE_CMD! up -d
if errorlevel 1 (
    echo [ERROR] Docker 服务启动失败。
    exit /b 1
)

echo [STEP] 等待服务就绪...
set "PG_OK="
set "REDIS_OK="
for /l %%i in (1,1,30) do (
    docker exec bbingyan-postgres pg_isready -U bbingyan -d bbingyan >nul 2>nul
    if not errorlevel 1 set "PG_OK=1"

    docker exec bbingyan-redis redis-cli ping | findstr /i "PONG" >nul 2>nul
    if not errorlevel 1 set "REDIS_OK=1"

    if defined PG_OK if defined REDIS_OK goto :services_ready

    echo [INFO] 第 %%i 次检查：服务尚未全部就绪，继续等待...
    timeout /t 2 /nobreak >nul
)

echo [ERROR] 等待 PostgreSQL/Redis 就绪超时。
exit /b 1

:services_ready
echo [OK] 基础服务已就绪。
set "INFRA_OK=1"

:skip_infra

if not exist "!BACKEND_DIR!" (
    echo [ERROR] 未找到 backend 目录。
    exit /b 1
)

if not exist "!FRONTEND_DIR!" (
    echo [ERROR] 未找到 frontend 目录。
    exit /b 1
)

if not exist "!BACKEND_DIR!\.env" (
    >"!BACKEND_DIR!\.env" echo APP_ENV=development
    >>"!BACKEND_DIR!\.env" echo APP_PORT=8080
    >>"!BACKEND_DIR!\.env" echo APP_BASE_URL=http://localhost:8080
    >>"!BACKEND_DIR!\.env" echo.
    >>"!BACKEND_DIR!\.env" echo POSTGRES_HOST=127.0.0.1
    >>"!BACKEND_DIR!\.env" echo POSTGRES_PORT=5432
    >>"!BACKEND_DIR!\.env" echo POSTGRES_DB=bbingyan
    >>"!BACKEND_DIR!\.env" echo POSTGRES_USER=bbingyan
    >>"!BACKEND_DIR!\.env" echo POSTGRES_PASSWORD=bbingyan_dev_password
    >>"!BACKEND_DIR!\.env" echo POSTGRES_SSLMODE=disable
    >>"!BACKEND_DIR!\.env" echo.
    >>"!BACKEND_DIR!\.env" echo REDIS_ADDR=127.0.0.1:6379
    >>"!BACKEND_DIR!\.env" echo REDIS_PASSWORD=
    >>"!BACKEND_DIR!\.env" echo REDIS_DB=0
    >>"!BACKEND_DIR!\.env" echo.
    >>"!BACKEND_DIR!\.env" echo JWT_ISSUER=bbingyan
    >>"!BACKEND_DIR!\.env" echo JWT_ACCESS_SECRET=change-me-access
    >>"!BACKEND_DIR!\.env" echo JWT_REFRESH_SECRET=change-me-refresh
    >>"!BACKEND_DIR!\.env" echo JWT_ACCESS_TTL=2h
    >>"!BACKEND_DIR!\.env" echo JWT_REFRESH_TTL=168h
    >>"!BACKEND_DIR!\.env" echo.
    >>"!BACKEND_DIR!\.env" echo UPLOAD_DIR=./storage
    >>"!BACKEND_DIR!\.env" echo MAX_UPLOAD_SIZE_MB=5
    echo [INFO] 已自动生成 backend\.env
)

echo [STEP] 检查 Go 环境...
where go >nul 2>nul
if errorlevel 1 (
    echo [ERROR] 未找到 Go，请先安装 Go 1.23+。
    exit /b 1
)

echo [STEP] 检查 Node.js 环境...
where node >nul 2>nul
if errorlevel 1 (
    echo [ERROR] 未找到 Node.js，请先安装 Node.js。
    exit /b 1
)

where npm >nul 2>nul
if errorlevel 1 (
    echo [ERROR] 未找到 npm，请确认 Node.js 安装完整。
    exit /b 1
)

if not exist "!BACKEND_DIR!\go.sum" (
    echo [STEP] 安装后端依赖...
    pushd "!BACKEND_DIR!"
    call go mod tidy
    if errorlevel 1 (
        popd
        echo [ERROR] 后端依赖安装失败。
        exit /b 1
    )
    popd
)

if not exist "!FRONTEND_DIR!\node_modules" (
    echo [STEP] 安装前端依赖...
    pushd "!FRONTEND_DIR!"
    call npm install
    if errorlevel 1 (
        popd
        echo [ERROR] 前端依赖安装失败。
        exit /b 1
    )
    popd
)

if exist "!BACKEND_LOG!" del /f /q "!BACKEND_LOG!" >nul 2>nul
if exist "!BACKEND_ERR_LOG!" del /f /q "!BACKEND_ERR_LOG!" >nul 2>nul
if exist "!FRONTEND_LOG!" del /f /q "!FRONTEND_LOG!" >nul 2>nul
if exist "!FRONTEND_ERR_LOG!" del /f /q "!FRONTEND_ERR_LOG!" >nul 2>nul

echo [STEP] 启动后端服务...
powershell -NoProfile -WindowStyle Hidden -Command "$env:APP_PORT='8080'; $p = Start-Process -FilePath 'go' -ArgumentList 'run','./cmd/server' -WorkingDirectory '!BACKEND_DIR!' -WindowStyle Hidden -RedirectStandardOutput '!BACKEND_LOG!' -RedirectStandardError '!BACKEND_ERR_LOG!' -PassThru; $p.Id | Set-Content '!ROOT_DIR!\backend.pid'"
timeout /t 4 /nobreak >nul

powershell -NoProfile -Command "try { $r = Invoke-WebRequest -UseBasicParsing http://127.0.0.1:8080/health; if ($r.StatusCode -eq 200) { exit 0 } else { exit 1 } } catch { exit 1 }"
if errorlevel 1 (
    echo [ERROR] 后端启动失败，请查看 backend.log
    exit /b 1
)

echo [STEP] 启动前端服务...
powershell -NoProfile -WindowStyle Hidden -Command "$p = Start-Process -FilePath 'npm.cmd' -ArgumentList 'run','dev' -WorkingDirectory '!FRONTEND_DIR!' -WindowStyle Hidden -RedirectStandardOutput '!FRONTEND_LOG!' -RedirectStandardError '!FRONTEND_ERR_LOG!' -PassThru; $p.Id | Set-Content '!ROOT_DIR!\frontend.pid'"
timeout /t 6 /nobreak >nul

powershell -NoProfile -Command "try { $r = Invoke-WebRequest -UseBasicParsing http://127.0.0.1:5173; if ($r.StatusCode -ge 200 -and $r.StatusCode -lt 500) { exit 0 } else { exit 1 } } catch { exit 1 }"
if errorlevel 1 (
    echo [ERROR] 前端启动失败，请查看 frontend.log
    exit /b 1
)

echo [OK] 前后端已启动。
if "!INFRA_OK!"=="1" (
    echo [INFO] PostgreSQL: 127.0.0.1:5432
    echo [INFO] Redis: 127.0.0.1:6379
) else (
    echo [WARN] PostgreSQL/Redis 未启动。如需数据库功能，请先安装 Docker Desktop。
)
echo [INFO] Backend: http://127.0.0.1:8080/health
echo [INFO] Frontend: http://127.0.0.1:5173
echo [INFO] 日志文件: backend.log, frontend.log
echo [INFO] 如需关闭服务，请执行 stop.bat 或 docker compose down
exit /b 0
