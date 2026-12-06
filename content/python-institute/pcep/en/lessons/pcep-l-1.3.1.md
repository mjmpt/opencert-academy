---
id: pcep-l-1.3.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.3.1, pcep-1.3.2]
lang: en
title: "Literals, variables and naming rules"
summary: "The four basic literal types, float accuracy, string quotes, how variables reference values, valid identifiers and the PEP 8 naming conventions."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Numbers", "Strings"]
  - url: https://docs.python.org/3/tutorial/floatingpoint.html
    title: "Floating-Point Arithmetic (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Floating-Point Arithmetic", "binary"]
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Identifiers and keywords", "String and Bytes literals"]
  - url: https://peps.python.org/pep-0008/
    title: "PEP 8, Style Guide for Python Code"
    checked: 2026-12-05
    expect: ["Naming Conventions", "lowercase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An onboarding script for new employees calculates a laptop budget. A teammate wrote `price = 1.1`, `qty = 3`, `total = price * qty`, and the report showed `3.3000000000000003` instead of `3.3`. The person reading the report asked whether the script was broken. In the same file a variable named `2nd_laptop` fails to run, and another called `Total Price` fails as well. All of these problems come from the same topic: which values Python can write directly in code, how a name is attached to a value, and which names are allowed.

## What you need to know

### Literals and the basic data types

A **literal** is a value written directly in the source code. Python has four basic types you must be able to recognize from their literals.

| Type | Meaning | Literal examples |
|---|---|---|
| `int` | Whole numbers, positive, negative or zero | `0`, `42`, `-7`, `1_000_000` |
| `float` | Numbers with a fractional part | `3.14`, `-0.5`, `2.`, `1e3`, `4.5e-2` |
| `str` | Text, a sequence of characters | `"Ready"`, `'ok'`, `""` |
| `bool` | Logical values | `True`, `False` |

The built-in function `type()` tells you what Python thinks a value is: `type(42)` shows `<class 'int'>`, `type(3.14)` shows `<class 'float'>`, `type("a")` shows `<class 'str'>` and `type(True)` shows `<class 'bool'>`.

**Integers** have no fixed size limit in Python, so `2 ** 100` works without overflow. You may use underscores to make large numbers readable: `1_000_000` is the same value as `1000000`. Prefixes give other bases: `0b101` is binary (value 5), `0o17` is octal (15) and `0xFF` is hexadecimal (255).

**Floats** use a decimal point or an exponent. `1e3` means 1 times ten to the third power, so the value is `1000.0`, and it is a `float` even though it looks like a round number. `3.` and `.5` are valid floats. `4.5e-2` equals `0.045`.

**Booleans** are exactly two values, `True` and `False`, spelled with a capital first letter. They are keywords. A `bool` behaves like a number in arithmetic: `True + True` gives `2`. That is a curiosity to recognize, not a style to use.

### Floating-point accuracy

Computers store floats in binary. Many decimal fractions, such as `0.1`, have no exact binary form, just like one third has no exact decimal form. Python shows the closest value it can store. The tutorial page on floating-point arithmetic explains that the stored value of `0.1` is slightly different from one tenth. The effect appears when you combine values:

```python
print(0.1 + 0.2)
print(0.1 + 0.2 == 0.3)
print(round(0.1 + 0.2, 2) == 0.3)
```

The three lines print `0.30000000000000004`, `False` and `True`. This is the behavior of binary floating-point, not a bug in Python. Practical rules:

- Never compare two floats for exact equality when they came from calculations. Round them first or check that the difference is very small.
- Money needs care. Real systems often keep integer cents (`1999` instead of `19.99`) or use the `decimal` module, which is beyond this exam.
- Display with rounding for people, and keep the full value for calculations.

### String literals

A **string literal** is text between quotes. Single quotes, double quotes and triple quotes are all valid. `'ok'` and `"ok"` are the same value, and the choice lets you include the other quote character without trouble: `"It's fine"` and `'say "hi"'`. A backslash starts an **escape sequence**, for example `\n` for a new line, `\t` for a tab, `\\` for one backslash, and `\"` or `\'` for a quote. Triple quotes (`'''` or `"""`) allow a string to run across several lines. Strings get a full lesson later in the course.

### Variables and names

A **variable** is a name that refers to a value. The assignment statement `price = 1.1` creates the float value and makes the name `price` refer to it. Python has no separate declaration step and no type written next to the name. The name can later refer to a value of a different type:

```python
count = 5
count = "five"
```

Both lines are valid. The name is only a label. That also means two names can refer to the same value, and re-assigning one name never changes the other:

```python
a = 10
b = a
a = 99
print(a, b)
```

The output is `99 10`. The line `b = a` made `b` refer to the same integer as `a`. Then `a = 99` moved only the name `a`.

### Valid identifiers

An **identifier** is a name that you choose for a variable, function or other object. The rules:

- It may contain letters, digits and the underscore.
- It cannot start with a digit. `2nd_laptop` is invalid, `laptop_2` is valid.
- It cannot contain spaces or symbols such as `-`, `$` or `.`. `Total Price` and `total-price` are invalid, `total_price` is valid.
- It cannot be a keyword.
- It is **case sensitive**: `Total`, `total` and `TOTAL` are three different names.

### PEP 8 naming and assignment style

PEP 8 is the official style guide. For variable names it recommends **lowercase words separated by underscores**, such as `unit_price` and `max_retries`. Names should say what the value is: `elapsed_seconds` is better than `x`. Constants are written in capital letters with underscores: `MAX_USERS = 50`. A single leading underscore marks a name as internal by convention. Put one space on each side of the `=` in an assignment, and avoid names that look like digits or are hard to tell apart, such as a lowercase `l` or capital `O`. Python also allows **multiple assignment** (`x = y = 0`) and **tuple unpacking** (`low, high = 1, 10`), which assign several names in one statement.

## How it works in practice

Rewrite the onboarding script with correct names and careful numeric handling:

```python
unit_price = 1.1
quantity = 3
total_price = unit_price * quantity
print(total_price)
print(round(total_price, 2))
print(type(total_price), type(quantity))

in_stock = True
MAX_ORDER = 10
print(quantity <= MAX_ORDER and in_stock)
```

`unit_price * quantity` is a `float` times an `int`, so the result is a `float`. The first `print` shows `3.3000000000000003`, which is exactly why the report used `round(total_price, 2)`, and the second `print` shows `3.3`. The `type` line shows `<class 'float'> <class 'int'>`. The last line prints `True`.

Check an identifier quickly in your head with this list:

| Name | Valid? | Reason |
|---|---|---|
| `server_01` | Yes | Letters, digits and underscore, starts with a letter |
| `01_server` | No | Starts with a digit |
| `server name` | No | Contains a space |
| `server-name` | No | The hyphen is the minus operator |
| `_cache` | Yes | May start with an underscore |
| `else` | No | Keyword |
| `Else` | Yes | Case sensitive, but poor style |

And a short check of the types of different literals:

```python
print(type(7), type(7.0), type("7"), type(True))
print(10 == 10.0)
print("10" == 10)
```

The first line shows `<class 'int'> <class 'float'> <class 'str'> <class 'bool'>`. The second line prints `True`, because Python compares the numeric values. The third prints `False`, because a string is never equal to a number.

## Common pitfalls

- **Starting a name with a digit or using a space or hyphen in it.** Use letters, digits and underscores, and start with a letter or underscore.
- **Assuming a float is exact.** `0.1 + 0.2` is not exactly `0.3`. Round for display, and never test floats for exact equality after a calculation.
- **Forgetting that `1e3` is a float.** Scientific notation always produces a `float`, even when the value is a whole number.
- **Mixing up `=` and `==`.** A single equals sign assigns a value to a name. Two equals signs compare two values.
- **Thinking `b = a` copies the value for later changes.** It makes two names for the same value. Re-assigning `a` afterwards does not change `b`.
- **Writing `true` or `none`.** The literals are `True`, `False` and `None`. Capital letters are required.

## Exam focus

- Name the type that a literal produces (`int`, `float`, `str` or `bool`) and recognize forms such as `1e3`, `0xFF` and `1_000`.
- Explain why floating-point results can show small errors, and choose rounding instead of exact comparison.
- Choose valid identifiers and reject invalid ones, including keywords and names that start with a digit.
- Apply PEP 8 naming: lowercase with underscores for variables, capital letters for constants.
- Trace what several names refer to after a sequence of assignments.

## Summary

- A literal is a value written in code. The four basic types are `int`, `float`, `str` and `bool`.
- Floats are stored in binary, so some decimal fractions cannot be exact. Round before comparing or displaying.
- Strings use single, double or triple quotes. A backslash starts an escape sequence.
- A variable is a name that refers to a value. Assignment creates or moves the reference.
- Identifiers use letters, digits and underscores, cannot start with a digit and are case sensitive.
- PEP 8 prefers lowercase names with underscores and capital letters for constants.
