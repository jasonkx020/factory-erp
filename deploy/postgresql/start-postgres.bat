@echo off
title PostgreSQL Server

set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "SAY=%SCRIPT_DIR%\say.ps1"

net session >nul 2>&1
if %errorLevel% neq 0 (
    echo Requesting administrator privileges...
    powershell start -FilePath """%~f0""" -verb runas >nul 2>&1
    exit /b
)

echo Loading config.ini ...
for /f "usebackq delims=" %%a in (`powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\read-postgres-config.ps1" -EmitBat`) do @%%a
if not defined PG_PORT (
    call :say config-fail
    call :hold
    exit /b 1
)

if not exist "%LOG_DIR%" mkdir "%LOG_DIR%"

if /I "%RUN_MODE%"=="service" goto :start_service
if /I "%RUN_MODE%"=="pg_ctl" goto :start_pgctl
call :say run-mode %RUN_MODE%
call :hold
exit /b 1

:start_service
echo Starting Windows service: %WINDOWS_SERVICE_NAME%
net start "%WINDOWS_SERVICE_NAME%" 2>nul
if %errorLevel% neq 0 (
    sc query "%WINDOWS_SERVICE_NAME%" | findstr /i "RUNNING" >nul
    if %errorLevel% neq 0 (
        call :say service-start-fail %PG_VERSION%
        call :hold
        exit /b 1
    )
    echo Service already running
)
goto :post_start

:start_pgctl
if not exist "%PG_CTL_EXE%" (
    call :say pgctl-missing "%PG_CTL_EXE%"
    call :hold
    exit /b 1
)

if not exist "%DATA_PATH%\PG_VERSION%" (
    if not exist "%INITDB_EXE%" (
        call :say initdb-missing "%INITDB_EXE%"
        call :hold
        exit /b 1
    )
    echo Initializing cluster: %DATA_PATH%
    "%INITDB_EXE%" -D "%DATA_PATH%" -U %POSTGRES_SUPERUSER% --encoding=UTF8 --locale=C
    if %errorLevel% neq 0 (
        call :say initdb-fail
        call :hold
        exit /b 1
    )
    powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\render-postgresql-conf.ps1"
)

powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\render-postgresql-conf.ps1"

"%PG_CTL_EXE%" status -D "%DATA_PATH%" >nul 2>&1
if %errorLevel% equ 0 (
    echo Cluster already running: %DATA_PATH%
    echo Reloading configuration ...
    "%PG_CTL_EXE%" reload -D "%DATA_PATH%" -s
    goto :post_start
)

echo Starting PostgreSQL ^(pg_ctl^) ...
"%PG_CTL_EXE%" start -D "%DATA_PATH%" -l "%LOG_DIR%\postgresql.log" -w
if %errorLevel% neq 0 (
    call :say start-fail "%LOG_DIR%"
    call :hold
    exit /b 1
)
goto :post_start

:post_start
if /I "%ADD_FIREWALL%"=="true" (
    netsh advfirewall firewall show rule name="PostgreSQL Port" >nul 2>&1
    if %errorLevel% neq 0 (
        netsh advfirewall firewall add rule name="PostgreSQL Port" dir=in action=allow protocol=tcp localport=%PG_PORT%
    )
)

call :say waiting %POSTGRES_HOST% %PG_PORT%
powershell -NoProfile -Command ^
  "$deadline=(Get-Date).AddSeconds(30); $ok=$false; while((Get-Date) -lt $deadline){ if(& '%PG_ISREADY_EXE%' -h '%POSTGRES_HOST%' -p %PG_PORT% -U '%POSTGRES_SUPERUSER%' 2>$null){ $ok=$true; break }; Start-Sleep -Seconds 1 }; if(-not $ok){ exit 1 }"
if %errorLevel% neq 0 (
    echo pg_isready timeout; server may still be starting
)

call :say started %RUN_MODE% %POSTGRES_HOST% %PG_PORT% %POSTGRES_USER% %POSTGRES_DB% "%TENANT_DSN%"
call :hold
exit /b 0

:say
powershell -NoProfile -ExecutionPolicy Bypass -File "%SAY%" %*
goto :eof

:hold
call :say hold
pause >nul
goto :eof
