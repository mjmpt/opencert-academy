; OpenCert Academy setup program for Windows (x64 and Arm64), built on Linux
; by app/deploy/installers.sh with makensis. Defines: VERSION, VIVERSION, CPU,
; SRC (the unpacked Windows package), ICON, OUTFILE.
;
; Per-user install: no administrator prompt. Files go to
; %LOCALAPPDATA%\Programs\OpenCertAcademy, with Start menu and desktop
; shortcuts and an entry in Apps and Features. Progress lives in
; %APPDATA%\OpenCertAcademy and is never touched by setup or uninstall.

Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel user
ManifestDPIAware true

!define APP "OpenCert Academy"
!define EXE "OpenCertAcademy.exe"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\OpenCertAcademy"

Name "${APP}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\OpenCertAcademy"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
BrandingText "${APP} ${VERSION}"

VIProductVersion "${VIVERSION}"
VIAddVersionKey "ProductName" "${APP}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "FileDescription" "${APP} setup (${CPU})"
VIAddVersionKey "LegalCopyright" "Code AGPL-3.0, content CC BY-SA 4.0"
VIAddVersionKey "CompanyName" "OpenCert Academy project"

!include "MUI2.nsh"
!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Start ${APP} now"
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\README.txt"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Show the README"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "${SRC}\LICENSE.txt"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "${APP}" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  ; An update replaces the course files completely, so lessons removed
  ; upstream do not linger.
  RMDir /r "$INSTDIR\content"
  RMDir /r "$INSTDIR\data"
  File /r "${SRC}\*.*"
  File "/oname=OpenCertAcademy.ico" "${ICON}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateShortcut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\OpenCertAcademy.ico" 0

  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "${APP}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "OpenCert Academy project"
  WriteRegStr HKCU "${UNINST_KEY}" "URLInfoAbout" "https://opencertacademy.org/"
  WriteRegStr HKCU "${UNINST_KEY}" "HelpLink" "https://github.com/mjmpt/opencert-academy"
  WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\OpenCertAcademy.ico"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINST_KEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Desktop shortcut" SecDesktop
  CreateShortcut "$DESKTOP\${APP}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\OpenCertAcademy.ico" 0
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "The program, all courses and the Start menu shortcut."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "A shortcut on the desktop."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  Delete "$SMPROGRAMS\${APP}.lnk"
  Delete "$DESKTOP\${APP}.lnk"
  RMDir /r "$INSTDIR\content"
  RMDir /r "$INSTDIR\data"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\OpenCertAcademy.ico"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\CONTENT-LICENSE.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINST_KEY}"
SectionEnd
