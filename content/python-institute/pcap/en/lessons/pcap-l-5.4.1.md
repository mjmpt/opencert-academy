---
id: pcap-l-5.4.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.4.1]
lang: en
title: "Input and output terminology, streams and file modes"
summary: "Streams, file handles, sys.stdin, sys.stdout and sys.stderr, text versus binary modes, and the r, w, a, x, b, t and + mode characters."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python documentation)"
    checked: 2026-12-23
    expect: ["'x' for exclusive creation, and 'a' for appending", "It defaults to 'r' which means open for reading in text mode"]
  - url: https://docs.python.org/3/library/io.html
    title: "io: Core tools for working with streams (Python documentation)"
    checked: 2026-12-23
    expect: ["Text I/O expects and produces str objects", "There are three main types of I/O"]
  - url: https://docs.python.org/3/library/sys.html
    title: "sys: System-specific parameters and functions (Python documentation)"
    checked: 2026-12-23
    expect: ["stdin is used for all interactive input"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A file report needs byte-exact and text views

A nightly job reads a list of server names from a file, writes a summary report to another file, and prints a warning to the console when a server does not answer. The job failed last week. The report was empty, and the log showed a `TypeError` about str and bytes. The cause was a file opened in binary mode, while the code wrote a string. A second problem was a warning that appeared in the report file instead of on the console. Before you change the code, you need the vocabulary: what a stream is, which stream is the console, and what each mode character means. This lesson covers those terms and the mode letters that the exam asks you to recognise.

## Streams, modes, and decoding behavior

### Streams and file handles

A **stream** is a sequence of data that moves in one direction, from a source to a destination, or from a source into your program. Python exposes streams as objects with methods such as `read()` and `write()`. The data may come from a keyboard, a pipe, a network connection or a file on disk.

A **file handle** is the object that your program holds for an open file. The value returned by `open()` is a file object, and the name you bind it to is the handle. Use the handle to read and write. When you finish, close the handle, so that the operating system can release the file.

The reference describes three main types of I/O. **Text I/O** expects and produces `str` objects. **Binary I/O** expects and produces bytes-like objects, such as `bytes` and `bytearray`. The third type is a raw stream, which the reference explains separately. For the exam, focus on text and binary.

### The standard streams

The `sys` module provides three standard streams. The `sys` reference explains that `sys.stdin` is used for all interactive input. `sys.stdout` receives normal output, and `sys.stderr` receives error and diagnostic output. The `print()` function writes to `sys.stdout` by default. A warning written to `sys.stderr` still appears on the console, but it is separate from the normal output. If you redirect standard output to a file, the warnings can still appear on the console.

This separation is the reason the nightly job printed warnings to `sys.stderr`. The report file receives only the normal output.

### Text and binary modes

The built-in `open()` function takes a mode string. The reference says that the mode defaults to `'r'`, which means open for reading in text mode. The mode characters are:

- `r`: open for reading. The file must exist.
- `w`: open for writing. The file is truncated first, so old content is lost.
- `x`: open for exclusive creation. The call fails if the file already exists.
- `a`: open for appending. Writes go to the end of the file.
- `b`: binary mode. Reads return `bytes`, and writes need bytes.
- `t`: text mode. This is the default, so it is rarely written.
- `+`: update mode. The file is open for both reading and writing.

The reference says that in text mode, if the encoding is not specified, UTF-8 is used by default. It falls back to the locale encoding only when Python's UTF-8 mode is disabled. For binary mode, leave the encoding unspecified, because encodings do not apply to bytes.

## Open the same fixture in binary and text modes

The following script writes a text report, appends a line, and then reads the file back in binary mode. The comments state the expected result of each step.

```python
import sys

with open("report.txt", "w", encoding="utf-8") as f:    # text, truncates the file
    f.write("line one\n")

with open("report.txt", "a", encoding="utf-8") as f:    # text, appends at the end
    f.write("line two\n")

with open("report.txt", "rb") as f:                     # binary read
    data = f.read()

print(type(data).__name__)   # bytes
print(data)                  # b'line one\nline two\n'

print("normal output")                       # goes to sys.stdout
sys.stderr.write("warning: slow host\n")     # goes to sys.stderr
```

Trace the steps:

1. `open("report.txt", "w", encoding="utf-8")` opens the file for writing in text mode. If the file already has content, it is emptied. The `write` call stores `line one` and a newline.
2. The block ends, so the file is closed. The data is flushed to disk.
3. `open("report.txt", "a", encoding="utf-8")` opens the same file for appending. The old content stays, and `line two` and a newline are added at the end.
4. `open("report.txt", "rb")` opens the file in binary mode. `f.read()` returns the raw bytes, which is why the output starts with `b`.
5. `type(data).__name__` prints `bytes`.
6. `print(data)` prints the bytes object, including the escaped newline characters.
7. `print` writes the normal line to standard output. `sys.stderr.write` writes the warning to standard error. Redirecting standard output to a file would keep the warning on the console.

The next example shows the mode error from the scenario:

```python
with open("report.txt", "wb") as f:
    f.write("summary")          # TypeError: a str is not bytes
```

The file is opened in binary mode, so `write` expects bytes. The fix is to encode the text first, or to use text mode:

```python
with open("report.txt", "wb") as f:
    f.write("summary".encode("utf-8"))   # writes b'summary'

with open("report.txt", "w", encoding="utf-8") as f:
    f.write("summary")                   # writes the text
```

## Comparison: text mode versus binary mode

| Feature | Text mode (`"r"`, `"w"`, `"a"`) | Binary mode (`"rb"`, `"wb"`, `"ab"`) |
|---|---|---|
| Read result | `str` | `bytes` |
| Write argument | `str` | bytes-like object |
| Encoding | applies, UTF-8 is the usual choice | does not apply |
| Newline handling | converted for the platform | no conversion |
| Typical use | logs, reports, CSV, source code | images, archives, network packets |

## Read one report field as bytes and as decoded text

The [built-in open reference](https://docs.python.org/3/library/functions.html#open) distinguishes binary byte streams from text streams that decode data. Use the same scratch file in both modes to check what the report's length column measures.

```python
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as work:
    path = Path(work) / "label.txt"
    path.write_bytes("café".encode("utf-8"))
    with open(path, "rb") as source:
        bytes_value = source.read()
    with open(path, "r", encoding="utf-8") as source:
        text_value = source.read()
    assert len(bytes_value) == 5
    assert len(text_value) == 4
    assert bytes_value.decode("utf-8") == text_value
    print(len(bytes_value), len(text_value))
```

The text view decodes inputs to a string. That is where code-point indexing or case methods belong. The binary view exposes bytes, which is the one to use for a protocol-defined offset. The demonstration prints `5 4`. Opening a stream in binary mode does not take a text encoding argument. File extension and stream mode do not tell you how the bytes were originally produced. Check the producer format separately, and include a non-ASCII input in the test because an ASCII-only fixture can hide a confusion between the two lengths.

## Select the mode based on the source format

1. **Writing a str to a binary file.** Encode the text first, or open the file in text mode.
2. **Using `w` when you meant `a`.** `w` truncates the file before writing. Use `a` to keep the old content.
3. **Expecting `x` to overwrite.** `x` fails when the file exists. Use `w` to replace it.
4. **Sending warnings to standard output.** Diagnostics belong on `sys.stderr`, so that they do not mix with the report data.
5. **Forgetting that `r` needs an existing file.** Opening a missing file for reading raises an error. Use `w`, `a` or `x` to create it.

## Trace streams, modes, and decoding behavior for the exam

- Identify the stream that a `print` call or a `sys.stderr.write` call uses.
- Choose the mode letters that match a stated file operation, such as create only if missing, or append to a log.
- Predict the type returned by a read, and recognise the error when a str is written to a binary file.
- Explain the difference between a stream, a file handle and a file on disk.

## Review the streams, modes, and decoding behavior contract

- A stream moves data from a source to a destination, and a file handle is the object your program uses.
- `sys.stdin`, `sys.stdout` and `sys.stderr` are the standard streams. `print` writes to `sys.stdout`.
- The default mode is `'r'`, which means read in text mode.
- `w` truncates, `a` appends, `x` creates only when the file is missing, and `+` allows both reading and writing.
- Text mode works with `str`, and binary mode works with bytes-like objects.
- Keep diagnostics on `sys.stderr` so that they do not enter the data stream.
