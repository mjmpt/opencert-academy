---
id: rhcsa-l-1.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.1]
lang: en
title: "Shell redirection, pipes, and grep with regular expressions"
summary: "Use the shell prompt with correct syntax, redirection, pipes, and grep patterns to inspect files and command output."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/grep.1.html
    title: "grep manual page (man7.org)"
    checked: 2026-12-11
    expect: ["searches for patterns", "input"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 02:00 Production Outage Brief
A nightly cron job exits with a non-zero status and leaves no summary email. You log into the Linux server over SSH with no GUI and must reconstruct what failed from `/var/log/nightly.log`: separate normal output from errors, chain read-only filters to count failures, and extract matching lines cleanly without modifying the original log file.
:::

## How standard streams and redirection order work

Every Linux process starts with three standard file descriptors: **stdin (`0`)** for input, **stdout (`1`)** for normal output, and **stderr (`2`)** for diagnostics and errors. Bash redirection operators rewire those descriptors before the command executes.

- `>` points stdout to a file and **truncates** any existing contents first.
- `>>` points stdout to a file and **appends** to the end without wiping prior lines.
- `2>` sends stderr to a separate error file.
- `>out.log 2>&1` redirects stdout to `out.log` first, then duplicates fd 2 to wherever fd 1 currently points (also `out.log`).

Order is evaluated left to right by the shell. Writing `command 2>&1 >out.log` duplicates stderr onto the original terminal stdout *before* stdout moves to `out.log`, which sends errors to the terminal instead of the file.

```oca-walkthrough
{
  "id": "rhcsa-l-1-1-streams",
  "mode": "flow",
  "platform": "Bash Shell (Red Hat Enterprise Linux)",
  "title": "How Bash wires file descriptors in a redirected pipeline",
  "caption": "Step-by-step data flow from file input through grep, stdout/stderr separation, and downstream pipe filters.",
  "trademark": "Illustrative shell flow schematic. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "nodes": [
    { "id": "log", "role": "Input file", "label": "/var/log/nightly.log" },
    { "id": "grep", "role": "Filter stage", "label": "grep -n -i \"error\"" },
    { "id": "pipe", "role": "Pipe |", "label": "stdout (fd 1) -> stdin (fd 0)" },
    { "id": "head", "role": "Sink stage", "label": "head -n 20 > /tmp/out.txt" }
  ],
  "edges": [
    { "from": "log", "to": "grep", "label": "read lines" },
    { "from": "grep", "to": "pipe", "label": "fd 1 only" },
    { "from": "pipe", "to": "head", "label": "filtered stream" }
  ],
  "steps": [
    {
      "label": "1. Read log input without modifying it",
      "note": "grep opens /var/log/nightly.log read-only and scans line by line.",
      "activeNodes": ["log", "grep"],
      "activeEdge": "log->grep",
      "states": { "log": "read-only", "grep": "scanning" },
      "badge": "fd 0/file -> grep pattern engine"
    },
    {
      "label": "2. Pipe carries stdout (fd 1) only",
      "note": "Matched lines travel through the pipe. Errors on stderr (fd 2) bypass the pipe unless redirected with 2>&1.",
      "activeNodes": ["grep", "pipe"],
      "activeEdge": "grep->pipe",
      "states": { "grep": "matches on fd 1", "pipe": "streaming" },
      "badge": "fd 1 -> pipe | fd 2 stays on terminal unless redirected"
    },
    {
      "label": "3. Truncate or append destination file",
      "note": "head takes the first 20 lines and > writes them to /tmp/out.txt (creating or truncating /tmp/out.txt before execution).",
      "activeNodes": ["pipe", "head"],
      "activeEdge": "pipe->head",
      "states": { "head": "writing 20 lines" },
      "badge": "End state: /tmp/out.txt holds evidence; original log untouched"
    }
  ]
}
```

## Composing verifiable pipelines and precise `grep` patterns

A pipe (`|`) connects the stdout of the left command to the stdin of the right command so small utilities (`grep`, `sort`, `uniq`, `head`, `tail`, `wc`) compose without temporary files. By default, a pipeline returns the exit status of its **last** command. If an earlier filter fails or matches zero lines, the final stage can still exit `0` unless `set -o pipefail` is active. Checking intermediate counts with `wc -l` catches empty stages immediately.

### Anchors, classes, and quoting

`grep` searches line by line. Use `-F` for fixed literal strings, `-i` for case-insensitive matching, `-v` to invert matches, `-n` for line numbers, `-c` for match counts, and `-E` for extended regular expressions:

- `^` and `$` anchor matches to the start or end of a line.
- Character classes such as `[0-9]+` or `[A-Z][a-z]+` match structured timestamps and codes.
- **Single quotes (`'...'`)** protect regex metacharacters from Bash expansion. **Double quotes (`"..."`)** preserve spaces while still expanding `$VAR` and command substitutions. Unquoted globs (`*`, `?`, `[...]`) expand against filenames in the current directory before `grep` ever sees them.

:::predict Predict before running: what does `run_job 2>&1 > /tmp/job.log` write to `/tmp/job.log`?
Only stdout goes to `/tmp/job.log`. Because Bash processes redirections left to right, `2>&1` copies fd 1 while fd 1 still points to your terminal, and only then redirects fd 1 to `/tmp/job.log`. To send both streams to the file, write `run_job > /tmp/job.log 2>&1`.
:::

## Hands-on terminal lab: investigate `/var/log/nightly.log`

Type real shell commands directly in the browser terminal below (nothing is installed on your machine). Use `ls` or `cat /var/log/nightly.log` to inspect the sample log, then complete all three diagnostic tasks.

```oca-lab
{
  "id": "rhcsa-l-1-1-term",
  "type": "terminal",
  "title": "Linux shell redirection, grep, and pipeline practice",
  "prompt": "Complete all three read-only log analysis and redirection tasks using standard Bash and grep syntax.",
  "trademark": "Browser-based shell practice simulator. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "promptText": "admin@rhel10:~$",
  "cwd": "/home/admin",
  "files": {
    "/var/log/nightly.log": "Dec 23 02:00:01 rhel10 nightly: START backup job\nDec 23 02:00:04 rhel10 nightly: INFO mounting /mnt/backup\nDec 23 02:00:07 rhel10 nightly: ERROR mount failed: permission denied\nDec 23 02:00:07 rhel10 nightly: FAILED stage=mount code=32\nDec 23 02:00:08 rhel10 nightly: ERROR skipping archive due to mount failure\nDec 23 02:00:08 rhel10 nightly: FAILED stage=archive code=1"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Search /var/log/nightly.log case-insensitively for 'error' and include line numbers (-n -i).",
      "hint": "Try: grep -n -i 'error' /var/log/nightly.log",
      "accept": [
        "^grep\\s+.*(-ni|-in|-n\\s+-i|-i\\s+-n).*['\"]?error['\"]?\\s+/var/log/nightly\\.log$"
      ],
      "output": "3:Dec 23 02:00:07 rhel10 nightly: ERROR mount failed: permission denied\n5:Dec 23 02:00:08 rhel10 nightly: ERROR skipping archive due to mount failure",
      "success": "Found both ERROR lines with exact line numbers without modifying the log.",
      "diagnostics": [
        { "match": "^grep\\s+.*error.*/var/log/nightly\\.log$", "why": "Include both -i (case-insensitive, since the log has uppercase ERROR) and -n (show line numbers)." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Count how many lines contain FAILED in /var/log/nightly.log (using grep -c or piping to wc -l).",
      "hint": "Try: grep -c 'FAILED' /var/log/nightly.log  OR  grep 'FAILED' /var/log/nightly.log | wc -l",
      "accept": [
        "^grep\\s+.*-c.*['\"]?FAILED['\"]?\\s+/var/log/nightly\\.log$",
        "^grep\\s+.*['\"]?FAILED['\"]?\\s+/var/log/nightly\\.log\\s*\\|\\s*wc\\s+-l$"
      ],
      "output": "2",
      "success": "Confirmed exactly 2 FAILED stages in the nightly run.",
      "diagnostics": [
        { "match": "^grep\\s+.*failed.*/var/log/nightly\\.log", "why": "Remember grep is case-sensitive by default: match uppercase FAILED or add -i." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Run /usr/local/bin/nightly-job and redirect BOTH stdout and stderr into /tmp/job.log in the correct order.",
      "hint": "Try: /usr/local/bin/nightly-job > /tmp/job.log 2>&1",
      "accept": [
        "^/usr/local/bin/nightly-job\\s+(1?>|&>)\\s*/tmp/job\\.log(\\s+2>&1)?$"
      ],
      "output": "(stdout and stderr captured cleanly in /tmp/job.log)",
      "success": "Correct left-to-right stream wiring: stdout points to /tmp/job.log first, then stderr duplicates stdout.",
      "diagnostics": [
        { "match": "2>&1\\s*>\\s*/tmp/job\\.log", "why": "Redirection order is reversed! '2>&1 > /tmp/job.log' sends stderr to the terminal before stdout moves to /tmp/job.log. Put '> /tmp/job.log' BEFORE '2>&1'." },
        { "match": "^/usr/local/bin/nightly-job\\s*>\\s*/tmp/job\\.log$", "why": "That redirects stdout only; stderr is still lost to the terminal. Append '2>&1' after '> /tmp/job.log'." }
      ]
    }
  ]
}
```

## Reference command sequence and stream table

During a live incident or performance exam, combine `grep` with `journalctl` and `systemctl` so two independent views confirm the same failure:

```bash
grep -n -i 'error' /var/log/nightly.log | head -20
grep -c 'FAILED' /var/log/nightly.log
tail -n 100 /var/log/nightly.log | grep -E '^[A-Z][a-z]+ [0-9]+' > /tmp/daylines.txt
systemctl status nightly-report --no-pager | head -30
journalctl -u nightly-report -n 50 --no-pager
```

| Operator | Stream behavior | Typical admin use |
|---|---|---|
| `>` | Redirects stdout to file, truncating existing content | Write a fresh report file |
| `>>` | Appends stdout to file | Grow an ongoing audit log |
| `2>` | Redirects stderr only | Isolate warnings and errors |
| `>file 2>&1` | Sends both stdout and stderr to `file` | Capture full cron job output |
| `\|` | Connects left stdout to right stdin | Chain filter utilities |

:::warning Shell mistakes that silently lose evidence
- **Redirecting stdout only**: running `job > /tmp/out.log` leaves stderr on the terminal or drops it in cron.
- **Reversing `2>&1` order**: `job 2>&1 > /tmp/out.log` sends errors to the old stdout, not the file.
- **Forgetting single quotes around regex patterns**: Bash expands unquoted brackets or asterisks against filenames before `grep` runs.
- **Truncating an input file you are reading**: `>` empties the target before the command starts, destroying evidence if input and output share the same path.
- **Trusting a `0` pipeline exit code**: without `set -o pipefail`, a middle failure is masked when `head` or `wc` succeeds.
:::

:::exam-lens RHCSA EX200 objective rhc-1.1 checklist
- Redirect stdin, stdout, and stderr accurately, including combined redirection (`>file 2>&1`) in proper order.
- Chain text utilities (`grep`, `head`, `tail`, `wc`, `sort`) with pipes and inspect intermediate outputs.
- Build anchored extended regular expressions (`grep -E`) and quote patterns safely against shell expansion.
- Keep diagnostic checks read-only until the root cause is verified.
:::
