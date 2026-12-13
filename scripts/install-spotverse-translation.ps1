param(
    [string]$CacheDirectory,
    [string]$InstallDirectory
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$env:PSModulePath = (Join-Path $PSHOME 'Modules') + [IO.Path]::PathSeparator + $env:PSModulePath
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
Add-Type -AssemblyName System.IO.Compression.FileSystem

if (!$CacheDirectory) { $CacheDirectory = Join-Path $env:LOCALAPPDATA 'SpotVerse\downloads' }
if (!$InstallDirectory) { $InstallDirectory = Join-Path $env:LOCALAPPDATA 'SpotVerse\LibreTranslate' }
$InstallDirectory = [IO.Path]::GetFullPath($InstallDirectory)
$null = New-Item -ItemType Directory -Force (Split-Path -Parent $InstallDirectory)
$lock = $null
for($attempt=0; !$lock -and $attempt -lt 600; $attempt++) {
    try { $lock = [IO.File]::Open("$InstallDirectory.setup.lock", 'OpenOrCreate', 'ReadWrite', 'None') }
    catch [IO.IOException] { Start-Sleep -Seconds 2 }
}
if(!$lock) { throw 'Another translation setup is still running.' }

if ((Test-Path -LiteralPath (Join-Path $InstallDirectory 'serve.py') -PathType Leaf) -and
    (Test-Path -LiteralPath (Join-Path $InstallDirectory 'python\python.exe') -PathType Leaf) -and
    (Test-Path -LiteralPath (Join-Path $InstallDirectory 'models\en_ar\model\model.bin') -PathType Leaf)) {
    'Offline translation is already installed. Open SpotVerse.'
    exit 0
}

$null = New-Item -ItemType Directory -Force $CacheDirectory
$stage = "$InstallDirectory.installing-$([guid]::NewGuid().ToString('N'))"
$null = New-Item -ItemType Directory -Force $stage

function Get-Asset($name, $url, $sha256) {
    $path = Join-Path $CacheDirectory $name
    if (!(Test-Path -LiteralPath $path) -or (Get-FileHash -LiteralPath $path).Hash -ne $sha256) {
        $download = "$path.$([guid]::NewGuid().ToString('N')).download"
        Write-Host "Downloading $name"
        & curl.exe -q --connect-timeout 25 --fail --location --retry 2 --silent --show-error --output $download $url
        if ($LASTEXITCODE -or (Get-FileHash -LiteralPath $download).Hash -ne $sha256) {
            throw "Could not verify $name."
        }
        Move-Item -LiteralPath $download -Destination $path -Force
    }
    return $path
}

$pythonZip = Get-Asset 'python-3.12.10-embed-amd64.zip' 'https://www.python.org/ftp/python/3.12.10/python-3.12.10-embed-amd64.zip' '4ACBED6DD1C744B0376E3B1CF57CE906F9DC9E95E68824584C8099A63025A3C3'
$pythonDir = Join-Path $stage 'python'
[IO.Compression.ZipFile]::ExtractToDirectory($pythonZip, $pythonDir)
$pth = Join-Path $pythonDir 'python312._pth'
[IO.File]::WriteAllText($pth, [IO.File]::ReadAllText($pth).Replace('#import site', 'import site'))
$pipBootstrap = Join-Path $stage 'get-pip.py'
& curl.exe -q --connect-timeout 25 --fail --location --retry 3 --silent --show-error --output $pipBootstrap https://bootstrap.pypa.io/get-pip.py
if ($LASTEXITCODE) { throw 'Could not download the Python package installer.' }
$python = Join-Path $pythonDir 'python.exe'
& $python $pipBootstrap --disable-pip-version-check
if ($LASTEXITCODE) { throw 'Python package installer setup failed.' }
$pipCache = Join-Path $CacheDirectory 'pip-cache'
& $python -m pip --disable-pip-version-check install --cache-dir $pipCache 'setuptools==80.9.0' 'wheel==0.45.1'
if ($LASTEXITCODE) { throw 'Python build tools setup failed.' }
# The embedded interpreter ignores pip's isolated PYTHONPATH. Build the
# packages that only ship source with these tools in the interpreter itself.
& $python -m pip --disable-pip-version-check install --no-build-isolation --cache-dir $pipCache 'libretranslate==1.9.4' 'argos-translate-lt==1.12.1'
if ($LASTEXITCODE) { throw 'LibreTranslate setup failed.' }

$models = @(
    @('en_ar', 'argos-en-ar.zip', 'translate-en_ar-1_0', 'E2A6E84337F7EBBB55F9DC61DCBA3A861C0D786AE5A46FA198FD8D6473F5C775', '6FA9F3A3B201687BD43E329B2B0736789EFC97B37883B5B759B31988DCA9F353'),
    @('ar_en', 'argos-ar-en.zip', 'translate-ar_en-1_0', 'BC98CD4E27CA1CEBFAE9B7086B2EBC635E4DBED45E7CB5F0891CB7D22FEACFAD', '44A1847101E1ADF667D4B9E1C7A0178D0AF016CE33D8E5FC58AEA1340C26835F'),
    @('de_en', 'translate-de_en-1_3.argosmodel', 'translate-de_en-1_3', 'BECC2B0011F8249FCB89BE9ECB75BA0D876B1FAB93C28EE6FF0420936897D637', '00320FE47A79269BF4A85B4E3AA9A4B367FCC2528AF23AA41CBAD0203B35D1E7'),
    @('es_en', 'translate-es_en-1_9.argosmodel', 'translate-es_en-1_9', 'C54DF2B62FCEAF54A3CE5D97DB6BF56EFD7940063329F6778F4212D2ACB370D4', '9774DD5ED1BD2D0566FA8D12EE59FD1D2C57B97127D004E03AA2B7B1CC6B2652')
)
$modelRoot = Join-Path $stage 'models'
$null = New-Item -ItemType Directory $modelRoot
foreach ($model in $models) {
    $pair, $filename, $remoteName, $hash, $splitHash = $model
    $archive = Get-Asset $filename "https://argos-net.com/v1/$remoteName.argosmodel" $hash
    $expanded = Join-Path $stage $pair
    [IO.Compression.ZipFile]::ExtractToDirectory($archive, $expanded)
    $folders = @(Get-ChildItem -LiteralPath $expanded -Directory)
    if ($folders.Count -ne 1 -or !(Test-Path -LiteralPath (Join-Path $folders[0].FullName 'model\model.bin'))) {
        throw "Unexpected model layout for $pair."
    }
    $destination = Join-Path $modelRoot $pair
    Move-Item -LiteralPath $folders[0].FullName -Destination $destination
    $lang = $pair.Split('_')[0]
    $sentence = Get-Asset "minisbd-$lang.onnx" "https://github.com/LibreTranslate/MiniSBD/releases/download/v0.0.1/$lang.onnx" $splitHash
    $splitDir = New-Item -ItemType Directory -Force (Join-Path $destination 'minisbd')
    Copy-Item -LiteralPath $sentence -Destination (Join-Path $splitDir.FullName "$lang.onnx") -Force
}

Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'serve-translation.py') -Destination (Join-Path $stage 'serve.py')
[IO.Directory]::Move($stage, $InstallDirectory)
'Offline translation is ready. Restart SpotVerse to use it.'
