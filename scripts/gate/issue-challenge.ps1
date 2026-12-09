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

function New-RandomTokenHex {
  $buf = New-Object byte[] 16
  $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
  try {
    $rng.GetBytes($buf)
    $hex = ([System.BitConverter]::ToString($buf)).Replace('-', '')
    return $hex.ToLowerInvariant()
  } finally {
    $rng.Dispose()
  }
}

function Get-TargetTreeAndFiles {
  param([string]$Root, [string]$Mode)
  if ($Mode -eq 'head') {
    $ref = 'HEAD^{tree}'
    $tree = (git -C $Root rev-parse $ref).Trim()
    $files = @(
      git -C $Root diff-tree --root --no-commit-id --name-only -r `
        --diff-filter=ACMR HEAD | Sort-Object
    )
  } else {
    $allDiff = @(git -C $Root diff --cached --name-only)
    if ($allDiff.Count -eq 0) {
      throw 'Nothing staged in Git index. Run git add first.'
    }
    $tree = (git -C $Root write-tree).Trim()
    $files = @(
      git -C $Root diff --cached --name-only --diff-filter=ACMR |
      Sort-Object
    )
  }
  if ($tree.Length -ne 64 -or $tree -notmatch '^[0-9a-f]+$') {
    throw "Expected 64-hex SHA-256 Git tree, got: $tree"
  }
  return [pscustomobject]@{
    Tree  = $tree
    Files = $files
  }
}

function Get-RequiredSkillLists {
  $builders = @(
    'strict-language-rules',
    'strict-modular-monolith',
    'google-standards',
    'misra-safety-rules',
    'google-benchmark',
    'ultra-low-latency'
  )
  $subagents = @(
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
  return [pscustomobject]@{
    Builders  = $builders
    Subagents = $subagents
  }
}

function Write-PrescanJson {
  param([string]$Root, [string]$Tree, [string[]]$Files,
    [string]$LockSha, [string]$RevDir)
  $blobs = @{}
  foreach ($row in @(git -C $Root ls-tree -r $Tree)) {
    if ($row -match '^(\d+) (\w+) ([0-9a-f]{64})\t(.+)$') {
      $blobs[$Matches[4]] = $Matches[3].ToLowerInvariant()
    }
  }
  $items = @()
  foreach ($f in $Files) {
    $blob = $blobs[$f]
    if ([string]::IsNullOrEmpty($blob)) {
      throw "Prescan cannot find staged file: $f"
    }
    $sizeText = (git -C $Root cat-file -s $blob).Trim()
    $size = [int64]$sizeText
    $lines = 0
    $maxLen = 0
    if ($size -gt 0 -and $size -le 524288) {
      $text = @(git -C $Root cat-file -p $blob)
      $lines = $text.Count
      foreach ($ln in $text) {
        if ($ln.Length -gt $maxLen) {
          $maxLen = $ln.Length
        }
      }
    }
    $items += [ordered]@{
      path = $f
      blob_sha256 = $blob
      size = $size
      lines = $lines
      max_line_len = $maxLen
    }
  }
  $doc = [ordered]@{
    schema_version = '1.0'
    tree_sha256 = $Tree
    skills_lock_sha256 = $LockSha
    issued_utc = (Get-Date).ToUniversalTime().ToString('o')
    files = @($items)
  }
  $json = ($doc | ConvertTo-Json -Depth 6) -replace "`r`n", "`n"
  if (-not $json.EndsWith("`n")) {
    $json += "`n"
  }
  $outPath = Join-Path $RevDir 'prescan.json'
  $utf8 = [System.Text.UTF8Encoding]::new($false)
  [System.IO.File]::WriteAllBytes($outPath, $utf8.GetBytes($json))
  Write-Host "PRESCAN_FILE=$outPath"
}

function Invoke-IssueChallenge {
  param([string]$Root, [string]$Vault, [string]$Mode, [string]$GateDir)
  $cacheDir = Join-Path $Root '.cache'
  & (Join-Path $GateDir 'prune-cache.ps1') -CacheDir $cacheDir
  & (Join-Path $GateDir 'check-geometry.ps1') `
    -RepoRoot $Root `
    -VaultDir $Vault
  $keyPath = Join-Path $Vault 'keys/gate.key'
  Initialize-LeviathanVaultKey -KeyPath $keyPath
  $lockFile = Join-Path $Vault 'policy/skills.lock'
  $lockSha = (Get-FileHash -LiteralPath $lockFile -Algorithm SHA256).Hash
  $lockSha = $lockSha.ToLowerInvariant()
  $info = Get-TargetTreeAndFiles -Root $Root -Mode $Mode
  $skills = Get-RequiredSkillLists
  $tokens = [ordered]@{}
  $parts = New-Object System.Collections.Generic.List[string]
  foreach ($s in $skills.Subagents) {
    $tok = New-RandomTokenHex
    $tokens[$s] = $tok
    $parts.Add("$s=$tok")
  }
  $tokenJoin = [string]::Join(';', $parts)
  $filesJoin = [string]::Join(',', $info.Files)
  $t = $info.Tree
  $msg = "challenge|$Mode|$t|$lockSha|$filesJoin|$tokenJoin"
  $sig = Get-LeviathanHmacHex -KeyPath $keyPath -Payload $msg
  $revDir = Join-Path $cacheDir "reviews/$t"
  $verDir = Join-Path $revDir 'verdicts'
  New-Item -ItemType Directory -Path $verDir -Force | Out-Null
  $doc = [ordered]@{
    schema_version     = '1.0'
    target_mode        = $Mode
    tree_sha256        = $t
    skills_lock_sha256 = $lockSha
    issued_utc         = (Get-Date).ToUniversalTime().ToString('o')
    required_files     = $info.Files
    builder_skills     = $skills.Builders
    subagent_tokens    = $tokens
    challenge_hmac     = $sig
  }
  $json = ($doc | ConvertTo-Json -Depth 6) -replace "`r`n", "`n"
  if (-not $json.EndsWith("`n")) {
    $json += "`n"
  }
  $outPath = Join-Path $revDir 'challenge.json'
  $utf8 = [System.Text.UTF8Encoding]::new($false)
  [System.IO.File]::WriteAllBytes($outPath, $utf8.GetBytes($json))
  Write-Host "CHALLENGE_TREE=$t"
  Write-Host "CHALLENGE_FILE=$outPath"
  Write-PrescanJson -Root $Root -Tree $t -Files @($info.Files) `
    -LockSha $lockSha -RevDir $revDir
}

Invoke-IssueChallenge `
  -Root $RepoRoot `
  -Vault $VaultDir `
  -Mode $Target `
  -GateDir $gateDir
