param([Parameter(Mandatory)][string]$Bundle, [string]$Root = (Join-Path $PSScriptRoot "..\..\content"))
# Splits a bundle file into content files. A line "@@@ relative/path" starts a file.
$enc = New-Object System.Text.UTF8Encoding($false)
$lines = [System.IO.File]::ReadAllLines($Bundle, $enc)
$path = $null; $buf = New-Object System.Collections.Generic.List[string]; $n = 0
function Save-Part { param($p, $b)
  if ($null -eq $p) { return }
  while ($b.Count -gt 0 -and $b[$b.Count-1].Trim() -eq "") { $b.RemoveAt($b.Count-1) }
  $full = Join-Path $Root $p
  New-Item -ItemType Directory -Force (Split-Path $full) | Out-Null
  [System.IO.File]::WriteAllText($full, (($b -join "`n") + "`n"), $enc)
}
foreach ($l in $lines) {
  if ($l.StartsWith("@@@ ")) { Save-Part $path $buf; $path = $l.Substring(4).Trim(); $buf = New-Object System.Collections.Generic.List[string]; $n++ }
  else { $buf.Add($l) }
}
Save-Part $path $buf
"wrote $n files"
