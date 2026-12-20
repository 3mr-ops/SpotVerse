#requires -Version 7.3
<#
.SYNOPSIS
Resume uncached Windows app regression shards at an exact, clean Git commit.
.DESCRIPTION
Run again with the same commit, selection, shard size, timeout and Go version.
Complete, verified shards are reused; interrupted shards start a new attempt.
Test failures stop the run and stay on disk. A false result is never auto-retried.
Use -Select for a diagnostic subset only. Use -MaxShards to bound one invocation.
Logs, exact coverage, and statuses are under outputs/regression; nothing runs
after the invocation ends. Exit 0: scope passed; 1: failure/error; 2: completed
with skips (including subtests); 3: incomplete. A subset is not a full pass.
Existing project-local Go caches are shared across shards, with no network fetch.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidatePattern('^[0-9a-f]{40}$')][string] $Commit,
    [string] $Go = 'go',
    [string] $Cache,
    [string] $ModuleCache,
    [ValidateRange(1, 60)][int] $ShardSize = 24,
    [ValidateRange(10, 3600)][int] $TimeoutSeconds = 240,
    [ValidateRange(1, 10000)][int] $MaxShards = 10000,
    [string] $Select
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
if (-not $IsWindows) { throw 'This runner requires Windows.' }
$root = [IO.Path]::GetFullPath((Split-Path -Parent $PSScriptRoot))
$package = 'vinyl/internal/app'
$utf8 = [Text.UTF8Encoding]::new($false)
$case = [StringComparison]::OrdinalIgnoreCase

function Assert-PlainPath([string] $path) {
    for ($p = $path; $p; $p = [IO.Path]::GetDirectoryName($p)) {
        $item = Get-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue
        if ($item -and ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw "Refusing a reparse point: $p"
        }
    }
}

function Safe-Child([string] $parent, [string] $path) {
    $abs = [IO.Path]::GetFullPath($path, $parent)
    if (-not $abs.StartsWith($parent.TrimEnd('\') + '\', $case)) {
        throw "Path not inside designated project directory: $abs"
    }
    Assert-PlainPath $abs
    return $abs
}

function New-Folder([string] $path) { [void][IO.Directory]::CreateDirectory($path) }

function Cache-Folder([string] $path, [string] $sharedName) {
    if (-not $path) { $path = "outputs/regression/$sharedName" }
    $abs = [IO.Path]::GetFullPath($path, $root)
    $parent = Split-Path -Parent $root
    # The multi-worktree project's existing work/gocache and work/gomod can
    # be selected explicitly. Do not write to arbitrary Windows directories.
    if ((Split-Path -Leaf $parent) -ceq 'work' -and
        $abs.Equals((Join-Path $parent $sharedName), $case) -and
        (Test-Path -LiteralPath $abs -PathType Container)) {
        Assert-PlainPath $abs
        return $abs
    }
    return Safe-Child $root $abs
}

function Assert-Commit {
    $head = & git rev-parse --verify HEAD
    if ($LASTEXITCODE -ne 0 -or $head -cne $Commit) { throw "Expected frozen commit $Commit; found $head." }
    $modified = @(& git status --porcelain --untracked-files=normal)
    if ($LASTEXITCODE -ne 0 -or $modified.Count) { throw 'Refusing to test a dirty checkout.' }
}

function Write-Json([string] $path, $data) {
    $tmp = "$path.$([Guid]::NewGuid().ToString('N')).tmp"
    [IO.File]::WriteAllText($tmp, ($data | ConvertTo-Json -Depth 10), $utf8)
    [IO.File]::Move($tmp, $path, $true)
}

function Use-SyntheticProfile([string] $path) {
    $env:USERPROFILE = $env:HOME = $path
    $env:APPDATA = Join-Path $path 'roaming'
    $env:LOCALAPPDATA = Join-Path $path 'local'
    $env:TMP = $env:TEMP = $env:GOTMPDIR = Join-Path $path 'temp'
    foreach ($dir in @($env:APPDATA, $env:LOCALAPPDATA, $env:TEMP)) { New-Folder $dir }
}

function Remove-SyntheticProfile([string] $parent, [string] $path) {
    if (-not $path -or -not (Test-Path -LiteralPath $path -PathType Container)) { return }
    $safe = Safe-Child $parent $path
    if ((Split-Path -Leaf $safe) -notlike 'profile-*' -or
        (Get-ChildItem -LiteralPath $safe -Force -Recurse -Attributes ReparsePoint | Select-Object -First 1)) {
        throw "Refusing to remove unexpected synthetic profile: $safe"
    }
    Remove-Item -LiteralPath $safe -Recurse -Force
}

function Read-TestLog([string] $path, [string[]] $expected, [Nullable[int]] $goExit) {
    $started = @{}; $finished = @{}; $skipped = @(); $packageEnd = @()
    $bad = $false; $failed = $false
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
        return [ordered]@{ status = 'incomplete'; started = @(); outcomes = @(); skipped = @() }
    }
    Assert-PlainPath $path
    foreach ($line in [IO.File]::ReadLines($path)) {
        if (-not $line.StartsWith('{')) { continue } # toolchain diagnostics are also preserved in the raw log
        try { $event = ConvertFrom-Json -AsHashtable -InputObject $line }
        catch { $bad = $true; continue }
        if ($event.Package -cne $package) { continue }
        if ($event.Action -eq 'fail') { $failed = $true }
        if (-not $event.Test) {
            if ($event.Action -in @('pass', 'fail', 'skip')) { $packageEnd += $event.Action }
            if ($event.Action -eq 'output' -and $event.Output -match '^ok\s+vinyl/internal/app\s+\(cached\)') { $bad = $true }
            continue
        }
        $test = [string]$event.Test
        if ($event.Action -eq 'skip') { $skipped += $test }
        if ($test.Contains('/')) { continue }
        if ($expected -cnotcontains $test) { $bad = $true; continue }
        if ($event.Action -eq 'run') {
            if ($started.ContainsKey($test)) { $bad = $true }
            $started[$test] = $true
        }
        if ($event.Action -in @('pass', 'fail', 'skip')) {
            if (-not $started.ContainsKey($test) -or $finished.ContainsKey($test)) { $bad = $true }
            $finished[$test] = $event.Action
        }
    }
    $status = if ($failed -or ($null -ne $goExit -and $goExit -ne 0)) { 'failed' }
        elseif ($bad -or $null -eq $goExit -or $packageEnd.Count -ne 1 -or $packageEnd[0] -ne 'pass' -or
            $started.Count -ne $expected.Count -or $finished.Count -ne $expected.Count) { 'incomplete' }
        elseif ($skipped.Count) { 'completed-with-skips' }
        else { 'passed' }
    return [ordered]@{
        status = $status
        started = @($expected | Where-Object { $started.ContainsKey($_) })
        outcomes = @($expected | Where-Object { $finished.ContainsKey($_) } | ForEach-Object {
            @{ test = $_; status = $finished[$_] }
        })
        skipped = @($skipped | Sort-Object -CaseSensitive -Unique)
    }
}

Push-Location -LiteralPath $root
$lock = $null; $profile = $null
$saved = @{}
$envOverrides = [ordered]@{
    CGO_ENABLED = '0'; GOOS = 'windows'; GOARCH = 'amd64'; GOAMD64 = 'v1'
    GOENV = 'off'; GOWORK = 'off'; GOTOOLCHAIN = 'local'; GOFLAGS = ''
    GOPROXY = 'off'; GOSUMDB = 'off'; GOTELEMETRY = 'off'
    LIVE = ''; NM_FRAMES = ''; VINYL_KEYCHAIN = ''; BETTERSPOT_LIVE_TRANSLATION = ''
    SPOTVERSE_TRANSLATION_JOB_FIXTURE = ''; SPOTVERSE_TRANSLATION_FIXTURE_PATH = ''
    MYGO_LOCALE = ''; WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS = ''
}
try {
    Assert-PlainPath $root
    if ((& git rev-parse --show-toplevel).Replace('/', '\') -ne $root -or $LASTEXITCODE) {
        throw 'Not at the SpotVerse checkout root.'
    }
    Assert-Commit
    $goExe = (Get-Command -CommandType Application $Go | Select-Object -First 1).Source
    if ((Split-Path -Leaf $goExe) -ine 'go.exe') { throw 'Use an actual Windows go.exe.' }
    $envOverrides.PATH = (Split-Path -Parent $goExe) + ';' + $env:PATH
    $envOverrides.GOCACHE = Cache-Folder $Cache 'gocache'
    $envOverrides.GOMODCACHE = Cache-Folder $ModuleCache 'gomod'
    foreach ($key in @('APPDATA','LOCALAPPDATA','USERPROFILE','HOME','TMP','TEMP','GOTMPDIR') + @($envOverrides.Keys)) {
        $saved[$key] = [Environment]::GetEnvironmentVariable($key, 'Process')
    }
    foreach ($key in $envOverrides.Keys) { [Environment]::SetEnvironmentVariable($key, $envOverrides[$key], 'Process') }
    New-Folder $env:GOCACHE
    New-Folder $env:GOMODCACHE
    $output = Safe-Child $root 'outputs/regression'
    $profile = Safe-Child $output "profile-list-$([Guid]::NewGuid().ToString('N').Substring(0,16))"
    Use-SyntheticProfile $profile
    $version = [string](& $goExe version)
    if ($LASTEXITCODE -ne 0 -or $version -notmatch '^go version go\S+ windows/amd64$') { throw "Unexpected Go toolchain: $version" }
    $inventory = @(& $goExe test -mod=readonly -count=1 -list '^(Test|Fuzz|Example)' ./internal/app)
    if ($LASTEXITCODE) { throw 'Could not enumerate Windows regression tests.' }
    $namePattern = '^(Test|Fuzz|Example)[\p{L}\p{Nd}_]*$'
    $listEnd = '^ok\s+vinyl/internal/app\s+'
    if (@($inventory | Where-Object { $_ -cmatch $listEnd }).Count -ne 1 -or
        @($inventory | Where-Object { $_ -and $_ -cnotmatch $namePattern -and $_ -cnotmatch $listEnd }).Count) {
        throw 'Unexpected Windows test inventory: refusing to silently omit any line.'
    }
    [string[]] $tests = @($inventory | Where-Object { $_ -cmatch $namePattern })
    $discovered = $tests.Count
    if ($Select) { $tests = @($tests | Where-Object { $_ -cmatch $Select }) }
    if ($tests.Count -eq 0 -or @($tests | Sort-Object -CaseSensitive -Unique).Count -ne $tests.Count) {
        throw 'No tests selected, or duplicate tests in inventory.'
    }
    [Array]::Sort($tests, [StringComparer]::Ordinal)
    Remove-SyntheticProfile $output $profile
    $profile = $null
    $plan = [ordered]@{
        version = 1; commit = $Commit; go = $version; selection = $Select
        scope = $(if ($Select) { 'subset' } else { 'all-windows-app-tests' })
        discovered = $discovered; timeoutSeconds = $TimeoutSeconds; shardSize = $ShardSize; tests = $tests
    }
    $planJson = $plan | ConvertTo-Json -Depth 10
    $planHash = [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($utf8.GetBytes($planJson))).ToLowerInvariant()
    $run = Safe-Child $output (Join-Path $Commit $planHash.Substring(0, 20))
    New-Folder $run
    $lock = [IO.File]::Open((Safe-Child $run 'run.lock'), 'OpenOrCreate', 'ReadWrite', 'None')
    $planPath = Safe-Child $run 'plan.json'
    if (Test-Path -LiteralPath $planPath) {
        if ([IO.File]::ReadAllText($planPath) -cne $planJson) { throw 'Existing plan does not match the frozen inventory.' }
    } else { Write-Json $planPath $plan }
    Write-Host "Regression results: $run"

    $summaries = [Collections.Generic.List[object]]::new()
    $attempted = 0; $bad = $false
    for ($offset = 0; $offset -lt $tests.Count; $offset += $ShardSize) {
        $number = [int]($offset / $ShardSize)
        $expected = $tests[$offset..([Math]::Min($offset + $ShardSize, $tests.Count) - 1)]
        $shard = Safe-Child $run ('shard-{0:d4}' -f $number)
        $result = $null
        if (Test-Path -LiteralPath $shard -PathType Container) {
            foreach ($item in (Get-ChildItem -LiteralPath $shard -Directory -Filter 'attempt-*' | Sort-Object Name)) {
                $attempt = Safe-Child $shard $item.FullName
                $log = Safe-Child $attempt 'go-test.jsonl'
                $resultPath = Safe-Child $attempt 'result.json'
                if (-not (Test-Path -LiteralPath $resultPath -PathType Leaf)) {
                    if ((Read-TestLog $log $expected $null).status -eq 'failed') {
                        $result = @{ status = 'failed'; attempt = $item.Name }
                        break
                    }
                    continue
                }
                $stored = Get-Content -Raw -LiteralPath $resultPath | ConvertFrom-Json -AsHashtable
                $verified = Read-TestLog $log $expected $stored.exitCode
                if ($stored.planSHA256 -cne $planHash -or $stored.shard -ne $number -or
                    $stored.logSHA256 -cne (Get-FileHash -LiteralPath $log).Hash -or
                    $stored.status -cne $verified.status) {
                    throw "Damaged shard evidence at $attempt; nothing was overwritten."
                }
                if ($stored.status -eq 'incomplete') { continue }
                $result = @{ status = $verified.status; attempt = $item.Name }
                if ($verified.status -eq 'failed') { break }
            }
        }
        if ($null -eq $result -and -not $bad -and $attempted -lt $MaxShards) {
            Assert-Commit
            $attempted++
            $attemptName = "attempt-$([DateTime]::UtcNow.ToString('yyyyMMddTHHmmss'))-$([Guid]::NewGuid().ToString('N').Substring(0,16))"
            $attempt = Safe-Child $shard $attemptName
            $log = Safe-Child $attempt 'go-test.jsonl'
            # Windows process working directories have tighter length limits than
            # our evidence files. Keep Go's temporary build path short and unique.
            $profile = Safe-Child $output "profile-$([Guid]::NewGuid().ToString('N').Substring(0,16))"
            Use-SyntheticProfile $profile
            New-Folder $attempt
            $pattern = '^(' + (($expected | ForEach-Object { [Regex]::Escape($_) }) -join '|') + ')$'
            Write-Host "Shard ${number}: $($expected.Count) tests ..."
            $writer = [IO.StreamWriter]::new($log, $false, $utf8)
            $writer.AutoFlush = $true
            try {
                & $goExe test -mod=readonly -count=1 -json "-timeout=$($TimeoutSeconds)s" -run $pattern ./internal/app 2>&1 |
                    ForEach-Object { $writer.WriteLine([string]$_) }
                $goExit = $LASTEXITCODE
            } finally { $writer.Dispose() }
            Assert-Commit
            $verified = Read-TestLog $log $expected $goExit
            $verified.planSHA256 = $planHash
            $verified.shard = $number
            $verified.expected = @($expected)
            $verified.exitCode = $goExit
            $verified.logSHA256 = (Get-FileHash -LiteralPath $log).Hash
            Write-Json (Safe-Child $attempt 'result.json') $verified
            Remove-SyntheticProfile $output $profile
            $profile = $null
            $result = @{ status = $verified.status; attempt = $attemptName }
        }
        if ($null -eq $result) { $result = @{ status = 'pending' } }
        $result.shard = $number
        $result.expected = @($expected)
        $summaries.Add($result)
        if ($result.status -in @('failed','incomplete')) { $bad = $true }
        Write-Host "Shard $number - $($result.status)"
    }
    Assert-Commit
    $exitCode = if (@($summaries | Where-Object status -eq 'failed').Count) { 1 }
        elseif (@($summaries | Where-Object status -in @('pending','incomplete')).Count) { 3 }
        elseif (@($summaries | Where-Object status -eq 'completed-with-skips').Count) { 2 }
        else { 0 }
    Write-Json (Safe-Child $run 'summary.json') ([ordered]@{
        commit = $Commit; planSHA256 = $planHash; scope = $plan.scope
        testsSelected = $tests.Count; newlyAttemptedShards = $attempted; exitCode = $exitCode; shards = $summaries.ToArray()
    })
    exit $exitCode
} finally {
    # Never remove an interrupted attempt's logs (or a profile a live
    # child might still be using). Completed attempts clean only their own profile.
    if ($lock) { $lock.Dispose() }
    foreach ($key in $saved.Keys) { [Environment]::SetEnvironmentVariable($key, $saved[$key], 'Process') }
    Pop-Location
}
