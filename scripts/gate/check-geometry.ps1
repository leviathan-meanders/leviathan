[CmdletBinding()]
param(
  [string]$RepoRoot = '.',
  [string]$VaultDir = '../leviathan-vault'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

# Explicit inbox Utility import: module auto-discovery breaks when a
# PowerShell 7 install shadows the v1.0 path (e.g. under Git sh).
$utilRoot = Join-Path $env:SystemRoot 'system32\WindowsPowerShell\v1.0'
$utilMod = Join-Path $utilRoot 'Modules\Microsoft.PowerShell.Utility'
Import-Module (Join-Path $utilMod 'Microsoft.PowerShell.Utility.psd1')

function Test-SkillsLock {
  param([string]$Root, [string]$Vault)
  $lockFile = Join-Path $Vault 'policy/skills.lock'
  if (-not (Test-Path -LiteralPath $lockFile)) {
    throw "Missing skills.lock at $lockFile"
  }
  $doc = Get-Content -LiteralPath $lockFile -Raw | ConvertFrom-Json
  $props = @($doc.locked_files.PSObject.Properties)
  if ($props.Count -ne 19) {
    throw "skills.lock must lock 19 files, found $($props.Count)"
  }
  foreach ($p in $props) {
    $target = Join-Path $Root $p.Name
    if (-not (Test-Path -LiteralPath $target)) {
      throw "Locked governance file missing: $($p.Name)"
    }
    $live = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash
    if ($live.ToLowerInvariant() -ne $p.Value) {
      throw "Tampered governance file (skills.lock): $($p.Name)"
    }
  }
}

function Test-SpecFirstOrder {
  param([string]$Root, [string[]]$Files)
  $codeExts = @(
    '.go', '.cpp', '.cc', '.cu', '.cuh',
    '.h', '.hpp', '.ts', '.html', '.scss', '.sql'
  )
  $needsSpecs = $false
  foreach ($f in $Files) {
    if ($f.EndsWith('.py')) {
      throw "Python file forbidden in native repo: $f"
    }
    if ($f.StartsWith('docs/')) {
      $needsSpecs = $true
    }
    $ext = [System.IO.Path]::GetExtension($f).ToLowerInvariant()
    if ($codeExts -contains $ext) {
      $needsSpecs = $true
    }
  }
  if (-not $needsSpecs) {
    return
  }
  $specsDir = Join-Path $Root 'specs'
  for ($i = 0; $i -le 11; $i++) {
    $prefix = $i.ToString('D2') + '-'
    $hit = @(
      Get-ChildItem -Path $specsDir -Filter "$prefix*.md" `
        -ErrorAction SilentlyContinue
    )
    if ($hit.Count -eq 0) {
      throw "Spec-first: specs/$prefix*.md required before code/docs"
    }
  }
}

function Test-FunctionLengths {
  param([string]$RelPath, [string[]]$Lines)
  $ext = [System.IO.Path]::GetExtension($RelPath).ToLowerInvariant()
  $checked = @(
    '.ps1', '.go', '.ts', '.js', '.mjs',
    '.cpp', '.cc', '.cu', '.cuh', '.h', '.hpp'
  )
  if ($checked -notcontains $ext) { return }
  $openCh = [string][char]123
  $closeCh = [string][char]125
  $fnRe = '^\s*(function\s+\S+|func\s+|export\s+function\s+)'
  $inFn = $false
  $depth = 0
  $start = 0
  for ($i = 0; $i -lt $Lines.Count; $i++) {
    $line = $Lines[$i]
    if (-not $inFn -and $line -match $fnRe -and $line.Contains($openCh)) {
      $inFn = $true
      $start = $i
      $depth = 0
    }
    if ($inFn) {
      $opens = $line.Length - $line.Replace($openCh, '').Length
      $closes = $line.Length - $line.Replace($closeCh, '').Length
      $depth += ($opens - $closes)
      if ($depth -le 0) {
        $span = ($i - $start) + 1
        if ($span -gt 60) {
          $ln = $start + 1
          throw "Function at $RelPath line $ln is $span lines (max 60)"
        }
        $inFn = $false
      }
    }
  }
}

function Test-EncodingAndPrivacy {
  param(
    [string]$FullPath,
    [string]$RelPath,
    [string]$Ext,
    [string[]]$BannedTerms
  )
  $bytes = [System.IO.File]::ReadAllBytes($FullPath)
  $hasBom = (
    $bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and
    $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF
  )
  if ($hasBom) {
    throw "UTF-8 BOM forbidden in $RelPath"
  }
  $raw = [System.Text.Encoding]::UTF8.GetString($bytes)
  $isBat = ($Ext -eq '.bat' -or $Ext -eq '.cmd')
  if (-not $isBat -and $raw.Contains("`r")) {
    throw "CRLF forbidden (LF required) in $RelPath"
  }
  $cmp = [System.StringComparison]::OrdinalIgnoreCase
  foreach ($term in $BannedTerms) {
    if ($raw.IndexOf($term, $cmp) -ge 0) {
      throw "Private banned term detected in $RelPath"
    }
  }
  # Match PEM armor headers (not bare words) so detector patterns in our own
  # hooks never flag this gate's sibling scripts as false positives.
  $leakRe = '([A-Za-z]:[\\]Us[e]rs[\\]|OneDrive[\\]Docu[m]ents|' + `
    '-----[A-Z -]*PRIV[A]TE[ -]KEY-----)'
  if ($raw -match $leakRe) {
    throw "Local user path or private key detected in $RelPath"
  }
  return $raw
}

function Test-CodeGeometry {
  param([string]$RelPath, [string]$Raw, [string[]]$BanRegexes)
  $lines = $Raw -split "`n"
  if ($lines.Count -gt 0 -and $lines[-1] -eq '') {
    $physCount = $lines.Count - 1
  } else {
    $physCount = $lines.Count
  }
  if ($physCount -gt 400) {
    throw "File $RelPath has $physCount lines (max 400)"
  }
  for ($i = 0; $i -lt $physCount; $i++) {
    if ($lines[$i].Length -gt 80) {
      $ln = $i + 1
      $w = $lines[$i].Length
      throw "Line $RelPath line $ln is $w chars (max 80)"
    }
  }
  # Case-SENSITIVE match (ported Python semantics): avoids flagging a Go
  # linter's own config entry while still catching real directives.
  foreach ($rx in $BanRegexes) {
    if ($Raw -cmatch $rx) {
      throw "Forbidden suppression token in $RelPath"
    }
  }
  Test-FunctionLengths -RelPath $RelPath -Lines $lines
}

function Invoke-GeometryGate {
  param([string]$Root, [string]$Vault)
  Test-SkillsLock -Root $Root -Vault $Vault
  $bannedFile = Join-Path $Vault 'policy/banned-terms.txt'
  $banned = @()
  if (Test-Path -LiteralPath $bannedFile) {
    $banned = @(
      Get-Content -LiteralPath $bannedFile |
      Where-Object { $_.Trim().Length -gt 0 }
    )
  }
  $banRx = @(
    '//no[l]int',
    'NO[L]INT',
    'pragma\s+warning\(sup[p]ress',
    'no_san[i]tize',
    '@Sup[p]ressLint',
    'eslint-dis[a]ble',
    '@ts-ig[n]ore',
    '@ts-expect-er[r]or',
    '#\s*no[q]a',
    '#\s*type:\s*ig[n]ore',
    '#\s*pragma:\s*no\s*co[v]er'
  )
  $files = @(git -C $Root ls-files)
  Test-SpecFirstOrder -Root $Root -Files $files
  $binExts = @('.png', '.ico', '.woff2', '.onnx', '.gguf')
  foreach ($rel in $files) {
    $ext = [System.IO.Path]::GetExtension($rel).ToLowerInvariant()
    $full = Join-Path $Root $rel
    if (($binExts -contains $ext) -or (-not (Test-Path -LiteralPath $full))) {
      continue
    }
    $raw = Test-EncodingAndPrivacy `
      -FullPath $full `
      -RelPath $rel `
      -Ext $ext `
      -BannedTerms $banned
    if ($ext -ne '.md') {
      Test-CodeGeometry -RelPath $rel -Raw $raw -BanRegexes $banRx
    }
  }
}

Invoke-GeometryGate -Root $RepoRoot -Vault $VaultDir
