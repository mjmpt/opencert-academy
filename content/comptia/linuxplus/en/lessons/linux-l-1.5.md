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
  - url: https://man7.org/linux/man-pages/man1/bash.1.html#REDIRECTION
    title: "GNU Bash descriptor redirection rules"
    checked: 2026-12-23
    expect:
      - "The order of redirections is significant"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A report filename breaks a scheduled copy
An administrator inherits a nightly job that copies logs with a hand written command containing unquoted variables and a relative path. The job worked for months, then silently copied nothing after a filename gained a space, and a second job overwrote a good backup when a download failed midway. The team lead asks for a lesson style explanation of shell operations that would prevent both failures: quoting, exit codes, redirection order, tests, and the difference between interactive convenience and script safety. The immediate ticket is to repair the copy command and prove it handles spaces and failures without manual retyping.
:::

## Quoting, shell expansion and redirection

### Shell expansion and quoting

**Pipes and redirection**: A pipe sends standard output of one command into standard input of the next, while redirection operators write or read from files using >, >>, <, and 2>. Redirection order matters, and 2>&1 joins error output to the same destination as standard output. State which stream each part of a pipeline carries.

**Quoting and word splitting**: Double quotes preserve spaces inside a single word while still expanding variables, single quotes suppress expansion entirely, and unquoted variables split on whitespace. The failed copy job split one filename with a space into two arguments because the variable was unquoted. Quote every variable expansion in scripts.

**Globbing**: The shell expands patterns such as *.log into matching filenames before the command runs, and an unmatched pattern is normally passed through literally. Counting or acting on files should therefore rely on tools such as find when names may contain spaces or newlines. Prefer find with -print0 for scripted file handling.

| Mechanism | Example | Failure it prevents |
|---|---|---|
| Double quotes | cp "$src" "$dst" | Splitting paths with spaces |
| Pipefail | set -o pipefail | Masked failure inside a pipeline |
| && chain | make && make install | Running after a failed step |
| Command substitution | stamp=$(date +%F) | Hard coded dates in names |

### Pipelines and output streams

**Variables and expansion**: Variables store values such as paths and options, and forms such as ${name} delimit the name clearly when text follows immediately. Command substitution runs a command and captures its output, which is powerful and equally capable of hiding a failure if the inner command fails. Brace variable names in scripts and update them deliberately.

**Exit codes and tests**: Every command returns an exit code, zero for success and non zero for failure, and test constructs such as [ ] and [[ ]] evaluate conditions for scripting decisions. Chaining with && runs the next command only after success, while ; runs regardless of the result. Check $? immediately or chain with &&.

**Shell options and history**: Interactive shells offer history expansion, completion, and aliases, while scripts should avoid relying on aliases and should set explicit options such as set -euo pipefail where appropriate. The same command can therefore behave differently in an interactive shell and in a unit or cron environment. Write scripts for a clean non interactive shell.

## Copy and check each report run

The repaired copy command quotes both expansions, uses an explicit end of options marker, and generates the destination name inside the script rather than by hand.

```bash
set -euo pipefail
src="$HOME/report final.log"
run_dir=$(mktemp -d "/srv/backups/report-$(date +%F)-XXXXXX")
dst="$run_dir/report.log"
cp -- "$src" "$dst"
ls -l -- "$dst"
```

set -euo pipefail enables several Bash error checks, including unset variable and earlier pipeline failure handling, which directly addresses the silent failure in the inherited job. Quoting "$src" keeps a filename containing a space as one argument to cp, and the double dash prevents a name beginning with a dash from being parsed as an option. The destination uses command substitution to stamp the current date, so a rerun creates an isolated directory even on the same date. The ls verification line confirms the destination exists and displays its size and timestamp. In the ticket explanation, contrast this with the original unquoted version: the shell split the source into two words, cp tried to copy two missing files, and because errors were ignored the backup step appeared to succeed. That contrast is the teaching point for the exam, where options often test whether you notice quoting, exit status handling, and redirection order rather than whether you recognise the base command.

### Preserve both the status stream and the destination

The Bash manual processes redirections from left to right. In the first command below, descriptor 1 is opened on the run log before descriptor 2 is duplicated from descriptor 1. In the second, descriptor 2 copies the original standard output first, so later sending descriptor 1 to the file leaves the error stream on the terminal. The test only uses one temporary run directory and short example messages.

```bash
printf 'readable report
' >"$run_dir/check.log"
ls -- "$src" "$run_dir/missing-report.log" >>"$run_dir/check.log" 2>&1
```

Here the second command has a deliberately invalid second path. The file receives both the valid listing and the error message, while the exit code still reflects the failed pathname. A log message alone may be easy to overlook on a successful-looking line, so the caller should check the command's status before publishing a result. Put the operation inside an explicit `if` when the error branch must send a different summary or preserve evidence.

Do not depend on `set -e` to cover every exception. Bash exempts commands used in conditions and certain list or pipeline positions. Use `pipefail` when a pipeline's earlier failure must affect its status, but still choose the exit codes that mean success for each tool. For `grep`, no matching lines returns 1 and can mean an empty result rather than an execution failure. In a report job, distinguish that case from an unreadable input instead of treating both outcomes as a successful copy.

The filename test for the repaired job includes spaces and a leading dash. Keep the names as data in quoted expansions and place `--` before path arguments. The dated temporary directory identifies the run and its isolated files without relying on a rerun happening on a different day.

```oca-lab
{
  "id": "linuxplus-1-5-report-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Find the error while preserving the original log",
  "prompt": "Read-only terminal simulation of a previously captured run log.",
  "promptText": "[learner@report-check ~]$",
  "hostTitle": "learner@report-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of a previously captured run log.",
  "files": {
    "/home/learner/check.log": "readable report\nls: cannot access '/tmp/report-run/missing-report.log': No such file or directory\n"
  },
  "commands": {},
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Show the line number of the missing-file message.",
      "hint": "Use grep -n with missing and the log pathname.",
      "accept": [
        "^grep\\s+\\-n\\s+missing\\s+/home/learner/check\\.log$"
      ]
    }
  ]
}
```

## Word splitting and overwritten evidence

- **Leaving variable expansions unquoted.** Word splitting breaks paths with spaces and can turn one argument into several.
- **Ignoring exit codes in scripts.** A failed download or copy must stop the job instead of feeding bad input onward.
- **Writing 2>&1 before > file.** Order decides where errors go, and the wrong order sends errors to the terminal instead of the file.
- **Relying on interactive aliases.** Units and cron jobs run a clean shell where personal aliases do not exist.
- **Using relative paths in scheduled jobs.** The working directory of a unit or cron job is not your interactive directory.

:::exam-lens Read shell redirections in order
Apply quoting before passing shell expansions as path arguments. Explain how changing the order of descriptor 1 and descriptor 2 redirections changes which output lands in the log.
:::

## Prove what the report job wrote

- Pipes and redirection: State which stream each part of a pipeline carries.
- Quoting and word splitting: Quote every variable expansion in scripts.
- Globbing: Prefer find with -print0 for scripted file handling.
- Variables and expansion: Brace variable names in scripts and update them deliberately.
- Exit codes and tests: Check $? immediately or chain with &&.
