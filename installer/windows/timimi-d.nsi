; Timimi-D setup for Windows: installs the timimi-d host program for the current user (no admin
; rights needed) and registers it, as "timimi_d" (no "-" allowed in host names), with Chrome, Chromium, Edge, Brave and Firefox.
; installer/build.sh copies timimi-d.exe next to this script and runs:
;   makensis -DVERSION=3.0.0 timimi-d.nsi
Unicode true
RequestExecutionLevel user

!ifndef VERSION
  !define VERSION "dev"
!endif
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Timimi-D"

!include "MUI2.nsh"
!define MUI_ICON "logo.ico"
; forward slashes work for makensis on Windows and on Linux
!define MUI_UNICON "${NSISDIR}/Contrib/Graphics/Icons/modern-uninstall.ico"
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\readme.txt"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "license.txt"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Name "Timimi-D ${VERSION}"
OutFile "Timimi-D-Setup-${VERSION}.exe"
InstallDir "$LOCALAPPDATA\Timimi-D"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
ShowInstDetails show
ShowUninstDetails show

Section "Timimi-D"
  SetOutPath "$INSTDIR"
  File "timimi-d.exe"
  File "timimi-d-chrome.json"
  File "timimi-d-firefox.json"
  File "license.txt"
  File "readme.txt"

  ; Each browser finds the host through its own registry key
  WriteRegStr HKCU "Software\Google\Chrome\NativeMessagingHosts\timimi_d" "" "$INSTDIR\timimi-d-chrome.json"
  WriteRegStr HKCU "Software\Chromium\NativeMessagingHosts\timimi_d" "" "$INSTDIR\timimi-d-chrome.json"
  WriteRegStr HKCU "Software\Microsoft\Edge\NativeMessagingHosts\timimi_d" "" "$INSTDIR\timimi-d-chrome.json"
  WriteRegStr HKCU "Software\BraveSoftware\Brave-Browser\NativeMessagingHosts\timimi_d" "" "$INSTDIR\timimi-d-chrome.json"
  WriteRegStr HKCU "Software\Mozilla\NativeMessagingHosts\timimi_d" "" "$INSTDIR\timimi-d-firefox.json"

  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "Timimi-D"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "Timimi-D"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  DeleteRegKey HKCU "Software\Google\Chrome\NativeMessagingHosts\timimi_d"
  DeleteRegKey HKCU "Software\Chromium\NativeMessagingHosts\timimi_d"
  DeleteRegKey HKCU "Software\Microsoft\Edge\NativeMessagingHosts\timimi_d"
  DeleteRegKey HKCU "Software\BraveSoftware\Brave-Browser\NativeMessagingHosts\timimi_d"
  DeleteRegKey HKCU "Software\Mozilla\NativeMessagingHosts\timimi_d"
  DeleteRegKey HKCU "${UNINST_KEY}"

  Delete "$INSTDIR\timimi-d.exe"
  Delete "$INSTDIR\timimi-d-chrome.json"
  Delete "$INSTDIR\timimi-d-firefox.json"
  Delete "$INSTDIR\license.txt"
  Delete "$INSTDIR\readme.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd
