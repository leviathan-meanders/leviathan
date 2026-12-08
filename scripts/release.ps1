[CmdletBinding()]
param(
  [Parameter(Mandatory = $true)]
  [ValidatePattern('^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$')]
  [string]$Version,
  [string]$RepoRoot = '.',
  [string]$VaultDir = '../leviathan-vault'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

function Invoke-VerifiedRelease {
  param(
    [string]$Ver,
    [string]$Root,
    [string]$Vault,
    [string]$ScriptDir
  )
  $tag = if ($Ver.StartsWith('v')) { $Ver } else { "v$Ver" }
  $status = git -C $Root status --porcelain
  if ($status) {
    throw "Release blocked: working tree dirty before tagging $tag."
  }
  $gateDir = Join-Path $ScriptDir 'gate'
  $cacheDir = Join-Path $Root '.cache'
  & (Join-Path $gateDir 'prune-cache.ps1') -CacheDir $cacheDir
  & (Join-Path $gateDir 'check-geometry.ps1') `
    -RepoRoot $Root `
    -VaultDir $Vault
  & (Join-Path $gateDir 'verify-receipt.ps1') `
    -RepoRoot $Root `
    -VaultDir $Vault `
    -Target 'head'
  git -C $Root tag -a $tag -m "Release $tag"
  git -C $Root push origin HEAD --follow-tags
  Write-Host "[leviathan-release] Verified 18-skill gate and pushed $tag."
}

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
Invoke-VerifiedRelease `
  -Ver $Version `
  -Root $RepoRoot `
  -Vault $VaultDir `
  -ScriptDir $here
