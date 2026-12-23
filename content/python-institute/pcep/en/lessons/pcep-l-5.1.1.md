---
id: pcep-l-5.1.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-5.1.1]
lang: en
title: "Reading and writing text files"
summary: "open() with modes r, w and a, reading with read, readline and iteration, writing and appending, the with statement, line endings, and the errors that file access can raise."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Reading and Writing Files", "with"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["open", "encoding"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["FileNotFoundError"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Production Incident: Deployment Log Wiped by `"w"` Mode
An operations engineer writes a script to append each release result to `events.log` and a companion report script to count `"FAILED"` entries at day's end. On the first test run, opening `events.log` with `"w"` wipes out the entire month's history before a single line is written, and a typo in the reader's filename crashes with `FileNotFoundError`. Safe file I/O rests on choosing the right mode (`"r"`, `"w"`, `"a"`), explicit UTF-8 encoding, and always using the `with` context manager.
:::

## Opening modes (`"r"`, `"w"`, `"a"`) and lifecycle flow

Built-in **`open(path, mode="r", encoding="utf-8")`** connects your program to an OS file relative to the **current working directory** (not necessarily the script's directory):

```oca-walkthrough
{
  "id": "pcep-l-5-1-1-file-flow",
  "mode": "flow",
  "title": "Python Text File Lifecycle Under a with Context Manager",
  "caption": "How open() selects file behavior by mode, tracks the sequential read/write cursor, and guarantees flush and close when exiting the with block.",
  "trademark": "Original OpenCert Academy instructional diagram based on Python 3 Input and Output documentation. Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    { "id": "open", "label": "with open(path, mode)", "sub": "encoding='utf-8'" },
    { "id": "mode", "label": "Mode Action", "sub": "r=read | w=TRUNCATE | a=append" },
    { "id": "io", "label": "Read / Write Cursor", "sub": "Moves forward sequentially" },
    { "id": "close", "label": "Auto Flush & Close", "sub": "Even if an exception fires" }
  ],
  "edges": [
    { "from": "open", "to": "mode" },
    { "from": "mode", "to": "io" },
    { "from": "io", "to": "close" }
  ],
  "steps": [
    {
      "active": ["open"],
      "label": "Step 1: Open with explicit encoding",
      "note": "Default mode is 'r'. Passing encoding='utf-8' ensures identical behavior on Linux, macOS, and Windows instead of relying on platform locale defaults."
    },
    {
      "active": ["mode"],
      "label": "Step 2: Mode determines existing-file behavior",
      "note": "'r' requires an existing file (else FileNotFoundError). 'w' immediately erases existing contents to 0 bytes or creates a new file. 'a' preserves existing data and positions writes at EOF."
    },
    {
      "active": ["io"],
      "label": "Step 3: Cursor advances with every read or write",
      "note": "Calling readline() advances the cursor so a subsequent readlines() returns only the remaining lines. Iterating 'for line in f:' streams one line at a time."
    },
    {
      "active": ["close"],
      "label": "Step 4: Exiting with flushes buffers and closes f",
      "note": "Leaving the with block automatically flushes buffered writes and closes the file descriptor, even if an exception occurred inside the block. Calling f.read() afterward raises ValueError."
    }
  ]
}
```

| Mode | Purpose | If file already exists | If file does not exist |
|---|---|---|---|
| **`"r"`** | Read (default) | Opens at start (byte 0) | Raises **`FileNotFoundError`** |
| **`"w"`** | Write | **Truncates (erases) to 0 bytes immediately** | Creates empty file |
| **`"a"`** | Append | Preserves data; writes at end | Creates empty file |

## Reading methods and trailing newline (`\n`) handling

| Operation | Return value | Best used when |
|---|---|---|
| `f.read()` | Entire remaining file as one **`str`** | Small config/text files |
| `f.readline()` | Next single line **including `\n`** (`""` at EOF) | Reading a header line before processing the rest |
| `f.readlines()` | **`list`** of all remaining line strings (each with `\n`) | Small files when you need index access |
| `for line in f:` | Yields one line string at a time | **Large log files** (constant low memory usage) |

Because every line returned from a file **retains its trailing `\n`**, passing `line` straight to `print(line)` prints an extra blank line (file `\n` + `print()`'s default `\n`). Strip line endings with **`line.rstrip("\n")`** or **`line.strip()`**.

## Writing strings and automatic closing with `with`

- **`f.write(text)`** requires a **`str`** and writes **no automatic newline**; append `"\n"` yourself. Passing an `int` (`f.write(42)`) raises **`TypeError`**, so convert via `str()` or an f-string.
- **`f.writelines(list_of_str)`** writes each string back-to-back, also adding **no** newlines.
- Always open files inside **`with open(...) as f:`**: Python guarantees `f.close()` runs upon leaving the block (even if an exception interrupts the body), flushing write buffers and preventing leaked file descriptors. Attempting I/O on a closed file afterward raises **`ValueError: I/O operation on closed file`**.

## Practical log writer, failure counter, and error handling

```python
# 1. Append deployment events safely (preserves prior history)
with open("events.log", "a", encoding="utf-8") as f:
    f.write("deploy web1 OK\n")
    f.write("deploy web2 FAILED\n")
    f.write("deploy db1 OK\n")

# 2. Stream line-by-line and count failures without loading the whole file
failed = 0
with open("events.log", "r", encoding="utf-8") as f:
    for line in f:
        clean = line.strip()
        if "FAILED" in clean:
            failed += 1
print("Failures:", failed)      # Failures: 1

# 3. Cursor advances across consecutive reads
with open("events.log", "r", encoding="utf-8") as f:
    first = f.readline()        # 'deploy web1 OK\n'
    rest = f.readlines()        # remaining 2 lines -> len(rest) == 2

# 4. Guard against missing files
try:
    with open("missing.log", "r", encoding="utf-8") as f:
        data = f.read()
except FileNotFoundError:
    data = ""
```

### Common file I/O exceptions

| Exception | Cause |
|---|---|
| `FileNotFoundError` | Path does not exist when opening with `"r"` (or parent folder missing) |
| `PermissionError` | OS denied read or write access to that file/folder |
| `IsADirectoryError` | Path points to a directory instead of a file |
| `ValueError` | Reading or writing after the file is closed |
| `TypeError` | Passing non-string (e.g., `int`) to `f.write()` |
| `io.UnsupportedOperation` | Calling `.read()` on `"w"` file or `.write()` on `"r"` file |

:::predict Predict before running: what happens after these lines execute on an existing 50-line file `events.log`?
```python
with open("events.log", "w", encoding="utf-8") as f:
    f.write("reset")
```
All 50 previous lines are **erased**, and `events.log` now contains only the 5 characters `reset` (with no trailing newline). Opening with `"a"` instead of `"w"` would have preserved the 50 lines and appended `reset` to the end.
:::

## Verify append behavior on a scratch file

The [Python tutorial example for reading and writing files](https://docs.python.org/3/tutorial/inputoutput.html#reading-and-writing-files) uses `with open(...)` and then checks `f.closed` after the block. The [built-in open reference](https://docs.python.org/3/library/functions.html#open) explains the file modes and encoding parameter. The following report example applies the documented structure to a fresh directory that is removed when the program exits the temporary directory block. Run this in CPython; the browser diagram models file operations.

```python
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as temporary:
    path = Path(temporary) / "shift.log"
    with open(path, "w", encoding="utf-8") as log:
        log.write("1 opened\n")
    with open(path, "a", encoding="utf-8") as log:
        log.write("2 checked\n")
    with open(path, encoding="utf-8") as log:
        first = log.readline()
        remainder = log.read()
        assert log.readline() == ""
    assert log.closed
    assert first == "1 opened\n"
    assert remainder == "2 checked\n"
    print(first.strip(), remainder.strip(), sep=" | ")
```

The first open creates a new file for the exercise and the first write adds a newline explicitly. The second open appends and keeps the existing line. The final open omits the mode, so it uses text reading by default. After `readline()`, the file position is after the first line. Reading without a size then returns all remaining text, including the second newline. The following read occurs at the end of the file and returns an empty string. A blank line in the middle is represented by a newline string instead. The last line prints `1 opened | 2 checked`.

| Step | Mode | Result for this file |
|---|---|---|
| First write | `"w"` | Opens an empty file for the initial record |
| Second write | `"a"` | Preserves the first line and appends the second |
| Verify the saved records | Default `"r"` | Reads the existing text |
| After context exit | Closed | The handle has closed automatically |

Run the exercise again with the second open changed to write mode in the same disposable directory. The old first line would be truncated at open, and the first-record assertion would catch it. A different test can omit the newline from the first record and check how adjacent write calls then produce a single line. This distinguishes opening-mode problems from formatting problems. Use a temporary or test file for both experiments because mode `"w"` can clear an existing report before any new text is written.

Keep the chosen encoding visible at the point where you open the file. The default encoding can depend on configuration or platform. If the file owner specifies UTF-8, setting it in both the writer and reader makes this example's format explicit. Confirm that a record with multibyte text still reads back as the same Python string.

Also test whether the file exists before the intended run. Opening an absent path in read mode raises `FileNotFoundError`, while opening it for writing or appending can create it if the directory exists and permits writes. The example creates the directory first and uses a known file name. If the file owner needs to keep the last approved report until a replacement is ready, write the candidate to a different file during tests and check it before replacing the approved copy.

:::warning Common text file I/O traps on PCEP-30-03
- **Opening an existing log in `"w"` mode**: wipes the file immediately on `open()`, even before `.write()` runs; use `"a"` to append.
- **Forgetting `"\n"` in `f.write()`**: consecutive writes glue together on a single line (`"a""b"` -> `"ab"`).
- **Double-spaced output when printing lines from `for line in f:`**: strip the file's trailing `\n` using `line.strip()` or `line.rstrip("\n")`.
- **Reading from `f` outside the `with` block**: `f` is already closed, raising `ValueError`.
- **Calling `f.read()` twice expecting the same text**: the first `f.read()` advances the cursor to EOF, so the second `f.read()` returns `""`.
:::

:::exam-lens PCEP objective 5.1.1 text file checklist
- Contrast modes `"r"` (read, default, `FileNotFoundError`), `"w"` (truncate/create), and `"a"` (append/create) and pass `encoding="utf-8"`.
- Compare `read()`, `readline()`, `readlines()`, and streaming `for line in f:`, tracking cursor movement and trailing `\n`.
- Write strings with explicit `\n`, manage cleanup automatically via `with open(...) as f:`, and identify `FileNotFoundError`, `PermissionError`, `ValueError` (closed file), and `TypeError` (`write(int)`).
:::
