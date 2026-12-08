[CmdletBinding()]
param(
  [string]$CacheDir = './.cache',
  [int]$RetentionDays = 7,
  [int]$MaxMegabytes = 1800,
  [int]$TargetMegabytes = 1400
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

# Explicit inbox Utility import: module auto-discovery breaks when a
# PowerShell 7 install shadows the v1.0 path (e.g. under Git sh).
$utilRoot = Join-Path $env:SystemRoot 'system32\WindowsPowerShell\v1.0'
$utilMod = Join-Path $utilRoot 'Modules\Microsoft.PowerShell.Utility'
Import-Module (Join-Path $utilMod 'Microsoft.PowerShell.Utility.psd1')

function Invoke-CachePrune {
  param(
    [string]$Dir,
    [int]$Days,
    [int]$MaxMb,
    [int]$TargetMb
  )
  if (-not (Test-Path -LiteralPath $Dir)) {
    New-Item -ItemType Directory -Path $Dir -Force | Out-Null
    return
  }
  $cutoff = (Get-Date).ToUniversalTime().AddDays(-$Days)
  $items = @(Get-ChildItem -LiteralPath $Dir -Recurse -File -Force)
  foreach ($item in $items) {
    if ($item.LastWriteTimeUtc -lt $cutoff) {
      Remove-Item -LiteralPath $item.FullName -Force
    }
  }
  $maxBytes = [int64]$MaxMb * 1MB
  $targetBytes = [int64]$TargetMb * 1MB
  $remaining = @(
    Get-ChildItem -LiteralPath $Dir -Recurse -File -Force |
    Sort-Object -Property LastWriteTimeUtc
  )
  $total = [int64]0
  foreach ($f in $remaining) {
    $total += $f.Length
  }
  if ($total -le $maxBytes) {
    return
  }
  foreach ($f in $remaining) {
    if ($total -le $targetBytes) {
      break
    }
    $len = $f.Length
    Remove-Item -LiteralPath $f.FullName -Force
    $total -= $len
  }
}

Invoke-CachePrune `
  -Dir $CacheDir `
  -Days $RetentionDays `
  -MaxMb $MaxMegabytes `
  -TargetMb $TargetMegabytes
