param(
  [Parameter(Mandatory = $true)]
  [ValidatePattern('^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$')]
  [string]$Version
)

$ErrorActionPreference = 'Stop'
$tag = if ($Version.StartsWith('v')) { $Version } else { "v$Version" }

$status = git status --porcelain
if ($status) {
  throw "Working tree is dirty. Commit changes before releasing $tag."
}

git tag -a $tag -m "Release $tag"
git push origin HEAD --follow-tags
Write-Host "[leviathan-release] Pushed $tag to origin for release."
