---
id: pcap-l-5.4.3
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.4.3]
lang: en
title: "Navigating and changing the filesystem with pathlib"
summary: "Path objects, the slash operator, relative and absolute paths, iterdir(), read_text(), write_text(), read_bytes() and write_bytes(), and the rules for joining paths."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/pathlib.html
    title: "pathlib: Object-oriented filesystem paths (Python documentation)"
    checked: 2026-12-23
    expect: ["The slash operator helps create child paths", "If the argument is an absolute path, the previous path is ignored.", "The children are yielded in arbitrary order"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python documentation)"
    checked: 2026-12-23
    expect: ["'x' for exclusive creation, and 'a' for appending"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Navigate and manipulate the filesystem using pathlib"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A cleanup job needs predictable paths

A backup script keeps one folder per day under a `reports` folder. Each day it writes a summary file and a binary image of the dashboard. A cleanup step must list the files that exist for the current month, read the summaries and print their first line. The first version builds paths by joining strings with `+` and `os.path.join` in several places. A bug appears when one configuration value starts with a slash. The path then points to the root of the disk, not to the `reports` folder, and the script writes a file in the wrong place. The team asks for a version that builds paths with `pathlib`, reads and writes text and bytes through path methods, and makes the relative and absolute cases clear.

## Path objects and scoped filesystem operations

### Path objects

The `pathlib` reference describes `Path` as an object-oriented way to work with filesystem paths. A `Path` object represents a file or a folder, and it provides methods for reading, writing, listing and testing. You create one by calling `Path` with a string, such as `Path("reports")`.

The reference describes two families of path classes: pure paths, which do no I/O, and concrete paths, which can access the filesystem. `Path` is a concrete path. The methods that read and write files belong to concrete paths.

### Combining paths with the slash operator

The reference says that the slash operator helps create child paths, in the same way as `os.path.join()`. `Path("reports") / "2026-12-08.txt"` gives a path to a file inside `reports`. The left side must be a path, and the right side can be a string or another path.

If the right side is an absolute path, the previous path is ignored. The reference states this rule. `Path("reports") / "/tmp/data"` therefore gives `/tmp/data`, not a folder inside `reports`. This is the cause of the bug in the scenario.

### Relative and absolute paths

A relative path is resolved from the current working directory. An absolute path starts from the root of the filesystem, such as `/` on Linux or a drive letter on Windows. `Path.is_absolute()` returns `True` for absolute paths. A script that depends on the working directory can behave differently when it is started from another folder, so decide early whether a path should be relative or absolute.

### Listing and naming

The `iterdir()` method yields the children of a directory as path objects. The reference states that the children are yielded in arbitrary order, and that the special entries `.` and `..` are not included. If you need a stable order, call `sorted()` on the result.

A `Path` object has properties such as `name`, `stem`, `suffix` and `parent`. The `name` is the final part of the path, `suffix` is the last extension, and `stem` is the name without the final suffix.

### Reading and writing through pathlib

The reference documents these convenience methods:

- `read_text()` and `write_text()` work with text, and accept `encoding`.
- `read_bytes()` and `write_bytes()` work with bytes.

These methods open and close the file for you, so you do not need a `with` block for simple reads and writes. For streaming large files, the `open()` method of `Path` gives a file object, and then the `with` statement is the right tool.

The `mkdir()` method creates a directory. By default it raises `FileExistsError` if the directory already exists. With `exist_ok=True`, the call succeeds when the directory is already there.

## Create, replace, and inspect scratch files

The first example creates a folder, writes a text summary, and reads it back.

```python
from pathlib import Path

base = Path("reports")
base.mkdir(exist_ok=True)

daily = base / "2026-12-08.txt"
daily.write_text("ok\n", encoding="utf-8")

print(daily)                          # reports/2026-12-08.txt on Linux
print(daily.read_text(encoding="utf-8"))   # ok
print(daily.name, daily.suffix, daily.stem)  # 2026-12-08.txt .txt 2026-12-08
print(daily.parent)                   # reports
```

Trace the steps:

1. `Path("reports")` creates a relative path object. `mkdir(exist_ok=True)` creates the folder if it is missing. If the folder exists, nothing happens and no error is raised.
2. `base / "2026-12-08.txt"` joins the two parts. The result is a child path inside `reports`.
3. `write_text` opens the file in text mode with UTF-8 encoding, writes `ok` and a newline, and closes the file.
4. `print(daily)` shows the path. The separator is `/` on Linux, and Windows would show a backslash.
5. `read_text` returns the content as a string.
6. `name` is the whole file name, `suffix` is `.txt`, and `stem` is the name without the suffix. `parent` gives the folder.

The second example lists the folder, reads and writes binary data, and shows the absolute-path rule:

```python
image = base / "dashboard.bin"
image.write_bytes(b"\x89PNG")
print(image.read_bytes())             # b'\x89PNG'

names = sorted(p.name for p in base.iterdir())
print(names)                          # ['2026-12-08.txt', 'dashboard.bin']

print(daily.is_absolute(), Path("/tmp").is_absolute())   # False True

print(Path("reports") / "/tmp/data")  # /tmp/data
```

The `iterdir()` call returns children in arbitrary order, so `sorted()` makes the output stable. Notice that the last line does not produce `reports/tmp/data`. The right side starts with a slash, so the path becomes absolute and the left side is ignored.

The bug in the scenario is fixed by checking for absolute values before joining, or by stripping the leading slash from configuration values:

```python
setting = "/2026-12-08.txt"

unsafe = Path("reports") / setting
print(unsafe)                          # /2026-12-08.txt

safe = Path("reports") / setting.lstrip("/")
print(safe)                            # reports/2026-12-08.txt
```

The `lstrip` call removes the leading slash from the string before joining, so the result stays inside `reports`.

## Comparison: pathlib methods and their uses

| Task | pathlib method | Notes |
|---|---|---|
| Join path parts | `base / "name"` | an absolute right side replaces the left side |
| Read text | `read_text(encoding=...)` | returns `str` |
| Write text | `write_text(data, encoding=...)` | takes a `str` |
| Read bytes | `read_bytes()` | returns `bytes` |
| Write bytes | `write_bytes(data)` | takes a bytes-like object |
| List a folder | `iterdir()` | arbitrary order, use `sorted()` |
| Create a folder | `mkdir(exist_ok=True)` | fails on an existing folder unless `exist_ok` is true |

## Verify the destination after a local rename

The [pathlib basic-use examples](https://docs.python.org/3/library/pathlib.html#basic-use) use Path objects to navigate and read files. The [Path.rename reference](https://docs.python.org/3/library/pathlib.html#pathlib.Path.rename) gives the renamed Path return and documents destination behavior. Use a fresh directory for this move so nothing outside the example can be overwritten.

```python
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as work:
    reports = Path(work) / "reports"
    reports.mkdir()
    candidate = reports / "candidate.txt"
    candidate.write_text("verified", encoding="utf-8")
    final = candidate.rename(reports / "approved.txt")
    assert not candidate.exists()
    assert final.read_text(encoding="utf-8") == "verified"
    assert final.name == "approved.txt"
    print(final.name)
```

This fixture avoids a collision by starting with an absent destination. It explicitly builds both paths under the same scratch directory. A relative rename target is interpreted relative to the process's working directory, so an unqualified destination name could land outside the intended reports folder. Building the target from `reports` preserves the known location. Before using a rename to replace a real file, establish the target platform's collision behavior or use the documented operation matching the replacement policy. The assertions compare both names and the new contents so a move to an unintended directory cannot appear successful.

## Resolve path operations inside the intended directory

1. **Joining a string that starts with a slash.** The result is absolute, and the base folder is ignored.
2. **Expecting iterdir to be sorted.** The order is arbitrary. Sort the names when the output must be stable.
3. **Writing bytes with write_text.** Use `write_bytes` for binary data, and `write_text` for `str` values.
4. **Expecting mkdir to succeed silently.** Without `exist_ok=True`, an existing folder raises `FileExistsError`.
5. **Mixing up name and stem.** `name` keeps the suffix, and `stem` removes only the final suffix.

## Trace path objects and scoped filesystem operations for the exam

- Predict the result of joining two paths with the slash operator, including an absolute right side.
- Distinguish relative and absolute paths, and state which one `is_absolute()` reports as absolute.
- Choose the right `pathlib` method for reading or writing text or bytes.
- Trace the output of `name`, `suffix`, `stem` and `parent` for a given path.

## Review the path objects and scoped filesystem operations contract

- `Path` objects represent files and folders, and `/` joins path parts.
- An absolute right side replaces the left side when joining.
- `read_text`, `write_text`, `read_bytes` and `write_bytes` handle whole files in one call.
- `iterdir()` yields children in arbitrary order, and `sorted()` gives a stable listing.
- `mkdir(exist_ok=True)` creates a folder and accepts an existing one.
- Use `name`, `stem`, `suffix` and `parent` to take a path apart.
