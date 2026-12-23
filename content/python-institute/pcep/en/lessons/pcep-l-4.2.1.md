---
id: pcep-l-4.2.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-4.2.1]
lang: en
title: "Exceptions and the common built-in errors"
summary: "What an exception is, how it interrupts the program, how to read a traceback, and which operations raise ValueError, TypeError, ZeroDivisionError, IndexError, KeyError and NameError."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Exceptions", "Syntax Errors"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["ZeroDivisionError", "ValueError", "TypeError", "IndexError", "KeyError", "NameError"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["exception"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief On-Call Alert: Two Nightly Metric Crashes With Different Tracebacks
A nightly script averages CPU readings across servers. On Sunday morning the host list is empty and the job terminates with `ZeroDivisionError`. On Monday a sensor outputs `"n/a"` and the job halts with `ValueError`. Neither crash is a syntax mistake: both are **runtime exceptions** triggered by valid Python code encountering unexpected data. Reading a traceback from the bottom up and matching symptoms to Python's six core built-in exception classes lets you diagnose crashes in seconds.
:::

## Syntax errors vs runtime exceptions

- A **`SyntaxError`** is detected **before execution starts** while Python parses the source file (missing `:`, unclosed `(`, invalid keyword placement). Line 1 never runs.
- A **runtime exception** occurs **during execution** of grammatically valid code when an operation cannot succeed (`10 / 0`, `int("n/a")`, `items[99]`). The instant an exception is raised, normal execution stops, all remaining lines in the current block are skipped, and Python unwinds the call stack looking for a handler.

## How exceptions propagate up the call stack

```oca-walkthrough
{
  "id": "pcep-l-4-2-1-stack-flow",
  "mode": "flow",
  "title": "Exception Propagation and Traceback Unwinding",
  "caption": "Watch how an unhandled exception inside average() skips remaining lines, unwinds through report() to top-level code, and prints a bottom-up traceback.",
  "trademark": "Original OpenCert Academy instructional diagram based on Python 3 Errors and Exceptions documentation. Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    { "id": "main", "label": "Top-Level Caller", "sub": "report([])" },
    { "id": "rep", "label": "report(values)", "sub": "calls average(values)" },
    { "id": "avg", "label": "average(values)", "sub": "sum(values) / len(values)" },
    { "id": "raise", "label": "ZeroDivisionError", "sub": "Raised on / 0" },
    { "id": "tb", "label": "Traceback Printed", "sub": "Read bottom line first" }
  ],
  "edges": [
    { "from": "main", "to": "rep" },
    { "from": "rep", "to": "avg" },
    { "from": "avg", "to": "raise" },
    { "from": "raise", "to": "tb" }
  ],
  "steps": [
    {
      "active": ["main", "rep"],
      "label": "Step 1: Call chain pushes stack frames",
      "note": "Top-level code calls report([]), which calls average([]). Python tracks each active file name and line number on the call stack."
    },
    {
      "active": ["avg", "raise"],
      "label": "Step 2: Failing expression raises exception object",
      "note": "len([]) evaluates to 0, so sum([]) / 0 immediately raises ZeroDivisionError. Any statements after that division inside average() never run."
    },
    {
      "active": ["rep", "main"],
      "label": "Step 3: Unhandled exception bubbles up callers",
      "note": "Because average() has no matching try/except, Python exits average() and gives report() a chance, then top-level code."
    },
    {
      "active": ["tb"],
      "label": "Step 4: Program terminates with a traceback",
      "note": "With no handler at top level, Python prints every stack frame oldest-first and places the exact exception class and message on the very last line."
    }
  ]
}
```

Always read a Python traceback **from the bottom line upward**:
1. **Last line**: exact exception class (`ZeroDivisionError`) and human-readable reason (`division by zero`).
2. **Line directly above it**: the exact source line where the failure occurred.
3. **Lines above that**: the call chain leading into that failing line.

## The six core built-in exceptions on PCEP-30-03

| Exception | Root cause | Concrete triggers |
|---|---|---|
| **`ValueError`** | Right argument **type**, invalid **content/value** | `int("abc")`, `int("3.7")`, `float("n/a")`, `math.sqrt(-4)` |
| **`TypeError`** | Operation applied to an incompatible **type** | `"5" + 3`, `len(42)`, `int([1, 2])`, `int(None)`, `"92" > 80` |
| **`ZeroDivisionError`** | Right-hand divisor is zero | `10 / 0`, `7 // 0`, `7 % 0` |
| **`IndexError`** | Sequence integer index out of bounds | `[1, 2, 3][3]`, `"abc"[10]`, `items[len(items)]` |
| **`KeyError`** | Dictionary key (or set `.remove()` item) absent | `{"a": 1}["b"]`, `{"x"}.remove("y")` |
| **`NameError`** | Identifier never defined or misspelled | `print(totl)` before assigning `totl`, reading a local outside `def` |

### Exception class hierarchy essentials

All built-in exceptions are classes in a tree under `BaseException`. Regular application errors inherit from **`Exception`**:
- `LookupError` is the shared parent of both **`IndexError`** and **`KeyError`**.
- `ArithmeticError` is the parent of **`ZeroDivisionError`**.
- `NameError` is the parent of **`UnboundLocalError`**.
- `OSError` is the parent of **`FileNotFoundError`** and **`PermissionError`**.
- `AttributeError` fires when accessing a missing method or attribute (`"hi".append("x")`).

## Separating `ValueError` from `TypeError` cleanly

This is the single most tested distinction on PCEP:
- Ask: **"Could ANY value of this exact type ever work here?"**
  - **`int("abc")`**: strings **can** be passed to `int()` (`int("42")` works), so the **type** (`str`) is right, only the **value** `"abc"` is bad -> **`ValueError`**.
  - **`int([1, 2])`** or **`int(None)`** or **`"5" + 3`**: a list or `None` can **never** be passed to `int()`, and `str + int` is never legal -> **`TypeError`**.

## Tracing crashes inside loops and multi-level functions

```python
# Loop halts immediately on the first unhandled exception
for text in ["4", "7", "x", "9"]:
    print(int(text) * 2)
# Prints 8, then 14, then crashes with ValueError on "x". "9" is NEVER reached.
```

| Failing snippet | Exact exception raised |
|---|---|
| `int("3.14")` | `ValueError` (string has decimal point, not base-10 int literal) |
| `len(99)` | `TypeError` (`int` has no length) |
| `[10, 20][2]` | `IndexError` (valid indexes are `0` and `1`) |
| `{"host": "web1"}["port"]` | `KeyError` (`'port'`) |
| `print(unknown_var)` | `NameError` |
| `15 % 0` | `ZeroDivisionError` |

:::predict Predict before running: what does this snippet output before terminating?
```python
print("step1")
data = {"cpu": 80}
print(data["mem"])
print("step2")
```
It prints **`step1`** and then terminates with **`KeyError: 'mem'`**. The line `print("step2")` never runs because the unhandled exception aborts execution immediately at `data["mem"]`.
:::

## Reproduce the distinct failures of a capacity parser

The [Python tutorial's errors chapter](https://docs.python.org/3/tutorial/errors.html#exceptions) demonstrates a division by zero, an unknown name, and an incompatible addition. Read the final traceback line to identify the exception class and then follow the listed call locations to the operation that failed. The sample below adapts that diagnostic technique to parsing an exported reading. The keys and values are course data.

```python
def capacity(record):
    return int(record["gb"])

fixtures = [
    {"gb": "120"},
    {"gb": "full"},
    {"gb": None},
    {},
]
for record in fixtures:
    try:
        print(capacity(record))
    except (ValueError, TypeError, KeyError) as error:
        print(type(error).__name__)
```

The output is `120`, `ValueError`, `TypeError`, then `KeyError`, on separate lines. The example is set up to show each error and proceed to the next independent fixture. On each call, Python first evaluates the dictionary access needed as the argument to `int()`. If the key is absent, that lookup raises `KeyError`, so conversion never runs. If the key exists, Python gives its value to `int()`. The unsupported value `None` triggers `TypeError`. The string `"full"` has a type the converter accepts, yet its contents do not form an integer and trigger `ValueError`.

| Scenario | Operation reached | Outcome |
|---|---|---|
| Text contains an integer | Lookup and conversion | 120 |
| Text contains an invalid number | Conversion | ValueError |
| Value is None | Conversion | TypeError |
| Key is absent | Lookup | KeyError |

Compare the script with a direct call such as `capacity({"gb": "full"})` outside the loop's handler. An uncaught exception reports a traceback in CPython. It identifies the caller and the line inside `capacity()` where conversion failed. Although the source is written on one line, you can reproduce the dictionary lookup and the conversion separately with the fixture to see which operation raises. The [built-in exceptions reference](https://docs.python.org/3/library/exceptions.html) defines the error classes without committing you to a particular message string.

Changing the script to a catch-all handler with one message would blur the distinction between incomplete source records and unsupported input types. Keep enough diagnostic context to correct the upstream field. A valid integer like `-1` might still be disallowed by an inventory policy, and that would call for a business-rule check independent of the converter. This example catches the three failures only to compare their behavior in a test. Decide in the real report whether an invalid row can be skipped or must stop the run, and verify that the report exposes that decision.

If the syntax of the sample file is itself invalid, the for loop cannot begin and its handler never sees any record. Check that the source loads before debugging the fixtures. When no rows are reported, that distinction saves time during triage.

:::warning Common exception diagnosis mistakes on PCEP-30-03
- **Labeling `ZeroDivisionError` or `NameError` a syntax error**: syntax errors happen before execution begins; exceptions occur at runtime.
- **Confusing `ValueError` and `TypeError`**: `int("3.7")` is `ValueError` (valid `str` type, bad content); `int(None)` and `"5" + 3` are `TypeError` (wrong type).
- **Forgetting that `// 0` and `% 0` also raise `ZeroDivisionError`**: all three division operators fail on a zero divisor.
- **Indexing `items[len(items)]`**: off by one; last valid index is `len(items)-1`, so `len(items)` always raises `IndexError`.
- **Reading a traceback from the top**: always jump straight to the **bottom line** for the exception type and message.
:::

:::exam-lens PCEP objective 4.2.1 exception checklist
- Distinguish compile-time `SyntaxError` from runtime exceptions and trace how an unhandled exception aborts the current block and propagates up the call stack.
- Read tracebacks bottom-up to identify exception type, message, and failing line.
- Classify triggers accurately across `ValueError`, `TypeError`, `ZeroDivisionError`, `IndexError`, `KeyError`, and `NameError` (plus `AttributeError` and `FileNotFoundError`).
:::
