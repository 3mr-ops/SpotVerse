[CmdletBinding()]
param([Parameter(Mandatory)][string]$Runtime,[Parameter(Mandatory)][string]$Output)
$ErrorActionPreference='Stop'
$root=(Resolve-Path -LiteralPath $Runtime).Path
$out=(Resolve-Path -LiteralPath $Output).Path
$stdout=Join-Path $out 'm2m-benchmark.json'
$stderr=Join-Path $out 'm2m-benchmark.stderr.log'
$watch=[Diagnostics.Stopwatch]::StartNew()
$maxWork=0L
$maxPrivate=0L
$maxMachineCPU=0.0
$lastWall=0.0
$lastCPU=0.0
$p=Start-Process -FilePath (Join-Path $root 'python\python.exe') -ArgumentList "-B -X utf8 -u `"$(Join-Path $root 'serve.py')`" --benchmark" -WorkingDirectory $root -WindowStyle Hidden -RedirectStandardOutput $stdout -RedirectStandardError $stderr -PassThru
try{
 while(!$p.HasExited){
  $p.Refresh()
  if(!$p.HasExited){
   $maxWork=[Math]::Max($maxWork,$p.PeakWorkingSet64)
   $maxPrivate=[Math]::Max($maxPrivate,$p.PrivateMemorySize64)
   $wall=$watch.Elapsed.TotalSeconds
   $cpu=$p.TotalProcessorTime.TotalSeconds
   if($wall-$lastWall -gt 0.075){$maxMachineCPU=[Math]::Max($maxMachineCPU,100*($cpu-$lastCPU)/($wall-$lastWall)/[Environment]::ProcessorCount);$lastWall=$wall;$lastCPU=$cpu}
  }
  if($watch.Elapsed.TotalSeconds -gt 180){throw 'Benchmark timed out'}
  Start-Sleep -Milliseconds 100
 }
 $p.WaitForExit()
 if($p.ExitCode -ne 0){Get-Content $stderr;throw "Benchmark exited $($p.ExitCode)"}
 $result=Get-Content -Raw -Encoding UTF8 $stdout | ConvertFrom-Json
 [pscustomobject]@{
  startupAndWorkWallSeconds=[math]::Round($watch.Elapsed.TotalSeconds,2)
  loadSeconds=[math]::Round($result.load_s,2)
  sixLinesSeconds=[math]::Round($result.six_wall_s,2)
  sixLinesCPUSeconds=[math]::Round($result.six_cpu_s,2)
  hundredLinesSeconds=[math]::Round($result.song_wall_s,2)
  hundredLinesCPUSeconds=[math]::Round($result.song_cpu_s,2)
  hundredLinesMeanMachineCPUPercent=[math]::Round(100*$result.song_cpu_s/$result.song_wall_s/$result.cpus,2)
  peakWorkingSetMB=[math]::Round($maxWork/1MB,0)
  peakSampledPrivateMB=[math]::Round($maxPrivate/1MB,0)
  peakSampleMachineCPUPercent=[math]::Round($maxMachineCPU,2)
  installedMiB=[math]::Round((Get-ChildItem -LiteralPath $root -File -Recurse | Measure-Object Length -Sum).Sum/1MB,0)
  logicalCPUCount=$result.cpus
  configuredInferenceCPUThreads=2
  gpuInference=$false
  sampleTranslations=$result.samples
 } | ConvertTo-Json -Depth 3 | Tee-Object -FilePath (Join-Path $out 'result.json')
}finally{
 if(!$p.HasExited){$p.Kill();$p.WaitForExit()}
}
