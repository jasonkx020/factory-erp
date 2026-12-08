@echo off
setlocal enabledelayedexpansion
title PostgreSQL Client
set "PGCLIENTENCODING=GBK"

set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "SAY=%SCRIPT_DIR%\say.ps1"

for /f "usebackq delims=" %%a in (`powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\read-postgres-config.ps1" -EmitBat`) do @%%a
if not defined PSQL_EXE (
    call :say config-fail
    call :hold
    exit /b 1
)

if not exist "%PSQL_EXE%" (
    call :say psql-missing "%PSQL_EXE%"
    call :hold
    exit /b 1
)

if not "%1"=="" (
    set "PGPASSWORD=%POSTGRES_PASSWORD%"
    "%PSQL_EXE%" -h %POSTGRES_HOST% -p %PG_PORT% -U %POSTGRES_USER% -d %POSTGRES_DB_EDGE% %*
    exit /b %errorLevel%
)

:menu
cls
call :say psql-menu %POSTGRES_HOST% %PG_PORT% %POSTGRES_USER% %POSTGRES_DB% %POSTGRES_SUPERUSER%
set /p choice=Enter 0-4:

if "%choice%"=="1" (
    set "PGPASSWORD=%POSTGRES_PASSWORD%"
    "%PSQL_EXE%" -h %POSTGRES_HOST% -p %PG_PORT% -U %POSTGRES_USER% -d %POSTGRES_DB_EDGE%
    call :say psql-back
    pause >nul
    goto :menu
)
if "%choice%"=="2" (
    set "PGPASSWORD=%POSTGRES_PASSWORD%"
    "%PSQL_EXE%" -h %POSTGRES_HOST% -p %PG_PORT% -U %POSTGRES_USER% -d %POSTGRES_DB_CLOUD%
    call :say psql-back
    pause >nul
    goto :menu
)
if "%choice%"=="3" (
    set "PGPASSWORD=%POSTGRES_SUPERUSER_PASSWORD%"
    "%PSQL_EXE%" -h %POSTGRES_HOST% -p %PG_PORT% -U %POSTGRES_SUPERUSER% -d postgres
    call :say psql-back
    pause >nul
    goto :menu
)
if "%choice%"=="4" (
    if exist "%DB_MIGRATE_SCRIPT%" (
        powershell -NoProfile -ExecutionPolicy Bypass -File "%DB_MIGRATE_SCRIPT%" status
    ) else (
        call :say psql-migrate-missing "%DB_MIGRATE_SCRIPT%"
    )
    call :say psql-back-key
    pause >nul
    goto :menu
)
if "%choice%"=="0" exit /b 0
call :say psql-bad-choice "%choice%"
goto :menu

:say
powershell -NoProfile -ExecutionPolicy Bypass -File "%SAY%" %*
goto :eof

:hold
call :say hold
pause >nul
goto :eof
