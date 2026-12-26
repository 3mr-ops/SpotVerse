# Sign only a reviewed, exact stable portable ZIP with the operator's separately
# provisioned, current-user DPAPI-encrypted Ed25519 key. No private bytes are
# printed, written in plaintext, passed as command arguments, or sent online.
param(
  [Parameter(Mandatory)][ValidatePattern('^\d+\.\d+\.\d+$')][string]$Version,
  [Parameter(Mandatory)][string]$Package,
  [Parameter(Mandatory)][ValidatePattern('^[0-9a-fA-F]{64}$')][string]$ExpectedSha256,
  [Parameter(Mandatory)][long]$ExpectedBytes,
  [Parameter(Mandatory)][string]$SigningDirectory
)
$ErrorActionPreference='Stop'
$repo=(Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$sign=(Resolve-Path -LiteralPath $SigningDirectory).Path
if($sign -eq $repo -or $sign.StartsWith($repo+[IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)){throw 'Keep signing credentials outside the repository'}
$public=([IO.File]::ReadAllText((Join-Path $repo 'resources\brand\windows-update-public-key.txt'))).Trim()
if([Convert]::FromBase64String($public).Length -ne 32){throw 'Invalid pinned public key'}
if(([IO.File]::ReadAllText((Join-Path $sign 'release-ed25519-public.txt'))).Trim() -cne $public){throw 'Signing identity does not match the reviewed public key'}
$file=Get-Item -LiteralPath $Package
$name="Vynero-$Version-windows-x64.zip"
if($file.Name -cne $name -or $file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $ExpectedBytes -le 0 -or $ExpectedBytes -gt 268435456 -or $file.Length -ne $ExpectedBytes){throw 'Unexpected portable package or byte count'}
$hash=(Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
if($hash -cne $ExpectedSha256.ToLowerInvariant()){throw 'Reviewed ZIP hash does not match'}
$message="Vynero portable update signature v1`nrepository=3mr-ops/Vynero`nplatform=windows-x64`nversion=$Version`nfile=$name`nsize=$ExpectedBytes`nsha256=$hash`n"
$keyPath=Join-Path $sign 'release-ed25519.dpapi'
$keyFile=Get-Item -LiteralPath $keyPath
if($keyFile.PSIsContainer -or ($keyFile.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw 'Invalid encrypted key file'}
$code=@'
const fs=require('fs'),c=require('crypto');
const input=JSON.parse(fs.readFileSync(0,'utf8')); const raw=Buffer.from(input.private,'base64');
try {
 const key=c.createPrivateKey({key:raw,format:'der',type:'pkcs8'});
 const publicKey=c.createPublicKey(key); const pub=publicKey.export({format:'der',type:'spki'}).subarray(-32).toString('base64');
 if(pub!==input.public) throw new Error('Public key mismatch');
 const msg=Buffer.from(input.message,'utf8');const signature=c.sign(null,msg,key);
 if(!c.verify(null,msg,publicKey,signature)) throw new Error('Signature self-check failed');
 process.stdout.write(signature.toString('base64'));
} finally {raw.fill(0)}
'@
$raw=[Security.Cryptography.ProtectedData]::Unprotect([IO.File]::ReadAllBytes($keyFile.FullName),$null,[Security.Cryptography.DataProtectionScope]::CurrentUser)
try {
  $body=@{private=[Convert]::ToBase64String($raw);public=$public;message=$message} | ConvertTo-Json -Compress
  $signature=($body | & node -e $code).Trim()
  if($LASTEXITCODE -ne 0 -or [Convert]::FromBase64String($signature).Length -ne 64){throw 'Signing failed'}
  # Public signature/checksum only. The ZIP is not changed.
  Write-Output ('**Windows ZIP SHA-256:** `{0}`' -f $hash)
  Write-Output ('**Windows ZIP Ed25519 signature:** `{0}`' -f $signature)
} finally {
  [Array]::Clear($raw,0,$raw.Length); $body=$null
}
