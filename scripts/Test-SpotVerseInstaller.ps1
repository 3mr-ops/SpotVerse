[CmdletBinding()]
param([Parameter(Mandatory)][string] $Setup, [Parameter(Mandatory)][string] $Sandbox, [switch] $TestM2M, [switch] $TestPreview)
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath $Setup).Path
if ([IO.Path]::GetFileName($exe) -cne 'SpotVerse-Installer-Smoke.exe') { throw 'Use the test-identity installer.' }
$base = (Resolve-Path -LiteralPath $Sandbox).Path
if ((Get-Item -LiteralPath $base).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Test workspace cannot be linked.' }
$root = Join-Path $base ('installer-smoke-' + [guid]::NewGuid().ToString('N'))
$install = Join-Path $root 'Test Application'
$profile = Join-Path $root 'test-profile.txt'
$appName = if ($TestPreview) { 'SpotVersePreview.exe' } else { 'SpotVerse.exe' }
$app = Join-Path $install $appName
$entry = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\SpotVerse.Installer.Smoke.1_is1'
if (Test-Path -LiteralPath $entry) { throw 'A previous installer test is still registered.' }
New-Item -Path $root -ItemType Directory | Out-Null
Set-Content -LiteralPath $profile -Value 'preserve profile'
for ($cycle=1; $cycle -le 2; $cycle++) {
 $log = Join-Path $root "setup-$cycle.log"
 $arguments = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/DIR="'+$install+'"'),('/LOG="'+$log+'"'))
 if ($TestM2M -and $cycle -eq 1) { $arguments += '/TASKS=m2m' }
 $p = Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -Wait -PassThru
 if ($TestM2M -and $p.ExitCode -eq 0) {
   $lines = [IO.File]::ReadAllText($log)
   $expect = if ($cycle -eq 1) { 'model task selected' } else { 'model task not selected' }
   if (!$lines.Contains("SpotVerse integration check: $expect")) { throw "Unexpected model task selection on cycle $cycle" }
   if ($lines.Contains('--install-m2m-translation')) { throw 'Silent setup launched the interactive model download.' }
 }
 if ($p.ExitCode -ne 0 -or !(Test-Path -LiteralPath $app)) { throw "Test install failed on cycle $cycle ($($p.ExitCode))." }
 $arp = Get-ItemProperty -LiteralPath $entry
 if ($arp.DisplayName -ne 'SpotVerse Installer Test' -or $arp.InstallLocation.TrimEnd('\') -ne $install) { throw 'Unexpected Installed apps registration.' }
 if ($arp.UninstallString -notmatch '^"([^"]+)"$') { throw 'Expected a direct graphical uninstaller command.' }
 $uninstall = (Resolve-Path -LiteralPath $Matches[1]).Path
 if ([IO.Path]::GetDirectoryName($uninstall) -ne $install -or [IO.Path]::GetFileName($uninstall) -notmatch '^unins\d{3}\.exe$') { throw 'Uninstaller is outside the test application folder.' }
 $unmanaged = Join-Path $install 'not-installed-by-setup.txt'
 Set-Content -LiteralPath $unmanaged -Value 'preserve unrelated file'
 $p = Start-Process -FilePath $uninstall -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -WindowStyle Hidden -Wait -PassThru
 if ($p.ExitCode -ne 0) { throw "Uninstall failed on cycle $cycle ($($p.ExitCode))." }
 for ($wait=0; $wait -lt 60 -and ((Test-Path -LiteralPath $entry) -or (Test-Path -LiteralPath $app)); $wait++) { Start-Sleep -Milliseconds 500 }
 if ((Test-Path -LiteralPath $entry) -or (Test-Path -LiteralPath $app)) { throw 'Installed apps registration or application was not removed.' }
 if ((Get-Content -LiteralPath $profile -Raw).Trim() -ne 'preserve profile' -or (Get-Content -LiteralPath $unmanaged -Raw).Trim() -ne 'preserve unrelated file') { throw 'Uninstall touched unmanaged data.' }
 Write-Host "Cycle $cycle passed: installation, direct uninstall registration, removal, and data preservation."
}
if ($TestPreview) {
 $regular = Join-Path $root 'Regular App Sentinel'
 New-Item -ItemType Directory -Path $regular | Out-Null
 $sentinel = Join-Path $regular 'SpotVerse.exe'
 Set-Content -LiteralPath $sentinel -Value 'preserve regular SpotVerse'
 $log = Join-Path $root 'blocked-regular.log'
 $arguments = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/DIR="'+$regular+'"'),('/LOG="'+$log+'"'))
 $p = Start-Process -FilePath $exe -ArgumentList $arguments -WindowStyle Hidden -Wait -PassThru
 if ($p.ExitCode -eq 0 -or (Test-Path -LiteralPath (Join-Path $regular $appName)) -or (Test-Path -LiteralPath $entry)) { throw 'Preview installer should refuse the regular app folder.' }
 if ((Get-Content -LiteralPath $sentinel -Raw).Trim() -ne 'preserve regular SpotVerse') { throw 'Preview touched the regular app sentinel.' }
 Write-Host 'Regular app folder rejected with no changes or registration.'
}
Write-Host 'Graphical installer package passed install/uninstall/reinstall checks.'
