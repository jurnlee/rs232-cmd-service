[Setup]
AppName=RS232 Shutdown Service
AppVersion=1.0.0
DefaultDirName={autopf}\RS232ShutdownService
DefaultGroupName=RS232ShutdownService
OutputBaseFilename=rs232-shutdown-setup
Compression=lzma
SolidCompression=yes
PrivilegesRequired=admin

[Files]
Source: "..\rs232-shutdown-service.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\config\config.json"; DestDir: "{app}\config"; Flags: ignoreversion
Source: "..\install-service.bat"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\uninstall-service.bat"; DestDir: "{app}"; Flags: ignoreversion

[Run]
Filename: "{app}\install-service.bat"; Flags: runhidden runascurrentuser

[UninstallRun]
Filename: "{app}\uninstall-service.bat"; Flags: runhidden runascurrentuser
