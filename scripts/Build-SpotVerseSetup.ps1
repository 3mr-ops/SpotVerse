[CmdletBinding()]
param(
 [Parameter(Mandatory)] [string] $Compiler,
 [Parameter(Mandatory)] [string] $Payload,
 [Parameter(Mandatory)] [string] $Output,
 [Parameter(Mandatory)] [string] $Sandbox,
 [ValidatePattern('^\d+\.\d+\.\d+$')] [string] $Version = '1.2.2',
 [switch] $EnableM2M
)
$ErrorActionPreference='Stop'
$compilerPath=(Resolve-Path -LiteralPath $Compiler).Path
$payloadPath=(Resolve-Path -LiteralPath $Payload).Path
if(!(Test-Path -LiteralPath (Join-Path $payloadPath 'SpotVerse.exe') -PathType Leaf)){throw 'Missing Windows build payload.'}
New-Item -ItemType Directory -Force -Path $Output | Out-Null
$out=(Resolve-Path -LiteralPath $Output).Path
$issPath=Join-Path $PSScriptRoot 'SpotVerseSetup.iss'
$options=@('/Qp',"/DSpotVersion=$Version","/DSpotPayload=$payloadPath","/DSpotOutput=$out")
if ($EnableM2M) { $options += '/DSpotM2M=1' }
& $compilerPath @options /DSpotTest=1 $issPath
if($LASTEXITCODE -ne 0){throw 'Compiling the isolated installer failed.'}
& (Join-Path $PSScriptRoot 'Test-SpotVerseInstaller.ps1') -Setup (Join-Path $out 'SpotVerse-Installer-Smoke.exe') -Sandbox $Sandbox -TestM2M:$EnableM2M
& $compilerPath @options $issPath
if($LASTEXITCODE -ne 0){throw 'Compiling the release installer failed.'}
$releaseFile="SpotVerse-$Version-windows-x64-setup.exe"
Get-FileHash -LiteralPath (Join-Path $out $releaseFile) | ForEach-Object { $_.Hash.ToLowerInvariant()+'  '+$releaseFile } | Set-Content -LiteralPath (Join-Path $out "$releaseFile.sha256") -Encoding ASCII
Write-Host 'Setup candidate and checksum are ready; nothing has been published.'
