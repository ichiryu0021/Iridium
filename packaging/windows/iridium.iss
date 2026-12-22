; Iridium's Windows installer. Build with scripts/windows-installer.ps1, which supplies AppExe,
; AppVersion and AppArch and sets the output directory. Runtime remains the single Iridium binary.

#ifndef AppVersion
  #define AppVersion "dev"
#endif
#ifndef AppArch
  #define AppArch "amd64"
#endif
#ifndef AppExe
  #error AppExe must name the built iridium.exe
#endif

#if AppArch == "arm64"
  #define ArchAllowed "arm64"
  #define ArchMode "arm64"
#else
  #define ArchAllowed "x64compatible"
  #define ArchMode "x64compatible"
#endif

[Setup]
; Keep this identifier stable: Windows uses it to recognize upgrades and the uninstaller.
AppId={{6D3D6F87-4E62-4C34-A2A2-6CF0C7D87E31}
AppName=Iridium
AppVersion={#AppVersion}
AppVerName=Iridium {#AppVersion}
AppPublisher=Iridium
AppPublisherURL=https://github.com/kumoSleeping/Iridium
AppSupportURL=https://github.com/kumoSleeping/Iridium/issues
AppUpdatesURL=https://github.com/kumoSleeping/Iridium/releases
VersionInfoVersion=0.0.0.0
VersionInfoProductName=Iridium
DefaultDirName={autopf}\Iridium
DefaultGroupName=Iridium
DisableProgramGroupPage=yes
AllowNoIcons=yes
UsePreviousAppDir=yes
UsePreviousTasks=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=commandline
ArchitecturesAllowed={#ArchAllowed}
ArchitecturesInstallIn64BitMode={#ArchMode}
OutputBaseFilename=Iridium-Setup-{#AppVersion}-{#AppArch}
SetupIconFile=Iridium.ico
UninstallDisplayIcon={app}\iridium.exe
UninstallDisplayName=Iridium
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=no
LanguageDetectionMethod=uilanguage
; Do not use Restart Manager: holders run the same iridium.exe and must not be terminated by an
; installer. Use Iridium's in-app update while the app is running; exit it before re-running Setup.
CloseApplications=no
RestartApplications=no
ChangesEnvironment=yes
MinVersion=10.0

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "chinesesimplified"; MessagesFile: "languages\ChineseSimplified.isl"
Name: "chinesetraditional"; MessagesFile: "languages\ChineseTraditional.isl"

[CustomMessages]
english.StartMenuIcon=Create a &Start Menu shortcut
chinesesimplified.StartMenuIcon=创建开始菜单快捷方式(&S)
chinesetraditional.StartMenuIcon=建立開始功能表圖示(&S)
english.UninstallIcon=Uninstall Iridium
chinesesimplified.UninstallIcon=卸载 Iridium
chinesetraditional.UninstallIcon=解除安裝 Iridium
english.UninstallPromptAll=Remove all users' Iridium settings, databases, credentials and caches?
chinesesimplified.UninstallPromptAll=是否同时删除所有用户的 Iridium 设置、数据库、凭据和缓存？
chinesetraditional.UninstallPromptAll=是否同時刪除所有使用者的 Iridium 設定、資料庫、認證資料與快取？
english.UninstallPromptUser=Remove this user's Iridium settings, databases, credentials and caches?
chinesesimplified.UninstallPromptUser=是否同时删除此用户的 Iridium 设置、数据库、凭据和缓存？
chinesetraditional.UninstallPromptUser=是否同時刪除此使用者的 Iridium 設定、資料庫、認證資料與快取？
english.UninstallYes=Yes - remove Iridium data and caches
chinesesimplified.UninstallYes=是 - 删除 Iridium 数据与缓存
chinesetraditional.UninstallYes=是 - 刪除 Iridium 資料與快取
english.UninstallNo=No - keep user data for a future reinstall
chinesesimplified.UninstallNo=否 - 保留用户数据，便于以后重新安装
chinesetraditional.UninstallNo=否 - 保留使用者資料，以便日後重新安裝
english.UninstallCancel=Cancel - do not uninstall
chinesesimplified.UninstallCancel=取消 - 不卸载
chinesetraditional.UninstallCancel=取消 - 不要解除安裝
english.UninstallAgentNote=Agent transcripts (such as Claude Code and Codex) are never removed.
chinesesimplified.UninstallAgentNote=不会删除各 Agent（如 Claude Code、Codex）自己的对话记录。
chinesetraditional.UninstallAgentNote=不會刪除各 Agent（如 Claude Code、Codex）自己的對話記錄。
english.InstallScopeLabel=Install &scope:
chinesesimplified.InstallScopeLabel=安装范围(&S)：
chinesetraditional.InstallScopeLabel=安裝範圍(&S)：
english.InstallScopeUser=Only for &me (current user, no admin rights)
chinesesimplified.InstallScopeUser=仅为我安装（当前用户，无需管理员权限）(&M)
chinesetraditional.InstallScopeUser=僅為我安裝（目前使用者，無需系統管理員權限）(&M)
english.InstallScopeAll=For &all users (requires admin rights)
chinesesimplified.InstallScopeAll=为所有用户安装（需要管理员权限）(&A)
chinesetraditional.InstallScopeAll=為所有使用者安裝（需要系統管理員權限）(&A)
english.AdminRequired=Installing for all users needs administrator approval. Try again or choose "Only for me".
chinesesimplified.AdminRequired=为所有用户安装需要管理员批准。请重试，或选择“仅为我安装”。
chinesetraditional.AdminRequired=為所有使用者安裝需要系統管理員核准。請重試，或選擇「僅為我安裝」。
english.RegisterIrCommand=Registering the ir command...
chinesesimplified.RegisterIrCommand=正在注册 ir 命令...
chinesetraditional.RegisterIrCommand=正在註冊 ir 命令...
english.CleanupStartFailed=Iridium could not start its uninstall cleanup. Setup will continue removing program files.
chinesesimplified.CleanupStartFailed=Iridium 未能启动卸载清理。安装程序将继续移除程序文件。
chinesetraditional.CleanupStartFailed=Iridium 未能啟動解除安裝清理。安裝程式將繼續移除程式檔案。
english.CleanupCodeFailed=Iridium cleanup returned error %1. Some PATH, task or user-data cleanup may need to be repeated.
chinesesimplified.CleanupCodeFailed=Iridium 清理返回错误 %1。卸载后可能需要手动清理 PATH、任务计划或用户数据。
chinesetraditional.CleanupCodeFailed=Iridium 清理傳回錯誤 %1。解除安裝後可能需要手動清理 PATH、工作排程或使用者資料。

[Tasks]
Name: "startmenuicon"; Description: "{cm:StartMenuIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: checkedonce
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: checkedonce

[Files]
Source: "{#AppExe}"; DestDir: "{app}"; DestName: "iridium.exe"; Flags: ignoreversion
Source: "iridium.managed-user"; DestDir: "{app}"; DestName: ".iridium-setup"; Flags: ignoreversion; Check: not IsAdminInstallMode
Source: "iridium.managed-all"; DestDir: "{app}"; DestName: ".iridium-setup"; Flags: ignoreversion; Check: IsAdminInstallMode

[InstallDelete]
; Earlier built-in installs put a single shortcut at the Programs root. Keep Inno's Start menu
; folder and the optional desktop shortcut managed solely by this wizard.
Type: files; Name: "{userprograms}\Iridium.lnk"

[Registry]
; Drop the old built-in installer's Add/Remove Programs entry. Inno owns the new one.
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Uninstall\Iridium"; ValueType: none; Flags: deletekey

[Icons]
Name: "{autoprograms}\Iridium\Iridium"; Filename: "{app}\iridium.exe"; WorkingDir: "{app}"; IconFilename: "{app}\iridium.exe"; Comment: "Iridium"; Tasks: startmenuicon
Name: "{autoprograms}\Iridium\{cm:UninstallIcon}"; Filename: "{uninstallexe}"; IconFilename: "{app}\iridium.exe"; Comment: "{cm:UninstallIcon}"; Tasks: startmenuicon
Name: "{autodesktop}\Iridium"; Filename: "{app}\iridium.exe"; WorkingDir: "{app}"; IconFilename: "{app}\iridium.exe"; Comment: "Iridium"; Tasks: desktopicon

[Run]
; The program creates ir.cmd and adds its chosen program directory to PATH. A machine-wide
; install edits the system PATH; a per-user install edits the current user's PATH.
Filename: "{app}\iridium.exe"; Parameters: "install --place --prefix ""{app}"" --bin ""{app}"""; StatusMsg: "{cm:RegisterIrCommand}"; Flags: runhidden waituntilterminated
Filename: "{app}\iridium.exe"; Description: "{cm:LaunchProgram,Iridium}"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
; Files created after installation (the alias, updater side files and transaction remnants).
Type: files; Name: "{app}\ir.cmd"
Type: files; Name: "{app}\iridium.exe.prev"
Type: files; Name: "{app}\iridium.exe.trial"
Type: files; Name: "{app}\iridium.exe.refused"
Type: files; Name: "{app}\iridium.exe.next"
Type: files; Name: "{app}\iridium.exe.old.*"
Type: filesandordirs; Name: "{app}\.iridium-update-*"
Type: filesandordirs; Name: "{app}\.iridium-install-*"

[Code]
var
  PurgeUserData: Boolean;
  AllUsersInstalled: Boolean;
  ContinueAllUsers: Boolean;
  HandingOff: Boolean;
  ScopeLabel: TNewStaticText;
  ScopeUser: TNewRadioButton;
  ScopeAll: TNewRadioButton;
  UserDefaultDir, AllDefaultDir: String;

procedure SelectScope(AllUsers: Boolean);
begin
  ScopeAll.Checked := AllUsers;
  ScopeUser.Checked := not AllUsers;
  if AllUsers then
  begin
    if CompareText(WizardForm.DirEdit.Text, UserDefaultDir) = 0 then
      WizardForm.DirEdit.Text := AllDefaultDir;
  end
  else
  begin
    if CompareText(WizardForm.DirEdit.Text, AllDefaultDir) = 0 then
      WizardForm.DirEdit.Text := UserDefaultDir;
  end;
end;

procedure ScopeUserClick(Sender: TObject);
begin
  SelectScope(False);
end;

procedure ScopeAllClick(Sender: TObject);
begin
  SelectScope(True);
end;

procedure InitializeWizard;
var
  Base: TWinControl;
begin
  ContinueAllUsers := ExpandConstant('{param:IRIDIUM_SCOPE|0}') = 'all';
  UserDefaultDir := ExpandConstant('{localappdata}\Programs\Iridium');
  AllDefaultDir := ExpandConstant('{commonpf}\Iridium');
  Base := WizardForm.DirEdit.Parent;

  ScopeLabel := TNewStaticText.Create(WizardForm);
  ScopeLabel.Parent := Base;
  ScopeLabel.Left := WizardForm.DirEdit.Left;
  ScopeLabel.Top := WizardForm.DirEdit.Top + WizardForm.DirEdit.Height + ScaleY(26);
  ScopeLabel.Caption := CustomMessage('InstallScopeLabel');

  ScopeUser := TNewRadioButton.Create(WizardForm);
  ScopeUser.Parent := Base;
  ScopeUser.Left := ScopeLabel.Left;
  ScopeUser.Top := ScopeLabel.Top + ScopeLabel.Height + ScaleY(10);
  ScopeUser.Width := Base.Width - ScopeUser.Left - ScaleX(24);
  ScopeUser.Caption := CustomMessage('InstallScopeUser');
  ScopeUser.OnClick := @ScopeUserClick;
  ScopeLabel.FocusControl := ScopeUser;

  ScopeAll := TNewRadioButton.Create(WizardForm);
  ScopeAll.Parent := Base;
  ScopeAll.Left := ScopeLabel.Left;
  ScopeAll.Top := ScopeUser.Top + ScopeUser.Height + ScaleY(6);
  ScopeAll.Width := ScopeUser.Width;
  ScopeAll.Caption := CustomMessage('InstallScopeAll');
  ScopeAll.OnClick := @ScopeAllClick;

  if ContinueAllUsers or IsAdminInstallMode then
  begin
    ScopeAll.Checked := True;
    ScopeUser.Checked := False;
    ScopeAll.Enabled := False;
    ScopeUser.Enabled := False;
  end
  else
    SelectScope(False);
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := ContinueAllUsers and (PageID <= wpSelectDir);
end;

procedure CancelButtonClick(CurPageID: Integer; var Cancel, Confirm: Boolean);
begin
  if HandingOff then
    Confirm := False;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Params: String;
  Code: Integer;
begin
  Result := True;
  if (CurPageID = wpSelectDir) and ScopeAll.Checked and not IsAdminInstallMode then
  begin
    Params := '/ALLUSERS /IRIDIUM_SCOPE=all /LANG=' + ExpandConstant('{language}') +
      ' /DIR="' + WizardForm.DirEdit.Text + '"';
    if ShellExec('runas', ExpandConstant('{srcexe}'), Params,
      ExtractFileDir(ExpandConstant('{srcexe}')), SW_SHOW, ewNoWait, Code) then
    begin
      HandingOff := True;
      WizardForm.Close;
      Result := False;
    end
    else
    begin
      MsgBox(CustomMessage('AdminRequired'), mbError, MB_OK);
      Result := False;
    end;
  end;
end;

function InstalledAllUsers: Boolean;
var
  Scope: AnsiString;
begin
  Result := False;
  if LoadStringFromFile(ExpandConstant('{app}\.iridium-setup'), Scope) then
    Result := Pos('scope=all', Lowercase(Scope)) > 0;
end;

function HasPurgeSwitch: Boolean;
var
  I: Integer;
begin
  Result := False;
  for I := 1 to ParamCount do
    if CompareText(ParamStr(I), '/PURGE') = 0 then
      Result := True;
end;

function InitializeUninstall(): Boolean;
var
  Prompt: String;
begin
  Result := True;
  PurgeUserData := HasPurgeSwitch;
  AllUsersInstalled := InstalledAllUsers;
  if UninstallSilent then
    Exit;

  if AllUsersInstalled then
    Prompt := CustomMessage('UninstallPromptAll')
  else
    Prompt := CustomMessage('UninstallPromptUser');
  Prompt := Prompt + #13#10#13#10 +
    CustomMessage('UninstallYes') + #13#10 +
    CustomMessage('UninstallNo') + #13#10 +
    CustomMessage('UninstallCancel') + #13#10#13#10 +
    CustomMessage('UninstallAgentNote');

  case MsgBox(Prompt, mbConfirmation, MB_YESNOCANCEL or MB_DEFBUTTON2) of
    mrYes: PurgeUserData := True;
    mrNo: PurgeUserData := False;
    mrCancel: Result := False;
  end;
end;

procedure RunInstalledUninstaller;
var
  Exe, Params: String;
  Code: Integer;
begin
  Exe := ExpandConstant('{app}\iridium.exe');
  if not FileExists(Exe) then
    Exit;
  Params := 'uninstall --app --quiet --from-setup';
  if PurgeUserData then
    Params := Params + ' --purge';
  if AllUsersInstalled then
    Params := Params + ' --all-users';
  if not Exec(Exe, Params, ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, Code) then
    MsgBox(CustomMessage('CleanupStartFailed'),
      mbError, MB_OK)
  else if Code <> 0 then
    MsgBox(FmtMessage(CustomMessage('CleanupCodeFailed'), [IntToStr(Code)]),
      mbError, MB_OK);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    RunInstalledUninstaller;
end;

procedure ParkExistingExe(Dir: String);
var
  Exe, Bak, Stamp: String;
  N: Integer;
begin
  Exe := AddBackslash(Dir) + 'iridium.exe';
  if not FileExists(Exe) then
    Exit;
  Stamp := GetDateTimeString('yyyymmddhhnnss', #0, #0);
  Bak := Exe + '.old.' + Stamp;
  N := 0;
  while FileExists(Bak) and not DeleteFile(Bak) do
  begin
    N := N + 1;
    Bak := Exe + '.old.' + Stamp + IntToStr(N);
  end;
  RenameFile(Exe, Bak);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep <> ssInstall then
    Exit;

  // Rename any existing binary in the target directory or legacy data directory so Inno can
  // write the new iridium.exe while background runtime/holders keep the old image mapped.
  // Pure-digit .old.<digits> names match Iridium's own cleanup rules.
  ParkExistingExe(ExpandConstant('{app}'));
  ParkExistingExe(ExpandConstant('{localappdata}\Iridium'));
end;
