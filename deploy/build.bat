@echo off
rem 在 Windows 本机一键构建打包（调用 build.ps1）
powershell -ExecutionPolicy Bypass -File "%~dp0build.ps1"
