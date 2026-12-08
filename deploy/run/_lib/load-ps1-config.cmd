@echo off
rem Shared Windows config loader for deploy/run/*/read-*-config.ps1
rem Usage:
rem   call "%~dp0load-ps1-config.cmd" "D:\path\read-xxx-config.ps1" [REQUIRED_VAR]
rem Writes UTF-8 set-lines via -WriteBatFile (avoids PowerShell 5 UTF-16 redirect),
rem then call them. stderr discarded so PS errors are never executed as cmd.

set "YCWL_CFG_SCRIPT=%~f1"
set "YCWL_CFG_REQUIRE=%~2"

if "%YCWL_CFG_SCRIPT%"=="" (
    echo usage: load-ps1-config.cmd ^<read-xxx-config.ps1^> [REQUIRED_VAR]
    exit /b 1
)
if not exist "%YCWL_CFG_SCRIPT%" (
    echo Config script not found: %YCWL_CFG_SCRIPT%
    exit /b 1
)

set "YCWL_CFG_TMP=%TEMP%\ycwl-cfg-%RANDOM%%RANDOM%.cmd"
powershell -NoProfile -ExecutionPolicy Bypass -File "%YCWL_CFG_SCRIPT%" -WriteBatFile "%YCWL_CFG_TMP%" 2>nul
if errorlevel 1 (
    echo Failed to run: %YCWL_CFG_SCRIPT%
    if exist "%YCWL_CFG_TMP%" del /q "%YCWL_CFG_TMP%" >nul 2>&1
    exit /b 1
)

if not exist "%YCWL_CFG_TMP%" (
    echo Failed to load configuration ^(empty output^)
    exit /b 1
)

findstr /b /c:"set " "%YCWL_CFG_TMP%" >nul
if errorlevel 1 (
    echo Failed to load configuration ^(no set lines^)
    echo Tip: open a console and run:
    echo   powershell -NoProfile -ExecutionPolicy Bypass -File "%YCWL_CFG_SCRIPT%" -PrintSummary
    del /q "%YCWL_CFG_TMP%" >nul 2>&1
    exit /b 1
)

call "%YCWL_CFG_TMP%"
del /q "%YCWL_CFG_TMP%" >nul 2>&1

if not "%YCWL_CFG_REQUIRE%"=="" (
    if not defined %YCWL_CFG_REQUIRE% (
        echo Failed to load configuration from config.ini
        echo Tip: open a console and run:
        echo   powershell -NoProfile -ExecutionPolicy Bypass -File "%YCWL_CFG_SCRIPT%" -PrintSummary
        exit /b 1
    )
)
exit /b 0
