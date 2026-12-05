; AIscendancy setup — remake only. Does not include the original game.
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
!include "WordFunc.nsh"
!include "nsDialogs.nsh"
!include "WinMessages.nsh"

!insertmacro GetParameters
!insertmacro GetOptions
!insertmacro GetDrives
!insertmacro WordReplace

Name "AIscendancy"
OutFile "AIscendancy-Setup.exe"
Unicode True
InstallDir "$LOCALAPPDATA\Programs\AIscendancy"
InstallDirRegKey HKCU "Software\AIscendancy" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ShowInstDetails show

!define APP_NAME "AIscendancy"
!define APP_VERSION "2026.12.05"
!define APP_REG "Software\Microsoft\Windows\CurrentVersion\Uninstall\AIscendancy"

VIProductVersion "2026.12.5.0"
VIAddVersionKey "ProductName" "AIscendancy"
VIAddVersionKey "FileDescription" "AIscendancy installer"
VIAddVersionKey "FileVersion" "${APP_VERSION}"
VIAddVersionKey "ProductVersion" "${APP_VERSION}"
VIAddVersionKey "LegalCopyright" "Remake: MIT licence (Mathieu CUNY). Original game not included."

; extract-cobs is used during setup only, never installed.
ReserveFile "extract-cobs.exe"

!define MUI_ICON "..\cmd\aiscendancy\icon\aiscendancy.ico"
!define MUI_UNICON "..\cmd\aiscendancy\icon\aiscendancy.ico"

!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Welcome to AIscendancy"
!define MUI_WELCOMEPAGE_TEXT "This will install AIscendancy, a modern remake of the 1995 game Ascendancy.$\r$\n$\r$\nYou need a copy of the original Ascendancy game already on this computer. That can be an installed copy (for example from GOG), a disc image file such as an .iso, or the CD in the drive. The installer will look for it for you.$\r$\n$\r$\nClick Next to continue."
!define MUI_LICENSEPAGE_TEXT_TOP "Please read the remake's licence. The original Ascendancy game is not included in this installer and remains your own copy."
!define MUI_DIRECTORYPAGE_TEXT_TOP "Please choose where to install AIscendancy, the remake. This is a new folder for the remake — not the folder of your original Ascendancy game."
!define MUI_DIRECTORYPAGE_TEXT_DESTINATION "Install AIscendancy in:"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Start AIscendancy now"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchGame
!define MUI_FINISHPAGE_TEXT "AIscendancy is installed. You can start it from the Desktop or the Start menu.$\r$\n$\r$\nYour original Ascendancy game has not been changed."
!define MUI_UNCONFIRMPAGE_TEXT_TOP "This will remove AIscendancy from your computer, including any original game files that were copied into the remake folder from a disc or disc image. Your original Ascendancy game, disc, image, and your saved games will be left as they are."

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "payload\LICENSE.txt"
!insertmacro MUI_PAGE_DIRECTORY
Page custom GameDirPage GameDirPageLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Var GameDir
Var GameDirFound
Var GameSource
Var Dialog
Var GameDirCtl
Var BrowseFolderBtn
Var BrowseImageBtn

; $R9 = folder to test. Sets $R8 to 1 if ASCEND00/01/02.COB are there.
Function HasThreeCobs
  StrCpy $R8 0
  IfFileExists "$R9\ASCEND00.COB" 0 has_done
  IfFileExists "$R9\ASCEND01.COB" 0 has_done
  IfFileExists "$R9\ASCEND02.COB" 0 has_done
  StrCpy $R8 1
  has_done:
FunctionEnd

; $R9 = folder the user chose or a candidate. Sets $R8 to a folder
; that contains the three COB files, or "" if none.
Function ResolveGameDir
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Return
  ${EndIf}
  Push $R9
  StrCpy $R7 $R9
  StrCpy $R9 "$R7\ASCEND"
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Pop $R9
    Return
  ${EndIf}
  StrCpy $R9 "$R7\Ascend"
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Pop $R9
    Return
  ${EndIf}
  StrCpy $R9 "$R7\GAME"
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Pop $R9
    Return
  ${EndIf}
  StrCpy $R9 "$R7\game"
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Pop $R9
    Return
  ${EndIf}
  StrCpy $R9 "$R7\DATA"
  Call HasThreeCobs
  ${If} $R8 == 1
    StrCpy $R8 $R9
    Pop $R9
    Return
  ${EndIf}
  Pop $R9
  StrCpy $R8 ""
FunctionEnd

; Classify $GameDir. Sets $GameSource to folder, image, or cd,
; may resolve $GameDir to the folder that actually holds the COBs,
; and sets $R7 to 1 if it is usable, or 0 if not.
Function ClassifySource
  StrCpy $GameSource ""
  StrCpy $R7 0
  ${If} $GameDir == ""
    Return
  ${EndIf}

  ; Accept a bare drive letter such as D:
  StrLen $0 $GameDir
  ${If} $0 == 2
    StrCpy $1 $GameDir 1 1
    ${If} $1 == ":"
      StrCpy $GameDir "$GameDir\"
    ${EndIf}
  ${EndIf}

  IfFileExists "$GameDir\*.*" classify_dir
  IfFileExists "$GameDir" classify_file
  Return

  classify_file:
    StrCpy $GameSource "image"
    nsExec::ExecToStack '"$PLUGINSDIR\extract-cobs.exe" --check --src "$GameDir"'
    Pop $0
    Pop $1
    ${If} $0 == 0
      StrCpy $R7 1
    ${EndIf}
    Return

  classify_dir:
    StrCpy $R9 $GameDir
    Call ResolveGameDir
    ${If} $R8 == ""
      StrCpy $R7 0
      Return
    ${EndIf}
    StrCpy $GameDir $R8
    StrCpy $0 $GameDir 2
    StrCpy $0 "$0\"
    System::Call 'kernel32::GetDriveType(t "$0") i .r1'
    ${If} $1 == 5
      StrCpy $GameSource "cd"
    ${Else}
      StrCpy $GameSource "folder"
    ${EndIf}
    StrCpy $R7 1
FunctionEnd

!macro TryGameCand PATH
  StrCpy $R9 "${PATH}"
  Call ResolveGameDir
  ${If} $R8 != ""
    StrCpy $GameDir $R8
    StrCpy $GameDirFound "1"
    StrCpy $GameSource "folder"
    Goto found_game
  ${EndIf}
!macroend

Function FindGameOnCd
  ; $9 is the drive, for example "D:\". GetDrives requires we push a result.
  Push $R7
  Push $R8
  Push $R9
  StrCpy $R9 $9
  Call ResolveGameDir
  ${If} $R8 != ""
    StrCpy $GameDir $R8
    StrCpy $GameDirFound "1"
    StrCpy $GameSource "cd"
    Pop $R9
    Pop $R8
    Pop $R7
    Push "StopGetDrives"
    Return
  ${EndIf}
  Pop $R9
  Pop $R8
  Pop $R7
  Push ""
FunctionEnd

Function FindGame
  ; Installed copies first (GOG, Steam, common folders, registry), then CDs.
  !insertmacro TryGameCand "C:\GOG Games\Ascendancy"
  !insertmacro TryGameCand "$PROGRAMFILES32\GOG Galaxy\Games\Ascendancy"
  !insertmacro TryGameCand "$PROGRAMFILES\GOG Galaxy\Games\Ascendancy"
  !insertmacro TryGameCand "$PROGRAMFILES32\Steam\steamapps\common\Ascendancy"
  !insertmacro TryGameCand "$PROGRAMFILES\Steam\steamapps\common\Ascendancy"
  !insertmacro TryGameCand "$PROFILE\dosbox\Ascend"
  !insertmacro TryGameCand "$PROFILE\DOSBox\Ascend"
  !insertmacro TryGameCand "C:\Ascendancy"
  !insertmacro TryGameCand "C:\ASCEND"
  !insertmacro TryGameCand "C:\Games\Ascendancy"
  !insertmacro TryGameCand "D:\Games\Ascendancy"
  !insertmacro TryGameCand "E:\Games\Ascendancy"
  !insertmacro TryGameCand "F:\Games\Ascendancy"
  !insertmacro TryGameCand "G:\Games\Ascendancy"
  !insertmacro TryGameCand "D:\GOG Games\Ascendancy"
  !insertmacro TryGameCand "E:\GOG Games\Ascendancy"
  !insertmacro TryGameCand "D:\Ascendancy"
  !insertmacro TryGameCand "E:\Ascendancy"

  Push $0
  Push $1
  Push $2
  StrCpy $0 0
  gog_loop:
    EnumRegKey $1 HKLM "Software\WOW6432Node\GOG.com\Games" $0
    StrCmp $1 "" gog_hkcu
    ReadRegStr $2 HKLM "Software\WOW6432Node\GOG.com\Games\$1" "path"
    StrCmp $2 "" 0 gog_try
    ReadRegStr $2 HKLM "Software\WOW6432Node\GOG.com\Games\$1" "PATH"
    StrCmp $2 "" gog_next
    gog_try:
      StrCpy $R9 $2
      Call ResolveGameDir
      ${If} $R8 != ""
        StrCpy $GameDir $R8
        StrCpy $GameDirFound "1"
        StrCpy $GameSource "folder"
        Pop $2
        Pop $1
        Pop $0
        Goto found_game
      ${EndIf}
    gog_next:
    IntOp $0 $0 + 1
    Goto gog_loop
  gog_hkcu:
  StrCpy $0 0
  gog_hkcu_loop:
    EnumRegKey $1 HKCU "Software\GOG.com\Games" $0
    StrCmp $1 "" steam_reg
    ReadRegStr $2 HKCU "Software\GOG.com\Games\$1" "path"
    StrCmp $2 "" 0 gog_hkcu_try
    ReadRegStr $2 HKCU "Software\GOG.com\Games\$1" "PATH"
    StrCmp $2 "" gog_hkcu_next
    gog_hkcu_try:
      StrCpy $R9 $2
      Call ResolveGameDir
      ${If} $R8 != ""
        StrCpy $GameDir $R8
        StrCpy $GameDirFound "1"
        StrCpy $GameSource "folder"
        Pop $2
        Pop $1
        Pop $0
        Goto found_game
      ${EndIf}
    gog_hkcu_next:
    IntOp $0 $0 + 1
    Goto gog_hkcu_loop
  steam_reg:
    ReadRegStr $2 HKLM "Software\WOW6432Node\Valve\Steam" "InstallPath"
    StrCmp $2 "" steam_user
    StrCpy $R9 "$2\steamapps\common\Ascendancy"
    Call ResolveGameDir
    ${If} $R8 != ""
      StrCpy $GameDir $R8
      StrCpy $GameDirFound "1"
      StrCpy $GameSource "folder"
      Pop $2
      Pop $1
      Pop $0
      Goto found_game
    ${EndIf}
  steam_user:
    ReadRegStr $2 HKCU "Software\Valve\Steam" "SteamPath"
    StrCmp $2 "" gog_pop
    StrCpy $R9 "$2\steamapps\common\Ascendancy"
    Call ResolveGameDir
    ${If} $R8 != ""
      StrCpy $GameDir $R8
      StrCpy $GameDirFound "1"
      StrCpy $GameSource "folder"
      Pop $2
      Pop $1
      Pop $0
      Goto found_game
    ${EndIf}
  gog_pop:
  Pop $2
  Pop $1
  Pop $0
  ; No installed copy found. Look at CD drives and mounted disc images.
  ${GetDrives} "CDROM" "FindGameOnCd"
  Return
  found_game:
FunctionEnd

Function .onInit
  InitPluginsDir
  SetOverwrite on
  File "/oname=$PLUGINSDIR\extract-cobs.exe" "extract-cobs.exe"
  StrCpy $GameDirFound "0"
  StrCpy $GameSource ""
  ${GetParameters} $0
  ClearErrors
  ${GetOptions} $0 "/GAME=" $1
  ${If} ${Errors}
  ${OrIf} $1 == ""
    Call FindGame
  ${Else}
    StrCpy $GameDir $1
    Call ClassifySource
    ${If} $R7 == 1
      StrCpy $GameDirFound "1"
    ${EndIf}
  ${EndIf}
FunctionEnd

Function GameDirPage
  !insertmacro MUI_HEADER_TEXT "Your original Ascendancy game" "This can be an installed copy, a disc image file, or the CD in the drive."
  nsDialogs::Create 1018
  Pop $Dialog

  ${If} $GameDirFound == "1"
    ${NSD_CreateLabel} 0 0 100% 40u "We found your original Ascendancy game below. If that is right, click Next. If not, choose a different folder, a disc image, or your CD drive."
  ${Else}
    ${NSD_CreateLabel} 0 0 100% 52u "We could not find your original Ascendancy game automatically. Please choose one of these:$\r$\n• the folder of an installed copy$\r$\n• a disc image file (usually ending in .iso)$\r$\n• the CD in the drive, or a disc image you have already opened"
  ${EndIf}
  Pop $0

  ${NSD_CreateLabel} 0 56u 100% 12u "Folder, disc image, or CD drive:"
  Pop $0
  ${NSD_CreateText} 0 70u 100% 12u "$GameDir"
  Pop $GameDirCtl
  ${NSD_CreateButton} 0 88u 48% 14u "Browse for folder..."
  Pop $BrowseFolderBtn
  ${NSD_OnClick} $BrowseFolderBtn GameDirBrowseFolder
  ${NSD_CreateButton} 52% 88u 48% 14u "Browse for disc image..."
  Pop $BrowseImageBtn
  ${NSD_OnClick} $BrowseImageBtn GameDirBrowseImage
  ${NSD_CreateLabel} 0 108u 100% 22u "If you choose a disc image or a CD, the needed files are copied into the remake folder, so you will not need the disc afterwards."
  Pop $0

  nsDialogs::Show
FunctionEnd

Function GameDirBrowseFolder
  ${NSD_GetText} $GameDirCtl $0
  ${If} $0 == ""
    StrCpy $0 $PROGRAMFILES32
  ${EndIf}
  nsDialogs::SelectFolderDialog "Choose the folder of your installed Ascendancy game, or the drive of a CD or opened disc image" $0
  Pop $0
  ${If} $0 != "error"
  ${AndIf} $0 != ""
    StrCpy $GameDir $0
    ${NSD_SetText} $GameDirCtl $GameDir
  ${EndIf}
FunctionEnd

Function GameDirBrowseImage
  ${NSD_GetText} $GameDirCtl $0
  nsDialogs::SelectFileDialog open "$0" "Disc images|*.iso;*.bin;*.cue;*.img;*.mdf|ISO files|*.iso|All files|*.*"
  Pop $0
  ${If} $0 != "error"
  ${AndIf} $0 != ""
    StrCpy $GameDir $0
    ${NSD_SetText} $GameDirCtl $GameDir
  ${EndIf}
FunctionEnd

Function GameDirPageLeave
  ${NSD_GetText} $GameDirCtl $GameDir
  Call ClassifySource
  ${If} $R7 == 1
    Return
  ${EndIf}
  ${If} $GameSource == "image"
    MessageBox MB_ICONEXCLAMATION "We could not read the original game files from that disc image.$\r$\n$\r$\nPlease check it is a copy of Ascendancy, that the file is not damaged, and that it has finished copying. You can also choose a folder or the CD in the drive."
  ${Else}
    MessageBox MB_ICONEXCLAMATION "That does not look like Ascendancy.$\r$\n$\r$\nPlease choose the folder that contains ASCEND00.COB, ASCEND01.COB and ASCEND02.COB, a disc image of the game (usually a file ending in .iso), or the CD drive if the disc is in the computer."
  ${EndIf}
  Abort
FunctionEnd

Function WriteGameConfig
  ; Default settings, plus the original-game folder chosen above.
  ; Backslashes must be doubled in JSON. Do not copy any personal settings.
  ${WordReplace} $GameDir "\" "\\" "+" $R0
  ${WordReplace} $R0 '"' '\"' "+" $R0
  FileOpen $0 "$INSTDIR\aiscendancy.json" w
  FileWrite $0 "{$\r$\n"
  FileWrite $0 '  "game": "$R0",$\r$\n'
  FileWrite $0 '  "music": true,$\r$\n'
  FileWrite $0 '  "volume": 0.6,$\r$\n'
  FileWrite $0 '  "music-gap": "3m",$\r$\n'
  FileWrite $0 '  "sfx": 0.6,$\r$\n'
  FileWrite $0 '  "intro-voiceover": true,$\r$\n'
  FileWrite $0 '  "fullscreen": true,$\r$\n'
  FileWrite $0 '  "widescreen": false,$\r$\n'
  FileWrite $0 '  "scale": "fit",$\r$\n'
  FileWrite $0 '  "filter": "nearest",$\r$\n'
  FileWrite $0 '  "vsync": true,$\r$\n'
  FileWrite $0 '  "window-width": 1280,$\r$\n'
  FileWrite $0 '  "window-height": 960$\r$\n'
  FileWrite $0 "}$\r$\n"
  FileClose $0
FunctionEnd

Function LaunchGame
  SetOutPath $INSTDIR
  Exec '"$INSTDIR\aiscendancy.exe"'
FunctionEnd

Section "AIscendancy" SecMain
  Call ClassifySource
  ${If} $R7 != 1
    MessageBox MB_ICONSTOP "AIscendancy needs your original Ascendancy game.$\r$\n$\r$\nPlease choose the folder of an installed copy, a disc image file (usually .iso), or the CD in the drive. For a silent install, pass /GAME= followed by that path."
    Abort
  ${EndIf}

  SetOutPath $INSTDIR
  File "payload\aiscendancy.exe"
  File "payload\LICENSE.txt"
  File "payload\README.txt"
  File "payload\README-upstream.md"
  ; Voice-over and HD portraits live in this repository; pack them when present.
  !if /FileExists "payload\voiceover\intro_vo.ogg"
    SetOutPath $INSTDIR\voiceover
    File "payload\voiceover\intro_vo.ogg"
    SetOutPath $INSTDIR
  !endif
  !if /FileExists "payload\hd\portraits\Arbryls.png"
    SetOutPath $INSTDIR
    File /r "payload\hd"
    SetOutPath $INSTDIR
  !endif

  ${If} $GameSource == "image"
  ${OrIf} $GameSource == "cd"
    DetailPrint "Copying the original game files (this may take a minute)..."
    CreateDirectory "$INSTDIR\gamedata"
    nsExec::ExecToLog '"$PLUGINSDIR\extract-cobs.exe" --src "$GameDir" --dst "$INSTDIR\gamedata"'
    Pop $0
    ${If} $0 != 0
      RMDir /r "$INSTDIR\gamedata"
      MessageBox MB_ICONSTOP "We could not copy the original game files from that disc or image.$\r$\n$\r$\nIf you chose a disc image, please check it is a copy of Ascendancy and that the file is not damaged. If you are using a CD, make sure it is in the drive and readable. Then try again, or choose a different folder or image."
      Abort
    ${EndIf}
    IfFileExists "$INSTDIR\gamedata\ASCEND00.COB" 0 copy_failed
    IfFileExists "$INSTDIR\gamedata\ASCEND01.COB" 0 copy_failed
    IfFileExists "$INSTDIR\gamedata\ASCEND02.COB" 0 copy_failed
    Goto copy_ok
    copy_failed:
      RMDir /r "$INSTDIR\gamedata"
      MessageBox MB_ICONSTOP "We could not copy the original game files from that disc or image.$\r$\n$\r$\nPlease try again, or choose a different folder or image."
      Abort
    copy_ok:
    StrCpy $GameDir "$INSTDIR\gamedata"
  ${EndIf}

  Call WriteGameConfig

  ; Shortcuts use the install folder as their start folder, so the
  ; remake finds aiscendancy.json next to the program.
  CreateDirectory "$SMPROGRAMS\AIscendancy"
  CreateShortCut "$SMPROGRAMS\AIscendancy\AIscendancy.lnk" "$INSTDIR\aiscendancy.exe" "" "$INSTDIR\aiscendancy.exe" 0 SW_SHOWNORMAL "" "AIscendancy"
  CreateShortCut "$SMPROGRAMS\AIscendancy\Uninstall AIscendancy.lnk" "$INSTDIR\Uninstall.exe"
  CreateShortCut "$DESKTOP\AIscendancy.lnk" "$INSTDIR\aiscendancy.exe" "" "$INSTDIR\aiscendancy.exe" 0 SW_SHOWNORMAL "" "AIscendancy"

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\AIscendancy" "InstallDir" $INSTDIR
  WriteRegStr HKCU "${APP_REG}" "DisplayName" "AIscendancy"
  WriteRegStr HKCU "${APP_REG}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${APP_REG}" "Publisher" "AIscendancy remake"
  WriteRegStr HKCU "${APP_REG}" "InstallLocation" $INSTDIR
  WriteRegStr HKCU "${APP_REG}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${APP_REG}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegStr HKCU "${APP_REG}" "DisplayIcon" "$INSTDIR\aiscendancy.exe"
  WriteRegDWORD HKCU "${APP_REG}" "NoModify" 1
  WriteRegDWORD HKCU "${APP_REG}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\aiscendancy.exe"
  Delete "$INSTDIR\aiscendancy.json"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\README-upstream.md"
  Delete "$INSTDIR\voiceover\intro_vo.ogg"
  RMDir "$INSTDIR\voiceover"
  RMDir /r "$INSTDIR\hd"
  RMDir /r "$INSTDIR\gamedata"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$DESKTOP\AIscendancy.lnk"
  Delete "$SMPROGRAMS\AIscendancy\AIscendancy.lnk"
  Delete "$SMPROGRAMS\AIscendancy\Uninstall AIscendancy.lnk"
  RMDir "$SMPROGRAMS\AIscendancy"
  DeleteRegKey HKCU "${APP_REG}"
  DeleteRegKey HKCU "Software\AIscendancy"
  ; Leave the original game, disc, image, and saved games (%LOCALAPPDATA%\aiscendancy) alone.
SectionEnd
