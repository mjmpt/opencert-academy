---
id: pcep-l-4.2.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-4.2.2]
lang: en
title: "Handling exceptions with try and except"
summary: "try and except blocks, catching specific exception types, several except branches, the exception object, the else and finally clauses, and tracing the flow with and without an error."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Handling Exceptions", "try", "except"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["try", "except", "finally"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["ValueError", "ZeroDivisionError"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The nightly average script from the last lesson still stops on bad data. The team lead gives it a new requirement: a bad reading should be reported and skipped, an empty list should print "no data", and the script must continue with the rest of the servers either way. The tool for this is the `try` and `except` statement. It lets the program try a risky operation and say what to do if a specific kind of exception occurs.

## What you need to know

### The try and except statement

```python
try:
    risky_statements
except SomeError:
    recovery_statements
```

Python runs the `try` block. If **no exception** occurs, the `except` block is skipped, and the program continues after the whole statement. If an exception **does** occur, the rest of the `try` block is abandoned immediately, Python looks at the `except` clauses, and if the exception matches, runs that block. Then the program continues after the statement, as if nothing had happened. If the exception does not match any `except`, it continues to propagate and can still stop the program.

Keep the `try` block **small**: include only the statements that can raise the error you are expecting. A big block makes it hard to tell what failed, and it can hide bugs.

### Handling specific exception types

Name the exception that you expect. This keeps your handler honest, because other problems still show up:

```python
try:
    number = int(text)
except ValueError:
    number = 0
```

Only a `ValueError` is caught here. A `NameError` caused by a typo would still stop the program, which is what you want, because it is a bug, not bad input.

A bare `except:` with no name catches **everything**, including mistakes and the user pressing Ctrl+C. Avoid it. If you must catch broadly, write `except Exception:`.

### Several except branches

You can handle different exceptions differently by adding several `except` clauses. Python checks them **in order** and runs the **first** one that matches. Only one branch runs.

```python
try:
    ratio = total / count
except ZeroDivisionError:
    ratio = 0
except TypeError:
    ratio = None
```

To handle several exceptions in the same way, put them in a tuple: `except (ValueError, TypeError):`.

### Getting the exception object

`except ValueError as error:` stores the exception in the name `error`. Printing it shows the message, which is useful for logs: `print("Bad value:", error)`. The name exists only for the `except` block.

### The else and finally clauses

Two optional clauses finish the statement.

- `else:` runs only if the `try` block finished **without** an exception. It is a good place for code that depends on the success of the `try` block.
- `finally:` runs **always**, whether there was an exception or not, even if there was a `return` in the `try`. It is used for cleanup, such as closing a file or releasing a connection.

The order in the code is `try`, `except` branches, `else`, `finally`.

### Tracing the flow

To trace a `try` statement, ask three questions in order. Did an exception happen in the `try` block? If yes, at which line, because lines after it are skipped. Does the exception match an `except` branch, checking from the top? If it matches, run that branch only. Finally, if there is a `finally`, run it, and continue with the next statement.

## How it works in practice

Skipping bad readings, as the scenario requires:

```python
readings = ["12", "n/a", "8", "x", "10"]
good = []

for text in readings:
    try:
        good.append(int(text))
    except ValueError:
        print("Skipping", text)

print(good)
```

The output is:

```
Skipping n/a
Skipping x
[12, 8, 10]
```

The loop does not stop when `int("n/a")` fails. The `except` block runs, and the loop goes on with the next item.

The empty list case, and the average:

```python
def average(values):
    try:
        return sum(values) / len(values)
    except ZeroDivisionError:
        return None

print(average([4, 6]))
print(average([]))
```

The output is `5.0` and `None`. The function never raises, and the caller can test for `None` and print "no data".

Several handlers, and the exception object:

```python
def read_ratio(a, b):
    try:
        return int(a) / int(b)
    except ValueError as error:
        print("Not a number:", error)
    except ZeroDivisionError:
        print("Divisor is zero")
    return None

read_ratio("8", "2")
read_ratio("8", "0")
read_ratio("8", "two")
```

The first call returns `4.0` and prints nothing. The second prints `Divisor is zero`. The third prints `Not a number: invalid literal for int() with base 10: 'two'`. Each call goes to exactly one branch.

The full structure with `else` and `finally`:

```python
def check(text):
    try:
        value = int(text)
    except ValueError:
        print("invalid")
    else:
        print("ok", value)
    finally:
        print("done")

check("5")
check("x")
```

The output is:

```
ok 5
done
invalid
done
```

For `"5"` there is no exception, so `else` runs, then `finally`. For `"x"`, the `except` branch runs, `else` is skipped, and `finally` still runs.

An unmatched exception:

```python
try:
    print(items[0])
except ValueError:
    print("value problem")
```

If `items` is not defined, a `NameError` occurs. It does not match `ValueError`, so nothing in the handler runs, and the program stops with a traceback.

### Which clause runs

| Situation | `try` rest | `except` | `else` | `finally` |
|---|---|---|---|---|
| No exception | Runs fully | Skipped | Runs | Runs |
| Exception matches a branch | Stops at the failing line | That branch runs | Skipped | Runs |
| Exception matches no branch | Stops at the failing line | Skipped | Skipped | Runs, then the error continues |

## Common pitfalls

- **Wrapping a huge block in `try`.** You will not know which line failed. Keep it to the risky statement.
- **Using a bare `except:`.** It hides real bugs. Name the exception.
- **Putting a general handler before a specific one.** The first matching branch wins, so `except Exception` before `except ValueError` makes the second one unreachable.
- **Expecting the lines after the failing statement in the `try` block to run.** They are skipped.
- **Swallowing the error silently with `pass`.** At least print or log a message.
- **Using the handler for normal logic that an `if` can check.** Test `if count == 0` when that is clearer.

## Exam focus

- Write `try` and `except` to handle a runtime exception without stopping the program.
- Catch specific exception types and use several `except` branches for different errors.
- Trace the flow when an exception occurs and when it does not, including which lines are skipped.
- Know that a bare `except:` is too broad and that an unmatched exception still stops the program.
- Recognize the roles of `else` and `finally`.

## Summary

- `try` runs risky code, and `except` handles a matching exception.
- When an exception occurs, the rest of the `try` block is skipped.
- Name the exception types you expect. Several `except` branches are checked in order, and one runs.
- `as error` gives access to the exception and its message.
- `else` runs when no exception occurred, and `finally` always runs.
- An exception that matches no branch continues to propagate.
