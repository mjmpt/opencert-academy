---
id: pcep-l-1.4.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.4.2]
lang: en
title: "Console input and output and type conversion"
summary: "print() with sep and end, input() always returning text, converting with int(), float() and str(), the errors a bad conversion raises, and a complete read-convert-process-print program."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["print", "input", "sep", "end"]
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Formatted String Literals"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Numeric Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Help Desk Tool Bug: `"3" * 60` Prints Sixty Threes
A support technician builds a quick console billing script: `hours = input("Hours: ")` followed by `print(hours * 60)`. Typing `3` prints `333333...` (sixty times) instead of `180`. After wrapping it in `float()`, typing `2,5` crashes with `ValueError`. Both bugs stem from Python's strict console I/O contract: `input()` **always** returns `str`, and Python **never** guesses numeric conversions silently.
:::

## Controlling console output with `print()`, `sep`, and `end`

`print()` converts every positional argument to text, joins them using **`sep`** (default: one space `" "`), and terminates the output with **`end`** (default: newline `"\n"`):

```python
print("Server", 12, True)                  # Server 12 True
print("2026", "12", "23", sep="-")         # 2026-12-23
print("Checking", end="")
print("..", end="")
print(" done")                             # Checking.. done
```

Calling `print()` with no arguments emits a blank line. Inside strings, `\n` inserts a newline and `\t` inserts a horizontal tab. Notice that passing multiple values to `print("Total:", amount)` avoids manual string conversion because `print()` calls `str()` on each argument automatically, whereas `"Total: " + amount` raises `TypeError` unless converted with `str(amount)`.

## Why `input()` always returns `str`

`input(prompt)` writes an optional prompt string, waits for the user to press Enter, strips the trailing newline, and **always returns a `str`**:

- If the user types `42`, `input()` returns `"42"` (`<class 'str'>`).
- `"42" + "1"` concatenates to `"421"`.
- `"42" * 2` repeats to `"4242"`.
- Pressing Enter with nothing typed returns the empty string `""` (falsy in `if not answer:`).

To perform math, convert immediately using Python's explicit conversion functions.

## Explicit type conversion (`int`, `float`, `str`, `bool`) and exceptions

| Conversion call | Result | Type | Critical behavior |
|---|---|---|---|
| `int("42")` / `int(" 7 ")` | `42` / `7` | `int` | Ignores surrounding whitespace |
| `int(3.9)` / `int(-3.9)` | `3` / `-3` | `int` | **Truncates toward zero** (does **not** round) |
| `int("3.5")` / `int("abc")` / `int("")` | **`ValueError`** | Exception | Decimal string must go through `float()` first: `int(float("3.5"))` -> `3` |
| `float("2.5")` / `float(3)` | `2.5` / `3.0` | `float` | Requires decimal point (`.`); `float("2,5")` raises `ValueError` |
| `str(42)` / `str(True)` | `"42"` / `"True"` | `str` | Converts any object to text for `+` concatenation |
| `bool(0)` / `bool("")` / `bool("0")` | `False` / `False` / **`True`** | `bool` | **Any non-empty string** (even `"False"` or `"0"`) is `True` |

Remember the two distinct exception classes tested on PCEP:
- **`ValueError`**: the argument has the right **type** (`str`), but an invalid **value** (`int("abc")`, `float("2,5")`, `int("3.5")`).
- **`TypeError`**: incompatible **types** combined in an operation (`"Total: " + 5`, `"5" * "2"`).

## The four-step read-convert-process-print pattern

Structure small CLI scripts in four clean stages (nested calls evaluate inside-out: `input()` runs first, then `float()` converts its returned string):

```python
# 1. Read & 2. Convert early
ticket = input("Ticket number: ").strip()
hours = float(input("Hours worked: "))
rate = 60

# 3. Process
amount = hours * rate

# 4. Print clearly
print("Ticket", ticket, "amount:", amount)
```

With inputs `T-481` and `2.5`, `ticket` stays `str` (it is an identifier, not a number), `hours` becomes `2.5`, `amount` becomes `150.0` (`float * int -> float`), and output is `Ticket T-481 amount: 150.0`.

Combining `//`, `%`, and `sep=""` formats duration cleanly without stray spaces:

```python
minutes = int(input("Minutes: "))   # e.g., 135
hours = minutes // 60               # 2
rest = minutes % 60                 # 15
print(hours, "h", rest, "min", sep="")
# Output: 2h15min
```

Later lessons add f-strings (`f"{hours}h{rest}min"`) and `try`/`except ValueError` blocks to catch malformed user entries like `2,5` gracefully without crashing.

### Checking user input before converting

Text typed at a console is unpredictable: users add accidental spaces or press Enter without typing anything. Remember two protective habits before converting:
1. Both `int()` and `float()` strip leading and trailing whitespace automatically (`float(" 2.5 ") == 2.5`), whereas calling `.strip()` explicitly keeps raw strings like ticket IDs clean before printing or comparing.
2. Pressing Enter on an empty prompt produces `""` (falsy in `if not raw:`), so checking `if raw == "":` lets your script print a helpful message instead of crashing with `ValueError: invalid literal for int() with base 10: ''`. Comparing `str(7) + "1"` (`"71"`) against `int("7") + 1` (`8`) reinforces why knowing the exact runtime type at each step prevents silent formatting bugs and crashes alike.

:::predict Predict before running: what does this two-line snippet print?
```python
print("A", "B", sep="-", end=":")
print(bool("False"), int(-3.9))
```
It prints **`A-B:True -3`** on a single line. `end=":"` replaces the first newline with `:`, `bool("False")` is `True` because `"False"` is a **non-empty string**, and `int(-3.9)` truncates toward zero to `-3` (unlike `-39 // 10` which floors to `-4`).
:::

## Preserve a ticket ID while converting its duration

Check the [built-in input reference](https://docs.python.org/3/library/functions.html#input) for the function's prompt and trailing newline behavior, and the [built-in print reference](https://docs.python.org/3/library/functions.html#print) for the `sep` and `end` defaults. The adapted help desk script below applies both documented interfaces. The input values and record layout are course examples.

```python
ticket = input("Ticket: ").strip()
raw_minutes = input("Minutes: ")
minutes = int(raw_minutes)
hours = minutes // 60
remaining = minutes % 60
print(ticket, hours, remaining, sep="|", end="\n")
```

Enter `0042` and then ` 135 `. The last line of the output is `0042|2|15`. The ticket is a text identifier whose leading zeros are meaningful, even though its characters look numeric. The duration is a quantity used in arithmetic, so converting it to an integer makes sense. If you also passed the ticket through `int()`, the result would contain `42` and fail a lookup that expects the original ID. The explicit separator places a pipe between values, and the explicit end adds a newline after the last value.

Now test a duration of `60` and expect one hour with zero minutes remaining. Test `59` and expect zero hours with 59 minutes remaining. These cases distinguish an hour boundary from an output formatting defect. The same script raises `ValueError` for `three` before it prints a record. If the input stream ends before a value is entered, `input()` raises `EOFError`; pressing Enter on an empty line gives the empty string instead. Both cases deserve separate tests when the script is used interactively or fed from a file.

| Input field | Value supplied | Keep or convert | Reason |
|---|---|---|---|
| Ticket | `0042` | Keep as text | Preserve the identifier as entered |
| Duration | ` 135 ` | Convert with `int()` | Calculate hours and remaining minutes |
| Duration | `2.5` | Reject for whole minutes | This field requires integer text |
| Ticket | Spaces only | Reject after stripping | The record requires an identifier |

A conversion also does not enforce the business rule. `int("-1")` produces a valid integer, while a negative work duration may be invalid for the ticket. Before saving, validate that the ticket is nonempty and the duration lies in the permitted range. Those checks belong after formatting cleanup and conversion, so their messages can name the field and the violated rule.

:::warning Common console I/O and conversion pitfalls
- **Multiplying raw `input()` by a number**: `input() * 60` repeats the string 60 times instead of multiplying numerically.
- **Calling `int("3.5")` directly**: raises `ValueError`. Convert with `float()` if the field accepts fractional values, and truncate only if the requirement calls for truncation.
- **Thinking `bool("0")` or `bool("False")` returns `False`**: every non-empty string is truthy in Python; only `""` is falsy.
- **Expecting `int()` to round**: `int(3.9)` returns `3`, not `4`; use `round(3.9)` when rounding is intended.
- **Concatenating strings and numbers with `+`**: `"Total: " + 5` raises `TypeError`; pass separate args to `print()` or convert via `str(5)`.
:::

:::exam-lens PCEP objective 1.4.2 I/O & conversion checklist
- Predict exact output of `print()` combining multiple positional arguments, `sep=`, `end=`, `\n`, and `\t`.
- Remember `input()` always returns `str`, trace read-convert-process-print pipelines, and distinguish `ValueError` (bad conversion value) from `TypeError` (incompatible types).
- Evaluate `int()` (truncation toward zero, rejection of `"3.5"`), `float()`, `str()`, and `bool()` (non-empty strings always `True`).
:::
