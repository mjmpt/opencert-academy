---
id: rhcsa-l-2.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-2.3]
lang: en
title: "Simple shell scripts: conditionals, loops, and inputs"
summary: "Write simple administrative shell scripts using conditionals, loops, positional inputs, and captured command output."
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

:::brief Automation Ticket: Morning Fleet Check Script
Operations currently runs manual `ping` and `df` checks across ten RHEL hosts every morning. You are asked to replace that routine with `/usr/local/bin/morning-check.sh`: an executable Bash script that accepts an optional disk-threshold percentage as `$1` (defaulting to `85`), loops through every host without aborting when one host is unreachable, tests exit codes and numeric thresholds cleanly, and prints one predictable report line per host even when invoked from `cron` or a systemd timer.
:::

## Script foundations: shebang, permissions, and safe quoting

An EX200 grading script tests your shell script from an arbitrary working directory with a minimal `PATH`. Build four habits into every script from line 1:

1. **Explicit shebang**: start line 1 with `#!/bin/bash` so the kernel invokes Bash regardless of the caller's login shell.
2. **Executable mode**: set `chmod 0755 /usr/local/bin/morning-check.sh` (or `0750` for ops-only scripts) and verify with `ls -l`.
3. **Quote variable expansions (`"$VAR"`)**: unquoted variables split on whitespace and expand glob wildcards (`*`, `?`), breaking on filenames with spaces or empty strings.
4. **Separate stdout from stderr**: send report lines to stdout (`echo`) and usage/error messages to stderr (`echo "Usage: $0 [threshold]" >&2`) followed by a non-zero exit code (`exit 2`).

## Conditionals, test operators, and exit statuses

Every Linux command finishes with an integer **exit status** stored in `$?`: `0` indicates success (true in Bash `if` statements) and `1` through `255` indicates failure (false). You can branch directly on a command's exit status (`if systemctl is-active --quiet sshd; then ... fi`) or evaluate conditions with `[ ... ]` (`test`) / `[[ ... ]]`:

| Category | Operator | Meaning |
|---|---|---|
| **Numeric** | `-eq`, `-ne`, `-gt`, `-ge`, `-lt`, `-le` | Compare integers (`[ "$USE" -gt "$LIMIT" ]`) |
| **String** | `=`, `!=`, `-z`, `-n` | Equal, not equal, empty string (`-z`), non-empty string (`-n`) |
| **File / path** | `-e`, `-f`, `-d`, `-r`, `-w`, `-x` | Exists, regular file, directory, readable, writable, executable |
| **Logic** | `&&`, `||`, `!` | Logical AND, OR, negation |

Watch the classic Bash trap: `>` inside single brackets `[ "$USE" > "$LIMIT" ]` does **not** compare numbers; it creates an empty file named after `$LIMIT` via output redirection. Always use `-gt`, `-lt`, `-eq`, or `(( USE > LIMIT ))` for arithmetic comparisons.

## Positional inputs, command substitution, and loops

| Special variable | Meaning inside a Bash script |
|---|---|
| `$0` | Path/name used to invoke the script |
| `$1`, `$2`, ... | First, second, ... positional arguments passed on the command line |
| `$#` | Count of positional arguments supplied |
| `"$@"` | Every positional argument preserved as a separate quoted word |
| `$(cmd)` | **Command substitution**: captures stdout of `cmd` into a variable |
| `${1:-85}` | Parameter default: uses `$1` if set and non-empty, otherwise `85` |

### Choosing `for` vs `while read` loops

- **`for` loops** iterate word lists, brace ranges (`for i in {1..10}`), file globs (`for f in /etc/yum.repos.d/*.repo`), or positional arguments (`for host in "$@"`).
- **`while IFS= read -r line; do ... done < hosts.txt`** reads a file line by line safely without word-splitting spaces or mangling backslashes.

Always isolate per-item failures inside the loop body so one unreachable server records `UNREACHABLE` and lets the remaining nine servers finish reporting.

## Implementing and verifying `/usr/local/bin/morning-check.sh`

```bash
#!/bin/bash
# Purpose: Check reachability and root disk usage against a percentage threshold.
# Usage: /usr/local/bin/morning-check.sh [limit_percent]

HOSTS="srv1 srv2 srv3"
LIMIT="${1:-85}"

if ! [[ "$LIMIT" =~ ^[0-9]+$ ]] || [ "$LIMIT" -lt 1 ] || [ "$LIMIT" -gt 100 ]; then
  echo "Usage: $0 [integer_percent_1_to_100]" >&2
  exit 2
fi

FAILS=0
for h in $HOSTS; do
  if /usr/bin/ping -c 1 -W 2 "$h" >/dev/null 2>&1; then
    USE=$(/usr/bin/df / --output=pcent | /usr/bin/tail -n 1 | /usr/bin/tr -dc '0-9')
    if [ "$USE" -gt "$LIMIT" ]; then
      echo "$h ALERT disk=${USE}% threshold=${LIMIT}%"
      FAILS=$((FAILS + 1))
    else
      echo "$h OK disk=${USE}%"
    fi
  else
    echo "$h UNREACHABLE"
    FAILS=$((FAILS + 1))
  fi
done

echo "SUMMARY issues=$FAILS"
exit 0
```

Test syntax, edge cases, and non-interactive execution from `/tmp` before closing the ticket:

```bash
chmod 0755 /usr/local/bin/morning-check.sh
bash -n /usr/local/bin/morning-check.sh
(cd /tmp && /usr/local/bin/morning-check.sh 50)
(cd /tmp && /usr/local/bin/morning-check.sh badarg; echo "exit=$?")
```

`bash -n` parses the entire script for syntax errors (missing `fi`, `done`, or unclosed quotes) without executing a single command.

| Script element | Purpose | Exam verification habit |
|---|---|---|
| `bash -n script.sh` | Dry-run syntax check | Catch missing `then` / `fi` / `done` before running |
| `bash -x script.sh` | Execution trace (`set -x`) | Inspect expanded variable values line by line |
| `cd /tmp && /path/script` | Test from different CWD | Prove zero hidden relative-path dependencies |
| `$?` check on bad args | Validate error path | Confirm stderr output and non-zero exit code |

:::predict Predict before checking: an EX200 candidate writes `if [ "$USE" > "$LIMIT" ]; then` inside a disk-check script and tests it with `USE=40` and `LIMIT=85`. What happens?
Single brackets `[ ... ]` treat `>` as a shell **output redirection operator**, not a greater-than comparison. Bash creates a blank file named `85` in the current directory and evaluates `[ "40" ]`, which is a non-empty string and therefore evaluates to **true**, falsely firing the alert. Use `[ "$USE" -gt "$LIMIT" ]`.
:::

:::warning Common RHCSA shell scripting pitfalls
- **Omitting `#!/bin/bash` or `chmod +x`**: scripts fail direct invocation by path during automated grading.
- **Using `=` or `>` for numeric comparisons inside `[ ... ]`**: string comparison treats `"9"` as greater than `"85"`, and `>` redirects output to a file. Always use `-eq`, `-ne`, `-gt`, `-ge`, `-lt`, `-le`.
- **Leaving spaces out around `[` and `]`**: `[` is a command; `[ "$a" = "$b" ]` requires whitespace immediately inside both brackets.
- **Forgetting absolute paths for cron/timer scripts**: non-interactive environments carry minimal `PATH`; verify with `env -i PATH=/usr/bin:/bin /usr/local/bin/script.sh`.
- **Printing debug text to stdout**: automated graders compare exact stdout lines; write diagnostics to stderr (`>&2`).
:::

:::exam-lens EX200 objective rhc-2.3 shell scripting checklist
- Create executable Bash scripts (`#!/bin/bash`, `chmod +x`, syntax checked with `bash -n`) safe from any working directory.
- Branch reliably using `if/elif/else/fi`, `case`, command exit codes (`$?`), file tests (`-f`, `-d`, `-e`), string tests (`-z`, `=`), and numeric tests (`-gt`, `-eq`).
- Process positional arguments (`$1`, `$#`, `"$@"`), command substitution (`$(...)`), and `for` / `while read` loops cleanly.
:::
