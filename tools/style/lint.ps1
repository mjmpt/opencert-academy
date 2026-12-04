<#
OpenCert Academy style lint. Checks text files under content/ and docs/ for:
  - em dash and en dash characters
  - a spaced hyphen used as a dash inside a sentence
  - the ellipsis character
  - exclamation marks in lessons and questions (content/ only)
  - phrases listed in tools/style/banned.txt
Code fences in Markdown are skipped. A line ending in "lint-ignore" is skipped.
Usage:  powershell -File tools/style/lint.ps1 [path ...]
Exit code 0 when clean, 1 when anything is found.
#>
param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Paths)

$root = Resolve-Path (Join-Path $PSScriptRoot '..\..')
if (-not $Paths) { $Paths = @('content', 'docs', 'data', 'CLAUDE.md', 'MEMORY.md') | ForEach-Object { Join-Path $root $_ } }

# Files that quote the rules themselves and would always trip them.
$exempt = @('docs\style-guide.md')

$banned = Get-Content -Encoding UTF8 (Join-Path $PSScriptRoot 'banned.txt') |
  Where-Object { $_.Trim() -and -not $_.TrimStart().StartsWith('#') }

$emDash = [string][char]0x2014
$enDash = [string][char]0x2013
$ellipsis = [string][char]0x2026

$files = foreach ($p in $Paths) {
  if (Test-Path $p -PathType Leaf) { Get-Item $p }
  elseif (Test-Path $p) { Get-ChildItem $p -Recurse -File -Include *.md, *.yaml, *.yml, *.txt }
}
# data\freshness holds copies of vendor pages (oca freshness), not our writing.
$files = $files | Where-Object { $_.FullName -notlike (Join-Path $root 'data\freshness\*') }

$findings = 0
foreach ($f in $files) {
  $rel = $f.FullName.Substring($root.Path.Length).TrimStart('\', '/')
  if ($exempt -contains $rel) { continue }
  $isContent = $rel -like 'content*'
  $inFence = $false
  $n = 0
  foreach ($line in (Get-Content -Encoding UTF8 $f.FullName)) {
    $n++
    if ($f.Extension -eq '.md' -and $line.TrimStart().StartsWith('```')) { $inFence = -not $inFence; continue }
    if ($inFence -or $line.TrimEnd().EndsWith('lint-ignore')) { continue }
    if ($line.TrimStart().StartsWith('#') -and $f.Extension -ne '.md') { continue }

    $hits = @()
    if ($line.Contains($emDash)) { $hits += 'em dash' }
    if ($line.Contains($enDash)) { $hits += 'en dash' }
    if ($line.Contains($ellipsis)) { $hits += 'ellipsis character' }
    # Spaced hyphen as a dash, ignoring a leading list bullet.
    $body = $line -replace '^\s*([-*+]|\d+\.)\s+', ''
    if ($body -match '\S\s-\s\S') { $hits += 'spaced hyphen used as a dash' }
    if ($isContent -and ($body -match '!(\s|$)') -and ($body -notmatch '^\s*!\[')) { $hits += 'exclamation mark' }
    foreach ($re in $banned) {
      $m = [regex]::Match($line, $re, 'IgnoreCase')
      if ($m.Success) { $hits += "banned phrase '$($m.Value)'" }
    }
    foreach ($h in $hits) {
      $findings++
      "{0}:{1}: {2}: {3}" -f $rel, $n, $h, $line.Trim()
    }
  }
}

if ($findings) { "`n$findings problem(s) found."; exit 1 }
"Style lint clean ($(@($files).Count) files)."
exit 0
