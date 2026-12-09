---
id: linux-l-4.2
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-4.2]
lang: en
title: "Shell scripting for administration tasks"
summary: "Write safe Bash scripts with quoting, functions, conditionals, loops, error handling, and logging for admin automation."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/find.1.html
    title: "find manual page (man7.org)"
    checked: 2026-12-09
    expect: ["search for files", "expression"]
  - url: https://man7.org/linux/man-pages/man1/crontab.1.html
    title: "crontab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crontab", "install"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The nightly backup check is a paste of commands in a wiki page, executed differently by each administrator and with no record of failures. The scripting ticket replaces it with a Bash script that verifies backup files exist, checks their age, logs results with timestamps, and exits with a meaningful status for monitoring. The script must handle filenames with spaces, stop on unexpected errors, and run correctly from cron where the environment is minimal. The reviewer asks for the script, its cron entry, and a test run with one deliberately aged backup file to prove the failure path works.

## What you need to know

### Core ideas for this ticket


**Script structure**: A Bash script starts with a shebang line naming the interpreter, sets strict options, defines variables and functions, and ends with a clear main flow. Making the file executable with chmod +x is the step forgotten most often in first deployments. Start with shebang and set -euo pipefail.

**Quoting and safe expansion**: Quoting variable expansions prevents word splitting and glob surprises, while arrays handle filename lists that contain spaces. The classic production incident in this lesson family is a variable holding a path with a space being split into two arguments. Quote expansions and prefer arrays.

**Conditionals and tests**: Test expressions with [ ] or [[ ]] check files, strings, and exit codes, driving if and case decisions. Testing -f for a regular file, -d for a directory, and -z for empty strings covers most administration branches. Test types explicitly rather than assuming.

| Practice | Form | Avoids |
|---|---|---|
| Strict mode | set -euo pipefail | Silent failures |
| Quoting | "$file" | Split paths with spaces |
| File loops | find -print0 | Broken filenames |
| Logging | timestamp function | Unattributable failures |

### How the pieces fit together

**Loops over files**: for loops over unquoted globs break on spaces and miss empty matches, while find with -print0 and while read -d '' handle real filenames. Process substitution keeps loop variables in the current shell where needed. Use find -print0 for filename loops.

**Functions and logging**: Functions group repeated checks and return meaningful codes, while a log function adds timestamps and levels consistently. Centralised logging decisions made once in the script prevent each check inventing its own format. Log through one function with timestamps.

**Error handling**: set -e stops on errors, set -u stops on unset variables, and trap can clean temporary files on exit. Exit codes communicate success or failure to cron, systemd, and monitoring without parsing log text. Return deliberate exit codes.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The script checks for backup archives older than seven days, logs either outcome with a timestamp, and exits with status one when a stale archive is found so monitoring can alert.

```bash
#!/bin/bash
set -euo pipefail
BACKUP_DIR="/srv/backups"
log() { printf '%s %s\n' "$(date '+%F %T')" "$*"; }
find "$BACKUP_DIR" -maxdepth 1 -name '*.tar.gz' -mtime +7 -print -quit | grep -q . && { log "stale backup found"; exit 1; }
log "backups fresh"
```

The shebang selects Bash explicitly, and set -euo pipefail stops the script on errors, unset variables, and pipeline failures instead of continuing with missing backups. The log function prefixes every message with a timestamp in one consistent format, so cron mail and log files stay parseable. find with -mtime +7 locates archives older than seven whole days and -quit stops at the first match, which is all the check requires. Piping into grep -q converts presence into an exit status that the && branch handles, logging the failure and returning exit code one. In cron the script runs by absolute path with output redirected to a log file, because the scheduled environment provides no interactive shell conveniences. Testing with a deliberately stale dummy archive proves the failure branch, and removing it proves the success branch, both recorded in the ticket. Exam scenarios reward exactly these properties: quoting, strict mode, test operators for file types, deliberate exit codes, and absolute paths in scheduled execution. Options that rely on unquoted globs, ignore exit codes, or assume the interactive working directory are the designed distractors.

## Common pitfalls

- **Unquoted variables and globs.** Paths with spaces split and empty globs pass literal patterns.
- **No shebang or no executable bit.** Cron and other users fail to run the script correctly.
- **Ignoring exit codes.** Monitoring cannot alert on a script that always exits zero.
- **Relative paths in cron jobs.** Scheduled working directories are not your shell directory.
- **Testing only the success path.** Failure branches need deliberate test cases too.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For shell scripting for administration tasks, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Script structure: Start with shebang and set -euo pipefail.
- Quoting and safe expansion: Quote expansions and prefer arrays.
- Conditionals and tests: Test types explicitly rather than assuming.
- Loops over files: Use find -print0 for filename loops.
- Functions and logging: Log through one function with timestamps.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
