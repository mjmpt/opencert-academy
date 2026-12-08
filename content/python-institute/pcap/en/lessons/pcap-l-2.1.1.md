---
id: pcap-l-2.1.1
exam: pcap
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCAP-31-03; retirement date of 31-03 to confirm)"
objective_ids: [pcap-2.1.1]
lang: en
title: "Handling exception types and inspecting exception objects"
summary: "Catching exceptions with try and except, matching one or several exception classes, binding the exception object with as and reading its type and message."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-08
    expect: ["Handling Exceptions"]
  - url: https://docs.python.org/3/reference/compound_stmts.html#the-try-statement
    title: "The try statement (Python Language Reference)"
    checked: 2026-12-08
    expect: ["except"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-08
    expect: ["BaseException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A field team imports order quantities from a spreadsheet export. Most rows are clean numbers, but some cells contain text such as "twelve" or are empty. The import job currently stops at the first bad cell and writes nothing. The change ticket asks for a job that reports each bad row, keeps going, and logs the exact reason for each failure. To build that, the developer needs to catch the right exception types, read the exception object, and decide which errors to handle and which to let through.

## What you need to know

### Exceptions and the try statement

An **exception** is an error signal that interrupts normal flow. Python raises an exception when an operation cannot complete, for example when `int()` receives text that is not a number. If nothing handles the exception, the program stops and prints a traceback.

The `try` statement lets you handle exceptions. The code that might fail goes in the `try` block. One or more `except` clauses name the exception types to handle. When an exception is raised in the `try` block, Python skips the rest of that block and runs the first `except` clause whose type matches. If no clause matches, the exception continues to propagate outward.

```text
try:
    ...the code that may fail...
except ValueError:
    ...the code to run when ValueError is raised...
```

### Matching exception types

An `except` clause matches an exception when the raised object is an instance of the named class, or of a subclass of that class. Because every built-in exception derives from `BaseException`, `except BaseException` catches everything, including `KeyboardInterrupt` and `SystemExit`. Catching that broadly is almost always a mistake.

Several types can be named in one clause, using a tuple:

```text
except (ValueError, TypeError):
    ...
```

A bare `except:` without a type catches every exception as well. It hides programming errors, so use it only with a clear reason, and re-raise when you can.

### Inspecting the exception object

The `as` keyword binds the exception object to a name for the body of the clause:

```text
except ValueError as err:
    ...
```

The object gives you three useful things:

- `type(err)` returns the class, and `type(err).__name__` returns its name as a string.
- `err.args` is a tuple of the arguments the exception was created with. For most built-in errors, the first item is the message.
- `str(err)` returns the message as text, which is the usual way to log the reason.

The name `err` is local to the clause. The reference documentation states that the name is cleared at the end of the `except` clause. Using it after the clause raises `NameError`, so copy the value to another variable if you need it later.

### Comparison of ways to catch

| Form | Catches | Use when |
|---|---|---|
| `except ValueError:` | ValueError and its subclasses | you expect one specific failure |
| `except (ValueError, TypeError):` | either type | two failures need the same handling |
| `except ValueError as err:` | the same, and binds the object | you need the message or type for logging |
| `except:` | every exception, including system exits | almost never |

## How it works in practice

The job reads each row, converts the quantity, and records the failures. The first program handles one exception type and prints the object's details.

```python
# parse_quantity.py
def parse_quantity(text):
    try:
        value = int(text)
    except ValueError as err:
        print("bad input:", err)
        print("type:", type(err).__name__)
        print("args:", err.args)
        return None
    return value

print(parse_quantity("12"))
print(parse_quantity("twelve"))
```

The output is:

```text
12
bad input: invalid literal for int() with base 10: 'twelve'
type: ValueError
args: ("invalid literal for int() with base 10: 'twelve'",)
None
```

The message text is produced by Python, so do not match on the exact words in production code. Match on the type instead.

The second program handles two exception types in one clause. An empty cell gives `None` in the export, which causes `int(None)` to raise `TypeError`. A text cell raises `ValueError`. Both should count as bad rows.

```python
# import_rows.py
rows = ["5", "twelve", None, "7"]
total = 0
bad = []

for number, cell in enumerate(rows, start=1):
    try:
        total += int(cell)
    except (ValueError, TypeError) as err:
        bad.append((number, type(err).__name__))

print("total:", total)     # total: 12
print("bad rows:", bad)    # bad rows: [(2, 'ValueError'), (3, 'TypeError')]
```

Trace the loop:

1. Row 1 converts `"5"`, so the total becomes 5.
2. Row 2 raises `ValueError`. The clause records `(2, 'ValueError')`.
3. Row 3 raises `TypeError`, and the same clause records `(3, 'TypeError')`.
4. Row 4 converts `"7"`, so the total becomes 12.

The `enumerate` call with `start=1` gives human row numbers. The job continues after each failure, because the exception is handled inside the loop.

The third program shows that the `as` name is cleared at the end of the clause.

```python
# name_scope.py
try:
    result = 10 / 0
except ZeroDivisionError as err:
    message = str(err)

print(message)     # division by zero
print(err)         # raises NameError: name 'err' is not defined
```

Copying the message into `message` keeps the text available. The last line is the one that stops the program, because `err` was cleared at the end of the clause.

## Common pitfalls

- **Catching `Exception` or `BaseException` too early.** A broad clause hides bugs such as a misspelled attribute. Catch the types you expect.
- **Matching on message text.** Message wording can change between Python versions. Match on the exception type.
- **Using a bare `except:`.** It also catches `KeyboardInterrupt`, so the user cannot stop the program with Ctrl+C.
- **Reading `err` after the clause.** The name is cleared at the end of the clause. Copy the value you need first.
- **Confusing the instance and the class.** `err` is the object, and `type(err)` or `ValueError` is the class. Use `isinstance(err, ValueError)` when you need an explicit check.

## Exam focus

- Predict which `except` clause runs for a given exception, including clauses that name a tuple of types.
- Read the type, message and arguments from an exception object bound with `as`.
- Explain why a bare `except:` or a clause for `BaseException` is a poor choice in most code.
- Recognize that the `as` name is not available after the `except` clause ends.
- Identify the output of a loop that records failures and continues.

## Summary

- A `try` block runs code that may raise an exception. The first matching `except` clause handles it.
- A clause matches the named class and its subclasses. A tuple of classes lists several types.
- `as err` binds the exception object for the clause. `type(err).__name__` and `err.args` describe it.
- The `as` name is cleared at the end of the clause, so copy values you need later.
- Catch the narrowest type you expect, and avoid a bare `except:`.
