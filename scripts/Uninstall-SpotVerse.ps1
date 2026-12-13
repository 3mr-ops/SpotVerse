[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param([string]$InstallDirectory)

$ErrorActionPreference = 'Stop'
if ([string]::IsNullOrWhiteSpace($InstallDirectory)) { $InstallDirectory = $PSScriptRoot }
$install = (Resolve-Path -LiteralPath $InstallDirectory).Path
$exe = Join-Path $install 'SpotVerse.exe'
if (!(Test-Path -LiteralPath $exe -PathType Leaf) -or
    !(Test-Path -LiteralPath (Join-Path $install 'SpotVerse-logo.svg') -PathType Leaf)) {
    throw 'Select the extracted SpotVerse release folder.'
}

function Test-LinkedPath([string]$Path) {
    for ($item = Get-Item -LiteralPath $Path -Force; $item; $item = $item.Parent) {
        if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { return $true }
        if (!$item.PSIsContainer) {
            $item = $item.Directory
            if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { return $true }
        }
    }
    return $false
}

function Remove-OwnedPath([string]$Path) {
    $item = Get-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
    if (!$item) { return }
    if (Test-LinkedPath $item.FullName) {
        Write-Warning "Skipped linked path: $Path"
        return
    }
    if ($item.PSIsContainer -and (Get-ChildItem -LiteralPath $item.FullName -Recurse -Force -Attributes ReparsePoint | Select-Object -First 1)) {
        Write-Warning "Skipped folder containing a linked path: $Path"
        return
    }
    if ($WhatIfPreference) {
        $null = $PSCmdlet.ShouldProcess($item.FullName, 'Remove SpotVerse files or saved data')
        return
    }
    Remove-Item -LiteralPath $item.FullName -Recurse -Force -Confirm:$false
}

if (Test-LinkedPath $install) { throw 'SpotVerse must be uninstalled from its actual folder.' }
$profile = Join-Path $env:APPDATA 'Vinyl Lyrics'
$local = Join-Path $env:LOCALAPPDATA 'SpotVerse'
$runtimes = @((Join-Path $local 'LibreTranslate'), (Join-Path $install 'LibreTranslate'))
$custom = $null
$pointer = Join-Path $profile 'translation-runtime.txt'
$reference = Join-Path $install 'support\serve-translation.py'
if ((Test-Path -LiteralPath $pointer -PathType Leaf) -and !(Test-LinkedPath $pointer)) {
    $saved = (Get-Content -LiteralPath $pointer -Raw).Trim()
    if ([IO.Path]::IsPathRooted($saved) -and $saved -match '^[A-Za-z]:[\\/]') {
        $path = [IO.Path]::GetFullPath($saved).TrimEnd('\', '/')
        if ($path -notin $runtimes -and (Test-Path -LiteralPath $path -PathType Container)) {
            $serve = Join-Path $path 'serve.py'
            $python = Join-Path $path 'python\python.exe'
            $owned = (Test-Path -LiteralPath $serve -PathType Leaf) -and
                (Test-Path -LiteralPath $python -PathType Leaf) -and
                (Test-Path -LiteralPath $reference -PathType Leaf) -and
                !(Test-LinkedPath $serve) -and !(Test-LinkedPath $python) -and !(Test-LinkedPath $reference) -and
                ((Get-FileHash -LiteralPath $serve).Hash -eq (Get-FileHash -LiteralPath $reference).Hash)
            if ($owned) {
                $custom = $path
                $runtimes += $path
            } else {
                Write-Warning "Custom translation folder could not be verified and will be kept: $path"
            }
        }
    }
}

$action = 'Uninstall SpotVerse, including local preferences, sign-in, and translation data'
if ($custom) { $action += " and the custom runtime at $custom (other copies may also use it)" }
if (!$WhatIfPreference -and !$PSCmdlet.ShouldProcess($exe, $action)) { return }
if (!$WhatIfPreference) {
    foreach ($process in @(Get-Process SpotVerse -ErrorAction SilentlyContinue | Where-Object Path -eq $exe)) {
        if ($process.CloseMainWindow()) { $null = $process.WaitForExit(2500) }
        if (!$process.HasExited) { Stop-Process -Id $process.Id; $null = $process.WaitForExit(4000) }
    }
    $pythonPaths = @($runtimes | ForEach-Object { Join-Path $_ 'python\python.exe' })
    foreach ($process in @(Get-Process python -ErrorAction SilentlyContinue | Where-Object { $_.Path -in $pythonPaths })) {
        Stop-Process -Id $process.Id
        $null = $process.WaitForExit(4000)
    }
}

$shell = New-Object -ComObject WScript.Shell
$shortcutFolders = @(
    [Environment]::GetFolderPath('Programs'),
    [Environment]::GetFolderPath('DesktopDirectory'),
    (Join-Path $env:APPDATA 'Microsoft\Internet Explorer\Quick Launch\User Pinned\TaskBar')
)
foreach ($folder in $shortcutFolders | Where-Object { $_ -and (Test-Path -LiteralPath $_ -PathType Container) }) {
    foreach ($shortcut in Get-ChildItem -LiteralPath $folder -Filter '*.lnk' -File -Force -Recurse) {
        if (!(Test-LinkedPath $shortcut.FullName) -and $shell.CreateShortcut($shortcut.FullName).TargetPath -eq $exe) {
            Remove-OwnedPath $shortcut.FullName
        }
    }
}

if ($custom) {
    foreach ($name in @('python', 'models', 'serve.py')) { Remove-OwnedPath (Join-Path $custom $name) }
    Remove-OwnedPath "$custom.setup.lock"
    if ((Test-Path -LiteralPath $custom) -and !(Get-ChildItem -LiteralPath $custom -Force | Select-Object -First 1)) {
        Remove-OwnedPath $custom
    }
}
foreach ($target in @($profile, $local, (Join-Path $env:LOCALAPPDATA 'Vinyl Lyrics'))) {
    Remove-OwnedPath $target
}
foreach ($name in @('SpotVerse.exe', 'SpotVerse-source.zip', 'SpotVerse-logo.png',
    'SpotVerse-logo.svg', 'Setup Offline Translation.cmd', 'Uninstall SpotVerse.cmd',
    'Uninstall-SpotVerse.ps1', 'README.txt', 'LICENSE', 'licenses', 'support', 'LibreTranslate')) {
    Remove-OwnedPath (Join-Path $install $name)
}
if (Test-Path -LiteralPath $install) {
    if (!(Get-ChildItem -LiteralPath $install -Force | Select-Object -First 1)) {
        Set-Location -LiteralPath (Split-Path -LiteralPath $install)
        Remove-OwnedPath $install
    } elseif (!$WhatIfPreference) {
        Write-Warning "The install folder still contains other files and was kept: $install"
    }
}