@echo off
REM 启动 admin 后台管理 API 服务
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Admin API" cmd /k "cd /d !ROOT_DIR!\app\admin\admin_api && go run admin.go"
