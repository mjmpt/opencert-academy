---
id: pcep-l-1.4.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.4.2]
lang: en
title: "Console input and output and type conversion"
summary: "print() with sep and end, input() always returning text, converting with int(), float() and str(), the errors a bad conversion raises, and a complete read-convert-process-print program."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["print", "input", "sep", "end"]
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Formatted String Literals"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Numeric Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A help desk technician needs a small tool for the shared PC. It asks for a ticket number and for the hours worked, and then prints the amount to bill. The first version is `hours = input("Hours: ")` followed by `print(hours * 60)`. With the input `3` it prints the digit 3 sixty times in a row instead of `180`. The second version crashes with a `ValueError` when someone types `2,5`. Both problems come from the same fact: the console gives your program text, and your program has to convert it.

## What you need to know

### Output with print()

The built-in `print()` function writes values to the console, followed by a new line. It accepts any number of values, separated by commas, and converts each of them to text.

```python
print("Server", 12, True)
```

This prints `Server 12 True`: the values are separated by one space. Two **keyword arguments** change the behavior.

- `sep` is the separator between values. The default is one space. `print("a", "b", "c", sep="-")` prints `a-b-c`.
- `end` is what is printed after the last value. The default is a new line (`"\n"`). `print("Loading", end="...")` leaves the cursor on the same line, so the next `print` continues after it.

`print()` with no arguments prints an empty line. Use `\n` inside a string for a line break and `\t` for a tab.

### Input with input()

`input()` waits for the user to type a line and press Enter. It returns what was typed **as a string**, without the final new line. An optional argument is the prompt text printed first.

```python
name = input("Name: ")
```

If the user types `42`, the variable holds the **string** `"42"`, not the number. This is the most tested fact about `input()`. `"42" + "1"` is `"421"`, and `"42" * 2` is `"4242"`. To calculate, convert first.

### Type conversion

Python converts between types only when you ask, with a **conversion function** named after the type.

| Function | Converts to | Examples | Result |
|---|---|---|---|
| `int()` | Whole number | `int("42")`, `int(3.9)`, `int(True)` | `42`, `3`, `1` |
| `float()` | Float | `float("2.5")`, `float(3)` | `2.5`, `3.0` |
| `str()` | Text | `str(42)`, `str(2.50)`, `str(True)` | `"42"`, `"2.5"`, `"True"` |
| `bool()` | Boolean | `bool(0)`, `bool("a")` | `False`, `True` |

Rules to remember:

- `int()` applied to a float **truncates toward zero**: `int(3.9)` is `3` and `int(-3.9)` is `-3`. It does not round.
- `int("3.5")` is an error. A string with a decimal point must go through `float()` first: `int(float("3.5"))` gives `3`.
- Text that does not look like a number raises a **`ValueError`**: `int("abc")`, `float("2,5")` and `int("")` all fail. Leading and trailing spaces are accepted, so `int(" 7 ")` is `7`.
- Mixing types in arithmetic follows a simple rule. An `int` with a `float` gives a `float`. Text and number never mix, and `"3" + 4` raises a `TypeError`.

### The standard program shape

Most small console programs follow four steps: **read** text, **convert** it to the right type, **process** the numbers, **print** the result. Convert as early as possible, and keep the converted value in its own variable or overwrite the old one: `hours = float(input("Hours: "))`. Nested calls are evaluated from the inside out: `input` runs first, then `float` converts what it returned.

### Cleaning and checking input before converting

Text typed by people is untidy. A user may add spaces around a number, or press Enter without typing anything. Two habits keep a small program stable. First, `int()` and `float()` already ignore spaces at both ends, so `float(" 2.5 ")` works. Second, an empty answer is the empty string `""`, which is false in a condition, so a check such as `if answer == "":` can ask the question again before any conversion is attempted. The `strip()` method, covered in the string lessons, removes unwanted spaces and is a common first step.

### Converting back to text for messages

When you build a message from pieces, remember that `+` joins only text. `str()` turns a number into text, so `"Total: " + str(amount)` works, while `"Total: " + amount` fails with a `TypeError`. Passing the pieces to `print()` as separate arguments avoids the conversion, because `print()` converts every argument itself. Later lessons show f-strings, which are the cleanest way to put values into a sentence.

## How it works in practice

The fixed version of the billing tool:

```python
ticket = input("Ticket number: ")
hours = float(input("Hours worked: "))
rate = 60

amount = hours * rate
print("Ticket", ticket, "amount:", amount)
```

If the user types `T-481` and `2.5`, the output is:

```
Ticket T-481 amount: 150.0
```

The ticket stays a string because it is an identifier, not a number. The hours become a float, and `2.5 * 60` is `150.0`. The program prints a float because one of the operands is a float.

To print a whole number, convert before the output:

```python
minutes = int(input("Minutes: "))
hours = minutes // 60
rest = minutes % 60
print(hours, "h", rest, "min", sep="")
```

With the input `135`, the output is `2h15min`. The `sep=""` removes the spaces between pieces. The `//` and `%` operators from the previous lesson split the minutes.

Handling the failure the technician hit: typing `2,5` makes `float("2,5")` raise a `ValueError`. For now the lesson is the cause: the string contains a comma, which is not a valid decimal separator in Python. A later lesson shows how to catch the exception with `try` and `except`.

Using `end` to build a line piece by piece:

```python
print("Checking", end="")
print(".", end="")
print(".", end="")
print(" done")
```

The output is the single line `Checking.. done`.

### Quick conversion table

| Expression | Result | Type |
|---|---|---|
| `int("7") + 1` | `8` | `int` |
| `"7" + "1"` | `"71"` | `str` |
| `float("1.5") * 2` | `3.0` | `float` |
| `str(7) + "1"` | `"71"` | `str` |
| `int(7.9)` | `7` | `int` |
| `int("7.9")` | `ValueError` | none |
| `bool("")` | `False` | `bool` |

## Common pitfalls

- **Doing arithmetic on the result of `input()`.** `input("Hours: ") * 60` repeats the text 60 times. Convert first with `int()` or `float()`.
- **Expecting `int()` to round.** It cuts off the fractional part. Use `round()` when you want rounding.
- **Calling `int()` on a string with a decimal point.** `int("3.5")` raises `ValueError`. Use `int(float("3.5"))`.
- **Joining text and numbers with `+`.** `print("Total: " + 5)` raises `TypeError`. Use `print("Total:", 5)` or `str(5)`.
- **Forgetting that `print()` adds a new line.** Use `end=""` when you want to stay on the same line.
- **Typing a decimal comma.** `float("2,5")` fails. Python expects a decimal point.

## Exam focus

- State that `input()` always returns a string, and predict what happens when the result is used in arithmetic without conversion.
- Use `int()`, `float()` and `str()` and predict the result, including truncation by `int()`.
- Predict the exact output of `print()` calls that use `sep` and `end`.
- Recognize when a conversion raises `ValueError` and when an operation raises `TypeError`.
- Put read, convert, process and print together in a short program and trace it with a given input.

## Summary

- `print()` accepts several values, separates them with `sep` (default one space) and finishes with `end` (default new line).
- `input()` returns a string, whatever the user types.
- `int()`, `float()` and `str()` convert between types on request, and Python does not convert text and numbers on its own.
- `int()` truncates floats and rejects strings that are not whole numbers.
- A bad conversion raises `ValueError`, and text mixed with numbers raises `TypeError`.
- Small programs read, convert, process and print, in that order.
