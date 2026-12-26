@echo off
pushd "%TEMP%"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Uninstall-Vynero.ps1" -InstallDirectory "%~dp0."
set "vyneroUninstallExit=%ERRORLEVEL%"
popd
pause
exit /b %vyneroUninstallExit%