; Timimi setup for Windows: installs the timimi host program for the current user (no admin
; rights needed) and registers it with Chrome, Chromium, Edge, Brave and Firefox.
; installer/build.sh copies timimi.exe next to this script and runs:
;   makensis -DVERSION=3.0.0 timimi.nsi
Unicode true
RequestExecutionLevel user

!ifndef VERSION
  !define VERSION "dev"
!endif
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Timimi"

!include "MUI2.nsh"
!define MUI_ICON "logo.ico"
!define MUI_UNICON "${NSISDIR}\Contrib\Graphics\Icons\modern-uninstall.ico"
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\readme.txt"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "license.txt"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Name "Timimi ${VERSION}"
OutFile "Timimi-Setup-${VERSION}.exe"
InstallDir "$LOCALAPPDATA\Timimi"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
ShowInstDetails show
ShowUninstDetails show

Section "Timimi"
  SetOutPath "$INSTDIR"
  File "timimi.exe"
  File "timimi-chrome.json"
  File "timimi-firefox.json"
  File "license.txt"
  File "readme.txt"

  ; Each browser finds the host through its own registry key
  WriteRegStr HKCU "Software\Google\Chrome\NativeMessagingHosts\timimi" "" "$INSTDIR\timimi-chrome.json"
  WriteRegStr HKCU "Software\Chromium\NativeMessagingHosts\timimi" "" "$INSTDIR\timimi-chrome.json"
  WriteRegStr HKCU "Software\Microsoft\Edge\NativeMessagingHosts\timimi" "" "$INSTDIR\timimi-chrome.json"
  WriteRegStr HKCU "Software\BraveSoftware\Brave-Browser\NativeMessagingHosts\timimi" "" "$INSTDIR\timimi-chrome.json"
  WriteRegStr HKCU "Software\Mozilla\NativeMessagingHosts\timimi" "" "$INSTDIR\timimi-firefox.json"

  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "Timimi"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "Timimi"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  DeleteRegKey HKCU "Software\Google\Chrome\NativeMessagingHosts\timimi"
  DeleteRegKey HKCU "Software\Chromium\NativeMessagingHosts\timimi"
  DeleteRegKey HKCU "Software\Microsoft\Edge\NativeMessagingHosts\timimi"
  DeleteRegKey HKCU "Software\BraveSoftware\Brave-Browser\NativeMessagingHosts\timimi"
  DeleteRegKey HKCU "Software\Mozilla\NativeMessagingHosts\timimi"
  DeleteRegKey HKCU "${UNINST_KEY}"

  Delete "$INSTDIR\timimi.exe"
  Delete "$INSTDIR\timimi-chrome.json"
  Delete "$INSTDIR\timimi-firefox.json"
  Delete "$INSTDIR\license.txt"
  Delete "$INSTDIR\readme.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd
