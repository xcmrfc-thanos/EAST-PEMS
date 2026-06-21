@echo off
setlocal
cd /d %~dp0
for /f %%i in ('powershell -NoProfile -Command "Get-Date -Format yyyyMMdd_HHmmss"') do set TS=%%i
set BACKUP_DIR=backup_%TS%
mkdir "%BACKUP_DIR%"
xcopy "data" "%BACKUP_DIR%\data" /E /I /H /Y
xcopy "config" "%BACKUP_DIR%\config" /E /I /H /Y
echo Backup completed: %BACKUP_DIR%
pause
endlocal
