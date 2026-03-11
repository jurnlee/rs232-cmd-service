@echo off
setlocal enabledelayedexpansion

set SERVICE_NAME=RS232ShutdownService
set APP_DIR=%~dp0
:: Remove trailing backslash
set APP_DIR=%APP_DIR:~0,-1%
set EXE_PATH=%APP_DIR%\rs232-shutdown-service.exe
set CFG_PATH=%APP_DIR%\config\config.json

echo Installing service...
echo Executable: %EXE_PATH%
echo Config: %CFG_PATH%

sc query "%SERVICE_NAME%" >nul 2>nul
if %errorlevel%==0 (
  echo Service already exists, attempting to start...
  sc start "%SERVICE_NAME%"
  exit /b 0
)

sc create "%SERVICE_NAME%" binPath= "\"%EXE_PATH%\" run --config \"%CFG_PATH%\"" start= auto DisplayName= "RS232 Shutdown Service"
if not %errorlevel%==0 (
  echo Create service failed.
  exit /b 1
)

echo Service created, starting...
sc start "%SERVICE_NAME%"
if not %errorlevel%==0 (
  echo Start service failed. Check Windows Event Viewer for details.
  exit /b 1
)

echo Service installed and started successfully.
exit /b 0
