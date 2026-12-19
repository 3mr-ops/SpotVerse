[CmdletBinding()]
param([string] $Go = 'go', [string] $Cache, [string] $ModuleCache)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$profileName = 'spotverse-smoke-' + [guid]::NewGuid().ToString('N')
$profilePath = Join-Path ([IO.Path]::GetTempPath()) $profileName
$checks = @(
 'TestHomeShelvesScrollIndependently'
 'TestHomeShelfRangeBoundsWarmOffscreenWork'
 'TestHomeShelfVirtualRangeKeepsFarCardsInBothDirections'
 'TestHomeShelfArabicHeaderArrowsFollowPhysicalDirection'
 'TestPlaylistHeaderPlayPausesAndResumesOnlyItsCollection'
 'TestPlaylistHeaderWaitsForConnectContextAndControlsIt'
 'TestStatsCardDisplaysInlineCountAndMinutes'
 'TestTranslationDemandNeedsARealLyricsSurface'
 'TestTranslationLeavesDesktopCycleRunningUntilLastSurfaceCloses'
 'TestTranslationWindowsJobReapsOnlyOwnedTree'
 'TestRecentSearchHistoryPersistsAndClears'
 'TestRecentSearchSidebarClickDownEnterAndClear'
 'TestArabicRecentSearchLocallyClears'
 'TestDesktopLyricsFirstWordUsesWallClockRate'
 'TestSharedPlayPauseGlyphMotionRendersAndRespectsReducedMotion'
 'TestPlayPausePillKeepsAdjacentLayoutWhenLabelChanges'
)
$pattern = '^(' + ($checks -join '|') + ')$'
$variables = @('APPDATA','LOCALAPPDATA','GOCACHE','GOMODCACHE','CGO_ENABLED')
$saved = @{}
foreach ($key in $variables) { $saved[$key] = [Environment]::GetEnvironmentVariable($key, 'Process') }
Push-Location -LiteralPath $root
try {
 $env:APPDATA = Join-Path $profilePath 'roaming'
 $env:LOCALAPPDATA = Join-Path $profilePath 'local'
 New-Item -ItemType Directory -Path $env:APPDATA,$env:LOCALAPPDATA | Out-Null
 if ($Cache) { $env:GOCACHE = $Cache }
 if ($ModuleCache) { $env:GOMODCACHE = $ModuleCache }
 $env:CGO_ENABLED = '0'
 $found = @(& $Go test -list $pattern ./internal/app)
 if ($LASTEXITCODE -ne 0) { throw 'Could not enumerate Windows smoke tests.' }
 $missing = @($checks | Where-Object { $found -notcontains $_ })
 if ($missing.Count) { throw ('Expected tests missing: ' + ($missing -join ', ')) }
 & $Go test -count=1 -timeout=90s -run $pattern -v ./internal/app
 if ($LASTEXITCODE -ne 0) { throw 'The SpotVerse smoke suite failed.' }
 Write-Host ("Passed all {0} automated SpotVerse checks." -f $checks.Count)
} finally {
 foreach ($key in $variables) { [Environment]::SetEnvironmentVariable($key, $saved[$key], 'Process') }
 Pop-Location
 $item = Get-Item -LiteralPath $profilePath -ErrorAction SilentlyContinue
 if ($item -and $item.FullName -eq [IO.Path]::GetFullPath($profilePath) -and
     $item.Name -eq $profileName -and -not ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
   Remove-Item -LiteralPath $item.FullName -Recurse -Force -ErrorAction SilentlyContinue
 }
}
