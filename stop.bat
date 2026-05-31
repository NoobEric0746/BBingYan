@echo off
setlocal
cd /d "%~dp0"

if exist "backend.pid" (
    set /p BACKEND_PID=<backend.pid
    taskkill /f /pid %BACKEND_PID% >nul 2>nul
    del /f /q backend.pid >nul 2>nul
)

if exist "frontend.pid" (
    set /p FRONTEND_PID=<frontend.pid
    taskkill /f /pid %FRONTEND_PID% >nul 2>nul
    del /f /q frontend.pid >nul 2>nul
)

for %%P in (5173 8080) do (
    for /f "tokens=5" %%I in ('netstat -ano ^| findstr :%%P ^| findstr LISTENING') do (
        taskkill /f /pid %%I >nul 2>nul
    )
)

where docker-compose >nul 2>nul
if errorlevel 1 (
    where docker >nul 2>nul
    if not errorlevel 1 docker compose down
) else (
    docker-compose down
)
