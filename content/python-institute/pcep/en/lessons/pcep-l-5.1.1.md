---
id: pcep-l-5.1.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-5.1.1]
lang: en
title: "Reading and writing text files"
summary: "open() with modes r, w and a, reading with read, readline and iteration, writing and appending, the with statement, line endings, and the errors that file access can raise."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Reading and Writing Files", "with"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["open", "encoding"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["FileNotFoundError"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An operations team wants a script that appends a line to `events.log` every time a deployment finishes, and another script that reads the same file at the end of the day and counts the lines with the word `FAILED`. The first test erases the whole log, because the file was opened in the wrong mode. The second test crashes on a typo in the file name. Working with files comes down to a few functions and one safe habit: open the file in the right mode, and let `with` close it.

## What you need to know

### Opening a file

The built-in `open()` function connects your program to a file. Its two main arguments are the **path** and the **mode**:

```python
f = open("events.log", "r")
```

The result is a **file object**. A relative path such as `"events.log"` is looked up from the **current working directory** of the program, not from the folder of the script. For text files, pass `encoding="utf-8"` so that the result does not depend on the system's default, for example `open("events.log", "r", encoding="utf-8")`.

### File modes

| Mode | Meaning | If the file exists | If the file does not exist |
|---|---|---|---|
| `"r"` | Read (the default) | Opens at the start | `FileNotFoundError` |
| `"w"` | Write | **Erases the content** | Creates it |
| `"a"` | Append | Keeps content, writes at the end | Creates it |

The mode `"w"` is the most dangerous: it truncates the file to zero length at the moment of opening, before you write anything. Use `"a"` when you want to add to the end.

### Reading

| Method | What it returns |
|---|---|
| `f.read()` | The whole file as one string |
| `f.readline()` | The next line, including its `\n`. An empty string at the end of the file |
| `f.readlines()` | A list of all lines |
| `for line in f:` | One line at a time, memory-friendly |

The line ending `\n` is part of each line you read, so `print(line)` shows an extra blank line. Use `line.strip()` or `line.rstrip("\n")` to remove it. Reading a large file with a `for` loop is the best habit, because only one line is in memory at a time.

### Writing and appending

`f.write(text)` writes a **string**, and it does not add a new line for you. Add `"\n"` yourself. Passing a number raises a `TypeError`, so convert it first with `str()` or an f-string. `f.writelines(list_of_strings)` writes several strings, and also adds no line breaks. Written data may stay in a buffer until the file is closed or flushed.

### The with statement

Every opened file should be **closed**. If you forget, data can be lost and resources stay locked. The `with` statement does it automatically, even when an exception occurs in the block:

```python
with open("events.log", "r", encoding="utf-8") as f:
    content = f.read()
```

The file object is called `f` inside the block, and Python closes it when the block ends. After the block the file is closed, and reading from it raises a `ValueError`. Using `with` is the recommended way to work with files.

### Common errors

| Error | Cause |
|---|---|
| `FileNotFoundError` | The file in mode `"r"` does not exist, or the folder in the path is wrong |
| `PermissionError` | No right to read or write that path |
| `IsADirectoryError` | The path names a folder |
| `ValueError` | Operation on a closed file |
| `TypeError` | `write()` got something other than a string |
| `io.UnsupportedOperation` | Reading a file opened with `"w"`, or writing to one opened with `"r"` |

Wrap the open in `try` and `except FileNotFoundError` when a missing file is an expected situation.

## How it works in practice

Appending an event, and reading the log back (the examples assume the file is in the current folder):

```python
with open("events.log", "a", encoding="utf-8") as f:
    f.write("deploy web1 OK\n")
    f.write("deploy web2 FAILED\n")
    f.write("deploy db1 OK\n")

with open("events.log", "r", encoding="utf-8") as f:
    for line in f:
        print(line.strip())
```

The output is the three lines `deploy web1 OK`, `deploy web2 FAILED` and `deploy db1 OK`. Each `write` adds its own `\n`. Without `strip()`, `print` would show a blank line after each line, because the `\n` from the file and the `\n` from `print` add up.

Counting failures:

```python
failed = 0
with open("events.log", "r", encoding="utf-8") as f:
    for line in f:
        if "FAILED" in line:
            failed += 1
print(failed)
```

This prints `1`.

The three read methods on the same file:

```python
with open("events.log", "r", encoding="utf-8") as f:
    first = f.readline()
    rest = f.readlines()

print(repr(first))
print(len(rest))
```

The first call returns `'deploy web1 OK\n'`. The second returns the remaining lines as a list, so `len(rest)` is `2`. The file position moves forward with each read, so `readlines()` starts where `readline()` stopped. The output is `'deploy web1 OK\n'` and `2`.

Overwriting by mistake, and the effect of `"w"`:

```python
with open("events.log", "w", encoding="utf-8") as f:
    f.write("new day\n")
```

After this block the file contains only `new day`. The three earlier lines are gone. The mode `"a"` would have kept them.

Handling a missing file:

```python
try:
    with open("evnts.log", "r", encoding="utf-8") as f:
        data = f.read()
except FileNotFoundError:
    print("File not found")
    data = ""
```

The typo in the file name raises `FileNotFoundError`. The handler prints a message and the script goes on with empty data.

Writing numbers:

```python
count = 3
with open("count.txt", "w", encoding="utf-8") as f:
    f.write(str(count) + "\n")
    f.write(f"total={count * 10}\n")
```

The file holds `3` and `total=30`. Writing `f.write(count)` directly would raise `TypeError`.

### Choosing the mode

| Goal | Mode |
|---|---|
| Read an existing file | `"r"` |
| Create or replace a file | `"w"` |
| Add lines to an existing log | `"a"` |

## Common pitfalls

- **Opening with `"w"` to add data.** It erases the file. Use `"a"`.
- **Forgetting `\n` after `write()`.** All the text lands on one line.
- **Printing lines without stripping.** Each line already ends in `\n`, so you get blank lines.
- **Not closing the file.** Use `with`, which closes it even if an error occurs.
- **Writing a number directly.** `write(5)` raises `TypeError`. Use `str(5)`.
- **Relying on the current folder by accident.** A relative path depends on where the program was started. Check the working directory when a file is "not found".

## Exam focus

- Open text files with `"r"`, `"w"` and `"a"`, and say what each mode does to existing content.
- Read data with `read()`, `readline()`, `readlines()` and by iterating over the file.
- Write and append text, and remember that line endings are your job.
- Use `with` to manage file access safely.
- Recognize `FileNotFoundError`, `PermissionError` and the errors for wrong operations.

## Summary

- `open(path, mode)` returns a file object. The default mode is `"r"`.
- `"w"` erases existing content, `"a"` appends, and `"r"` needs an existing file.
- Reading a line keeps its `\n`, and writing needs strings with explicit `\n`.
- Iterating over the file reads one line at a time.
- `with open(...) as f:` closes the file automatically.
- A missing file raises `FileNotFoundError`, which `try` and `except` can handle.
