Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

Add-Type -AssemblyName System.Security

# Explicit inbox Utility import: module auto-discovery breaks when a
# PowerShell 7 install shadows the v1.0 path (e.g. under Git sh).
$utilRoot = Join-Path $env:SystemRoot 'system32\WindowsPowerShell\v1.0'
$utilMod = Join-Path $utilRoot 'Modules\Microsoft.PowerShell.Utility'
Import-Module (Join-Path $utilMod 'Microsoft.PowerShell.Utility.psd1')

function Initialize-LeviathanVaultKey {
  param([Parameter(Mandatory = $true)][string]$KeyPath)
  if (Test-Path -LiteralPath $KeyPath) {
    return
  }
  $dir = Split-Path -Parent $KeyPath
  if (-not (Test-Path -LiteralPath $dir)) {
    New-Item -ItemType Directory -Path $dir -Force | Out-Null
  }
  $raw = New-Object byte[] 32
  $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
  try {
    $rng.GetBytes($raw)
    $sc = [System.Security.Cryptography.DataProtectionScope]::CurrentUser
    $enc = [System.Security.Cryptography.ProtectedData]::Protect(
      $raw,
      $null,
      $sc
    )
    [System.IO.File]::WriteAllBytes($KeyPath, $enc)
  } finally {
    [Array]::Clear($raw, 0, $raw.Length)
    $rng.Dispose()
  }
}

function Get-LeviathanHmacHex {
  param(
    [Parameter(Mandatory = $true)][string]$KeyPath,
    [Parameter(Mandatory = $true)][string]$Payload
  )
  if (-not (Test-Path -LiteralPath $KeyPath)) {
    throw 'Vault DPAPI gate key is missing.'
  }
  $enc = [System.IO.File]::ReadAllBytes($KeyPath)
  $sc = [System.Security.Cryptography.DataProtectionScope]::CurrentUser
  $raw = [System.Security.Cryptography.ProtectedData]::Unprotect(
    $enc,
    $null,
    $sc
  )
  $hmac = New-Object System.Security.Cryptography.HMACSHA256(,$raw)
  try {
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($Payload)
    $sig = $hmac.ComputeHash($bytes)
    $hex = ([System.BitConverter]::ToString($sig)).Replace('-', '')
    return $hex.ToLowerInvariant()
  } finally {
    [Array]::Clear($raw, 0, $raw.Length)
    $hmac.Dispose()
  }
}
