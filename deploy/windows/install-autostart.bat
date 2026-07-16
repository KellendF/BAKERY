@echo off
rem 设为 Windows 开机自启（系统启动时运行，无需登录），以 SYSTEM 身份在后台运行。
rem ⚠️ 必须「以管理员身份运行」此脚本（右键 → 以管理员身份运行）。
cd /d "%~dp0"

set "TASK=BakeryServer"
set "RUN=%~dp0start.bat"

echo 正在创建开机自启任务（系统启动即运行，无需登录）...
schtasks /Create /TN "%TASK%" /TR "\"%RUN%\"" /SC ONSTART /RU SYSTEM /RL HIGHEST /F

if %errorlevel%==0 (
    echo.
    echo ✅ 已配置开机自启。重启电脑后将自动在后台运行。
    echo    管理：任务计划程序 → 任务 → %TASK%
    echo    移除：运行 uninstall-autostart.bat
    echo    日志：程序运行目录下的 nohup.out / 控制台输出（由 start.bat 启动）
) else (
    echo.
    echo ❌ 配置失败。请右键本文件 →「以管理员身份运行」后重试。
)
pause
