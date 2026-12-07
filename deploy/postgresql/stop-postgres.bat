@echo off
title PostgreSQL Stop

set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "SAY=%SCRIPT_DIR%\say.ps1"

echo Loading config.ini ...
for /f "usebackq delims=" %%a in (`powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\read-postgres-config.ps1" -EmitBat`) do @%%a
if not defined PG_PORT (
    call :say config-fail
    call :hold
    exit /b 1
)

if /I "%RUN_MODE%"=="service" goto :stop_service
if /I "%RUN_MODE%"=="pg_ctl" goto :stop_pgctl
call :say stop-run-mode %RUN_MODE%
call :hold
exit /b 1

:stop_service
call :say stopping-service %WINDOWS_SERVICE_NAME%
net stop "%WINDOWS_SERVICE_NAME%" 2>nul
if %errorLevel% equ 0 (
    call :say service-stopped
) else (
    sc query "%WINDOWS_SERVICE_NAME%" | findstr /i "STOPPED" >nul
    if %errorLevel% equ 0 (
        call :say service-already-stopped
    ) else (
        call :say stop-service-fail
    )
)
call :hold
exit /b 0

:stop_pgctl
if not exist "%PG_CTL_EXE%" (
    call :say pgctl-missing "%PG_CTL_EXE%"
    call :hold
    exit /b 1
)
if not exist "%DATA_PATH%\PG_VERSION%" (
    call :say data-missing "%DATA_PATH%"
    call :hold
    exit /b 0
)
call :say stopping-cluster "%DATA_PATH%"
"%PG_CTL_EXE%" stop -D "%DATA_PATH%" -m fast -w
if %errorLevel% equ 0 (
    call :say cluster-stopped
) else (
    call :say stop-cluster-fail
)
call :hold
exit /b 0

:say
powershell -NoProfile -ExecutionPolicy Bypass -File "%SAY%" %*
goto :eof

:hold
call :say hold
pause >nul
goto :eof
