@echo off
setlocal EnableExtensions
cd /d "%~dp0"

echo Select launch mode:
echo   1^> run
echo   2^> back run
choice /c 12 /n /m "Enter 1 or 2: "
set "MODE=%errorlevel%"

start "" /b powershell -NoProfile -WindowStyle Hidden -Command "Start-Sleep -Seconds 2; Start-Process 'http://localhost:8000'"

if "%MODE%"=="2" (
  start "" /b east-pems.exe server -c config/settings.sqlite.yml
  exit /b
)

cmd /k east-pems.exe server -c config/settings.sqlite.yml
