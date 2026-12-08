[CmdletBinding()]
param(
  [string]$RepoRoot = '.',
  [string]$VaultDir = '../leviathan-vault',
  [ValidateSet('staged', 'head')][string]$Target = 'staged'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$gateDir = Split-Path -Parent $MyInvocation.MyCommand.Path
. (Join-Path $gateDir 'dpapi-hmac.ps1')

function Get-VerifiedTreeHex {
  param([string]$Root, [string]$Mode)
  if ($Mode -eq 'head') {
    $ref = 'HEAD^{tree}'
    $tree = (git -C $Root rev-parse $ref).Trim()
  } else {
    $tree = (git -C $Root write-tree).Trim()
  }
  if ($tree.Length -ne 64 -or $tree -notmatch '^[0-9a-f]+$') {
    throw "Invalid 64-hex SHA-256 tree: $tree"
  }
  return $tree
}

function Assert-VerdictFilesIntact {
  param([string]$RevDir, [pscustomobject]$Receipt)
  $bPath = Join-Path $RevDir 'builder-skills.json'
  if (-not (Test-Path -LiteralPath $bPath)) {
    throw 'Missing builder-skills.json for sealed receipt.'
  }
  $liveB = (Get-FileHash -LiteralPath $bPath -Algorithm SHA256).Hash
  if ($liveB.ToLowerInvariant() -ne $Receipt.builder_attestation_sha256) {
    throw 'Tampered builder-skills.json detected.'
  }
  $expectedSkills = @(
    'subagent-code-quality',
    'subagent-performance',
    'subagent-defects',
    'subagent-red-team',
    'subagent-clean-room',
    'subagent-regression',
    'subagent-architecture',
    'subagent-maintainability',
    'subagent-race-conditions',
    'subagent-high-availability',
    'subagent-spec-review',
    'subagent-security-review'
  )
  $props = @($Receipt.verdict_sha256s.PSObject.Properties)
  if ($props.Count -ne 12) {
    throw "Receipt must contain 12 subagent verdicts, got $($props.Count)"
  }
  $parts = New-Object System.Collections.Generic.List[string]
  foreach ($s in $expectedSkills) {
    $prop = $Receipt.verdict_sha256s.PSObject.Properties[$s]
    if ($null -eq $prop) {
      throw "Receipt missing mandatory subagent skill: $s"
    }
    $vFile = Join-Path $RevDir "verdicts/$s.json"
    if (-not (Test-Path -LiteralPath $vFile)) {
      throw "Missing verdict transcript on disk: $s"
    }
    $liveV = (Get-FileHash -LiteralPath $vFile -Algorithm SHA256).Hash
    if ($liveV.ToLowerInvariant() -ne $prop.Value) {
      throw "Tampered subagent verdict transcript: $s"
    }
    $parts.Add("$s=$($prop.Value)")
  }
  return [string]::Join(';', $parts)
}

function Invoke-VerifyReceipt {
  param([string]$Root, [string]$Vault, [string]$Mode)
  $tree = Get-VerifiedTreeHex -Root $Root -Mode $Mode
  $lockFile = Join-Path $Vault 'policy/skills.lock'
  $lockSha = (Get-FileHash -LiteralPath $lockFile -Algorithm SHA256).Hash
  $lockSha = $lockSha.ToLowerInvariant()
  $revDir = Join-Path $Root ".cache/reviews/$tree"
  $rcptPath = Join-Path $revDir 'receipt.json'
  if (-not (Test-Path -LiteralPath $rcptPath)) {
    throw "Hard-block: 18-skill DPAPI receipt missing for tree $tree"
  }
  $rcpt = Get-Content -LiteralPath $rcptPath -Raw | ConvertFrom-Json
  if ($rcpt.schema_version -ne '1.0' -or $rcpt.tree_sha256 -ne $tree) {
    throw 'Hard-block: receipt tree_sha256 mismatch.'
  }
  if ($rcpt.skills_lock_sha256 -ne $lockSha) {
    throw 'Hard-block: receipt stale against current skills.lock.'
  }
  $vJoin = Assert-VerdictFilesIntact -RevDir $revDir -Receipt $rcpt
  $bSha = $rcpt.builder_attestation_sha256
  $payload = "receipt|v1|$tree|$lockSha|$bSha|$vJoin"
  $keyPath = Join-Path $Vault 'keys/gate.key'
  $want = Get-LeviathanHmacHex -KeyPath $keyPath -Payload $payload
  if ($want -ne $rcpt.receipt_hmac) {
    throw 'Hard-block: invalid DPAPI HMAC signature on receipt.'
  }
  Write-Host "RECEIPT_VERIFIED=$tree (18/18 skills attested)"
}

Invoke-VerifyReceipt -Root $RepoRoot -Vault $VaultDir -Mode $Target
