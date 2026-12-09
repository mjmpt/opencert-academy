---
id: linux-l-1.5
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.5]
lang: en
title: "Common shell operations for administrators"
summary: "Use pipes, redirection, globbing, variables, and exit codes safely in daily shell work and simple administration scripts."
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
  - url: https://man7.org/linux/man-pages/man1/grep.1.html
    title: "grep manual page (man7.org)"
    checked: 2026-12-09
    expect: ["searches for patterns", "input"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An administrator inherits a nightly job that copies logs with a hand written command containing unquoted variables and a relative path. The job worked for months, then silently copied nothing after a filename gained a space, and a second job overwrote a good backup when a download failed midway. The team lead asks for a lesson style explanation of shell operations that would prevent both failures: quoting, exit codes, redirection order, tests, and the difference between interactive convenience and script safety. The immediate ticket is to repair the copy command and prove it handles spaces and failures without manual retyping.

## What you need to know

### Core ideas for this ticket


**Pipes and redirection**: A pipe sends standard output of one command into standard input of the next, while redirection operators write or read from files using >, >>, <, and 2>. Redirection order matters, and 2>&1 joins error output to the same destination as standard output. State which stream each part of a pipeline carries.

**Quoting and word splitting**: Double quotes preserve spaces inside a single word while still expanding variables, single quotes suppress expansion entirely, and unquoted variables split on whitespace. The failed copy job split one filename with a space into two arguments because the variable was unquoted. Quote every variable expansion in scripts.

**Globbing**: The shell expands patterns such as *.log into matching filenames before the command runs, and an unmatched pattern is normally passed through literally. Counting or acting on files should therefore rely on tools such as find when names may contain spaces or newlines. Prefer find with -print0 for scripted file handling.

| Mechanism | Example | Failure it prevents |
|---|---|---|
| Double quotes | cp "$src" "$dst" | Splitting paths with spaces |
| Pipefail | set -o pipefail | Masked failure inside a pipeline |
| && chain | make && make install | Running after a failed step |
| Command substitution | stamp=$(date +%F) | Hard coded dates in names |

### How the pieces fit together

**Variables and expansion**: Variables store values such as paths and options, and forms such as ${name} delimit the name clearly when text follows immediately. Command substitution runs a command and captures its output, which is powerful and equally capable of hiding a failure if the inner command fails. Brace variable names in scripts and update them deliberately.

**Exit codes and tests**: Every command returns an exit code, zero for success and non zero for failure, and test constructs such as [ ] and [[ ]] evaluate conditions for scripting decisions. Chaining with && runs the next command only after success, while ; runs regardless of the result. Check $? immediately or chain with &&.

**Shell options and history**: Interactive shells offer history expansion, completion, and aliases, while scripts should avoid relying on aliases and should set explicit options such as set -euo pipefail where appropriate. The same command can therefore behave differently in an interactive shell and in a unit or cron environment. Write scripts for a clean non interactive shell.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The repaired copy command quotes both expansions, uses an explicit end of options marker, and generates the destination name inside the script rather than by hand.

```bash
set -euo pipefail
src="$HOME/report final.log"
dst="/srv/backups/report-$(date +%F).log"
cp -- "$src" "$dst"
ls -l -- "$dst"
```

set -euo pipefail makes the script stop on errors, on unset variables, and on failures hidden inside pipelines, which directly addresses the silent failure in the inherited job. Quoting "$src" keeps a filename containing a space as one argument to cp, and the double dash prevents a name beginning with a dash from being parsed as an option. The destination uses command substitution to stamp the current date, so a rerun creates an inspectable name instead of overwriting the same fixed file. The ls verification line proves the copy exists with the expected size and timestamp. In the ticket explanation, contrast this with the original unquoted version: the shell split the source into two words, cp tried to copy two missing files, and because errors were ignored the backup step appeared to succeed. That contrast is the teaching point for the exam, where options often test whether you notice quoting, exit status handling, and redirection order rather than whether you recognise the base command.

## Common pitfalls

- **Leaving variable expansions unquoted.** Word splitting breaks paths with spaces and can turn one argument into several.
- **Ignoring exit codes in scripts.** A failed download or copy must stop the job instead of feeding bad input onward.
- **Writing 2>&1 before > file.** Order decides where errors go, and the wrong order sends errors to the terminal instead of the file.
- **Relying on interactive aliases.** Units and cron jobs run a clean shell where personal aliases do not exist.
- **Using relative paths in scheduled jobs.** The working directory of a unit or cron job is not your interactive directory.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For common shell operations for administrators, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Pipes and redirection: State which stream each part of a pipeline carries.
- Quoting and word splitting: Quote every variable expansion in scripts.
- Globbing: Prefer find with -print0 for scripted file handling.
- Variables and expansion: Brace variable names in scripts and update them deliberately.
- Exit codes and tests: Check $? immediately or chain with &&.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
