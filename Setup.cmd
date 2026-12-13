@echo off
setlocal
set "cpu=%PROCESSOR_ARCHITECTURE%"
if defined PROCESSOR_ARCHITEW6432 set "cpu=%PROCESSOR_ARCHITEW6432%"
if /i "%cpu%"=="ARM64" goto arm
if /i not "%cpu%"=="AMD64" exit /b 1
"%~dp0bin\setup-amd64.exe" %*
goto end
:arm
"%~dp0bin\setup-arm64.exe" %*
:end
set "result=%errorlevel%"
if "%~1"=="" pause
exit /b %result%
