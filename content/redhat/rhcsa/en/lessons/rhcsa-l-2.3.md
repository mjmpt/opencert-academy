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

## Scenario

The operations team checks ten servers every morning by hand: ping each host, test disk space, and print a one line verdict per host. The administrator automates it as a small Bash script with a host list variable, a loop, a disk threshold test, script inputs for the threshold, and clean output the team can paste into the morning report. Exam scripts are graded on behaviour, so the script must run from any directory, handle missing arguments gracefully, and produce predictable output.

## What you need to know

### Scripts start with a shebang and executable permission

The first line names the interpreter, commonly #!/bin/bash on RHEL. Without it, execution depends on the invoking shell fallback. Making the script executable with chmod +x allows direct invocation by path. Scripts should use absolute paths for external commands in scheduled contexts, because cron and systemd environments carry minimal PATH values. Quoting variables prevents word splitting when values contain spaces, a failure that scales with the first filename containing a space. A two line header comment stating purpose and usage pays for itself at the first 02:00 debugging session.

Set the shebang, the executable bit, and absolute command paths before any logic. Invocation context is part of the script.

### Conditionals test exit codes and values

The test construct and its bracket form evaluate conditions: string equality, numeric comparison, file existence with -f, -d, and -e, and emptiness with -z. After any command, $? holds its exit status, and an if statement can branch on that status directly. A missing service check becomes if systemctl is-active --quiet service; then ... fi. Numeric thresholds need numeric comparison operators, not string equality, and missing variables break integer tests unless defaults are supplied. Conditionals turn scripts from command lists into small decision makers, which is the entire point of automation.

Branch on exit codes and explicit tests. Echo text is not a condition.

### Loops iterate inputs and command output

for loops iterate word lists, ranges with brace expansion, or captured command output. Iterating over command substitution output word-splits by whitespace, which suits simple token lists such as hostnames. While loops suit line oriented processing with read. Each iteration should be self-contained: act, report, continue. The morning check loops over a HOSTS variable, tests each host, and prints one verdict line per host. A loop that aborts on the first failure produces the least useful report possible, so per-item failure handling inside the loop matters as much as the loop syntax itself.

Design loops to complete the full iteration set. One bad host must not silence nine good reports.

### Inputs and captured output connect script to administrator

Positional parameters $1, $2, and onward accept invocation values such as a disk threshold percentage. The $# count parameter enables usage validation when arguments are missing. Command substitution in backticks or parentheses captures output into variables for testing or reporting. Scripts should validate inputs, print usage to stderr with a nonzero exit when arguments are wrong, and keep stdout for the report itself. That discipline lets cron, systemd timers, and humans all consume the same script safely. Exam scripts fail on unhandled missing input and on output polluted by diagnostics, so the interface contract matters as much as the logic.

Validate inputs, separate diagnostics from report output, and exit nonzero on misuse.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the ten-server morning check script and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Automate the morning ten-server check as a reusable script.

1. Write the script with shebang, HOSTS variable, and threshold positional input with usage check.
2. Loop over hosts, test reachability, and check disk use with df output parsed by awk.
3. Print one verdict line per host and a summary count at the end.
4. Make the script executable and run it with two different thresholds to compare behaviour.
5. Run it from a different working directory and via cron environment rules to confirm absolute paths work.

```bash
#!/bin/bash
HOSTS="srv1 srv2 srv3"
LIMIT="${1:-85}"
for h in $HOSTS; do
  if ping -c1 -W2 "$h" >/dev/null 2>&1; then
    USE=$(df / --output=pcent | tail -1 | tr -d '%')
    if [ "$USE" -gt "$LIMIT" ]; then echo "$h DISK ${USE}% over $LIMIT"; else echo "$h OK disk ${USE}%"; fi
  else
    echo "$h UNREACHABLE"
  fi
done
```

The loop completes all hosts regardless of individual failures, because each test is contained. The threshold input defaults safely when omitted and is validated implicitly by the numeric comparison failing loudly on text. Command substitution captures only the percentage digits after filtering, and quoting protects hostnames and numbers throughout. Running from another directory proves no hidden relative-path dependency exists.

| Construct | Purpose | Exam trap |
|---|---|---|
| if [ ... ]; then | Branch on test result | String equality for numbers |
| for x in list | Iterate tokens or captures | Aborting on first failure |
| $1 and $# | Inputs and validation | Missing argument crashes |
| $(command) | Capture output to variable | Unquoted splitting on spaces |

## Common pitfalls

- **Scripts without shebang or executable bit.** Invocation fails or falls back unpredictably. Set both explicitly.
- **Unquoted variables.** Spaces split arguments and break commands. Quote expansions by default.
- **Loops that abort early.** The report must cover every item. Contain failures per iteration.
- **Diagnostics polluting stdout.** Reports and errors need separate streams. Send usage errors to stderr.
- **Relative paths in scheduled scripts.** Cron starts elsewhere. Use absolute paths everywhere.

## Exam focus

- Write executable scripts with shebang, quoting, and absolute paths.
- Use conditionals on exit codes, file tests, and numeric thresholds.
- Loop over inputs and captured output without early abort.
- Validate positional inputs and separate report output from diagnostics.

## Summary

- The ten-server morning check script comes first: read the current state before changing anything.
- **Scripts start with a shebang and executable permission**: The first line names the interpreter, commonly #!/bin/bash on RHEL.
- **Conditionals test exit codes and values**: The test construct and its bracket form evaluate conditions: string equality, numeric comparison, file existence with -f, -d, and -e, and emptiness with -z.
- **Loops iterate inputs and command output**: for loops iterate word lists, ranges with brace expansion, or captured command output.
- **Inputs and captured output connect script to administrator**: Positional parameters $1, $2, and onward accept invocation values such as a disk threshold percentage.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
