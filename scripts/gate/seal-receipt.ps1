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
  param([pscustomobject]$Chal, [string]$Tree, [string]$LockSha,
    [string]$Key)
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

function Get-TreeBlobMap {
  param([string]$Root, [string]$Tree)
  $map = @{}
  $rows = @(git -C $Root ls-tree -r $Tree)
  foreach ($row in $rows) {
    if ($row -match '^(\d+) (\w+) ([0-9a-f]{64})\t(.+)$') {
      $map[$Matches[4]] = $Matches[3].ToLowerInvariant()
    }
  }
  return $map
}

function Get-VerifiedPriorReceipt {
  param([string]$RevRoot, [string]$PriorTree, [string]$LockSha,
    [string]$KeyPath, [hashtable]$Done)
  if ($Done.ContainsKey($PriorTree)) {
    return $Done[$PriorTree]
  }
  $rcptPath = Join-Path $RevRoot "$PriorTree/receipt.json"
  if (-not (Test-Path -LiteralPath $rcptPath)) {
    throw "Missing prior receipt for reuse: $PriorTree"
  }
  $rcpt = Get-Content -LiteralPath $rcptPath -Raw | ConvertFrom-Json
  if ($rcpt.schema_version -ne '1.0') {
    throw "Bad prior receipt schema: $PriorTree"
  }
  if ($rcpt.tree_sha256 -ne $PriorTree) {
    throw "Prior receipt tree mismatch: $PriorTree"
  }
  if ($rcpt.skills_lock_sha256 -ne $LockSha) {
    throw "Prior receipt lock mismatch: $PriorTree"
  }
  $skills = @(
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
  $parts = New-Object System.Collections.Generic.List[string]
  foreach ($s in $skills) {
    $prop = $rcpt.verdict_sha256s.PSObject.Properties[$s]
    if ($null -eq $prop) {
      throw "Prior receipt missing skill: $s"
    }
    $parts.Add("$s=$($prop.Value)")
  }
  $join = [string]::Join(';', $parts)
  $bSha = $rcpt.builder_attestation_sha256
  $payload = "receipt|v1|$PriorTree|$LockSha|$bSha|$join"
  $want = Get-LeviathanHmacHex -KeyPath $KeyPath -Payload $payload
  if ($want -ne $rcpt.receipt_hmac) {
    throw "Prior receipt HMAC invalid: $PriorTree"
  }
  $Done[$PriorTree] = $rcpt
  return $rcpt
}

function Get-PriorVerdictStatus {
  param([string]$RevRoot, [string]$PriorTree, [string]$SkillId,
    [string]$Path)
  $vPath = Join-Path $RevRoot "$PriorTree/verdicts/$SkillId.json"
  if (-not (Test-Path -LiteralPath $vPath)) {
    return ''
  }
  $v = Get-Content -LiteralPath $vPath -Raw | ConvertFrom-Json
  foreach ($af in @($v.audited_files)) {
    if ([string]$af.path -eq $Path) {
      return [string]$af.status
    }
  }
  return ''
}

function Assert-GovernanceUnchanged {
  param([hashtable]$CurMap, [hashtable]$PriMap)
  $prefixes = @(
    'AGENTS.md',
    '.opencode/skills/',
    '.githooks/',
    'scripts/gate/'
  )
  $keys = @($CurMap.Keys) + @($PriMap.Keys) | Sort-Object -Unique
  foreach ($k in $keys) {
    $isGov = $false
    foreach ($pre in $prefixes) {
      if ($k -eq $pre -or $k.StartsWith($pre)) {
        $isGov = $true
      }
    }
    if (-not $isGov) {
      continue
    }
    $c = $CurMap[$k]
    $p = $PriMap[$k]
    if ($c -ne $p) {
      throw "Governance changed ($k); fresh PASS required."
    }
  }
}

function Assert-SpecJurorFresh {
  param([string]$SkillId, [hashtable]$CurMap, [hashtable]$PriMap)
  if ($SkillId -ne 'subagent-spec-review' -and
    $SkillId -ne 'subagent-architecture') {
    return
  }
  $keys = @($CurMap.Keys) + @($PriMap.Keys) | Sort-Object -Unique
  foreach ($k in $keys) {
    if (-not $k.StartsWith('specs/')) {
      continue
    }
    if ($CurMap[$k] -ne $PriMap[$k]) {
      throw "Specs changed; $SkillId needs fresh PASS."
    }
  }
}

function Test-ReusedFileEntry {
  param([pscustomobject]$Entry, [string]$SkillId, [hashtable]$CurMap,
    [string]$CurTree, [string]$Root, [string]$RevRoot,
    [string]$LockSha, [string]$KeyPath, [hashtable]$Maps,
    [hashtable]$Done)
  $prior = [string]$Entry.reused_from_tree
  $claimed = [string]$Entry.blob_sha256
  if ($prior -notmatch '^[0-9a-f]{64}$') {
    throw "Bad reused_from_tree for: $($Entry.path)"
  }
  if ($claimed -notmatch '^[0-9a-f]{64}$') {
    throw "Bad blob_sha256 for: $($Entry.path)"
  }
  if ($prior -eq $CurTree) {
    throw "Reuse must point at an older tree: $($Entry.path)"
  }
  $path = [string]$Entry.path
  $curBlob = $CurMap[$path]
  if ([string]::IsNullOrEmpty($curBlob) -or $curBlob -ne $claimed) {
    throw "Current blob mismatch for reused: $path"
  }
  if (-not $Maps.ContainsKey($prior)) {
    $Maps[$prior] = (Get-TreeBlobMap -Root $Root -Tree $prior)
  }
  $priMap = $Maps[$prior]
  if ($priMap[$path] -ne $claimed) {
    throw "Prior blob mismatch for reused: $path"
  }
  Assert-GovernanceUnchanged -CurMap $CurMap -PriMap $priMap
  Assert-SpecJurorFresh -SkillId $SkillId -CurMap $CurMap `
    -PriMap $priMap
  $null = Get-VerifiedPriorReceipt -RevRoot $RevRoot `
    -PriorTree $prior -LockSha $LockSha -KeyPath $KeyPath -Done $Done
  $priorStatus = Get-PriorVerdictStatus -RevRoot $RevRoot `
    -PriorTree $prior -SkillId $SkillId -Path $path
  if ($priorStatus -ne 'PASS') {
    throw "Reuse needs prior PASS, got '$priorStatus': $path"
  }
}

function Assert-SingleSubagentVerdict {
  param(
    [string]$VerdictPath,
    [string]$SkillId,
    [string]$Token,
    [string]$Tree,
    [string[]]$ReqFiles,
    [string]$Root,
    [string]$RevRoot,
    [hashtable]$CurMap,
    [string]$LockSha,
    [string]$KeyPath,
    [hashtable]$Maps,
    [hashtable]$Done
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
    $map[[string]$af.path] = $af
  }
  foreach ($rf in $ReqFiles) {
    if (-not $map.ContainsKey($rf)) {
      throw "Subagent $SkillId missing file: $rf"
    }
    $entry = $map[$rf]
    $st = [string]$entry.status
    if ($st -eq 'PASS') {
      continue
    }
    if ($st -eq 'REUSED') {
      Test-ReusedFileEntry -Entry $entry -SkillId $SkillId `
        -CurMap $CurMap -CurTree $Tree -Root $Root -RevRoot $RevRoot `
        -LockSha $LockSha -KeyPath $KeyPath -Maps $Maps -Done $Done
      continue
    }
    throw "Subagent $SkillId bad status '$st': $rf"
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
  $revRoot = Join-Path $Root '.cache/reviews'
  $revDir = Join-Path $revRoot $tree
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
  $curMap = Get-TreeBlobMap -Root $Root -Tree $tree
  $maps = @{}
  $maps[$tree] = $curMap
  $done = @{}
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
      -ReqFiles $reqFiles `
      -Root $Root `
      -RevRoot $revRoot `
      -CurMap $curMap `
      -LockSha $lockSha `
      -KeyPath $keyPath `
      -Maps $maps `
      -Done $done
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
