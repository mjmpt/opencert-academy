---
id: pcep-l-1.3.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.3.1, pcep-1.3.2]
lang: en
title: "Literals, variables and naming rules"
summary: "The four basic literal types, float accuracy, string quotes, how variables reference values, valid identifiers and the PEP 8 naming conventions."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Numbers", "Strings"]
  - url: https://docs.python.org/3/tutorial/floatingpoint.html
    title: "Floating-Point Arithmetic (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Floating-Point Arithmetic", "binary"]
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-23
    expect: ["Identifiers and keywords", "String and Bytes literals"]
  - url: https://peps.python.org/pep-0008/
    title: "PEP 8, Style Guide for Python Code"
    checked: 2026-12-23
    expect: ["Naming Conventions", "lowercase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: `3.3000000000000003` and Invalid Identifiers in `budget.py`
An onboarding script multiplies `price = 1.1` by `qty = 3` and prints `3.3000000000000003`, prompting Finance to ask whether Python's math engine is broken. Worse, a teammate added variables named `2nd_laptop` and `Total Price`, causing `SyntaxError` before the script can even launch. Mastering Python's four basic literal types, binary floating-point behavior, object references, and PEP 8 naming rules resolves every issue cleanly.
:::

## Recognizing Python's four basic literal types

A **literal** is a fixed value written directly in source code. Inspect any value's runtime type with `type(value)`:

| Type | Meaning | Valid literal forms |
|---|---|---|
| `int` | Arbitrary-precision whole numbers | `0`, `42`, `-7`, `1_000_000`, `0b101` (`5`), `0o17` (`15`), `0xFF` (`255`) |
| `float` | Binary floating-point numbers | `3.14`, `-0.5`, `2.`, `.5`, `1e3` (`1000.0`), `4.5e-2` (`0.045`) |
| `str` | Immutable character sequence | `"Ready"`, `'ok'`, `""`, `"""multi\nline"""` |
| `bool` | Logical truth values | `True`, `False` (capitalized keywords) |

Three literal details appear repeatedly on PCEP-30-03:

- **Integer prefixes and underscores**: `0b` (binary), `0o` (octal), and `0x` (hexadecimal) all produce ordinary `int` values, and underscores (`1_000_000`) are purely visual separators ignored by the parser. Python integers have arbitrary precision, so `2 ** 100` never overflows.
- **Scientific notation is always `float`**: `1e3` produces `1000.0` (`<class 'float'>`), even though mathematically it is a whole number. Similarly `2.` and `.5` are valid floats.
- **String quotes and escapes**: single (`'...'`), double (`"..."`), and triple (`"""..."""`) quotes create identical `str` objects. Choosing `"It's fine"` or `'say "hi"'` avoids escaping quotes; backslashes introduce escape sequences (`\n` newline, `\t` tab, `\\` literal backslash, `\"`, `\'`).
- **Booleans as a subclass of `int`**: `True` behaves as `1` and `False` as `0` in arithmetic (`True + True == 2`), though you should recognize this behavior rather than write arithmetic with booleans in production code.

## Why binary floating-point produces `3.3000000000000003`

CPython stores `float` values in IEEE 754 **binary** floating-point format. Just as `1/3` cannot be written exactly in base 10 (`0.3333...`), base-10 fractions such as `0.1`, `0.2`, and `1.1` repeat infinitely in base 2 and are stored as their nearest binary approximation:

```python
print(0.1 + 0.2)                  # 0.30000000000000004
print(0.1 + 0.2 == 0.3)           # False
print(round(0.1 + 0.2, 2) == 0.3) # True
```

Practical developer rules:
- Never test computed floats with exact `==` equality; round first or check `abs(a-b) < 1e-9`.
- Keep full precision during intermediate calculations and round only when formatting output for humans (or store financial totals in integer cents, such as `110` cents, or use Python's `decimal` module in production). Note also that `round(2.5)` in Python 3 uses banker's rounding (round half to even), so `round(2.5)` produces `2` while `round(3.5)` produces `4`. Understanding IEEE 754 representation alongside `round()` prevents surprises when comparing floating-point totals in reports or PCEP exam output questions.

## Variables are dynamic references, not fixed boxes

Assigning `price = 1.1` binds the name `price` to a `float` object in memory without requiring a type declaration. Rebinding the same name to another type (`count = 5; count = "five"`) is completely valid.

Because assignment binds a **reference**, copying a name creates a second label pointing to the same object, and rebinding one label later never alters the other:

```python
a = 10
b = a
a = 99
print(a, b)   # 99 10
```

Python also supports chained assignment (`x = y = 0`) and tuple unpacking (`low, high = 1, 10`).

## Valid identifiers and PEP 8 naming conventions

| Rule | Legal example | Illegal example & why |
|---|---|---|
| Letters, digits, underscores only | `server_01`, `_cache` | `server name` (space), `server-name` (minus operator) |
| Cannot start with a digit | `laptop_2` | `2nd_laptop` (starts with `2`) |
| Cannot be a keyword | `tier`, `Else` (legal but poor style) | `else`, `class`, `for` |
| Case sensitive | `Total`, `total`, `TOTAL` are three distinct names | Typo `Total` when `total` was defined -> `NameError` |

**PEP 8 conventions** (readability, not syntax errors):
- Variables and functions: **`snake_case`** (`unit_price`, `max_retries`, `elapsed_seconds`).
- Constants: **`UPPER_SNAKE_CASE`** (`MAX_ORDER = 10`).
- Internal/private hint: single leading underscore (`_cache`).
- Avoid ambiguous single-letter names `l`, `O`, `I`, and surround assignment `=` with single spaces.

## Rewriting `budget.py` cleanly

```python
unit_price = 1.1
quantity = 3
total_price = unit_price * quantity

print(total_price)                  # 3.3000000000000003
print(round(total_price, 2))        # 3.3
print(type(total_price), type(quantity))  # <class 'float'> <class 'int'>

in_stock = True
MAX_ORDER = 10
print(quantity <= MAX_ORDER and in_stock) # True

# Cross-type equality check
print(10 == 10.0)   # True (equal numeric value)
print("10" == 10)   # False (str never equals int)
```

:::predict Predict before running: what does this snippet print?
```python
x = 1e2
y = 0x10
print(type(x), x, y)
```
It prints `<class 'float'> 100.0 16`. Scientific notation `1e2` always creates a **`float`** (`100.0`), while hexadecimal literal `0x10` equals `1 * 16 + 0 = 16` (`int`).
:::

## Store cent values and label each unit

The [Python tutorial on floating-point arithmetic](https://docs.python.org/3/tutorial/floatingpoint.html) gives an example in which `0.1 + 0.1 + 0.1 == 0.3` is false. Use that comparison to test the budget script. The example below assigns integer cents to a ticket estimate. Its identifiers and prices are course examples, and the assertions can run in CPython.

```python
unit_price_cents = 110
planned_units = 3
projected_cents = unit_price_cents * planned_units
assert projected_cents == 330
paid_cents = projected_cents
planned_units = 4
assert paid_cents == 330
assert unit_price_cents * planned_units == 440
print(paid_cents)
```

The first two literals are integers. The result is also an integer and records an exact count of cents. Separately, `1.10` is a float literal, regardless of the written trailing zero. If a spreadsheet exports numeric-looking text, `"110"` is a string literal representing the exported characters. Before performing arithmetic with imported values, find which unit the column specifies and which type the importer supplies. Converting dollars and labeling them as cents introduces an entirely different error from floating-point approximation.

Trace the names after the first assertion. Both `paid_cents` and `projected_cents` refer to the current integer result. Rebinding `planned_units` does not recompute the multiplication. If revised estimates should appear in the report, calculate an updated result explicitly. A test that checks both an unchanged payment and a revised projection protects the distinction.

Choose an identifier that identifies its unit, for example `unit_price_cents`. It meets the syntax rules and follows the [PEP 8 function and variable naming convention](https://peps.python.org/pep-0008/#function-and-variable-names). An identifier can be syntactically valid and still communicate poorly. In a charge worksheet, `data` leaves reviewers to infer whether a value contains a quantity, a price, or a status.

For measured values modeled as floats, a different comparison can be appropriate. The same Python tutorial demonstrates `math.isclose()` for values that are close enough for a stated tolerance. A cents-based bill has an exact integer requirement, while a sensor test can have an explicit tolerance derived from its measurement policy. Choose the representation and validation together, then cover the boundary in the test.

:::warning Common literal and naming pitfalls
- **Assuming `1e3` or `2.` is an `int`**: both produce `float` objects (`1000.0`, `2.0`).
- **Comparing computed floats with `==`**: binary rounding makes `0.1 + 0.2 == 0.3` evaluate to `False`.
- **Putting hyphens or spaces inside variable names**: `total-price` parses as `total` minus `price`; use `total_price`.
- **Assuming `b = a` links `b` permanently to future reassignments of `a`**: rebinding `a = 99` leaves `b` referencing `10`.
- **Confusing numeric equality with string equality**: `10 == 10.0` is `True`, whereas `"10" == 10` is `False`.
:::

:::exam-lens PCEP objectives 1.3.1 & 1.3.2 checklist
- Identify `int` (including `0b`, `0o`, `0x`, `_` separators), `float` (including `1e3`, `2.`, `.5`), `str` (quotes & escape sequences), and `bool` literals and their `type()`.
- Explain binary floating-point imprecision (`0.1 + 0.2`) and safe rounding/comparison strategies.
- Validate legal Python identifiers vs illegal names, trace dynamic variable rebinding, and apply PEP 8 `snake_case` and `UPPER_SNAKE_CASE` conventions.
:::
