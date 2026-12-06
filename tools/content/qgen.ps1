# Builds English question files for a course from a compact spec, to cut repetition.
# Spec format (one question per block, blocks separated by a line "==="):
#   id|objective|type|difficulty|answer(s comma)
#   S: scenario
#   Q: question
#   a: option text || why wrong (or "" for correct)
#   ...
#   C: correct explanation
#   R: url || title || expect1;expect2
#   A: other accepted spelling;another   (type "fill" only, optional)
#   F: fold                              (type "fill" only, optional: ignore letter case)
# Type "fill": the learner types the answer; the options are the autocomplete
# list (exact code, command or name text, kept in English in translations).
param([Parameter(Mandatory)][string]$Spec, [Parameter(Mandatory)][string]$Exam, [Parameter(Mandatory)][string]$Version, [Parameter(Mandatory)][string]$Dir, [string]$Checked = "2026-11-22", [string]$Lang = "en")
$enc = New-Object System.Text.UTF8Encoding($false)
$raw = [IO.File]::ReadAllText($Spec, $enc) -replace "`r", ""
function Q([string]$s) { '"' + ($s -replace '\\', '\\' -replace '"', '\"') + '"' }
$n = 0
foreach ($block in ($raw -split "`n===`n")) {
  $lines = $block -split "`n" | Where-Object { $_.Trim() -ne "" }
  if ($lines.Count -eq 0) { continue }
  $h = $lines[0].Split("|")
  $id = $h[0].Trim()
  if ($Lang -eq "en") { $obj = $h[1].Trim(); $type = $h[2].Trim(); $diff = $h[3].Trim(); $ans = $h[4].Split(",") | % { $_.Trim() } }
  $opts = @(); $wrong = [ordered]@{}; $src = @(); $S = ""; $Qn = ""; $C = ""; $acc = @(); $fold = $false
  foreach ($l in $lines[1..($lines.Count-1)]) {
    if ($l -cmatch '^S: (.*)$') { $S = $Matches[1] }
    elseif ($l -cmatch '^A: (.*)$') { $acc = $Matches[1].Split(";") | % { $_.Trim() } | ? { $_ -ne "" } }
    elseif ($l -cmatch '^F: fold\s*$') { $fold = $true }
    elseif ($l -cmatch '^Q: (.*)$') { $Qn = $Matches[1] }
    elseif ($l -cmatch '^C: (.*)$') { $C = $Matches[1] }
    elseif ($l -cmatch '^R: (.*)$') { $src += ,($Matches[1] -split '\s*\|\|\s*') }
    elseif ($l -cmatch '^([a-f]): (.*)$') { $k = $Matches[1]; $p = $Matches[2] -split '\s*\|\|\s*', 2; $opts += ,@($k, $p[0]); if ($p.Count -gt 1 -and $p[1].Trim() -ne "") { $wrong[$k] = $p[1] } }
  }
  $o = New-Object System.Collections.Generic.List[string]
  if ($Lang -ne "en") {
    $o.Add("id: $id"); $o.Add("exam: $Exam"); $o.Add("lang: $Lang"); $o.Add("scenario: $(Q $S)"); $o.Add("question: $(Q $Qn)"); $o.Add("options:")
    foreach ($x in $opts) { $o.Add("  - { id: $($x[0]), text: $(Q $x[1]) }") }
    $o.Add("explanation:"); $o.Add("  correct: $(Q $C)"); $o.Add("  wrong:")
    foreach ($k in $wrong.Keys) { $o.Add("    ${k}: $(Q $wrong[$k])") }
    New-Item -ItemType Directory -Force $Dir | Out-Null
    [IO.File]::WriteAllText((Join-Path $Dir "$id.yaml"), (($o -join "`n") + "`n"), $enc); $n++; continue
  }
  $o.Add("id: $id");$o.Add("exam: $Exam"); $o.Add("exam_version: $(Q $Version)"); $o.Add("objective_ids: [$obj]"); $o.Add("type: $type"); $o.Add("difficulty_target: $diff"); $o.Add("origin: ai-draft"); $o.Add("lang: en")
  $o.Add("scenario: $(Q $S)"); $o.Add("question: $(Q $Qn)"); $o.Add("options:")
  foreach ($x in $opts) { $o.Add("  - { id: $($x[0]), text: $(Q $x[1]) }") }
  $o.Add("answer: [$($ans -join ', ')]")
  if ($acc.Count -gt 0) { $o.Add("accept: [" + (($acc | % { Q $_ }) -join ", ") + "]") }
  if ($fold) { $o.Add("fold_case: true") }
  $o.Add("explanation:"); $o.Add("  correct: $(Q $C)"); $o.Add("  wrong:")
  foreach ($k in $wrong.Keys) { $o.Add("    ${k}: $(Q $wrong[$k])") }
  $o.Add("sources:")
  foreach ($r in $src) { $o.Add("  - url: $($r[0])"); $o.Add("    title: $(Q $r[1])"); $o.Add("    checked: $Checked"); if ($r.Count -gt 2 -and $r[2].Trim() -ne "") { $e = ($r[2].Split(";") | % { Q $_.Trim() }) -join ", "; $o.Add("    expect: [$e]") } }
  $o.Add("review:"); $o.Add('  expert: { by: "", date: "" }'); $o.Add('  second: { by: "", date: "" }'); $o.Add("status: draft")
  New-Item -ItemType Directory -Force $Dir | Out-Null
  [IO.File]::WriteAllText((Join-Path $Dir "$id.yaml"), (($o -join "`n") + "`n"), $enc); $n++
}
"wrote $n questions"
