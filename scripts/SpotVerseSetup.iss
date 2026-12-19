#ifndef SpotVersion
  #define SpotVersion "1.2.2"
#endif
#ifndef SpotPayload
  #define SpotPayload "..\dist\windows-x64"
#endif
#ifndef SpotOutput
  #define SpotOutput "..\dist"
#endif
#ifdef SpotTest
  #define SpotName "SpotVerse Installer Test"
  #define SpotID "SpotVerse.Installer.Smoke.1"
  #define SpotFile "SpotVerse-Installer-Smoke"
#elif defined(SpotPreview)
  #define SpotName "SpotVerse Preview"
  #define SpotID "SpotVerse.Preview.Overnight"
  #define SpotFile "SpotVerse-" + SpotVersion + "-windows-x64-preview-setup"
#else
  #define SpotName "SpotVerse"
  #define SpotID "SpotVerse.3mr-ops"
  #define SpotFile "SpotVerse-" + SpotVersion + "-windows-x64-setup"
#endif

#ifdef SpotPreview
  #define SpotExe "SpotVersePreview.exe"
#else
  #define SpotExe "SpotVerse.exe"
#endif

[Setup]
AppId={#SpotID}
AppName={#SpotName}
AppVersion={#SpotVersion}
AppPublisher=SpotVerse
AppPublisherURL=https://github.com/3mr-ops/SpotVerse
AppSupportURL=https://github.com/3mr-ops/SpotVerse/issues
DefaultDirName={localappdata}\Programs\{#SpotName}
DisableProgramGroupPage=yes
DisableDirPage=no
UsePreviousAppDir=yes
UsePreviousTasks=no
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
UninstallDisplayName={#SpotName}
UninstallDisplayIcon={app}\{#SpotExe}
CloseApplications=yes
CloseApplicationsFilter={#SpotExe}
RestartApplications=no
OutputDir={#SpotOutput}
OutputBaseFilename={#SpotFile}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Files]
Source: "{#SpotPayload}\SpotVerse.exe"; DestDir: "{app}"; DestName: "{#SpotExe}"; Flags: ignoreversion
Source: "{#SpotPayload}\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SpotPayload}\licenses\*"; DestDir: "{app}\licenses"; Flags: ignoreversion recursesubdirs

[Icons]
#ifndef SpotTest
Name: "{userprograms}\{#SpotName}"; Filename: "{app}\{#SpotExe}"; WorkingDir: "{app}"
#endif

; Only setup-owned files are uninstalled. Never remove profile or user files.

#ifdef SpotM2M
[Tasks]
Name: "m2m"; Description: "Download offline lyrics translation (M2M100, about 545 MB with runtime)"; Flags: unchecked

#endif

[Code]
#ifdef SpotPreview
function PreviewFolderError(Directory: String): String;
begin
  Result := '';
  if FileExists(AddBackslash(Directory) + 'SpotVerse.exe') then
    Result := 'That folder already contains regular SpotVerse. Choose a separate folder for SpotVerse Preview.';
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Detail: String;
begin
  Result := True;
  if (CurPageID = wpSelectDir) and (not WizardSilent) then
  begin
    Detail := PreviewFolderError(WizardDirValue);
    if Detail <> '' then
    begin
      MsgBox(Detail, mbError, MB_OK);
      Result := False;
    end;
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := PreviewFolderError(ExpandConstant('{app}'));
end;
#endif

#ifdef SpotM2M
procedure CurStepChanged(CurStep: TSetupStep);
var
  ResultCode: Integer;
  Started: Boolean;
begin
#ifdef SpotTest
  if CurStep = ssInstall then
  begin
    if WizardIsTaskSelected('m2m') then
      Log('SpotVerse integration check: model task selected')
    else
      Log('SpotVerse integration check: model task not selected');
  end;
#endif
  if (CurStep = ssPostInstall) and (not WizardSilent) and WizardIsTaskSelected('m2m') then
  begin
    WizardForm.StatusLabel.Caption := 'Downloading offline translation (about 545 MB)...';
    WizardForm.StatusLabel.Update;
    Started := Exec(ExpandConstant('{app}\{#SpotExe}'), '--install-m2m-translation',
      ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, ResultCode);
    if not Started or (ResultCode <> 0) then
      MsgBox('SpotVerse is installed. The optional translation download did not finish. You can try again from Settings > Lyrics.', mbInformation, MB_OK);
  end;
end;
#endif
