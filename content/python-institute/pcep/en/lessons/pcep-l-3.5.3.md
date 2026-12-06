---
id: pcep-l-3.5.3
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.5.3]
lang: en
title: "Formatting values as strings"
summary: "f-strings with replacement fields, expressions and format specifiers, the format() method, and the older percent operator, with number and width formatting."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Formatted String Literals", "str.format"]
  - url: https://docs.python.org/3/library/string.html
    title: "string module (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Format Specification Mini-Language", "Format String Syntax"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["str.format"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A finance script prints an invoice line: item name, quantity, unit price and total. The first version uses `+` and `str()` everywhere and ends up as a long line of quotes and plus signs. The output is also untidy: prices with one or three decimals do not line up in columns. The task is to produce `Cable       3   19.99   59.97` with fixed widths and two decimals. Python has three ways to build such text, and the modern one, the f-string, makes it short.

## What you need to know

### f-strings

An **f-string** is a string literal with the letter `f` right before the opening quote. Inside it, anything in curly braces `{}` is a **replacement field**: Python evaluates the expression and puts its text into the string.

```python
name = "Ana"
age = 30
print(f"{name} is {age} years old")
```

This prints `Ana is 30 years old`. The braces may contain any expression, not just names: `f"{2 + 3}"` gives `5`, `f"{name.upper()}"` gives `ANA`, and `f"{age * 12} months"` gives `360 months`. Values are converted to text automatically, so no `str()` is needed. To print a literal brace, double it: `f"{{x}}"` gives `{x}`.

### Format specifiers

After the expression, a colon introduces a **format specifier** that controls the look:

```python
price = 19.5
print(f"{price:.2f}")
```

This prints `19.50`. The most useful specifiers:

| Specifier | Meaning | Example | Result |
|---|---|---|---|
| `.2f` | Fixed-point, two decimals (rounds) | `f"{3.14159:.2f}"` | `3.14` |
| `d` | Integer | `f"{42:d}"` | `42` |
| `05d` | Width 5, padded with zeros | `f"{42:05d}"` | `00042` |
| `>8` | Right-aligned in width 8 | `f"{'ab':>8}"` | `      ab` |
| `<8` | Left-aligned in width 8 | `f"{'ab':<8}"` | `ab      ` |
| `^8` | Centered in width 8 | `f"{'ab':^8}"` | `   ab   ` |
| `,` | Thousands separator | `f"{1234567:,}"` | `1,234,567` |
| `.1%` | Percent with one decimal | `f"{0.256:.1%}"` | `25.6%` |

The full syntax is the **format specification mini-language**, documented in the `string` module reference. Numbers align to the right by default, and text aligns to the left.

### The format() method

Before f-strings, text formatting used the `format()` method. The string contains `{}` placeholders and the values are arguments of the method:

```python
"{} has {} disks".format("web1", 4)
```

This gives `web1 has 4 disks`. The placeholders can carry numbers, `{0}` and `{1}`, to choose arguments by position, or names, as in `"{host}".format(host="web1")`, and the same specifiers work after a colon: `"{:.2f}".format(3.14159)` gives `3.14`. You must be able to **read** this form, because a lot of existing code uses it.

### The percent operator

The oldest style uses `%` with codes inside the string. The values follow the operator, in a tuple when there are several:

```python
"%s has %d disks" % ("web1", 4)
```

`%s` inserts text, `%d` an integer and `%f` a float, and `%.2f` gives two decimals. For one value no tuple is needed: `"Total: %d" % 5`. This style still appears in older scripts, and the exam expects you to recognize it, not to prefer it.

### Which style to use

| Style | Example | When |
|---|---|---|
| f-string | `f"{name}: {x:.1f}"` | New code. Short and readable |
| `format()` | `"{}: {:.1f}".format(name, x)` | Templates stored apart from the values |
| `%` operator | `"%s: %.1f" % (name, x)` | Reading old code |

### Rounding and displaying numbers

A common confusion is the difference between rounding a value and formatting it. `round(2.675, 2)` returns a new float, and because of binary storage the result can surprise you (it gives `2.67`). A format specifier such as `:.2f` only changes the text that is produced and leaves the variable alone. For reports, format at the moment of printing and keep the full precision in the variable, so later calculations are not affected by early rounding.

### Building tables of text

To print a table, decide the width of each column first and then use the same specifiers in every row, including the header. Right-align numbers so that the digits line up, and left-align names. A loop over a list of records, with one f-string per row, produces a tidy report in a few lines. Using the same width constants in the header and in the rows keeps the columns aligned when a value is longer than you expected.

## How it works in practice

The invoice line:

```python
item = "Cable"
qty = 3
unit = 19.99
total = qty * unit

print(f"{item:<10}{qty:>3}{unit:>8.2f}{total:>8.2f}")
```

The output is `Cable       3   19.99   59.97`. Each field has a fixed width: the item is left-aligned in 10 characters, the quantity is right-aligned in 3, and the two prices are right-aligned in 8 characters with two decimals. The specifier controls only the display and does not change the stored value.

The same line with the other two styles:

```python
print("{:<10}{:>3}{:>8.2f}{:>8.2f}".format(item, qty, unit, total))
print("%-10s%3d%8.2f%8.2f" % (item, qty, unit, total))
```

Both print the identical line. In the `%` style a minus sign before the width, `%-10s`, means left-aligned.

Expressions and formatted numbers together:

```python
used = 45
size = 60
print(f"Disk: {used}/{size} GB, {used / size:.0%} full")
print(f"Ticket {7:04d} opened")
print(f"{1234567.891:,.2f}")
```

The output is:

```
Disk: 45/60 GB, 75% full
Ticket 0007 opened
1,234,567.89
```

Putting a quote inside an f-string uses the other quote type. In older Python versions you cannot reuse the same quote type inside the braces, so write `f"{data['user']}"` for a dictionary lookup.

Debugging with `=`: `f"{used=}"` prints `used=45`, the expression and its value. It is a handy shortcut while testing.

### Quick check

| Code | Output |
|---|---|
| `f"{'x':>3}"` | `  x` |
| `f"{5:03d}"` | `005` |
| `f"{2/3:.3f}"` | `0.667` |
| `"{1} {0}".format("a", "b")` | `b a` |
| `"%d%%" % 50` | `50%` |

## Common pitfalls

- **Forgetting the `f` prefix.** Without it, the braces are printed as they are, and the values are never inserted.
- **Using the wrong quote inside the braces.** In an f-string delimited by double quotes, use single quotes for the dictionary key inside.
- **Expecting the specifier to change the stored value.** `{x:.2f}` only changes the display. `x` keeps all its digits.
- **Mixing up the number of placeholders and arguments.** `"{} {}".format("a")` raises `IndexError`, and a `%` string with too few values raises `TypeError`.
- **Forgetting the tuple in the `%` style.** More than one value must be in parentheses after the operator.
- **Writing `{{` or `}}` by accident.** Doubled braces print a literal brace and are not replacement fields.

## Exam focus

- Build f-strings with variables and expressions in `{}`.
- Apply common specifiers for decimals, width, alignment and zero padding, and predict the result.
- Recognize and read `format()` with `{}` placeholders and `%` formatting with `%s`, `%d` and `%f`.
- Choose between the three styles and say that f-strings are preferred in new code.
- Explain that formatting changes the displayed text, not the number.

## Summary

- An f-string starts with `f` and evaluates expressions inside `{}`.
- After a colon, specifiers such as `.2f`, `05d`, `>8`, `,` and `%` control the format.
- `str.format()` uses `{}` placeholders, optionally numbered or named.
- The `%` operator uses `%s`, `%d` and `%f` and takes a tuple for several values.
- Doubled braces print literal braces.
- Formatting never changes the stored value.
