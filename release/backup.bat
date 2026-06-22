@echo off
setlocal EnableExtensions
cd /d "%~dp0"

for /f %%i in ('powershell -NoProfile -Command "Get-Date -Format yyyyMMdd_HHmmss"') do set TS=%%i
set BACKUP_DIR=backup_%TS%
mkdir "%BACKUP_DIR%"

rem 备份 data（排除未完成分片临时目录 data\files\.chunks）
robocopy "data" "%BACKUP_DIR%\data" /E /XD ".chunks" /NFL /NDL /NJH /NJS /NC /NS /NP >nul
if errorlevel 8 (
  echo Backup failed: data copy error
  pause
  exit /b 1
)

xcopy "config" "%BACKUP_DIR%\config" /E /I /H /Y >nul
echo Backup completed: %BACKUP_DIR%
echo Note: incomplete upload chunks in data\files\.chunks are excluded.
pause
endlocal
