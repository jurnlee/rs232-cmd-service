@echo off
setlocal

set SERVICE_NAME=RS232ShutdownService
set EXE_PATH=%~dp0rs232-shutdown-service.exe
set CFG_PATH=%~dp0config\config.json

sc query "%SERVICE_NAME%" >nul 2>nul
if %errorlevel%==0 (
  echo Service already exists.
  sc start "%SERVICE_NAME%"
  exit /b 0
)

sc create "%SERVICE_NAME%" binPath= "\"%EXE_PATH%\" run --config \"%CFG_PATH%\"" start= auto
if not %errorlevel%==0 (
  echo Create service failed.
  exit /b 1
)

sc start "%SERVICE_NAME%"
if not %errorlevel%==0 (
  echo Start service failed.
  exit /b 1
)

echo Service installed and started.
exit /b 0
