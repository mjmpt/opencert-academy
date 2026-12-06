---
id: pcep-l-5.1.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-5.1.2]
lang: en
title: "Working with CSV files"
summary: "The structure of a CSV file, reading rows with csv.reader(), writing with csv.writer(), the newline argument, headers, converting text fields to numbers, and processing the rows."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/csv.html
    title: "csv module (Python Library Reference)"
    checked: 2026-12-05
    expect: ["reader", "writer", "newline", "delimiter"]
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Reading and Writing Files", "with"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["open"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A capacity planner receives `servers.csv` from the monitoring tool every morning. Each line holds a host name, its CPU percentage and a short note. She must list the hosts above 80 percent and add the average to a summary file that a spreadsheet will open. The first script splits every line with `split(",")`, and it breaks on the line `db1,92,"hot, check"`, because the note contains a comma. The `csv` module exists to handle exactly this.

## What you need to know

### The structure of a CSV file

CSV means **comma-separated values**. It is a plain text format for tables. Each **line** is one **row** (record), and the **fields** (columns) of a row are separated by a **delimiter**, usually a comma. The first row often holds the **column names** and is called the **header**.

```
host,cpu,note
web1,35,ok
db1,92,"hot, check"
```

A field that contains the delimiter, a quote or a line break is enclosed in double quotes, as in `"hot, check"`. Splitting by hand ignores those rules, which is why you should use the module. CSV files hold **only text**. The number 35 is stored as the characters `3` and `5`.

### Importing and opening

The `csv` module belongs to the standard library, so you only need `import csv`. Open the file as you would any text file, with `with`, and add `newline=""`. The module does its own handling of line endings, and this argument stops Python from changing them a second time.

```python
import csv

with open("servers.csv", "r", newline="", encoding="utf-8") as f:
    reader = csv.reader(f)
```

### Reading with csv.reader()

`csv.reader(f)` returns an object that you can loop over. Each iteration gives **one row as a list of strings**. Quotes around fields are removed, and commas inside quoted fields stay in the field. An empty field becomes an empty string. Because the values are strings, convert numbers yourself with `int()` or `float()`.

- The header is the first row. Read it with `header = next(reader)`, which also moves the reader on to the data rows.
- To keep all rows in memory, use `rows = list(reader)`.
- Another delimiter is set with `csv.reader(f, delimiter=";")`, which is common in files exported from systems that use a decimal comma.

### Writing with csv.writer()

`csv.writer(f)` returns an object for a file opened with mode `"w"` (or `"a"`) and `newline=""`. Its methods:

- `writer.writerow(row)` writes one row from a list.
- `writer.writerows(rows)` writes a list of rows.

Values that are not strings, such as numbers, are converted to text automatically. Fields that need quotes get them. The default line ending written is `\r\n`, which spreadsheets accept.

### Processing the data

A typical task reads the rows, converts the fields, and computes a result: a sum, a count, a filter. Because each row is a list, you pick a field by index, for example `row[1]` for the CPU. A small mistake is to forget the header, because `int("cpu")` raises a `ValueError`.

### Rows as lists: indexes and unpacking

Each row from `csv.reader` is an ordinary list, so everything from the list lessons applies. `row[0]` is the first field and `row[-1]` is the last. When the layout is fixed, unpacking makes the code readable: `host, cpu, note = row` gives each field a name, and a row with a different number of fields raises `ValueError`. Short or damaged rows are a real-world problem. A line with a missing field produces a shorter list, and `row[2]` then raises `IndexError`. Checking `len(row)` before reading, or wrapping the conversion in `try` and `except`, keeps one bad line from stopping the whole report.

### Typical workflow

A reliable CSV script follows the same steps every time. Open the file with `with` and `newline=""`. Create the reader. Read and remember the header. Loop over the rows. Convert the numeric fields with `int()` or `float()`. Update totals, counters or lists. After the loop, print or write the result. If the result goes to a new file, open it in a second `with` block with mode `"w"` and create a writer. Keeping reading and writing in separate blocks avoids mixing up the two file objects.

## How it works in practice

Create the file, then read it back:

```python
import csv

with open("servers.csv", "w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(["host", "cpu", "note"])
    w.writerow(["web1", 35, "ok"])
    w.writerow(["db1", 92, "hot, check"])
    w.writerows([["web2", 40, "ok"], ["web3", 55, "ok"]])
```

The file now contains five lines. The note `hot, check` was written in quotes automatically, so the line is `db1,92,"hot, check"`.

Reading it and finding the busy hosts:

```python
with open("servers.csv", "r", newline="", encoding="utf-8") as f:
    reader = csv.reader(f)
    header = next(reader)
    print(header)
    for row in reader:
        host = row[0]
        cpu = int(row[1])
        if cpu > 80:
            print(host, cpu, row[2])
```

The output is:

```
['host', 'cpu', 'note']
db1 92 hot, check
```

The note kept its comma, because the reader understood the quotes. `row[1]` was converted with `int()` before the comparison. Without the conversion, `"92" > 80` raises a `TypeError`.

The average, with the header skipped:

```python
total = 0
count = 0
with open("servers.csv", "r", newline="", encoding="utf-8") as f:
    reader = csv.reader(f)
    next(reader)
    for row in reader:
        total += int(row[1])
        count += 1
print(total, total / count)
```

The values 35, 92, 40 and 55 add up to 222, so the output is `222 55.5`.

Writing the summary with another delimiter:

```python
with open("summary.csv", "w", newline="") as f:
    csv.writer(f, delimiter=";").writerow(["average", 55.5])
```

The file contains `average;55.5`. Reading it back needs the same delimiter, `csv.reader(f, delimiter=";")`, and gives `[['average', '55.5']]`, with the number as a string.

Counting the lines with `len(list(reader))` includes the header, so a file with five lines gives 5, and 4 data rows. Empty fields show as empty strings: the line `1,,3` becomes `['1', '', '3']`.

### Reader and writer at a glance

| Task | Call |
|---|---|
| Read rows as lists | `csv.reader(f)` |
| Skip the header | `next(reader)` |
| Write one row | `writer.writerow(list)` |
| Write many rows | `writer.writerows(list_of_lists)` |
| Another separator | `delimiter=";"` |
| Open correctly | `open(path, newline="")` |

## Common pitfalls

- **Splitting CSV lines with `split(",")`.** Quoted commas break the result. Use `csv.reader`.
- **Forgetting that every field is a string.** Convert with `int()` or `float()` before arithmetic or comparison.
- **Processing the header as data.** Call `next(reader)` first.
- **Leaving out `newline=""`.** On some systems you get blank lines between rows in the output.
- **Using the wrong delimiter.** One column with the whole line means the file uses another separator.
- **Writing with mode `"w"` when you meant to add rows.** `"w"` erases the file. Use `"a"`.

## Exam focus

- Explain the structure of a CSV file: rows, fields, delimiter and header.
- Import `csv`, read rows with `csv.reader()`, and handle each row as a list of strings.
- Write data with `csv.writer()` using `writerow()` and `writerows()`.
- Process values read from a file, including conversion and the header row.
- Combine `with`, `open()` and the `csv` module safely.

## Summary

- A CSV file is a text table with one row per line and fields separated by a delimiter.
- `csv.reader(f)` yields each row as a list of strings, and it understands quoted fields.
- `csv.writer(f)` writes rows with `writerow()` and `writerows()`.
- Open CSV files with `newline=""` inside a `with` block.
- Numbers come back as text, so convert them before calculating.
- The header is an ordinary row. Skip it with `next(reader)`.
