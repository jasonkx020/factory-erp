@echo off
title NanoMQ Stopper (YCWL)

set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"

echo Loading config.ini ...
call "%SCRIPT_DIR%\..\_lib\load-ps1-config.cmd" "%SCRIPT_DIR%\read-nanomq-config.ps1" NANOMQ_BIN
if errorlevel 1 (
    pause
    exit /b 1
)

if not exist "%NANOMQ_BIN%" (
    echo Error: NanoMQ executable not found: %NANOMQ_BIN%
    pause
    exit /b 1
)

echo Stopping NanoMQ ...
"%NANOMQ_BIN%" stop

if %errorLevel% equ 0 (
    echo NanoMQ has been stopped.
) else (
    echo No running NanoMQ process found.
)
pause
