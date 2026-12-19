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
#else
  #define SpotName "SpotVerse"
  #define SpotID "SpotVerse.3mr-ops"
  #define SpotFile "SpotVerse-" + SpotVersion + "-windows-x64-setup"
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
UninstallDisplayIcon={app}\SpotVerse.exe
CloseApplications=yes
CloseApplicationsFilter=SpotVerse.exe
RestartApplications=no
OutputDir={#SpotOutput}
OutputBaseFilename={#SpotFile}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Files]
Source: "{#SpotPayload}\SpotVerse.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SpotPayload}\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SpotPayload}\licenses\*"; DestDir: "{app}\licenses"; Flags: ignoreversion recursesubdirs

[Icons]
#ifndef SpotTest
Name: "{userprograms}\SpotVerse"; Filename: "{app}\SpotVerse.exe"; WorkingDir: "{app}"
#endif

; Only setup-owned files are uninstalled. Never remove profile or user files.

#ifdef SpotM2M
[Tasks]
Name: "m2m"; Description: "Download offline lyrics translation (M2M100, about 500 MB plus runtime)"; Flags: unchecked

[Run]
Filename: "{app}\SpotVerse.exe"; Parameters: "--install-m2m-translation"; WorkingDir: "{app}"; Tasks: m2m; Flags: nowait skipifsilent
#endif
#ifdef SpotTest
  #ifdef SpotM2M
[Code]
procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssInstall then
  begin
    if WizardIsTaskSelected('m2m') then
      Log('SpotVerse integration check: model task selected')
    else
      Log('SpotVerse integration check: model task not selected');
  end;
end;
  #endif
#endif