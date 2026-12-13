@echo off
pushd "%TEMP%"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Uninstall-SpotVerse.ps1" -InstallDirectory "%~dp0."
set "spotverseUninstallExit=%ERRORLEVEL%"
popd
pause
exit /b %spotverseUninstallExit%