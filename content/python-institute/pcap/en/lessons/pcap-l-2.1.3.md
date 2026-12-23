---
id: pcap-l-2.1.3
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-2.1.3]
lang: en
title: "Analyzing Python's exception hierarchy and exception objects"
summary: "Reading the built-in exception classes as a tree, using issubclass() and except order to pick the right handler, and using the attributes every exception object carries."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Exception hierarchy"]
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Handling Exceptions"]
  - url: https://docs.python.org/3/library/exceptions.html#OSError
    title: "OSError (Python Library Reference)"
    checked: 2026-12-23
    expect: ["errno"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two file failures share a handler

A data engineer reads a log of a nightly job. The job failed with `FileNotFoundError` on one run and `PermissionError` on another, and both were caught by a single handler that wrote "disk problem" to the log. A reviewer asks the engineer to explain why the two errors were grouped, which handler should run first, and why a handler for `Exception` did not catch the job's keyboard interrupt when an operator pressed Ctrl+C. Answering these questions requires knowing that the built-in exceptions form a tree of classes, and that each exception object carries attributes that describe the failure.

## Hierarchy, matching order, and exception attributes

### The exception hierarchy is a tree of classes

Every built-in exception is a class. The classes form a tree with `BaseException` at the top. The most important branches are:

- `BaseException` has three direct children that are not errors in the usual sense: `SystemExit`, raised by `sys.exit()`, `KeyboardInterrupt`, raised by Ctrl+C, and `GeneratorExit`.
- `Exception` is the base class for almost all ordinary errors. Most programs catch subclasses of `Exception`, not `BaseException`.
- Under `Exception` there are families such as `ArithmeticError` (with `ZeroDivisionError` and `OverflowError`), `LookupError` (with `IndexError` and `KeyError`), `ValueError`, `TypeError`, `NameError`, `AttributeError`, `ImportError` and `OSError`.
- `OSError` covers operating system failures. Its subclasses include `FileNotFoundError` and `PermissionError`. `ImportError` has the subclass `ModuleNotFoundError`.

The library reference lists the tree in its section on the exception hierarchy. Reading the tree is the skill the objective tests.

### Checking relationships with issubclass()

The built-in function `issubclass(cls, parent)` returns `True` when `cls` is `parent` or derives from it. An `except` clause uses the same rule. Therefore an `except OSError` clause also catches `FileNotFoundError` and `PermissionError`. The table below shows several results.

| Expression | Result | Reason |
|---|---|---|
| `issubclass(FileNotFoundError, OSError)` | True | a file error is an OS error |
| `issubclass(KeyError, LookupError)` | True | a missing key is a lookup failure |
| `issubclass(KeyError, ValueError)` | False | the two families are separate |
| `issubclass(ModuleNotFoundError, ImportError)` | True | a missing module is an import failure |
| `issubclass(KeyboardInterrupt, Exception)` | False | Ctrl+C is a BaseException, not an Exception |

### The order of except clauses

When an exception is raised, Python checks the except clauses from top to bottom and runs the first one that matches. A clause for a parent class placed above a clause for its child makes the child clause unreachable. For `FileNotFoundError` and `OSError`, the specific clause must come first. When you review a long chain of except clauses, read the list from the bottom up as well. The bottom clause should be the most general, and each clause above it should be narrower than the one below it. Any clause that breaks this pattern is a candidate for a dead handler.

### Attributes of exception objects

Each exception object has attributes that describe it:

- `args` is a tuple with the arguments given when the exception was created. For `KeyError`, the first argument is the missing key.
- `str(err)` returns the printable message. For `KeyError`, the message is the key shown in quotes.
- `OSError` and its subclasses add `errno` (the numeric error code), `strerror` (the system message) and `filename` (the path involved).
- `__traceback__` holds the traceback object, which shows where the exception was raised.
- `__cause__` and `__context__` link an exception to the one that led to it. They are set when an exception is raised while another is being handled, or when `raise ... from` is used.

## Classify specific file failures

The first program checks the tree with `issubclass()` and prints the results.

```python
# tree_check.py
print(issubclass(FileNotFoundError, OSError))            # True
print(issubclass(KeyError, LookupError))                 # True
print(issubclass(KeyError, ValueError))                  # False
print(issubclass(KeyboardInterrupt, Exception))          # False
```

The second program shows the effect of except order. The function returns a short result for each failure type.

```python
# load_status.py
def load_status(path):
    try:
        with open(path, encoding="utf-8") as f:
            return "loaded"
    except FileNotFoundError:
        return "missing"
    except OSError as err:
        return f"os error, errno={err.errno}"
    except Exception:
        return "unexpected"

print(load_status("/no/such/report.txt"))   # missing
```

The first clause matches the missing file, so the result is `missing`. If the two OS clauses were swapped, the `OSError` clause would match first, and the `FileNotFoundError` clause would never run. The objective expects you to spot that ordering mistake in a code review.

The third program inspects a `KeyError` object. The key is in `args`, and the message is the quoted key.

```python
# inspect_keyerror.py
settings = {"region": "eu-west"}

try:
    value = settings["timeout"]
except LookupError as err:
    print(type(err).__name__)   # KeyError
    print(err.args)             # ('timeout',)
    print(str(err))             # 'timeout'
```

The clause catches `LookupError` because `KeyError` derives from it. This is a valid use of a parent class when several lookup failures should be handled the same way.

The fourth program reads the attributes of an `OSError` subclass. Its message and `errno` values depend on the system, so the program prints only the class name and the type of each attribute.

```python
# oserror_fields.py
try:
    open("/no/such/report.txt")
except OSError as err:
    print(type(err).__name__)          # FileNotFoundError
    print(isinstance(err.errno, int))  # True
    print(err.filename)                # /no/such/report.txt
```

The `filename` attribute gives the path that failed, which is useful in a log line. The `errno` attribute holds a code that is the same on every run for the same failure type, so the log can use it for grouping.

## Route two synthetic operating-system errors

The [built-in OSError reference](https://docs.python.org/3/library/exceptions.html#OSError) defines structured fields for an operating-system error, and the [exception hierarchy](https://docs.python.org/3/library/exceptions.html#exception-hierarchy) places missing-file and permission failures under that class. Construct controlled exceptions from the [errno reference](https://docs.python.org/3/library/errno.html) to exercise handler selection without changing file permissions.

```python
import errno

def route(error):
    try:
        raise error
    except FileNotFoundError as failure:
        return "missing", failure.filename
    except PermissionError as failure:
        return "permission", failure.filename
    except OSError as failure:
        return "other", failure.filename

missing = OSError(errno.ENOENT, "fixture", "report.csv")
denied = OSError(errno.EACCES, "fixture", "report.csv")
assert isinstance(missing, FileNotFoundError)
assert route(missing) == ("missing", "report.csv")
assert route(denied) == ("permission", "report.csv")
print(route(missing), route(denied))
```

The base `OSError` constructor selects certain subclasses based on the numeric error passed to it. The sample uses named constants instead of assuming platform-specific error numbers, and later retrieves the filename from the structured attribute. Switching the generic handler to the first position makes both synthetic cases produce `other`. That is valid Python, so the two assertions protect an application policy that a compile check would miss.

An exception can inherit from more than one custom class, even though the familiar built-in hierarchy is often displayed as a tree. Use `issubclass()` to answer a relationship question for a declared class. Use an actual raised instance and a handler trace to verify which matching handler wins when several could apply.

## Put specific handlers before their parents

- **Grouping unrelated errors under one handler.** `FileNotFoundError` and `PermissionError` are both `OSError`, but they need different actions. Put the specific clauses first.
- **Placing a parent class above a child class.** The child clause never runs. Read the except clauses from top to bottom and check the tree.
- **Assuming `Exception` catches everything.** `KeyboardInterrupt` and `SystemExit` derive from `BaseException`, so `except Exception` does not catch them. Ctrl+C still stops the program.
- **Reading `errno` from a non-OS exception.** Only `OSError` and its subclasses have `errno`. Other exception objects raise `AttributeError` for that name.
- **Relying on the message text.** The message is for people. Use the type, `errno` or `args` for decisions.

## Read inheritance and attributes for the exam

- Draw or read the parts of the exception hierarchy that matter for a given scenario.
- Predict which except clause runs when several clauses could match.
- Use `issubclass()` to decide whether a clause will catch a given exception.
- Name the attributes of an exception object, including `args`, `errno` and `filename`.
- Explain why `KeyboardInterrupt` is not caught by `except Exception`.

## Use the exception object for triage

- Built-in exceptions form a class tree with `BaseException` at the top.
- `Exception` is the base of ordinary errors. `KeyboardInterrupt` and `SystemExit` are not `Exception` subclasses.
- An except clause matches its class and every subclass, so the specific clause must come before the general one.
- `issubclass()` answers the same question that an except clause asks.
- Exception objects carry `args`, `str()` text and, for OS errors, `errno` and `filename`.
