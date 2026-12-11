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

## Scenario

At 02:00 a cron-fired script dies silently. The on call administrator opens a shell on the server and must reconstruct what ran: which lines went to the error file, what the last successful stage printed, and whether a configuration line matches a pattern. There is no graphical editor and no time to install tools. The work is pure shell craft: redirect streams deliberately, pipe stages together, and search text with patterns precise enough to separate the one relevant line from ten thousand log lines.

## What you need to know

### Redirect each stream on purpose

Every command has three standard streams: stdin (0), stdout (1), and stderr (2). Redirection operators attach them to files or to each other. The greater-than sign truncates a file and sends stdout there. Double greater-than appends. The 2> operator captures errors separately, which is how the administrator kept the nightly script failure instead of losing it. The 2>&1 form sends errors to wherever stdout currently points, commonly a log file. Order matters: command >out.log 2>&1 sends both streams to the file, while command 2>&1 >out.log sends errors to the terminal and output to the file. Misordered redirection is a classic silent failure.

Judge a redirection by what lands in each file afterwards. If errors vanish, the streams were wired wrong.

### Pipes compose small tools into pipelines

A pipe connects the stdout of one command to the stdin of the next, so filters chain without intermediate files. Text flows through stages such as grep, sort, uniq, head, and wc, each doing one job. The exit status of a pipeline is the status of its last command unless pipefail is set, which surprises administrators whose middle stage failed silently. Building pipelines from trivially verifiable stages, checking counts between stages, is faster and safer than writing one opaque compound command under pressure.

Verify pipelines stage by stage with counts. A pipeline whose middle stage produced nothing has failed, whatever the final exit code says.

### grep patterns must match intent, not hope

grep searches text line by line for patterns. Fixed strings suit literal searches. Regular expressions suit structure: anchored patterns with ^ and $ match line starts and ends, character classes narrow the search, and counted repetition finds formats such as dates or error codes. Options such as i for case-insensitive, v for inverted match, c for count, and n for line numbers turn grep into an evidence tool. The administrator searching logs for failed logins needs a pattern for the failure wording, not a vague keyword that matches every login line in the file.

Test patterns on a minority sample first. A pattern that matches everything or nothing has not been understood yet.

### Quoting protects patterns and filenames

The shell expands globs, variables, and command substitutions before a command sees its arguments. Single quotes preserve text literally, which is what regular expressions usually need so the shell does not reinterpret metacharacters. Double quotes allow variable expansion while protecting spaces. Filenames with spaces need quoting or escaping or the shell splits them into two arguments. Redirection targets are created or truncated by the shell before the command runs, so a mistyped output path can destroy the evidence file the command meant to read. Deliberate quoting is not pedantry. It is how the intended bytes reach the intended program.

When output surprises you, suspect expansion first. Echo the exact arguments with set -x or printf before blaming the tool.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the nightly job log reconstruction and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Reconstruct the failed nightly job from its log files with pipes and grep.

1. Open the shell and confirm identity, host, and current directory before touching anything.
2. List the job output files with sizes and timestamps to see which stages produced output.
3. Search the error file for the failure pattern with grep and line numbers.
4. Pipe the full log through grep for the error code, then count matches per stage with wc -l.
5. Extract the ten lines around the first error with context options and save them to the ticket.
6. Re-run the failing stage manually with stdout and stderr separated to observe the error live.

```bash
grep -n -i "error" /var/log/nightly.log | head -20
grep -c "FAILED" /var/log/nightly.log
tail -n 100 /var/log/nightly.log | grep -E "^[A-Z][a-z]+ [0-9]+" > /tmp/daylines.txt
systemctl status nightly-report --no-pager | head -30
journalctl -u nightly-report -n 50 --no-pager
```

The pattern error search surfaces the first real failure instead of the noisiest repeated warning. Counting matches tells whether the failure is singular or systemic. Saving extracted lines to a file preserves evidence for the ticket, and journalctl adds the service view of the same failure. Notice that every command is read only: reconstruction never disturbs the evidence it examines.

| Operator | Effect | Typical use |
|---|---|---|
| > | stdout to file, truncating it | Fresh output files |
| >> | stdout appended to file | Growing logs |
| 2> | stderr to file | Error capture |
| >file 2>&1 | stdout and stderr to same file | Combined job logs |
| | | stdout piped to next stdin | Filter chains |

## Common pitfalls

- **Losing errors by redirecting stdout only.** The failure text went to the terminal or nowhere. Capture stderr deliberately.
- **Ordering redirections wrong.** command 2>&1 >file sends errors to the old stdout. Order is semantics, not style.
- **Letting the shell expand patterns.** Unquoted expressions get globbed or substituted before grep sees them. Quote patterns.
- **Trusting pipeline exit codes.** The last stage status hides middle failures. Check stage outputs.
- **Truncating evidence files.** > creates and empties the target before the command runs. Append or choose fresh names.

## Exam focus

- Apply redirection with correct stream numbers and order.
- Compose pipelines and verify stage outputs with counts.
- Write grep patterns with anchors and classes for log evidence.
- Quote arguments so expansion matches intent.

## Summary

- The nightly job log reconstruction comes first: read the current state before changing anything.
- **Redirect each stream on purpose**: Every command has three standard streams: stdin (0), stdout (1), and stderr (2).
- **Pipes compose small tools into pipelines**: A pipe connects the stdout of one command to the stdin of the next, so filters chain without intermediate files.
- **grep patterns must match intent, not hope**: grep searches text line by line for patterns.
- **Quoting protects patterns and filenames**: The shell expands globs, variables, and command substitutions before a command sees its arguments.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
