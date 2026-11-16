@echo off
REM 启动 backend 后台管理 API 服务
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Backend Admin" cmd /k "cd /d !ROOT_DIR!\app\backend_admin && go run backend.go"
