---
id: pcap-l-5.4.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.4.2]
lang: en
title: "Reading and writing text files safely with with, read and write"
summary: "Opening files with the with statement, the read(), readline() and readlines() methods, writing text, and handling FileNotFoundError, PermissionError and UnicodeDecodeError."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python tutorial)"
    checked: 2026-12-23
    expect: ["It is good practice to use the with keyword when dealing", "f.readline() reads a single line from the file"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python documentation)"
    checked: 2026-12-23
    expect: ["exception FileNotFoundError", "exception UnicodeDecodeError"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Perform text and binary file operations safely"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A text report must preserve data and close each file

A log-review script reads an application log, counts the lines that start with `ERROR`, and writes the count to a summary file. The script runs on a build server. Last week it crashed in two ways. On one server the log file was missing, and the traceback showed a `FileNotFoundError` at the first line. On another server the script left the summary file half written, because an exception happened between the `open` call and the `close` call. The team asks for a version that closes every file, reports a missing log clearly, and reads the lines in a predictable way. This lesson covers the `with` statement, the three read methods, the write method, and the exceptions that file operations raise.

## Context-managed reads and writes

### Why the with statement matters

The Python tutorial says that it is good practice to use the `with` keyword when you work with file objects. The file is properly closed after its suite finishes, even if an exception is raised at some point. The tutorial also says that `with` is shorter than the equivalent `try` and `finally` code.

If you do not use `with`, you must call `close()` yourself. The tutorial warns that calling `write()` without `with` or `close()` can leave the arguments not completely written to disk, even if the program exits successfully. After a file is closed, any attempt to use it fails. The tutorial shows a `ValueError` with the text `I/O operation on closed file`.

The `with` statement also gives you a clear end of use. The file handle name still exists after the block, but the file is closed. You can check this with the `closed` attribute.

### Reading methods

The tutorial describes three reading methods:

- `read(size)` reads some data and returns it as a string in text mode or as bytes in binary mode. When `size` is omitted or negative, the whole file is read. At the end of the file, `read()` returns an empty string in text mode.
- `readline()` reads one line. The newline character is left at the end of the string, except on the last line when the file does not end in a newline. An empty string means the end of the file. A blank line is returned as `'\n'`.
- `readlines()` returns the remaining lines as a list. The tutorial also notes that `list(f)` gives the same result.

Iterating over the file object with a `for` loop reads one line at a time, which keeps memory use low for large logs.

### Writing text

The `write()` method takes a string in text mode and returns the number of characters written. It does not add a newline for you. Include `\n` at the end of each line when you need one line per record.

### Exceptions from file operations

The built-in exceptions page lists several types that file code raises. `FileNotFoundError` is raised when a file does not exist. `PermissionError` is raised when the operating system refuses the access. `FileExistsError` is raised when a file is created in exclusive mode and already exists. `UnicodeDecodeError` is raised when bytes cannot be decoded with the chosen text encoding.

The `OSError` exception has a `filename` attribute. The page says that for some functions, this attribute is the file name passed to the function. You can use it to build a clear message.

## Read a fresh file back with the specified encoding

The first part creates a sample log, then reads it with `readline()` and `readlines()`.

```python
with open("app.log", "w", encoding="utf-8") as f:
    f.write("INFO start\nERROR disk full\nINFO retry\nERROR timeout\n")

with open("app.log", encoding="utf-8") as f:
    first = f.readline()
    print(repr(first))           # 'INFO start\n'
    rest = f.readlines()
    print(len(rest))             # 3
    print(repr(rest[0]))         # 'ERROR disk full\n'
    print(f.readline())          # empty: the end of the file is reached
```

Trace the read:

1. The first `with` block writes four lines. Each line ends with `\n`. When the block ends, the file is closed.
2. The second `with` block opens the file for reading in text mode, with UTF-8 encoding.
3. `readline()` returns the first line, including its newline. The `repr` output shows `'INFO start\n'`.
4. `readlines()` returns the remaining three lines as a list. The position moves to the end of the file.
5. `rest[0]` is the second line of the file, so its `repr` is `'ERROR disk full\n'`.
6. A further `readline()` returns an empty string, because the end of the file has been reached. `print` shows a blank line.

The second part counts errors and handles a missing file:

```python
def count_errors(path):
    try:
        with open(path, encoding="utf-8") as f:
            lines = f.readlines()
    except FileNotFoundError as err:
        return f"cannot open {err.filename}"
    return sum(1 for line in lines if line.startswith("ERROR"))

print(count_errors("app.log"))        # 2
print(count_errors("missing.log"))    # cannot open missing.log
```

For `app.log`, the function reads four lines, and two of them start with `ERROR`. The generator expression inside `sum` returns 1 for each matching line, so the total is 2. For `missing.log`, the `open` call raises `FileNotFoundError` before the `with` block starts. The `except` clause catches it, and `err.filename` is `missing.log`. The `with` block was never entered, so there is no file to close.

The last part shows the write step in a `with` block, and the closed state after the block:

```python
with open("summary.txt", "w", encoding="utf-8") as out:
    out.write("errors: 2\n")

print(out.closed)     # True
```

The `write` call returns 10 here, which is the number of characters in `errors: 2\n`, but the value is not printed. The file is closed after the block, even if `write` had raised an error inside the block.

## Comparison: read methods

| Method | Returns | At end of file | Typical use |
|---|---|---|---|
| `read()` | one string with the whole file | empty string | small files |
| `readline()` | one line with its newline | empty string | reading a header or one record at a time |
| `readlines()` | a list of lines | empty list | short files where a list is needed |
| `for line in f` | one line per loop turn | loop ends | large logs |

## Preserve a blank line and detect end of file separately

The [Python tutorial's file methods](https://docs.python.org/3/tutorial/inputoutput.html#methods-of-file-objects) show that the newline remains on a line returned by `readline()` and that the empty string signals EOF. Adapt the documented example to a two-entry report with a blank line between records.

```python
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as work:
    path = Path(work) / "report.txt"
    with open(path, "w", encoding="utf-8") as output:
        output.write("first\n\nsecond\n")
    with open(path, encoding="utf-8") as source:
        assert source.readline() == "first\n"
        assert source.readline() == "\n"
        assert source.readline() == "second\n"
        assert source.readline() == ""
    assert source.closed
    print("verified")
```

The blank line is a newline string, whereas EOF is empty text. If you strip the line before checking whether a read reached end of file, both cases can look empty and stop a report early. Test the return of `readline()` before stripping for that reason. Iterating over the file object is another documented way to process lines without manually checking an EOF sentinel. Use a disposable file for write-mode exercises because opening an existing path in that mode truncates its contents.

## Do not mistake newline handling for missing data

1. **Using a file after the with block.** The file is closed. Reading or writing raises `ValueError`.
2. **Forgetting the newline in write.** `write` does not add `\n`, so the lines run together.
3. **Expecting readline to return None at the end.** It returns an empty string.
4. **Catching every error with a bare except.** Catch `FileNotFoundError` or `PermissionError` by name, so that real bugs still show.
5. **Reading the file and then reading it again without seeking.** The position stays at the end, so the second `read()` returns an empty string.

## Trace context-managed reads and writes for the exam

- Predict the output of `readline()`, `readlines()` and `read()` on a short file, including the value at the end of the file.
- Explain why a file opened in a `with` block is closed, even if an exception happens.
- Identify the exception that a missing file or a failed decode raises.
- Recognise the effect of `write` without a newline on the resulting file content.

## Review the context-managed reads and writes contract

- Use `with` for file objects, because the file is closed at the end of the block even after an error.
- `read()` returns text from the current position through the end when no size limit is given, `readline()` returns one line, and `readlines()` returns a list of the remaining lines.
- At the end of a file, `read` and `readline` return an empty string.
- `write` in text mode does not add a newline.
- `FileNotFoundError`, `PermissionError` and `UnicodeDecodeError` are common file exceptions.
- Catch file exceptions by name and use the `filename` attribute to report a missing file clearly.
