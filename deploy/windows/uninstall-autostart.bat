@echo off
rem 移除开机自启任务（与 install-autostart.bat 对应）。
cd /d "%~dp0"
set "TASK=BakeryServer"

schtasks /Delete /TN "%TASK%" /F
if %errorlevel%==0 (
    echo ✅ 已移除开机自启任务 %TASK%。
) else (
    echo ⚠️ 未找到任务 %TASK%（可能未配置，或已被手动删除）。
)
pause
