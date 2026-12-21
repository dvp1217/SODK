#ifndef AppVersion
  #define AppVersion "1.0.6"
#endif
#ifndef AppTag
  #define AppTag "V1.0.6"
#endif

[Setup]
AppId={{2C7604E0-24DE-4BC8-98C7-202420241001}
AppName=Пилот СОДК для AutoCAD 2024
AppVersion={#AppVersion}
AppPublisher=СОДК
DefaultDirName={userappdata}\Autodesk\ApplicationPlugins\SODK2024.bundle
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
OutputDir=..\dist
OutputBaseFilename=SODK2024-Setup-{#AppTag}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=no
RestartApplications=no
UninstallDisplayName=Пилот СОДК для AutoCAD 2024
Uninstallable=yes

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Files]
Source: "..\autocad\SODK2024.bundle\*"; DestDir: "{app}"; Flags: recursesubdirs createallsubdirs ignoreversion

[UninstallDelete]
Type: filesandordirs; Name: "{app}"
