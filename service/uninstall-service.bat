@echo off
setlocal

set SERVICE_NAME=RS232ShutdownService

echo Uninstalling service...

sc query "%SERVICE_NAME%" >nul 2>nul
if not %errorlevel%==0 (
  echo Service does not exist.
  exit /b 0
)

echo Stopping service...
sc stop "%SERVICE_NAME%" >nul 2>nul
timeout /t 2 /nobreak >nul

echo Deleting service...
sc delete "%SERVICE_NAME%"
if not %errorlevel%==0 (
  echo Delete service failed.
  exit /b 1
)

echo Service uninstalled successfully.
exit /b 0
