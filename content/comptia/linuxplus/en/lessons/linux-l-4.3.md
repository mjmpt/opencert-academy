---
id: linux-l-4.3
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-4.3]
lang: en
title: "Python basics for Linux administration"
summary: "Use Python scripts for parsing, automation, and API tasks, covering variables, control flow, functions, and standard libraries."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The team needs a small reporting script that reads server inventory output, counts hosts by state, and writes a summary file for the morning review. Bash would work, but the data is structured text with fields that need parsing, sorting, and aggregation, so the lead proposes Python. The ticket asks for a readable script using variables, conditionals, loops, functions, a dictionary for counts, and file handling, plus guidance on running it with python3 and on installing extra libraries only when needed. A junior administrator must also explain when Python is the wrong tool compared with a one line shell command.

## What you need to know

### Core ideas for this ticket


**Running Python**: Scripts run with python3 by name or through a shebang naming python3, and packages are managed with pip inside virtual environments rather than system wide. The python3 command name matters on modern distributions where python may not exist. Invoke python3 explicitly in servers.

**Variables and types**: Python names hold strings, integers, lists, and dicts, and type determines operations such as slicing a string or iterating a list. Dynamic typing removes declarations but makes reading types from values, print output, and small tests part of safe scripting. Inspect values while developing scripts.

**Control flow**: if elif else branches select paths, for loops iterate collections, and while loops repeat while a condition holds. Guard clauses returning early keep nesting shallow in administration scripts that validate inputs at the top. Prefer early returns over deep nesting.

| Need | Python tool | Bash equivalent |
|---|---|---|
| Count categories | collections.Counter | sort and uniq -c |
| Parse paths | pathlib.Path | String handling in shell |
| Run a command | subprocess list form | Direct shell command |
| Read JSON | json module | grep, fragile for nested data |

### How the pieces fit together

**Functions and modules**: Functions package repeated logic with parameters and return values, while the standard library covers files, paths through pathlib, regular expressions, subprocess, and JSON without extra installs. Importing pathlib replaces fragile string path building. Use pathlib and standard modules first.

**File and text handling**: open with a context manager reads or writes files safely, text processing splits lines and strips newlines, and collections Counter tallies categories without manual loops. Closing files reliably is what the with statement guarantees. Use with open for files.

**Subprocess caution**: The subprocess module runs system commands from Python, which is powerful and risky when shell strings are built from user input. Passing argument lists without shell redirection avoids injection while keeping output capture structured. Pass command lists, avoid shell strings.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The script reads an inventory file with pathlib, counts the second field of each line with Counter, and prints sorted totals. It uses only standard library modules.

```bash
#!/usr/bin/env python3
from collections import Counter
from pathlib import Path

def count_states(path):
    counts = Counter()
    for line in Path(path).read_text().splitlines():
        parts = line.split()
        if len(parts) >= 2:
            counts[parts[1]] += 1
    return counts

result = count_states("/srv/inventory.txt")
for state, total in sorted(result.items()):
    print(f"{state}: {total}")
```

The shebang uses env to locate python3 in PATH, which suits servers where the interpreter path can vary. count_states encapsulates reading and counting so the main flow stays readable, and the len guard skips malformed lines instead of crashing on unexpected input. Path.read_text loads the file through the standard pathlib API, splitlines removes newline handling from the author, and Counter tallies categories that would need a sort and uniq pipeline in Bash. Sorting items gives deterministic output for ticket comparison across runs. Running the file with chmod +x and python3 path checks both invocation styles, and a small test input with known counts proves the parser. The lesson point for the exam is tool selection: Python earns its place for structured parsing, aggregation, JSON, and reusable functions, while a single pipeline command remains clearer for a one off filter. Virtual environments and pip belong in the ticket when a third party library is proposed, because system wide installs complicate upgrades and security patching. Subprocess guidance matters for security reviews, since building shell strings from input data is a classic injection path that argument lists avoid.

## Common pitfalls

- **Calling python instead of python3.** Many servers provide only python3 by that name.
- **Installing packages system wide by default.** Prefer virtual environments for project libraries.
- **Building shell strings from input in subprocess.** Use argument lists without a shell.
- **Deep nesting instead of guard clauses.** Early returns keep validation readable.
- **Using Python for a one line filter.** A pipeline command is clearer for simple text tasks.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For python basics for linux administration, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Running Python: Invoke python3 explicitly in servers.
- Variables and types: Inspect values while developing scripts.
- Control flow: Prefer early returns over deep nesting.
- Functions and modules: Use pathlib and standard modules first.
- File and text handling: Use with open for files.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
