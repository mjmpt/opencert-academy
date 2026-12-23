---
id: pcep-l-4.2.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-4.2.2]
lang: en
title: "Handling exceptions with try and except"
summary: "try and except blocks, catching specific exception types, several except branches, the exception object, the else and finally clauses, and tracing the flow with and without an error."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Handling Exceptions", "try", "except"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["try", "except", "finally"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["ValueError", "ZeroDivisionError"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Follow-Up: Keeping the Nightly Collector Running Past Bad Readings
After yesterday's crash on `"n/a"`, the platform lead adds a hard resilience requirement: log and skip malformed sensor strings, return `None` when a server list is empty, and finish processing every remaining host without aborting the batch. Python's `try` / `except` / `else` / `finally` construct intercepts expected runtime failures cleanly while letting genuine bugs surface.
:::

## Core structure of `try` and `except`

```python
try:
    number = int(text)      # keep try focused on the risky call
except ValueError:
    number = 0              # runs ONLY if ValueError was raised inside try
```

Execution rules to trace carefully:
1. Python executes statements inside `try:` top-to-bottom.
2. **If no exception occurs**, every `except` clause is skipped completely.
3. **If an exception occurs**, all remaining statements inside `try:` are **skipped immediately**. Python checks `except` clauses from top to bottom and executes **at most one** matching handler (the **first** match wins).
4. **If no `except` matches**, the exception propagates upward out of the `try` block and terminates the script unless an outer handler catches it.

## Specific handlers, multiple branches, tuples, and `as error`

- **Always name specific exceptions**: a bare `except:` catches everything, including programmer typos (`NameError`) and `KeyboardInterrupt` (Ctrl+C). If you truly need a broad fallback, use `except Exception:`.
- **Specific before general**: because Python picks the **first** matching branch top-to-bottom, always place specific subclasses (`except ZeroDivisionError:`, `except ValueError:`) **above** broader parents (`except ArithmeticError:`, `except Exception:`). Putting `except Exception:` first makes lower branches dead code.
- **Grouping multiple types**: handle several exceptions identically with a tuple: `except (ValueError, TypeError):`.
- **Inspecting the exception object**: bind the instance with `except ValueError as err:` to log `err` cleanly inside that handler (`err` is removed automatically once the `except` block exits).

## Complete clause order: `try` -> `except` -> `else` -> `finally`

| Runtime outcome | Remaining `try` lines | Matching `except` | `else` | `finally` |
|---|---|---|---|---|
| **No exception** | Runs completely | Skipped | **Runs** | **Runs** |
| **Matched exception** | Skipped after failing line | **Runs** (first match only) | Skipped | **Runs** |
| **Unmatched exception** | Skipped after failing line | Skipped | Skipped | **Runs**, then exception keeps propagating |

- **`else:`** runs **only** when `try` completes cleanly without raising. Moving post-success logic into `else:` keeps the `try:` block minimal so you do not accidentally catch exceptions from downstream code.
- **`finally:`** runs **unconditionally** on every path (success, handled error, unhandled error, or even `return` inside `try`), making it ideal for closing connections or releasing locks.

## Interactive Python 3 workbench: skip malformed readings in `safe_parse.py`

Run `safe_parse.py` below first to see it crash with `ValueError` on `"n/a"`. Then wrap `total += int(item)` inside `try:` and `except ValueError:` (e.g., `skipped += 1`) so the script finishes cleanly and prints `20`:

```oca-lab
{
  "id": "pcep-l-4-2-2-try-except-code",
  "type": "code",
  "lang": "python",
  "file": "safe_parse.py",
  "title": "Catch ValueError Inside a Loop to Keep Processing Readings",
  "prompt": "Wrap the int(item) conversion in try / except ValueError so bad readings ('n/a', 'x') are skipped and the final print(total) outputs 20.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "readings = [\"12\", \"n/a\", \"8\", \"x\"]\ntotal = 0\nfor item in readings:\n    total += int(item)\nprint(total)",
  "hint": "Indent total += int(item) under try: and add except ValueError: with a fallback such as skipped = 1 inside the loop. Keep the console output to the final total.",
  "diagnostics": [
    { "match": "^\\s*except\\s*:", "why": "Avoid bare except:. Name the specific exception: except ValueError:" }
  ],
  "tests": [
    {
      "name": "Handles ValueError specifically and prints 20",
      "mustMatch": "except\\s+ValueError\\s*:",
      "expectOutput": "20",
      "okMsg": "Caught ValueError cleanly on 'n/a' and 'x', summing 12 + 8 = 20 without aborting.",
      "failMsg": "Add try: and except ValueError: inside the loop so stdout prints exactly 20."
    }
  ]
}
```

## Tracing `else`, `finally`, and multi-branch handlers

```python
def parse_ratio(a, b):
    try:
        num = int(a)
        den = int(b)
        result = num / den
    except ValueError as err:
        print("Bad number:", err)
    except ZeroDivisionError:
        print("Divisor is zero")
    else:
        print("OK:", result)
    finally:
        print("Done")

parse_ratio("8", "2")    # Prints: OK: 4.0  then  Done
parse_ratio("8", "0")    # Prints: Divisor is zero  then  Done
parse_ratio("8", "two")  # Prints: Bad number: ...  then  Done
```

Notice how `parse_ratio("8", "two")` never even reaches `num / den`: `int("two")` raises `ValueError`, jumps straight into the first `except`, skips `else:`, and still runs `finally:`.

:::predict Predict before running: what does this snippet print?
```python
for val in ["5", "0", "bad"]:
    try:
        out = 10 // int(val)
    except ValueError:
        print("V")
    except ZeroDivisionError:
        print("Z")
    else:
        print(out)
    finally:
        print("-")
```
It prints six lines: **`2`**, **`-`**, **`Z`**, **`-`**, **`V`**, **`-`**. For `"5"`, `else` runs (`2`) then `finally` (`-`). For `"0"`, `ZeroDivisionError` runs (`Z`), `else` is skipped, `finally` runs (`-`). For `"bad"`, `ValueError` runs (`V`), `else` is skipped, `finally` runs (`-`).
:::

## Record one result for every parse attempt

The [Python tutorial's exception handler example](https://docs.python.org/3/tutorial/errors.html#handling-exceptions) retries an integer conversion after `ValueError`. A later file example uses `else` for operations that should happen only when the protected operation succeeds. The [try statement reference](https://docs.python.org/3/reference/compound_stmts.html#the-try-statement) defines how `finally` runs when the statement is left. The fixture below adapts those rules to a batch import. The example uses in-memory lists so it can be checked in CPython without touching a file.

```python
accepted = []
rejected = []
attempted = []
for raw in ("8", "invalid", "0"):
    try:
        amount = int(raw)
    except ValueError:
        rejected.append(raw)
    else:
        accepted.append(amount)
    finally:
        attempted.append(raw)

assert accepted == [8, 0]
assert rejected == ["invalid"]
assert attempted == ["8", "invalid", "0"]
print(len(accepted), len(rejected), len(attempted))
```

The first conversion succeeds, so the except clause is skipped and the amount is appended in the else suite. The finally suite runs after that. The second conversion raises `ValueError`, so the except suite records the original text. The else suite is skipped. Finally still records the attempted value. The third conversion succeeds with zero, which is added to the accepted list because its validity depends on successful conversion rather than the truth value of the result. The printed counts are `2 1 3`.

| Clause | Executes for this fixture | Purpose |
|---|---|---|
| `try` | Every row | Attempt one integer conversion |
| `except ValueError` | The invalid text row | Keep the rejected source text |
| `else` | The rows that convert successfully | Save converted amounts |
| `finally` | Every attempted row | Record that the attempt finished |

Scoping the try suite to the conversion means that a future error raised while storing accepted data is not misclassified as bad input. A separate storage error should retain its own context. If your source changes from strings to mixed values, `int(None)` would raise `TypeError`; this handler only catches `ValueError`, although its finally suite still runs before the exception propagates. The tests can exercise that difference without modifying the original data.

A production cleanup step might close a resource or report that an attempt completed, leaving the underlying exception intact. Avoid putting a return into a cleanup suite just to force a success result. A return in this location can override a pending return or suppress a propagating exception. The vendor reference covers that control flow. This sample's finally suite only records an attempt. Test an entirely valid sequence, a malformed first row, and a valid row after an invalid one, then verify both the accepted values and the attempted count. The browser workbench checks a smaller subset of this logic and the full four-clause example runs in CPython.

When a test deliberately raises a second exception in the else suite, the locally rejected count should stay the same because the conversion succeeded. In a larger queue the second exception might stop processing more rows; the surrounding system decides whether to retry or mark the current attempt failed. Separate counters expose that the importer completed a conversion before it failed to save a result. Verify the policy for partial runs by checking which result records were saved and which were only attempted, especially when an operator can retry the same file.

:::warning Common `try`/`except` traps on PCEP-30-03
- **Placing `except Exception:` above `except ValueError:`**: `Exception` is the parent class, so it catches `ValueError` first and makes the second branch unreachable.
- **Assuming lines after the failing statement in `try:` still execute**: control transfers out of `try:` the instant the exception fires.
- **Using bare `except:` with silent `pass`**: masks typos (`NameError`), `KeyboardInterrupt`, and logic bugs.
- **Putting `finally:` before `else:`**: strict Python clause order is `try` -> `except` -> `else` -> `finally`.
- **Thinking `except ValueError:` catches `NameError` or `ZeroDivisionError`**: unmatched exceptions still propagate and crash the script (after `finally:` runs).
:::

:::exam-lens PCEP objective 4.2.2 exception handling checklist
- Write focused `try` / `except` blocks targeting specific exception classes (and tuple groupings `except (ValueError, TypeError):`) with `as err`.
- Order multiple `except` clauses from most specific subclass to most general parent class.
- Trace exact output across `try`, `except`, `else` (only on clean `try`), and `finally` (always executes) for clean, handled, and unhandled runs.
:::
