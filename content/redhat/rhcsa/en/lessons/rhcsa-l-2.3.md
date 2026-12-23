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
  - url: https://man7.org/linux/man-pages/man1/bash.1.html#EXPANSION
    title: "GNU Bash command substitution reference"
    checked: 2026-12-23
    expect:
      - "with any trailing newlines deleted"
  - url: https://man7.org/linux/man-pages/man1/df.1.html
    title: "GNU df selectable report columns"
    checked: 2026-12-23
    expect:
      - "use the output format defined by FIELD_LIST"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Automation Ticket: Morning Filesystem Check Script
Operations checks filesystem usage on each RHEL host before morning batch jobs begin. Build a local executable `/usr/local/bin/morning-check.sh` that accepts a disk threshold, defaults to 85 percent, and checks each supplied path. A missing path must report an error and leave later checks running. The scheduler needs a predictable report and an exit status that reflects any problem encountered during the run.
:::

## Script foundations: shebang, permissions, and safe quoting

A noninteractive operator or scheduler can invoke this script from an arbitrary working directory with a reduced `PATH`. Build four habits into every script from line 1:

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

Handle each input inside the loop so an unreadable path does not prevent the remaining checks.

## Implementing and verifying `/usr/local/bin/morning-check.sh`

```bash
#!/bin/bash
# Usage: morning-check.sh [limit_percent [path ...]]
limit=${1:-85}
if ! [[ $limit =~ ^[0-9]{1,3}$ ]] || (( 10#$limit < 1 || 10#$limit > 100 )); then
  printf 'Usage: %s [integer_percent_1_to_100 [path ...]]\n' "$0" >&2
  exit 2
fi
if (( $# > 0 )); then
  shift
fi
if (( $# == 0 )); then
  set -- /
fi

failures=0
for path in "$@"; do
  if ! report=$(/usr/bin/df --output=pcent -- "$path") ||
     ! [[ $report =~ ([0-9]+)%[[:space:]]*$ ]]; then
    printf '%s ERROR reading usage\n' "$path" >&2
    failures=$((failures + 1))
    continue
  fi
  used=${BASH_REMATCH[1]}
  if (( 10#$used > 10#$limit )); then
    printf '%s ALERT disk=%s%% threshold=%s%%\n' "$path" "$used" "$limit"
    failures=$((failures + 1))
  else
    printf '%s OK disk=%s%%\n' "$path" "$used"
  fi
done

printf 'SUMMARY issues=%s\n' "$failures"
if (( failures > 0 )); then
  exit 1
fi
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

## Test input parsing and output handling with independent fixtures

GNU Bash performs command substitution in a subshell and removes trailing newlines from its output. The disk-check script keeps each pathname as a separate quoted argument, then inspects one explicit `df` column. A query failure is checked before interpreting its text. Parsing an empty result as zero would report a path as healthy even when the filesystem query failed. The bounded numeric check also avoids Bash treating a leading zero as an octal base in an arithmetic expression.

The first input sets a threshold. Remaining inputs are mounted filesystem paths on the host running the script. Pinning the column makes the parser independent of the width and position of other output fields. The unit reports one outcome for each input and preserves a nonzero overall result if any path could not be inspected or exceeded the threshold. This intentionally keeps a bad path from hiding the status of earlier or later paths.

```console
$ fixture=$(mktemp -d)
$ mkdir "$fixture/report data"
$ bash -n /usr/local/bin/morning-check.sh
$ /usr/local/bin/morning-check.sh 100 "$fixture/report data" "$fixture/no-such-volume"
```

The example's first path should receive a valid usage report and the second should report an inspection error. Use a known authorized fixture filesystem when testing threshold behavior, and record the actual usage rather than assuming a workshop machine is empty. Malformed input should fail before querying any filesystem. A parser that branches on command status and a checked output format can later be adapted to a documented remote collector. Pinging a remote node and then running local `df` would measure the collector host and produce a misleading remote report.

Keep a log of test inputs and expected actions. Exercise the script both from its file directory and from an unrelated path. Run it under the same identity and reduced environment as the scheduled service to prove it does not depend on aliases, additional privileges or login profile variables.

:::predict Predict before checking: an EX200 candidate writes `if [ "$USE" > "$LIMIT" ]; then` inside a disk-check script and tests it with `USE=40` and `LIMIT=85`. What happens?
Single brackets `[ ... ]` treat `>` as a shell **output redirection operator**, not a greater-than comparison. Bash creates a blank file named `85` in the current directory and evaluates `[ "40" ]`, which is a non-empty string and therefore evaluates to **true**, falsely firing the alert. Use `[ "$USE" -gt "$LIMIT" ]`.
:::

:::warning Common RHCSA shell scripting pitfalls
- **Omitting `#!/bin/bash` or `chmod +x`**: direct invocation from the scheduler requires a declared interpreter and an executable file.
- **Using `=` or `>` for numeric comparisons inside `[ ... ]`**: `=` tests string equality, so `09` and `9` compare unequal. An unquoted `>` redirects output to a file. Use `-eq`, `-ne`, `-gt`, `-ge`, `-lt` or `-le`.
- **Leaving spaces out around `[` and `]`**: `[` is a command; `[ "$a" = "$b" ]` requires whitespace immediately inside both brackets.
- **Forgetting absolute paths for cron/timer scripts**: non-interactive environments carry minimal `PATH`; verify with `env -i PATH=/usr/bin:/bin /usr/local/bin/script.sh`.
- **Printing debug text to stdout**: write script diagnostics to stderr (`>&2`) when stdout is a report consumed by another command.
:::

:::exam-lens EX200 objective rhc-2.3 shell scripting checklist
- Create executable Bash scripts (`#!/bin/bash`, `chmod +x`, syntax checked with `bash -n`) safe from any working directory.
- Branch reliably using `if/elif/else/fi`, `case`, command exit codes (`$?`), file tests (`-f`, `-d`, `-e`), string tests (`-z`, `=`), and numeric tests (`-gt`, `-eq`).
- Process positional arguments (`$1`, `$#`, `"$@"`), command substitution (`$(...)`), and `for` / `while read` loops cleanly.
:::
