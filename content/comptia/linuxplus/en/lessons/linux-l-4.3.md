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
  - url: https://docs.python.org/3.13/library/collections.html#collections.Counter
    title: "Python 3.13 Counter reference"
    checked: 2026-12-23
    expect:
      - "for counting"
  - url: https://docs.python.org/3.13/library/pathlib.html
    title: "Python 3.13 pathlib reference"
    checked: 2026-12-23
    expect:
      - "Open the file pointed to by the path"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Turn host inventory rows into reproducible counts
The team needs a small reporting script that reads server inventory output, counts hosts by state, and writes a summary file for the morning review. Bash would work, but the data is structured text with fields that need parsing, sorting, and aggregation, so the lead proposes Python. The ticket asks for a readable script using variables, conditionals, loops, functions, a dictionary for counts, and file handling, plus guidance on running it with python3 and on installing extra libraries only when needed. A junior administrator must also explain when Python is the wrong tool compared with a one line shell command.
:::

## Python values, file input, validation and aggregation

### Functions, loops and data types

**Running Python**: Scripts run with python3 by name or through a shebang naming python3, and packages are managed with pip inside virtual environments rather than system wide. The python3 command name matters on modern distributions where python may not exist. Invoke python3 explicitly in servers.

**Variables and types**: Python names hold strings, integers, lists, and dicts, and type determines operations such as slicing a string or iterating a list. Dynamic typing removes declarations but makes reading types from values, print output, and small tests part of safe scripting. Inspect values while developing scripts.

**Control flow**: if elif else branches select paths, for loops iterate collections, and while loops repeat while a condition holds. Guard clauses returning early keep nesting shallow in administration scripts that validate inputs at the top. Prefer early returns over deep nesting.

| Need | Python tool | Bash equivalent |
|---|---|---|
| Count categories | collections.Counter | sort and uniq -c |
| Parse paths | pathlib.Path | String handling in shell |
| Run a command | subprocess list form | Direct shell command |
| Read JSON | json module | grep, fragile for nested data |

### Python parsing and subprocess boundaries

**Functions and modules**: Functions package repeated logic with parameters and return values, while the standard library covers files, paths through pathlib, regular expressions, subprocess, and JSON without extra installs. Importing pathlib replaces fragile string path building. Use pathlib and standard modules first.

**File and text handling**: open with a context manager reads or writes files safely, text processing splits lines and strips newlines, and collections Counter tallies categories without manual loops. Closing files reliably is what the with statement guarantees. Use with open for files.

**Subprocess caution**: The subprocess module runs system commands from Python, which is powerful and risky when shell strings are built from user input. Passing argument lists without shell redirection avoids injection while keeping output capture structured. Pass command lists, avoid shell strings.

## Run the inventory report against a controlled sample

The script reads a text inventory with pathlib, validates the host and state fields and aggregates states with Counter, and prints sorted totals. It uses only standard library modules.

```python
#!/usr/bin/env python3
from argparse import ArgumentParser
from collections import Counter
from pathlib import Path

def count_states(path):
    counts = Counter()
    seen_hosts = set()
    with Path(path).open(encoding="utf-8") as inventory:
        for line_number, line in enumerate(inventory, start=1):
            entry = line.strip()
            if not entry or entry.startswith("#"):
                continue
            fields = entry.split()
            if len(fields) != 2 or fields[1] not in {"up", "down", "maintenance"}:
                raise ValueError(f"line {line_number}: expected a host and known state")
            host, state = fields
            if host in seen_hosts:
                raise ValueError(f"line {line_number}: duplicate host")
            seen_hosts.add(host)
            counts[state] += 1
    return counts

parser = ArgumentParser(description="Count host states")
parser.add_argument("inventory", type=Path)
args = parser.parse_args()
try:
    result = count_states(args.inventory)
except (OSError, ValueError) as error:
    parser.exit(1, f"Inventory check failed: {error}\n")
for state, total in sorted(result.items()):
    print(f"{state}: {total}")
```

The shebang uses env to locate python3 in PATH, which suits servers where the interpreter path can vary. The count_states function reads and validates the input before publishing counts. The Path object opens UTF-8 data, and Counter tallies the three allowed states. The command-line parser requires the inventory path and the error branch reports why the input failed. Sorting items gives deterministic output for ticket comparison across runs. Running python3 with the script and its inventory path checks the supported workflow, and a small test input with known counts proves the parser. The lesson point for the exam is tool selection: Python earns its place for structured parsing, aggregation, JSON, and reusable functions, while a single pipeline command remains clearer for a one off filter. Virtual environments and pip belong in the ticket when a third party library is proposed, because system wide installs complicate upgrades and security patching. Subprocess guidance matters for security reviews, since building shell strings from input data is a classic injection path that argument lists avoid.

### Define which rows count before writing the report

Python 3.13 documents `Counter` as a dictionary subclass for counting keys, and `Path.open` as a way to open a path with explicit text decoding. The example uses these APIs to aggregate the second field of each inventory row. Its accepted states and rejection behavior are part of the input contract. A silent skip can be dangerous when a malformed line represents a host that should be visible in the morning review.

```text
# inventory.txt, example
staging-a up
staging-b down
staging-c up
```

```console
$ python3 count-states.py inventory.txt
down: 1
up: 2
```

The example emits sorted state counts for comparison across runs. Add a blank line and a comment to the fixture and confirm they do not affect the count. Test a duplicate host, an unknown state and a missing input file. Duplicates and malformed rows are rejected rather than being included in the output. If the inventory export includes host names containing spaces or more fields, adopt a documented TSV or CSV format instead of introducing exceptions into the whitespace parser.

The function keeps file reading and validation separate from output. This makes it possible to assert expected totals without writing temporary state. It also lets a scheduler capture the failure code and send the error to the operations log. The script prints validated results only after the whole file is accepted. If the job later writes a shared summary file, write it to a temporary file in the same directory and rename after successful completion so a malformed inventory cannot overwrite the last good report with partial data.

Use the installed Python interpreter's version in the run record and test with the service's real access permissions. This sample needs no third-party installation. Do not add a package dependency for a standard-library operation. A missing input file is a different failure from a valid empty inventory export. Run the fixture with the same locale and data export format used by the scheduled report. Compare the command output before replacing an established downstream reader. Agree whether an empty export is permitted before treating an empty report as a successful fleet check.

```oca-lab
{
  "id": "linuxplus-4-3-inventory-report",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Run the report against a teaching inventory",
  "prompt": "Terminal simulation with two up hosts and one down host.",
  "promptText": "[learner@inventory-report ~]$",
  "hostTitle": "learner@inventory-report:~",
  "envBadge": "Simulation",
  "welcome": "Terminal simulation with two up hosts and one down host.",
  "commands": {
    "python3 count-states.py inventory.txt": "down: 1\nup: 2"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Run the provided Python report on inventory.txt.",
      "hint": "Invoke python3 with the script and inventory paths.",
      "accept": [
        "^python3\\s+count\\-states\\.py\\s+inventory\\.txt$"
      ]
    }
  ]
}
```

## Silent data loss and unsafe shell interpolation

- **Calling python instead of python3.** Many servers provide only python3 by that name.
- **Installing packages system wide by default.** Prefer virtual environments for project libraries.
- **Building shell strings from input in subprocess.** Use argument lists without a shell.
- **Deep nesting instead of guard clauses.** Early returns keep validation readable.
- **Using Python for a one line filter.** A pipeline command is clearer for simple text tasks.

:::exam-lens Use Python when a structured parser is needed
Choose explicit state validation before aggregating an inventory. Detect malformed and duplicate rows, and test the parser with fixed expected totals.
:::

## Verify totals and rejected input

- Running Python: Invoke python3 explicitly in servers.
- Variables and types: Inspect values while developing scripts.
- Control flow: Prefer early returns over deep nesting.
- Functions and modules: Use pathlib and standard modules first.
- File and text handling: Use with open for files.
