@echo off
rem 移除「登录时自动启动」的注册表项（与 enable-login-autostart.bat 对应）。
cd /d "%~dp0"

reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /V "BakeryServer" /F
if %errorlevel%==0 (
    echo ✅ 已移除登录自启项 BakeryServer。
) else (
    echo ⚠️ 未找到注册表项 BakeryServer（可能未配置）。
)
pause
