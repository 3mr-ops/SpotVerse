[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param([string]$InstallDirectory, [switch]$RemoveUserData = $true)

$ErrorActionPreference = 'Stop'
if ([string]::IsNullOrWhiteSpace($InstallDirectory)) { $InstallDirectory = $PSScriptRoot }
$install = (Resolve-Path -LiteralPath $InstallDirectory).Path
$exe = Join-Path $install 'SpotVerse.exe'
if (!(Test-Path -LiteralPath $exe -PathType Leaf) -or
    !(Test-Path -LiteralPath (Join-Path $install 'SpotVerse-logo.svg') -PathType Leaf)) {
    throw 'Select the extracted SpotVerse release folder.'
}

if ((Test-Path -LiteralPath (Join-Path $install '.git')) -or
    (Test-Path -LiteralPath (Join-Path $install 'go.mod')) -or
    (Test-Path -LiteralPath (Join-Path $install 'internal\app') -PathType Container)) {
    throw 'Refusing to uninstall from a source checkout.'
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
$runtimes = @((Join-Path $install 'LibreTranslate'))
if ($RemoveUserData) { $runtimes += Join-Path $local 'LibreTranslate' }
$custom = $null
$pointer = Join-Path $profile 'translation-runtime.txt'
$reference = Join-Path $install 'support\serve-translation.py'
if ($RemoveUserData -and (Test-Path -LiteralPath $pointer -PathType Leaf) -and !(Test-LinkedPath $pointer)) {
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

$action = 'Uninstall SpotVerse, keeping preferences, sign-in, and downloaded translation files'
if ($RemoveUserData) { $action = 'Uninstall SpotVerse, including local preferences, sign-in, and translation data' }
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

function Test-OwnCommand([object]$Value, [string]$Target) {
    if ($Value -isnot [string]) { return $false }
    $command = [Environment]::ExpandEnvironmentVariables($Value.Trim())
    foreach ($candidate in @($Target, ('"' + $Target + '"'))) {
        if ($command -eq $candidate -or $command.StartsWith($candidate + ' ', [StringComparison]::OrdinalIgnoreCase) -or
            $command.StartsWith($candidate + ',', [StringComparison]::OrdinalIgnoreCase)) { return $true }
    }
    return $false
}

function Remove-OwnRegistry([string]$Target, [string]$Directory) {
    $version = 'Software\Microsoft\Windows\CurrentVersion'
    foreach ($hive in @('HKCU:', 'HKLM:')) {
        $base = "$hive\$version"
        foreach ($kind in @('Run', 'RunOnce')) {
            $startup = "$base\$kind"
            $item = Get-Item -LiteralPath $startup -ErrorAction SilentlyContinue
            if (!$item) { continue }
            foreach ($value in $item.GetValueNames()) {
                if ($value -and (Test-OwnCommand $item.GetValue($value) $Target) -and
                    $PSCmdlet.ShouldProcess("$startup\$value", 'Remove SpotVerse startup entry')) {
                    Remove-ItemProperty -LiteralPath $startup -Name $value -ErrorAction Stop
                    $approval = "$base\Explorer\StartupApproved\$kind"
                    if (Get-ItemProperty -LiteralPath $approval -Name $value -ErrorAction SilentlyContinue) {
                        Remove-ItemProperty -LiteralPath $approval -Name $value -ErrorAction Stop
                    }
                }
            }
        }
        foreach ($class in @('spotverse','vinyl-lyrics','Applications\SpotVerse.exe')) {
            $key = "$hive\Software\Classes\$class"
            $command = Get-Item -LiteralPath "$key\shell\open\command" -ErrorAction SilentlyContinue
            if ($command -and (Test-OwnCommand $command.GetValue('') $Target) -and
                $PSCmdlet.ShouldProcess($key, 'Remove SpotVerse file or protocol registration')) {
                Remove-Item -LiteralPath $key -Recurse -Force -Confirm:$false
            }
        }
        foreach ($subkey in @('Software\Microsoft\Windows\CurrentVersion\Uninstall','Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall')) {
            $uninstallRoot = "$hive\$subkey"
            foreach ($entry in @(Get-ChildItem -LiteralPath $uninstallRoot -ErrorAction SilentlyContinue)) {
                if ($entry.GetValue('DisplayName') -ne 'SpotVerse') { continue }
                $location = [string]$entry.GetValue('InstallLocation', '')
                $uninstaller = Join-Path $Directory 'Uninstall-SpotVerse.ps1'
                $own = ($location.TrimEnd('\','/') -eq $Directory) -or
                    (Test-OwnCommand $entry.GetValue('DisplayIcon') $Target) -or
                    (Test-OwnCommand $entry.GetValue('UninstallString') $uninstaller)
                if ($own -and $PSCmdlet.ShouldProcess($entry.PSPath, 'Remove SpotVerse uninstall registration')) {
                    Remove-Item -LiteralPath $entry.PSPath -Recurse -Force -Confirm:$false
                }
            }
        }
    }
}
Remove-OwnRegistry $exe $install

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
if ($RemoveUserData) {
    foreach ($target in @($profile, $local, (Join-Path $env:LOCALAPPDATA 'Vinyl Lyrics'))) {
        Remove-OwnedPath $target
    }
}
foreach ($name in @('SpotVerse.exe', 'SpotVerse-source.zip', 'SpotVerse-logo.png',
    'SpotVerse-logo.svg', 'Setup Offline Translation.cmd', 'Uninstall SpotVerse.cmd',
    'Uninstall-SpotVerse.ps1', 'README.txt', 'LICENSE', 'licenses', 'support', 'LibreTranslate')) {
    Remove-OwnedPath (Join-Path $install $name)
}
if (Test-Path -LiteralPath $install) {
    if (!(Get-ChildItem -LiteralPath $install -Force | Select-Object -First 1)) {
        Set-Location -LiteralPath ([IO.Directory]::GetParent($install).FullName)
        Remove-OwnedPath $install
    } elseif (!$WhatIfPreference) {
        Write-Warning "The install folder still contains other files and was kept: $install"
    }
}
if (!$WhatIfPreference -and !(Test-Path -LiteralPath $exe -PathType Leaf)) { Write-Host 'SpotVerse was uninstalled.' }
