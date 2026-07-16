@echo off
rem 手动启动面包店管理系统（前台运行，日志直接打印；关闭窗口即停止）。
rem 双击运行；或作为开机自启任务的启动入口。
cd /d "%~dp0"
bakery-server.exe
