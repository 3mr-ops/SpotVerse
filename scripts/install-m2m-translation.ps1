param([Parameter(Mandatory)][string]$InstallDirectory,[Parameter(Mandatory)][string]$CacheDirectory)
$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
Add-Type -AssemblyName System.IO.Compression.FileSystem
$parent=Split-Path -Parent $InstallDirectory
New-Item -ItemType Directory -Force $parent,$CacheDirectory | Out-Null
if(Test-Path -LiteralPath (Join-Path $InstallDirectory 'ready-v1')){exit 0}
$lock=[IO.File]::Open((Join-Path $parent 'M2M100.install.lock'),'OpenOrCreate','ReadWrite','None')
$stage=Join-Path $parent ('M2M100.staging-'+[guid]::NewGuid().ToString('N'))
function Get-VerifiedAsset($url,$name,$hash){
 $p=Join-Path $CacheDirectory $name
 if(Test-Path -LiteralPath $p){if((Get-FileHash -LiteralPath $p).Hash -ieq $hash){return $p}}
 # The exclusive setup lock also protects this stable partial filename.
 # Keep it on network failure/restart; verify the whole file before use.
 $tmp=$p+'.part'
 if((Test-Path -LiteralPath $tmp) -and !(Get-Item -LiteralPath $tmp -Force).PSIsContainer){
  if((Get-Item -LiteralPath $tmp -Force).Attributes -band [IO.FileAttributes]::ReparsePoint){throw "Unexpected link for $name"}
  if($name -eq 'model.bin' -and (Get-Item -LiteralPath $tmp).Length -eq 490667752 -and (Get-FileHash -LiteralPath $tmp).Hash -ieq $hash){
   Move-Item -LiteralPath $tmp -Destination $p -Force
   return $p
  }
 }
 & curl.exe -q -fsSL --connect-timeout 25 --retry 2 -C - -o $tmp $url
 if($LASTEXITCODE -eq 33){
  # CDN without range support: safely retry this same app-owned file.
  & curl.exe -q -fsSL --connect-timeout 25 --retry 2 -o $tmp $url
 }
 if($LASTEXITCODE -ne 0){throw "Could not download $name"}
 if((Get-FileHash -LiteralPath $tmp).Hash -ine $hash){
  Remove-Item -LiteralPath $tmp -Force
  throw "Checksum mismatch for $name"
 }
 Move-Item -LiteralPath $tmp -Destination $p -Force
 return $p
}
try{
 if(Test-Path -LiteralPath (Join-Path $InstallDirectory 'ready-v1')){exit 0}
 if(Test-Path -LiteralPath $InstallDirectory){throw 'Unexpected partial runtime directory.'}
 New-Item -ItemType Directory -Path $stage | Out-Null
 $py=Join-Path $stage python
 $pkgs=Join-Path $stage packages
 $model=Join-Path $stage model
 New-Item -ItemType Directory -Path $pkgs,$model | Out-Null
 $p=Get-VerifiedAsset 'https://www.python.org/ftp/python/3.12.10/python-3.12.10-embed-amd64.zip' 'python-3.12.10-embed-amd64.zip' '4ACBED6DD1C744B0376E3B1CF57CE906F9DC9E95E68824584C8099A63025A3C3'
 [IO.Compression.ZipFile]::ExtractToDirectory($p,$py)
 [IO.File]::AppendAllText((Join-Path $py 'python312._pth'),[Environment]::NewLine+'..\packages'+[Environment]::NewLine,[Text.Encoding]::ASCII)
 $wheels=@(
  @('db/f8/1aec2aaf0e8a09987085dd2e4a876619fee6026f20ed28a2c2efc6235bec/ctranslate2-4.8.3-cp312-cp312-win_amd64.whl','b5daf0758d522a422c76e53eb02ce9f42465a9aba938a86b27249fb5db2571b9'),
  @('36/fa/8c9210162ca1b88529ab76b41ba02d433fd54fecaf6feb70ef9f124683f1/numpy-2.2.6-cp312-cp312-win_amd64.whl','c1f9540be57940698ed329904db803cf7a402f3fc200bfe599334c9bd84a40b2'),
  @('2d/81/92df5673c067148c2545b1bfe49adfd775bcc3a169a047f5a0e6575ddaca/sentencepiece-0.2.1-cp312-cp312-win_amd64.whl','4cdc7c36234fda305e85c32949c5211faaf8dd886096c7cea289ddc12a2d02de'),
  @('9d/1c/8212ea872d236af0aea37043fb6feeaa9a43449183782b19d342f8ddd343/py3langid-0.3.0-py3-none-any.whl','38f022eec31cf9a2bf6f142acb2a9b350fd7d0d5ae7762b1392c6d3567401fd3'),
  @('0c/e8/4f648c598b17c3d06e8753d7d13d57542b30d56e6c2dedf9c331ae56312e/PyYAML-6.0.2-cp312-cp312-win_amd64.whl','7e7401d0de89a9a855c839bc697c079a4af81cf878373abd7dc625847d25cbd8'),
  @('a3/dc/17031897dae0efacfea57dfd3a82fdd2a2aeb58e0ff71b77b87e44edc772/setuptools-80.9.0-py3-none-any.whl','062d34222ad13e0cc312a4c02d73f059e86a4acbfbdea8f8f76b28c99f306922')
 )
 foreach($wheel in $wheels){
  $file=$wheel[0].Split('/')[-1]
  $p=Get-VerifiedAsset ('https://files.pythonhosted.org/packages/'+$wheel[0]) $file $wheel[1]
  [IO.Compression.ZipFile]::ExtractToDirectory($p,$pkgs)
 }
 $base='https://huggingface.co/mydubber-org/m2m100-418M-ct2-int8/resolve/71ff251591f41fa743595db5577a144460d77296/'
 $files=@(
  @('config.json','72901FBD8ABD89FB5CF4A388F26FC681F5C4C58A1E1A88B30B879F107270E7EE'),
  @('model.bin','590e9c7e229e84de8affe7b15487660a286d3d76e44a4ca10e33099b198d9a76'),
  @('sentencepiece.bpe.model','d8f7c76ed2a5e0822be39f0a4f95a55eb19c78f4593ce609e2edbc2aea4d380a'),
  @('shared_vocabulary.json','18916AC68F9AC8FBD5250CA603DCB3861AAC8672924D93A8DADC82EB3147F941'),
  @('LICENSE','52412D7BC7CE4157EA628BBAACB8829E0A9CB3C58F57F99176126BC8CF2BFC85')
 )
 foreach($file in $files){
  $cacheName=if($file[0] -eq 'model.bin'){"model.bin"}else{"m2m-"+$file[0]}
  $p=Get-VerifiedAsset ($base+$file[0]) $cacheName $file[1]
  Copy-Item -LiteralPath $p -Destination (Join-Path $model $file[0])
 }
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'serve-m2m-translation.py') -Destination (Join-Path $stage 'serve.py')
 & (Join-Path $py 'python.exe') '-B' '-X' 'utf8' (Join-Path $stage 'serve.py') '--check'
 if($LASTEXITCODE -ne 0){throw 'M2M100 runtime check failed.'}
 Set-Content -LiteralPath (Join-Path $stage 'ready-v1') -Value 'M2M100-418M-INT8' -Encoding ASCII
 [IO.Directory]::Move($stage,$InstallDirectory)
 # Do not keep a second 491 MB copy once installation has succeeded.
 Remove-Item -LiteralPath (Join-Path $CacheDirectory 'model.bin') -Force -ErrorAction SilentlyContinue
}finally{
 $lock.Dispose()
 if(Test-Path -LiteralPath $stage){$resolved=(Resolve-Path -LiteralPath $stage).Path; if([string]::Equals($resolved,[IO.Path]::GetFullPath($stage),[StringComparison]::OrdinalIgnoreCase) -and (Split-Path -Parent $resolved) -eq $parent -and (Split-Path -Leaf $resolved) -match '^M2M100\.staging-[a-f0-9]{32}$' -and -not ((Get-Item -LiteralPath $resolved).Attributes -band [IO.FileAttributes]::ReparsePoint)){Remove-Item -LiteralPath $resolved -Recurse -Force}}
}
