@echo off
setlocal

echo Building RS232 Shutdown Service Installer...

cd /d "%~dp0"

:: Check if executables exist
if not exist "dist\rs232-shutdown-service.exe" (
    echo Service executable not found! Please run build.bat first.
    exit /b 1
)

if not exist "dist\rs232-gui.exe" (
    echo GUI executable not found! Please run build.bat first.
    exit /b 1
)

:: Build installer
echo Building installer...
cd installer
"ISCC.exe" installer.iss
if errorlevel 1 (
    echo Failed to build installer!
    exit /b 1
)
cd ..

echo.
echo Installer built successfully!
echo Output: installer\Output\rs232-shutdown-setup.exe
echo.
pause