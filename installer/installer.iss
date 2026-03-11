[Setup]
AppName=RS232 Shutdown Service
AppVersion={#AppVersion}
DefaultDirName={autopf}\RS232ShutdownService
DefaultGroupName=RS232ShutdownService
OutputBaseFilename=rs232-shutdown-setup
Compression=lzma
SolidCompression=yes
PrivilegesRequired=admin
OutputDir=Output

[Files]
; Service executable
Source: "..\dist\rs232-shutdown-service.exe"; DestDir: "{app}"; Flags: ignoreversion
; GUI executable
Source: "..\dist\rs232-gui.exe"; DestDir: "{app}"; Flags: ignoreversion
; Configuration
Source: "..\config\config.json"; DestDir: "{app}\config"; Flags: ignoreversion
; Helper scripts
Source: "..\service\install-service.bat"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\service\uninstall-service.bat"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\RS232 Shutdown Service GUI"; Filename: "{app}\rs232-gui.exe"
Name: "{group}\Uninstall"; Filename: "{uninstallexe}"
Name: "{autodesktop}\RS232 Shutdown Service"; Filename: "{app}\rs232-gui.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[UninstallRun]
Filename: "{app}\uninstall-service.bat"; Flags: runhidden runascurrentuser

[Run]
Filename: "{app}\rs232-gui.exe"; Description: "启动管理界面"; Flags: nowait postinstall skipifsilent

[Code]
var
  SerialPage: TInputQueryWizardPage;
  SignalPage: TInputQueryWizardPage;

function JsonEscape(const S: string): string;
var
  T: string;
begin
  T := S;
  StringChangeEx(T, '\', '\\', True);
  StringChangeEx(T, '"', '\"', True);
  Result := T;
end;

function BuildConfigJson(): string;
begin
  Result :=
    '{' + #13#10 +
    '  "serviceName": "RS232ShutdownService",' + #13#10 +
    '  "comPort": "' + JsonEscape(Trim(SerialPage.Values[0])) + '",' + #13#10 +
    '  "serial": {' + #13#10 +
    '    "baudRate": ' + Trim(SerialPage.Values[1]) + ',' + #13#10 +
    '    "dataBits": ' + Trim(SerialPage.Values[2]) + ',' + #13#10 +
    '    "parity": "' + JsonEscape(Uppercase(Trim(SerialPage.Values[3]))) + '",' + #13#10 +
    '    "stopBits": ' + Trim(SerialPage.Values[4]) + ',' + #13#10 +
    '    "readTimeoutMs": ' + Trim(SignalPage.Values[0]) + #13#10 +
    '  },' + #13#10 +
    '  "shutdownSignal": "' + JsonEscape(Trim(SignalPage.Values[1])) + '",' + #13#10 +
    '  "debounceMs": 5000,' + #13#10 +
    '  "minShutdownIntervalSec": 60,' + #13#10 +
    '  "logPath": "C:\\ProgramData\\RS232ShutdownService\\logs\\service.log",' + #13#10 +
    '  "enabled": true' + #13#10 +
    '}';
end;

function ValidateSerialInputs(): Boolean;
var
  I: Integer;
  P: string;
begin
  Result := False;

  if Trim(SerialPage.Values[0]) = '' then
  begin
    MsgBox('COM口不能为空', mbError, MB_OK);
    Exit;
  end;

  I := StrToIntDef(Trim(SerialPage.Values[1]), 0);
  if I <= 0 then
  begin
    MsgBox('波特率必须为正整数', mbError, MB_OK);
    Exit;
  end;

  I := StrToIntDef(Trim(SerialPage.Values[2]), 0);
  if (I < 5) or (I > 8) then
  begin
    MsgBox('数据位必须在5到8之间', mbError, MB_OK);
    Exit;
  end;

  P := Uppercase(Trim(SerialPage.Values[3]));
  if (P <> 'N') and (P <> 'E') and (P <> 'O') then
  begin
    MsgBox('校验位只能是 N/E/O', mbError, MB_OK);
    Exit;
  end;

  I := StrToIntDef(Trim(SerialPage.Values[4]), 0);
  if (I <> 1) and (I <> 2) then
  begin
    MsgBox('停止位只能是1或2', mbError, MB_OK);
    Exit;
  end;

  Result := True;
end;

function ValidateSignalInputs(): Boolean;
var
  I: Integer;
begin
  Result := False;
  I := StrToIntDef(Trim(SignalPage.Values[0]), 0);
  if I <= 0 then
  begin
    MsgBox('读超时必须为正整数(毫秒)', mbError, MB_OK);
    Exit;
  end;

  if Trim(SignalPage.Values[1]) = '' then
  begin
    MsgBox('关机信号不能为空', mbError, MB_OK);
    Exit;
  end;

  Result := True;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := True;
  if CurPageID = SerialPage.ID then
    Result := ValidateSerialInputs()
  else if CurPageID = SignalPage.ID then
    Result := ValidateSignalInputs();
end;

procedure InitializeWizard();
begin
  SerialPage := CreateInputQueryPage(
    wpSelectDir,
    '串口配置',
    '配置目标电脑的COM口与RS232参数',
    '请填写串口参数'
  );
  SerialPage.Add('COM口(例如 COM3):', False);
  SerialPage.Values[0] := 'COM3';
  SerialPage.Add('波特率 baudRate:', False);
  SerialPage.Values[1] := '9600';
  SerialPage.Add('数据位 dataBits(5-8):', False);
  SerialPage.Values[2] := '8';
  SerialPage.Add('校验位 parity(N/E/O):', False);
  SerialPage.Values[3] := 'N';
  SerialPage.Add('停止位 stopBits(1/2):', False);
  SerialPage.Values[4] := '1';

  SignalPage := CreateInputQueryPage(
    SerialPage.ID,
    '关机信号配置',
    '配置外部设备触发关机的信号',
    '请填写 readTimeoutMs 与 shutdownSignal，安装后会写入 config\config.json'
  );
  SignalPage.Add('读超时 readTimeoutMs:', False);
  SignalPage.Values[0] := '500';
  SignalPage.Add('关机信号 shutdownSignal:', False);
  SignalPage.Values[1] := 'AA BB CC 01 01 00 02 DD EE FF';
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  ConfigPath: string;
  JsonText: string;
  ResultCode: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    ConfigPath := ExpandConstant('{app}\config\config.json');
    JsonText := BuildConfigJson();
    if not SaveStringToFile(ConfigPath, JsonText, False) then
      RaiseException('写入配置文件失败: ' + ConfigPath);

    if not Exec(
      ExpandConstant('{app}\install-service.bat'),
      '',
      ExpandConstant('{app}'),
      SW_HIDE,
      ewWaitUntilTerminated,
      ResultCode
    ) then
      RaiseException('执行服务安装脚本失败');

    if ResultCode <> 0 then
      RaiseException('服务安装脚本返回错误码: ' + IntToStr(ResultCode));
  end;
end;