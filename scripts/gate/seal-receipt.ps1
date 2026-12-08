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

function Get-CurrentTreeHex {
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

function Assert-ChallengeAuthentic {
  param([pscustomobject]$Chal, [string]$Tree, [string]$LockSha, [string]$Key)
  if ($Chal.tree_sha256 -ne $Tree) {
    throw 'Challenge tree_sha256 does not match live Git tree.'
  }
  if ($Chal.skills_lock_sha256 -ne $LockSha) {
    throw 'skills.lock changed since challenge was issued.'
  }
  $parts = New-Object System.Collections.Generic.List[string]
  foreach ($p in $Chal.subagent_tokens.PSObject.Properties) {
    $parts.Add("$($p.Name)=$($p.Value)")
  }
  $tokJoin = [string]::Join(';', $parts)
  $reqFiles = @($Chal.required_files)
  $filesJoin = [string]::Join(',', $reqFiles)
  $mode = $Chal.target_mode
  $msg = "challenge|$mode|$Tree|$LockSha|$filesJoin|$tokJoin"
  $want = Get-LeviathanHmacHex -KeyPath $Key -Payload $msg
  if ($want -ne $Chal.challenge_hmac) {
    throw 'Challenge DPAPI HMAC verification failed.'
  }
}

function Assert-BuilderAttestation {
  param(
    [string]$AttestPath,
    [string]$Tree,
    [string[]]$Builders,
    [pscustomobject]$LockDoc
  )
  if (-not (Test-Path -LiteralPath $AttestPath)) {
    throw "Missing 6-builder skill attestation: $AttestPath"
  }
  $doc = Get-Content -LiteralPath $AttestPath -Raw | ConvertFrom-Json
  if ($doc.schema_version -ne '1.0' -or $doc.tree_sha256 -ne $Tree) {
    throw 'Builder skill attestation tree or schema mismatch.'
  }
  foreach ($b in $Builders) {
    $relKey = ".opencode/skills/$b/SKILL.md"
    $lockProp = $LockDoc.locked_files.PSObject.Properties[$relKey]
    $attProp = $doc.applied_skills.PSObject.Properties[$b]
    if (($null -eq $lockProp) -or ($null -eq $attProp)) {
      throw "Missing builder skill attestation for: $b"
    }
    if ($attProp.Value.ToLowerInvariant() -ne $lockProp.Value) {
      throw "Builder skill hash mismatch for: $b"
    }
  }
  $sha = (Get-FileHash -LiteralPath $AttestPath -Algorithm SHA256).Hash
  return $sha.ToLowerInvariant()
}

function Assert-SingleSubagentVerdict {
  param(
    [string]$VerdictPath,
    [string]$SkillId,
    [string]$Token,
    [string]$Tree,
    [string[]]$ReqFiles
  )
  if (-not (Test-Path -LiteralPath $VerdictPath)) {
    throw "Missing subagent verdict file for: $SkillId"
  }
  $v = Get-Content -LiteralPath $VerdictPath -Raw | ConvertFrom-Json
  if ($v.schema_version -ne '1.0' -or $v.skill_id -ne $SkillId) {
    throw "Invalid schema or skill_id in verdict: $SkillId"
  }
  if ($v.challenge_token -ne $Token -or $v.tree_sha256 -ne $Tree) {
    throw "Challenge token or tree mismatch in verdict: $SkillId"
  }
  if ($v.verdict -ne 'PASS' -or @($v.findings).Count -ne 0) {
    throw "Subagent $SkillId blocked commit or reported findings."
  }
  $map = @{}
  foreach ($af in @($v.audited_files)) {
    $map[[string]$af.path] = [string]$af.status
  }
  foreach ($rf in $ReqFiles) {
    if ((-not $map.ContainsKey($rf)) -or ($map[$rf] -ne 'PASS')) {
      throw "Subagent $SkillId did not PASS required file: $rf"
    }
  }
  $sha = (Get-FileHash -LiteralPath $VerdictPath -Algorithm SHA256).Hash
  return $sha.ToLowerInvariant()
}

function Write-ReceiptJson {
  param(
    [string]$RevDir,
    [string]$Tree,
    [string]$LockSha,
    [string]$BuilderSha,
    [System.Collections.Specialized.OrderedDictionary]$VerdictMap,
    [string]$Hmac
  )
  $receipt = [ordered]@{
    schema_version             = '1.0'
    tree_sha256                = $Tree
    skills_lock_sha256         = $LockSha
    builder_attestation_sha256 = $BuilderSha
    verdict_sha256s            = $VerdictMap
    sealed_utc                 = (Get-Date).ToUniversalTime().ToString('o')
    receipt_hmac               = $Hmac
  }
  $json = ($receipt | ConvertTo-Json -Depth 6) -replace "`r`n", "`n"
  if (-not $json.EndsWith("`n")) {
    $json += "`n"
  }
  $rcptPath = Join-Path $RevDir 'receipt.json'
  $utf8 = [System.Text.UTF8Encoding]::new($false)
  [System.IO.File]::WriteAllBytes($rcptPath, $utf8.GetBytes($json))
  Write-Host "RECEIPT_SEALED=$rcptPath"
}

function Invoke-SealReceipt {
  param([string]$Root, [string]$Vault, [string]$Mode, [string]$GateDir)
  & (Join-Path $GateDir 'check-geometry.ps1') `
    -RepoRoot $Root `
    -VaultDir $Vault
  $tree = Get-CurrentTreeHex -Root $Root -Mode $Mode
  $keyPath = Join-Path $Vault 'keys/gate.key'
  $lockFile = Join-Path $Vault 'policy/skills.lock'
  $lockSha = (Get-FileHash -LiteralPath $lockFile -Algorithm SHA256).Hash
  $lockSha = $lockSha.ToLowerInvariant()
  $lockDoc = Get-Content -LiteralPath $lockFile -Raw | ConvertFrom-Json
  $revDir = Join-Path $Root ".cache/reviews/$tree"
  $chalPath = Join-Path $revDir 'challenge.json'
  if (-not (Test-Path -LiteralPath $chalPath)) {
    throw "Missing challenge.json for tree $tree"
  }
  $chal = Get-Content -LiteralPath $chalPath -Raw | ConvertFrom-Json
  Assert-ChallengeAuthentic -Chal $chal -Tree $tree `
    -LockSha $lockSha -Key $keyPath
  $bSha = Assert-BuilderAttestation `
    -AttestPath (Join-Path $revDir 'builder-skills.json') `
    -Tree $tree `
    -Builders @($chal.builder_skills) `
    -LockDoc $lockDoc
  $tokProps = @($chal.subagent_tokens.PSObject.Properties)
  if ($tokProps.Count -ne 12) {
    throw "Expected 12 subagent tokens, found $($tokProps.Count)"
  }
  $vMap = [ordered]@{}
  $vParts = New-Object System.Collections.Generic.List[string]
  $reqFiles = @($chal.required_files)
  foreach ($p in $tokProps) {
    $vFile = Join-Path $revDir "verdicts/$($p.Name).json"
    $vSha = Assert-SingleSubagentVerdict `
      -VerdictPath $vFile `
      -SkillId $p.Name `
      -Token $p.Value `
      -Tree $tree `
      -ReqFiles $reqFiles
    $vMap[$p.Name] = $vSha
    $vParts.Add("$($p.Name)=$vSha")
  }
  $vJoin = [string]::Join(';', $vParts)
  $payload = "receipt|v1|$tree|$lockSha|$bSha|$vJoin"
  $hmac = Get-LeviathanHmacHex -KeyPath $keyPath -Payload $payload
  Write-ReceiptJson -RevDir $revDir -Tree $tree -LockSha $lockSha `
    -BuilderSha $bSha -VerdictMap $vMap -Hmac $hmac
}

Invoke-SealReceipt `
  -Root $RepoRoot `
  -Vault $VaultDir `
  -Mode $Target `
  -GateDir $gateDir
