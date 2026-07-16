@echo off
rem 备选方案：设为「登录时自动启动」（无需管理员权限，但需用户登录后才运行）。
rem 通过注册表 HKEY_CURRENT_USER\...\Run 实现；与 install-autostart.bat（开机自启）二选一即可。
cd /d "%~dp0"

set "RUN=%~dp0start.bat"
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /V "BakeryServer" /t REG_SZ /D "\"%RUN%\"" /F

if %errorlevel%==0 (
    echo ✅ 已设置登录时自动启动（下次登录生效）。
    echo    移除：运行 disable-login-autostart.bat
) else (
    echo ❌ 设置失败。
)
pause
