@echo off
setlocal enabledelayedexpansion
title PostgreSQL Init DB

set "SCRIPT_DIR=%~dp0"
set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "SAY=%SCRIPT_DIR%\say.ps1"

set "SCOPE="
set "WITH_SCHEMA=0"

:parse_args
if "%~1"=="" goto :run
if /I "%~1"=="tenant" set "SCOPE=tenant" & shift & goto :parse_args
if /I "%~1"=="platform" set "SCOPE=platform" & shift & goto :parse_args
if /I "%~1"=="all" set "SCOPE=all" & shift & goto :parse_args
if /I "%~1"=="--schema" set "WITH_SCHEMA=1" & shift & goto :parse_args
if /I "%~1"=="-Schema" set "WITH_SCHEMA=1" & shift & goto :parse_args
call :say init-bad-arg %~1
call :hold
exit /b 1

:run
for /f "usebackq delims=" %%a in (`powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\read-postgres-config.ps1" -EmitBat`) do @%%a
if not defined DEFAULT_SCOPE (
    call :say config-fail
    call :hold
    exit /b 1
)

if not defined SCOPE set "SCOPE=%DEFAULT_SCOPE%"

set "ENV_FILE=%SCRIPT_DIR%\postgres.env"
powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\render-postgresql-conf.ps1"
if /I "%RUN_MODE%"=="pg_ctl" (
    if exist "%DATA_PATH%\PG_VERSION%" (
        if exist "%PG_CTL_EXE%" (
            "%PG_CTL_EXE%" status -D "%DATA_PATH%" >nul 2>&1
            if !errorLevel! equ 0 (
                echo Reloading pg_hba.conf ...
                "%PG_CTL_EXE%" reload -D "%DATA_PATH%" -s
            )
        )
    )
)
powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\read-postgres-config.ps1" -WriteEnvFile "%ENV_FILE%"
if %errorLevel% neq 0 (
    call :say env-fail
    call :hold
    exit /b 1
)

if not exist "%DB_INIT_SCRIPT%" (
    call :say missing-init "%DB_INIT_SCRIPT%"
    call :hold
    exit /b 1
)

if "%PSQL_EXE%"=="" (
    call :say psql-path
    call :hold
    exit /b 1
)
if not exist "%PSQL_EXE%" (
    call :say psql-missing "%PSQL_EXE%"
    call :hold
    exit /b 1
)

call :say init-params %SCOPE% %WITH_SCHEMA% %POSTGRES_DB%
if "%WITH_SCHEMA%"=="1" (
    powershell -NoProfile -ExecutionPolicy Bypass -File "%DB_INIT_SCRIPT%" -Scope %SCOPE% -ConfigFile "%ENV_FILE%" -Schema
) else (
    powershell -NoProfile -ExecutionPolicy Bypass -File "%DB_INIT_SCRIPT%" -Scope %SCOPE% -ConfigFile "%ENV_FILE%"
)
if %errorLevel% neq 0 (
    call :say init-fail
    call :hold
    exit /b 1
)

call :say init-done %POSTGRES_DB% %POSTGRES_USER% "%DB_MIGRATE_SCRIPT%"
call :hold
exit /b 0

:say
powershell -NoProfile -ExecutionPolicy Bypass -File "%SAY%" %*
goto :eof

:hold
call :say hold
pause >nul
goto :eof
