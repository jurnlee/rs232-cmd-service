@echo off
setlocal enabledelayedexpansion

cd /d "%~dp0"

:: Read version from VERSION file
set /p APP_VERSION=<VERSION
if "%APP_VERSION%"=="" set APP_VERSION=1.0.0

echo ========================================
echo Building RS232 Shutdown Service v%APP_VERSION%
echo ========================================

:: Create dist directory if not exists
if not exist "dist" mkdir dist

:: Build service
echo.
echo [1/3] Building service executable...
cd service
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w -X main.Version=%APP_VERSION%" -o ..\dist\rs232-shutdown-service.exe ./cmd/service
if errorlevel 1 (
    echo [ERROR] Failed to build service!
    cd ..
    exit /b 1
)
cd ..
echo       Service built successfully.

:: Build GUI (with Wails build tags)
echo.
echo [2/3] Building GUI application...
cd gui
go build -tags desktop,production -ldflags="-s -w -H windowsgui -X main.Version=%APP_VERSION%" -o ..\dist\rs232-gui.exe .
if errorlevel 1 (
    echo [ERROR] Failed to build GUI!
    cd ..
    exit /b 1
)
cd ..
echo       GUI built successfully.

:: Build installer
echo.
echo [3/3] Building installer...
cd installer
ISCC.exe /DAppVersion=%APP_VERSION% installer.iss
if errorlevel 1 (
    echo [ERROR] Failed to build installer!
    cd ..
    exit /b 1
)
cd ..

:: Copy installer to dist with version
copy /Y installer\Output\rs232-shutdown-setup.exe dist\rs232-shutdown-setup-v%APP_VERSION%.exe >nul

echo.
echo ========================================
echo Build complete!
echo ========================================
echo   Service:   dist\rs232-shutdown-service.exe
echo   GUI:       dist\rs232-gui.exe
echo   Installer: dist\rs232-shutdown-setup-v%APP_VERSION%.exe
echo ========================================
echo.