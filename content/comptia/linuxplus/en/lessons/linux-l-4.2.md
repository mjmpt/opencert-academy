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
  - url: https://man7.org/linux/man-pages/man1/bash.1.html#SHELL_BUILTIN_COMMANDS
    title: "GNU Bash syntax-only mode"
    checked: 2026-12-23
    expect:
      - "Read commands but do not execute them"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A scheduled backup check reports success for an empty directory
The nightly backup check is a paste of commands in a wiki page, executed differently by each administrator and with no record of failures. The scripting ticket replaces it with a Bash script that verifies backup files exist, checks their age, logs results with timestamps, and exits with a meaningful status for monitoring. The script must handle filenames with spaces, stop on unexpected errors, and run correctly from cron where the environment is minimal. The reviewer asks for the script, its cron entry, and a test run with one deliberately aged backup file to prove the failure path works.
:::

## Bash conditionals, per-branch exit status and scheduling

### Variables, loops and conditionals

**Script structure**: A Bash script starts with a shebang line naming the interpreter, sets strict options, defines variables and functions, and ends with a clear main flow. Making the file executable with chmod +x is the step forgotten most often in first deployments. Start with shebang and set -euo pipefail.

**Quoting and safe expansion**: Quoting variable expansions prevents word splitting and glob surprises, while arrays handle filename lists that contain spaces. The classic production incident in this lesson family is a variable holding a path with a space being split into two arguments. Quote expansions and prefer arrays.

**Conditionals and tests**: Test expressions with [ ] or [[ ]] check files, strings, and exit codes, driving if and case decisions. Testing -f for a regular file, -d for a directory, and -z for empty strings covers most administration branches. Test types explicitly rather than assuming.

| Practice | Form | Avoids |
|---|---|---|
| Strict mode | set -euo pipefail | Silent failures |
| Quoting | "$file" | Split paths with spaces |
| File loops | find -print0 | Broken filenames |
| Logging | timestamp function | Unattributable failures |

### Quoting, logging and cron

**Loops over files**: for loops over unquoted globs break on spaces and miss empty matches, while find with -print0 and while read -d '' handle real filenames. Process substitution keeps loop variables in the current shell where needed. Use find -print0 for filename loops.

**Functions and logging**: Functions group repeated checks and return meaningful codes, while a log function adds timestamps and levels consistently. Centralised logging decisions made once in the script prevent each check inventing its own format. Log through one function with timestamps.

**Error handling**: set -e stops on errors, set -u stops on unset variables, and trap can clean temporary files on exit. Exit codes communicate success or failure to cron, systemd, and monitoring without parsing log text. Return deliberate exit codes.

## Validate the script against real scratch fixtures

The script checks for at least one recent regular archive. It reports no recent archive as status 1 and a scanner error as status 2.

```bash
#!/bin/bash
set -euo pipefail
backup_dir=${1:-/srv/backups}
log() { printf '%s %s\n' "$(date '+%F %T')" "$*"; }
if ! recent=$(find "$backup_dir" -maxdepth 1 -type f -name '*.tar.gz' -mtime -7 -printf 'yes' -quit); then
    log "backup scan failed"
    exit 2
fi
if [[ -z $recent ]]; then
    log "no recent backup found"
    exit 1
fi
log "recent backup found"
```

The Bash shebang declares the intended interpreter. The log function prefixes each status with a timestamp. The first conditional checks the find exit status, while the second checks whether a recent regular archive was found. The emitted marker is independent of the filename, so spaces or newlines in filenames cannot change the branch. In cron the script runs by absolute path with output redirected to a log file, because the scheduled environment provides no interactive shell conveniences. Test the success, missing freshness and failed scan branches separately. Exam scenarios reward exactly these properties: quoting, strict mode, test operators for file types, deliberate exit codes, and absolute paths in scheduled execution. Options that rely on unquoted globs, ignore exit codes, or assume the interactive working directory are the designed distractors.

### Publish a result that monitoring can distinguish

A successful `find` invocation can produce empty output. A failed invocation can also produce empty output while writing an error to standard error. Preserving both the command status and a separate match marker prevents those cases from collapsing into the same result. The shell's `if !` checks the exit status of the whole assignment, including the command substitution. This is more reliable for this use case than relying on `set -e` to decide behavior in a chained pipeline. The report marker contains literal text rather than a filename. It stays valid regardless of which regular archive satisfied the policy.

### Test syntax, age and scanner failures separately

The Bash manual documents `-n` as a syntax check. The GNU find manual documents how ages are compared in completed 24-hour periods. A policy of at least one regular archive less than seven days old is expressed as `-mtime -7`. This asks whether the truncated completed-day count is less than seven. An old archive only matters if no valid new archive exists. Keeping multiple old archives for retention does not by itself mean the backup failed.

```console
$ bash -n ./backup-check.sh
$ lab_dir=$(mktemp -d)
$ ./backup-check.sh "$lab_dir"
$ touch -d '8 days ago' "$lab_dir/old report.tar.gz"
$ ./backup-check.sh "$lab_dir"
$ touch "$lab_dir/current report.tar.gz"
$ ./backup-check.sh "$lab_dir"
```

The first two runs of the script after syntax validation report missing freshness evidence. The third succeeds because at least one current archive exists. The paths include spaces so the fixture exercises quoting. Capture the status immediately after each run when checking it at a shell prompt. Do not put an expected failure into a script that would exit before collecting the other test results.

Use a separate check run against a nonexistent pathname to exercise the scan error branch. That case needs a different report from a successful scan that found no current file. The distinction prevents a monitoring ticket from incorrectly attributing missing results to the backup producer when its storage mount is unreachable. The script's age criterion is a minimal service health check. It cannot prove the archive can be restored, so keep periodic restore verification as a separate task.

For production scheduling, keep any log directories prepared for the operating identity. Use the script's exact absolute path and pass a reviewed backup directory. Capture standard output and errors in the supported logging location. If uptime monitoring reads only process status, validate that the scheduler or reporting wrapper surfaces the nonzero codes to the system responsible for alerting.

```oca-lab
{
  "id": "linuxplus-4-2-backup-job",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Check the backup script syntax and run a missing-archive case",
  "prompt": "Terminal simulation of an empty scratch backup directory. Neither command changes files.",
  "promptText": "[learner@backup-job ~]$",
  "hostTitle": "learner@backup-job:~",
  "envBadge": "Simulation",
  "welcome": "Terminal simulation of an empty scratch backup directory. Neither command changes files.",
  "commands": {
    "bash -n ./backup-check.sh": "",
    "bash ./backup-check.sh /srv/lab-backups": "2026-12-23 09:00:00 no recent backup found"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Check the backup script syntax before executing it.",
      "hint": "Use bash -n ./backup-check.sh.",
      "accept": [
        "^bash\\s+\\-n\\s+\\./backup\\-check\\.sh$"
      ]
    },
    {
      "id": "check-2",
      "prompt": "Run the fixture with no recent archive.",
      "hint": "Invoke Bash with the script and the simulated input directory.",
      "accept": [
        "^bash\\s+\\./backup\\-check\\.sh\\s+/srv/lab\\-backups$"
      ]
    }
  ]
}
```

## Missing files and hidden command failures

- **Unquoted variables and globs.** Paths with spaces split and empty globs pass literal patterns.
- **No shebang or no executable bit.** Cron and other users fail to run the script correctly.
- **Ignoring exit codes.** Monitoring cannot alert on a script that always exits zero.
- **Relative paths in cron jobs.** Scheduled working directories are not your shell directory.
- **Testing only the success path.** Failure branches need deliberate test cases too.

:::exam-lens Choose the exit status for each result
Treat an empty or stale backup inventory differently from a scanner failure. Test condition branches, quote expansions, and check the scheduler exposes the right exit status.
:::

## Prove monitoring sees the failure branches

- Script structure: Start with shebang and set -euo pipefail.
- Quoting and safe expansion: Quote expansions and prefer arrays.
- Conditionals and tests: Test types explicitly rather than assuming.
- Loops over files: Use find -print0 for filename loops.
- Functions and logging: Log through one function with timestamps.
