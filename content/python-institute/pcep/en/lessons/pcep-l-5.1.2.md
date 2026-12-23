---
id: pcep-l-5.1.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-5.1.2]
lang: en
title: "Working with CSV files"
summary: "The structure of a CSV file, reading rows with csv.reader(), writing with csv.writer(), the newline argument, headers, converting text fields to numbers, and processing the rows."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/csv.html
    title: "csv module (Python Library Reference)"
    checked: 2026-12-23
    expect: ["reader", "writer", "newline", "delimiter"]
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Reading and Writing Files", "with"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["open"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Capacity Planning Ticket: Quoted Commas Breaking Naive `.split(",")`
Every morning a monitoring export delivers `servers.csv` containing host names, CPU percentages, and operator notes. A quick parser built with `line.split(",")` breaks immediately on `db1,92,"hot, check"` because the comma inside the quoted note splits one column into two, shifting every column after it. Python's standard-library **`csv`** module implements RFC-style quoting, custom delimiters, and safe row serialization cleanly.
:::

## CSV anatomy and why `split(",")` fails

A **CSV (comma-separated values)** file stores tabular data in plain text: each line is one **row (record)**, values inside a row are **fields (columns)** separated by a **delimiter** (commonly `,`, sometimes `;` or `\t`), and the first row usually contains column names (**header**):

```text
host,cpu,note
web1,35,ok
db1,92,"hot, check"
```

Two rules explain nearly every exam question about CSV files:
1. **Fields containing the delimiter, quotes, or newlines are wrapped in double quotes** (`"hot, check"`). `csv.reader` keeps `"hot, check"` intact as a single list item (`'hot, check'`), whereas `line.split(",")` shatters it into `'"hot'` and `' check"'`.
2. **CSV files store text only**: every field returned by `csv.reader` is a **`str`**, never an `int` or `float`. You must explicitly convert numeric columns (`int(row[1])`, `float(row[2])`) before arithmetic or numeric comparisons (`"92" > 80` raises **`TypeError`**).

## Opening CSV files with `newline=""`

Always open CSV files inside a `with` block passing **`newline=""`** (and `encoding="utf-8"`):

```python
import csv

with open("servers.csv", "r", newline="", encoding="utf-8") as f:
    reader = csv.reader(f)
```

Why `newline=""`? The `csv` module performs its own line-ending parsing (including embedded newlines inside quoted fields) and writes `\r\n` by default. Omitting `newline=""` on Windows causes Python's text layer to double-translate line endings, inserting blank lines between every written row.

## Reading rows (`csv.reader`), headers, and custom delimiters

- Looping `for row in reader:` yields each row as a **`list` of `str`** (`['db1', '92', 'hot, check']`). Empty cells become empty strings (`1,,3` -> `['1', '', '3']`).
- **Skipping or capturing the header**: call **`header = next(reader)`** once before the `for` loop. Forgetting to advance past the header causes `int("cpu")` to crash with **`ValueError`**.
- **Materializing all rows**: `rows = list(reader)` loads all remaining rows into a 2D list (remember a `reader` is a single-pass iterator; iterating a second time yields nothing unless you reopen the file).
- **Custom delimiters**: pass `delimiter=";"` (common in European spreadsheet exports where `,` is the decimal separator) to both `csv.reader(f, delimiter=";")` and `csv.writer(f, delimiter=";")`.

## Writing rows (`csv.writer`, `writerow`, `writerows`)

```python
import csv

with open("servers.csv", "w", newline="", encoding="utf-8") as f:
    writer = csv.writer(f)
    writer.writerow(["host", "cpu", "note"])
    writer.writerow(["web1", 35, "ok"])
    writer.writerow(["db1", 92, "hot, check"])    # auto-quoted as "hot, check"
    writer.writerows([["web2", 40, "ok"], ["web3", 55, "ok"]])
```

Unlike `f.write()`, `csv.writer` automatically converts integers and floats (`35`, `92`) to text and wraps fields containing delimiters or quotes in double quotes. Use **`writerow(one_row)`** for a single list and **`writerows(list_of_rows)`** for a nested sequence of rows.

## End-to-end filtering, averaging, and defensive parsing

```python
import csv

total_cpu = 0
host_count = 0

with open("servers.csv", "r", newline="", encoding="utf-8") as f:
    reader = csv.reader(f)
    header = next(reader)             # ['host', 'cpu', 'note']
    for row in reader:
        if len(row) < 3:              # guard against malformed short rows
            continue
        host, cpu_text, note = row    # clean unpacking for fixed schemas
        try:
            cpu = int(cpu_text)
        except ValueError:
            continue
        total_cpu += cpu
        host_count += 1
        if cpu > 80:
            print(host, cpu, note)    # db1 92 hot, check

avg = total_cpu / host_count          # 222 / 4 = 55.5
with open("summary.csv", "w", newline="", encoding="utf-8") as out:
    csv.writer(out, delimiter=";").writerow(["average", avg])
```

### Quick CSV reference

| Task | Idiomatic Python call |
|---|---|
| Open for CSV reading or writing | `with open(path, mode, newline="", encoding="utf-8") as f:` |
| Create row-list reader | `reader = csv.reader(f)` (or `delimiter=";"`) |
| Consume and store header row | `header = next(reader)` |
| Write a single row | `writer.writerow(["host", 35, "ok"])` |
| Write multiple rows at once | `writer.writerows(rows)` |
| Convert numeric field safely | `int(row[1])` or `float(row[1])` inside `try`/`except ValueError` |

:::predict Predict before running: what does `row` equal when `csv.reader` parses the line `db1,, "hot, check"` vs `db1,,"hot, check"`?
For `db1,,"hot, check"`, `csv.reader` produces the 3-element list **`['db1', '', 'hot, check']`** (the empty middle field becomes `''` and the comma inside quotes stays inside element 2). Comparing `row[1] > 80` without converting raises **`TypeError`**, while `int(row[1])` on `''` raises **`ValueError`**.
:::

## Verify a CSV round trip with punctuation in a field

The [official csv.writer usage example](https://docs.python.org/3/library/csv.html#csv.writer) opens a file with `newline=""`, declares a delimiter, and writes multiple list values as rows. The [csv.reader example](https://docs.python.org/3/library/csv.html#csv.reader) opens the input with the same newline handling and reads fields according to the dialect. Combine those examples in a small maintenance report. These two rows and the delimiter are course data.

```python
import csv
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as temporary:
    path = Path(temporary) / "handoff.csv"
    with open(path, "w", newline="", encoding="utf-8") as output:
        writer = csv.writer(output, delimiter=";")
        writer.writerow(["ticket", "note", "minutes"])
        writer.writerow(["R14", "restarted; checked", 15])
        writer.writerow(["R15", 'label "reviewed"', 0])
    with open(path, newline="", encoding="utf-8") as source:
        rows = list(csv.reader(source, delimiter=";"))

assert rows[0] == ["ticket", "note", "minutes"]
assert rows[1] == ["R14", "restarted; checked", "15"]
assert rows[2] == ["R15", 'label "reviewed"', "0"]
print(sum(int(row[2]) for row in rows[1:]))
```

The writer quotes fields when needed under its default quoting rule. The semicolon inside the first note remains part of one field. The quotes in the next note remain part of the parsed field as well. Unlike a manual split, the reader interprets the quoting and reconstructs the original field boundaries. It returns textual fields with the default reader settings, so the two minute counts are `"15"` and `"0"`. Converting the minute fields and ignoring the header yields a printed sum of 15.

| Input feature | Verify after reading |
|---|---|
| Semicolon inside a note | Three fields remain in the row |
| Double quotes inside a note | The parsed note retains the quote characters |
| Numeric value written | Default reader returns its text form |
| First line used as a header | Conversion starts at the next row |

A reader set to the wrong delimiter can return a row of the wrong length without raising an exception on that line. Checking the expected header and number of fields makes the mismatch visible before indexing or arithmetic. Test a malformed quantity with the intended delimiter to distinguish a dialect error from a numeric data error. Also test a quoted field that contains a newline if the exporting system allows that value. The module handles CSV newline semantics when the file is opened as documented, and one CSV record can span more than one physical text line. A successful parse does not certify that a report value fits its business rule. Validate nonnegative minutes if the report relies on that assumption.

When a downstream program supplies a header contract, compare the actual field names and order to that contract rather than assuming any three-column row is correct. If the note and minutes columns switch places but still meet the expected row length, only a header check or a typed field assertion will identify the mismatch. Verify both before trusting the sum.

:::warning Common CSV module traps on PCEP-30-03
- **Parsing CSV with `line.split(",")`**: fails on quoted fields containing commas (`"hot, check"`).
- **Forgetting to skip the header (`next(reader)`)**: converting column title `"cpu"` with `int()` raises `ValueError`.
- **Comparing string fields directly against integers (`row[1] > 80`)**: raises `TypeError`; convert with `int()` or `float()`.
- **Omitting `newline=""` in `open()`**: inserts unintended blank lines between rows on Windows.
- **Passing a single flat row `["a", 1]` to `writerows()` instead of `writerow()`**: `writerows` treats each element as a row, splitting `"a"` into separate characters `'a'` or failing on `int` (`TypeError: iterable expected, not int`).
:::

:::exam-lens PCEP objective 5.1.2 CSV checklist
- Describe CSV structure (rows, fields, header, delimiters, quoted fields) and why `csv` beats manual `.split(",")`.
- Open CSV files safely with `with open(..., newline="", encoding="utf-8")` and iterate `csv.reader(f)` (skipping header via `next(reader)` and converting numeric strings with `int()`/`float()`).
- Write single and multiple rows with `csv.writer`, `writerow()`, `writerows()`, and custom `delimiter=`, handling short or malformed rows gracefully.
:::
