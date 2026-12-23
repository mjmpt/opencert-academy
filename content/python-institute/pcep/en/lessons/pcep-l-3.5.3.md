---
id: pcep-l-3.5.3
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.5.3]
lang: en
title: "Formatting values as strings"
summary: "f-strings with replacement fields, expressions and format specifiers, the format() method, and the older percent operator, with number and width formatting."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/inputoutput.html
    title: "Input and Output (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Formatted String Literals", "str.format"]
  - url: https://docs.python.org/3/library/string.html
    title: "string module (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Format Specification Mini-Language", "Format String Syntax"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["str.format"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Reporting Ticket: Aligning Invoice Columns Without Manual `+ str()` Glue
A billing script concatenates item names, quantities, unit prices, and totals using `+` and `str()`, producing jagged columns where `19.5` prints one decimal and `59.9700001` spills past the margin. Operations needs fixed-width tabular lines like `Cable       3   19.99   59.97`. Python provides three string formatting mechanisms: modern **f-strings**, **`str.format()`**, and legacy **`%` formatting**. Knowing all three lets you write clean new code and accurately read legacy code on the PCEP exam.
:::

## Modern f-strings (`f"..."`) and replacement fields

An **f-string** (formatted string literal) places `f` or `F` directly before the opening quote. Each `{...}` block is a **replacement field** evaluated at runtime and converted to text automatically without explicit `str()`:

```python
name = "Ana"
age = 30
print(f"{name} is {age} years old")        # Ana is 30 years old
print(f"{name.upper()}: {age * 12} mos")   # ANA: 360 mos
print(f"{{literal}}")                      # {literal}  (double braces escape { and })
print(f"{age=}")                           # age=30     (quick debug specifier)
```

Remember: **forgetting the `f` prefix** is completely valid syntax; Python simply prints the literal text `"{name} is {age} years old"` without evaluating anything.

## The Format Specification Mini-Language

Inside a replacement field, a colon (`:`) introduces a **format specifier** controlling width, alignment, padding, grouping, and numeric precision:

| Specifier | Meaning | Example | Output |
|---|---|---|---|
| `.2f` | Fixed-point float rounded to 2 decimals | `f"{3.14159:.2f}"` | `"3.14"` |
| `d` | Base-10 integer | `f"{42:d}"` | `"42"` |
| `05d` | Zero-padded integer in width 5 | `f"{42:05d}"` | `"00042"` |
| `<8` | Left-aligned in width 8 (default for strings) | `f"{'ab':<8}"` | `"ab      "` |
| `>8` | Right-aligned in width 8 (default for numbers) | `f"{'ab':>8}"` | `"      ab"` |
| `^8` | Centered in width 8 | `f"{'ab':^8}"` | `"   ab   "` |
| `,` | Thousands comma separator | `f"{1234567:,}"` | `"1,234,567"` |
| `,.2f` | Thousands separator + 2 fixed decimals | `f"{1234567.891:,.2f}"` | `"1,234,567.89"` |
| `.1%` | Multiplies by 100, adds `%`, 1 decimal | `f"{0.256:.1%}"` | `"25.6%"` |

### Display formatting vs stored precision

Formatting with `:.2f` changes **only the rendered output string**. The underlying float variable keeps its full binary precision intact. Keep unrounded values in variables for downstream arithmetic and apply format specifiers only when producing final output. Also note that `round(2.675, 2)` produces `2.67` due to IEEE 754 binary floating-point representation and round-half-to-even rules.

## Reading `str.format()` and legacy `%` formatting

### `str.format()`

`str.format()` separates the template string from the values, which remains helpful when templates come from configuration files or translation catalogs. Placeholders support automatic positional order (`{}`), explicit numeric indexes (`{0}`, `{1}`), keyword names (`{host}`), and the exact same mini-language after `:`:

```python
print("{} has {} disks".format("web1", 4))             # web1 has 4 disks
print("{1} before {0}".format("first", "second"))      # second before first
print("{host}: {pct:.1%}".format(host="db1", pct=0.82)) # db1: 82.0%
```

Supplying fewer arguments than `{}` placeholders raises **`IndexError`** (or **`KeyError`** for missing named keys).

### Legacy `%` operator (`printf`-style)

Older Python scripts use `%` with type codes (`%s` string, `%d` integer, `%f` float, `%.2f` two decimals, `%%` literal percent sign):

```python
print("Total: %d" % 5)                       # Total: 5 (single value needs no tuple)
print("%s has %d disks" % ("web1", 4))       # web1 has 4 disks (multiple values REQUIRE tuple)
print("Progress: %d%%" % 75)                 # Progress: 75%
```

Passing multiple values without wrapping them in a tuple (or passing the wrong count of values) raises **`TypeError`**.

## Comparing all three styles on the invoice line

```python
item = "Cable"
qty = 3
unit = 19.99
total = qty * unit

# 1. f-string (preferred in modern Python)
print(f"{item:<10}{qty:>3}{unit:>8.2f}{total:>8.2f}")

# 2. str.format() (stored templates)
print("{:<10}{:>3}{:>8.2f}{:>8.2f}".format(item, qty, unit, total))

# 3. Legacy % formatting (%-10s means left-aligned width 10)
print("%-10s%3d%8.2f%8.2f" % (item, qty, unit, total))
```

All three produce the exact aligned line: `Cable       3   19.99   59.97`.

| Style | Preferred use case | Missing-value error | Literal brace / percent escape |
|---|---|---|---|
| f-string (`f"..."`) | Default choice for all new Python code | `NameError` at runtime | `{{` and `}}` |
| `str.format()` | Reusable templates stored separately from data | `IndexError` / `KeyError` | `{{` and `}}` |
| `%` operator | Maintaining legacy scripts & logging calls | `TypeError` | `%%` |

### Quote pairing and multi-row table alignment

When accessing a dictionary key inside a double-quoted f-string, use the opposite quote type inside the braces (`f"{data['user']}"`) so your code stays readable and compatible across every Python 3 version (Python 3.12+ relaxed quote reuse, but alternating quotes avoids ambiguity on older runtimes and exam questions). When printing multi-row reports, apply the exact same column widths in both the header row (`f"{'Item':<10}{'Qty':>4}{'Total':>9}"`) and every data row so headers and numeric digits align vertically even as numbers grow from 1 digit to 4 digits. Remember that if a string or number is wider than the specified width (for example `f"{123456:>4}"`), Python **never truncates** the number: it expands the field to show all digits faithfully.

:::predict Predict before running: what does this snippet print?
```python
x = 7
rate = 0.25
print(f"#{x:03d} {rate:.0%} {{ok}}")
```
It prints **`#007 25% {ok}`**. `03d` zero-pads `7` to width 3 (`007`), `.0%` multiplies `0.25` by 100 with zero decimal places (`25%`), and doubled braces `{{ok}}` render literal `{ok}`.
:::

## Render a charge line and preserve the stored value

The [Python tutorial's formatted string examples](https://docs.python.org/3/tutorial/inputoutput.html#formatted-string-literals) show `f'{math.pi:.3f}'` producing `3.142` and an integer field with a minimum width for aligning a table. Adapt both patterns to a maintenance charge report. The label and charge are course data.

```python
ticket = "R14"
hours = 3
charge = 12.375
line = f"{ticket:<6}{hours:>3d}{charge:>9.2f}"
assert line == "R14     3    12.38"
assert charge == 12.375
print(line)
```

The label field is left-aligned to a minimum width of six characters, adding three spaces after `R14`. The hours field is right-aligned in three characters, adding two more spaces before the 3. The last field is nine characters wide and displays two decimal places. Its value renders as `12.38`, preceded by four spaces. The numeric object under `charge` still has its original value because formatting constructs a string. Testing the exact line allows a reviewer to catch incorrect spacing separately from wrong charge arithmetic.

The [format specification reference](https://docs.python.org/3/library/string.html#format-specification-mini-language) defines width as a minimum. A ticket identifier longer than six characters is kept in full and extends the total line length. If the file needs fixed-width columns for another program, check input lengths before formatting or use a delimiter format that supports variable width. A human-readable report can tolerate a wide label, even if the next field shifts.

| Requirement | Format | Effect |
|---|---|---|
| Left-aligned ticket label | `{ticket:<6}` | Pads on the right when short |
| Right-aligned integer count | `{hours:>3d}` | Pads on the left when short |
| Charge with two decimals | `{charge:>9.2f}` | Decimal presentation with minimum width |

Test a zero count, a long identifier, and a negative amount if the ticket can represent refunds. The minus sign occupies one position in the field. Try passing the text `"3"` to the integer formatting expression. Python expects an integer-compatible value for the `d` format and will complain when it is given this string. The report boundary is also where you choose how much precision to show. The formatting rule can round the display without changing stored data, and it should follow the reporting policy for that field.

:::warning Common string formatting traps on PCEP-30-03
- **Forgetting the leading `f`**: `"{price:.2f}"` prints literal braces instead of formatting `price`.
- **Thinking `{x:.2f}` rounds `x` in memory**: `x` remains completely unchanged; only the returned string is formatted.
- **Forgetting that `.1%` multiplies by 100**: `f"{25:.1%}"` prints `"2500.0%"`, not `"25.0%"`; pass `0.25` for `25.0%`.
- **Omitting tuple parentheses with `%` for 2+ values**: `"%s %d" % "a", 1` fails with `TypeError`; write `("a", 1)`.
- **Mismatched placeholder counts**: `"{} {}".format("only_one")` raises `IndexError`; `"%s %s" % ("only_one",)` raises `TypeError`.
:::

:::exam-lens PCEP objective 3.5.3 string formatting checklist
- Build f-strings containing expressions, method calls, escaped `{{}}` braces, and `f"{x=}"` debug notation.
- Predict exact outputs for `.2f`, `05d`, `<`, `>`, `^`, `,`, and `%` format specifiers without confusing display formatting with variable mutation.
- Read and trace `str.format()` (positional, numbered, named) and legacy `%` (`%s`, `%d`, `%f`, `%%`) formatting accurately.
:::
