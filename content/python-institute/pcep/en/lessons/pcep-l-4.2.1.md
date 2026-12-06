---
id: pcep-l-4.2.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-4.2.1]
lang: en
title: "Exceptions and the common built-in errors"
summary: "What an exception is, how it interrupts the program, how to read a traceback, and which operations raise ValueError, TypeError, ZeroDivisionError, IndexError, KeyError and NameError."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Exceptions", "Syntax Errors"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["ZeroDivisionError", "ValueError", "TypeError", "IndexError", "KeyError", "NameError"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["exception"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A nightly script reads a list of server names and CPU readings, divides the total by the number of servers and prints the average. On a quiet weekend the list is empty and the job dies with a long message that ends in `ZeroDivisionError`. On Monday a reading arrives as `"n/a"` and the job dies again, with a different last line. The on-call engineer must read both messages and say what caused each. This lesson explains what an exception is and which built-in exceptions you will meet most often.

## What you need to know

### What an exception is

An **exception** is an object that Python creates when something goes wrong while the program is **running**. It signals that the current operation cannot be completed. Exceptions are different from syntax errors: a syntax error is found before the program starts, while an exception appears during execution, in code that is grammatically correct.

When an exception is raised, the normal flow stops **immediately**. The rest of the current block is skipped, Python looks for code that handles the exception, and if none exists, the program ends and prints a **traceback**. Any statement after the failing line, in the same block, never runs.

```python
print("before")
print(10 / 0)
print("after")
```

The first line prints `before`. The second raises `ZeroDivisionError`. The third never runs.

### Reading a traceback

A traceback lists the chain of calls that led to the error, with the file name and line number of each step. Read it from the **bottom**. The last line has two parts: the **name of the exception** and a short **message**, for example `ZeroDivisionError: division by zero`. The line above it shows the statement that failed. The lines further up show which function called which.

### The common built-in exceptions

The exam focuses on six. Each one has a typical cause.

| Exception | Typical cause | Example |
|---|---|---|
| `ValueError` | The type is right but the value is not acceptable | `int("abc")`, `float("n/a")` |
| `TypeError` | An operation is applied to the wrong type | `"5" + 3`, `len(42)` |
| `ZeroDivisionError` | Division or modulo by zero | `10 / 0`, `7 % 0`, `7 // 0` |
| `IndexError` | A sequence index is out of range | `[1, 2, 3][5]`, `"abc"[10]` |
| `KeyError` | A dictionary key does not exist | `{"a": 1}["b"]` |
| `NameError` | A name was never defined (or is misspelled) | `print(totl)` |

A few more appear soon in the course: `FileNotFoundError` when a file does not exist, and `AttributeError` when an object has no such attribute. All of them are **classes** arranged in a hierarchy, with `Exception` near the top, so `except Exception` catches almost everything. `KeyError` and `IndexError` also belong to a common parent, `LookupError`.

### How to tell ValueError from TypeError

This pair is the most commonly confused. Ask what is wrong.

- If the **kind** of object is wrong for the operation, it is a `TypeError`. `int([1, 2])` fails because a list cannot be turned into an integer in any way. `"a" + 1` fails because text and numbers cannot be added.
- If the kind is acceptable but the **content** is not, it is a `ValueError`. `int("abc")` accepts a string, which is the right kind of argument, but the characters do not form a number.

### Exceptions in the flow of the program

An exception travels **up** the chain of calls. If a function raises it and does not handle it, the function that called it gets the chance, then the next one, up to the top of the program. At the top, Python prints the traceback and stops. This is why one failing line in a helper can end an entire script. The next lesson shows how to catch an exception and keep the program running.

## How it works in practice

Each of the six exceptions, produced on purpose in the interactive interpreter:

```python
>>> int("abc")
ValueError: invalid literal for int() with base 10: 'abc'
>>> "5" + 3
TypeError: can only concatenate str (not "int") to str
>>> 10 / 0
ZeroDivisionError: division by zero
>>> [1, 2, 3][5]
IndexError: list index out of range
>>> {"a": 1}["b"]
KeyError: 'b'
>>> print(totl)
NameError: name 'totl' is not defined
```

Only the last line of each traceback is shown here. The message texts can vary a little between Python versions, but the exception names are stable.

The scenario script:

```python
readings = []
total = sum(readings)
average = total / len(readings)
print("Average:", average)
```

With an empty list, `len(readings)` is `0`, and `total / 0` raises `ZeroDivisionError`, so the last `print` never runs. The cause is not a coding typo. It is an input that the code did not expect.

The second problem, the reading `"n/a"`:

```python
value = float("n/a")
```

raises `ValueError: could not convert string to float: 'n/a'`. The argument is a string, which `float()` accepts as a kind, but the content cannot be a number.

An exception in the middle of a loop stops the loop:

```python
for text in ["4", "7", "x", "9"]:
    print(int(text) * 2)
```

The output is `8` and `14`. At the third item, `int("x")` raises `ValueError`, and the item `"9"` is never processed.

A traceback with two levels:

```python
def average(values):
    return sum(values) / len(values)

def report(values):
    return average(values)

report([])
```

The traceback lists `report([])` at the top level, then the call to `average(values)` inside `report`, then the line in `average` where the division happened. The last line is `ZeroDivisionError: division by zero`. The fix is at the bottom of the chain, where the bad value appears, or in the function that decides what to do about an empty list.

### Matching the cause to the exception

| What the code did | Exception |
|---|---|
| Converted `"3.7"` with `int()` | `ValueError` |
| Added a string and an integer | `TypeError` |
| Divided by a variable that held `0` | `ZeroDivisionError` |
| Used `items[len(items)]` | `IndexError` |
| Read `config["host"]` when only `"hostname"` exists | `KeyError` |
| Used a variable before assigning it | `NameError` |
| Called `len(5)` | `TypeError` |
| Called `int(None)` | `TypeError` |

## Common pitfalls

- **Calling every runtime error a syntax error.** Syntax errors stop the program before it starts. Exceptions happen while it runs.
- **Reading the traceback from the top.** The error name and message are at the bottom.
- **Mixing up `ValueError` and `TypeError`.** Wrong kind of object means `TypeError`. Right kind with unacceptable content means `ValueError`.
- **Using `items[len(items)]`.** The last valid index is one less than the length.
- **Assuming a dictionary returns `None` for a missing key.** Brackets raise `KeyError`. Only `get()` returns `None`.
- **Dividing by a count that can be zero.** Check for an empty list first, or handle the exception.

## Exam focus

- Explain what an exception is and that it interrupts the normal flow of the program.
- Recognize `ValueError`, `TypeError`, `ZeroDivisionError`, `IndexError`, `KeyError` and `NameError` from a short snippet.
- Relate each exception to the operation that causes it.
- Read the last line of a traceback to find the exception name.
- Predict which lines run before an exception stops a block.

## Summary

- An exception is raised at run time when an operation cannot be completed, and it stops the normal flow.
- An unhandled exception ends the program and prints a traceback. Read it from the bottom.
- `ValueError` is a bad value of the right type, and `TypeError` is a wrong type.
- `ZeroDivisionError`, `IndexError`, `KeyError` and `NameError` have clear causes: zero divisor, bad index, missing key, unknown name.
- Exceptions travel up the call chain until something handles them.
- Syntax errors are different, because they are found before the program runs.
