---
id: pcep-l-1.4.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.4.1]
lang: en
title: "Numeric operators, assignment and precedence"
summary: "The seven numeric operators, plus and times with strings, assignment and augmented assignment, unary and binary operators, and the precedence and associativity rules."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-05
    expect: ["precedence", "unary", "binary"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Numeric Types", "Boolean Operations"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Numbers", "floor division"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An operations analyst builds a quick capacity calculator. A server has 1,000 GB of disk and each backup takes 48 GB. The script must report how many full backups fit, how much space is left over, and what percentage of the disk one backup uses. The first version prints `20.833333333333332` backups, which makes no sense for a count of whole files, and a colleague's fix `1000 // 48 * 100 / 1000` gives a different answer than `1000 // (48 * 100 / 1000)`. Understanding what each operator returns, and in what order Python applies them, solves both problems.

## What you need to know

### The numeric operators

Python has seven arithmetic operators that the exam expects you to know.

| Operator | Name | Example | Result | Notes |
|---|---|---|---|---|
| `+` | Addition | `7 + 2` | `9` | Also joins strings |
| `-` | Subtraction | `7-2` | `5` | Also negates a number |
| `*` | Multiplication | `7 * 2` | `14` | Also repeats strings |
| `/` | True division | `7 / 2` | `3.5` | Always returns a `float` |
| `//` | Floor division | `7 // 2` | `3` | Rounds down to the next lower whole number |
| `%` | Modulo (remainder) | `7 % 2` | `1` | Remainder of floor division |
| `**` | Exponentiation | `7 ** 2` | `49` | Power |

Three details cause most exam mistakes.

- `/` always produces a `float`, even when the division is exact. `8 / 2` is `4.0`, not `4`.
- `//` rounds toward **minus infinity**, not toward zero. `7 // 2` is `3`, but `-7 // 2` is `-4`. If either operand is a float, the result is a float with a whole value: `7 // 2.0` is `3.0`.
- `%` goes together with `//`. For every pair, `(a // b) * b + a % b` equals `a`. The result of `%` takes the sign of the right operand, so `-7 % 3` is `2`. For ordinary positive numbers it is simply the remainder, which makes it perfect for questions such as "is this number even" (`n % 2 == 0`).

If both operands are `int`, `+`, `-`, `*`, `//`, `%` and `**` (with a non-negative exponent) give an `int`. If either operand is a `float`, the result is a `float`. A negative exponent such as `2 ** -1` also gives a float, `0.5`.

### Plus and times with strings

The same symbols work on text, with a different meaning.

- `+` between two strings **concatenates** them: `"disk" + "01"` is `"disk01"`.
- `*` between a string and an integer **repeats** the string: `"-" * 5` is `"-----"`.

Python never converts silently between text and numbers. `"Total: " + 5` raises a `TypeError`, and `"5" * "5"` does too. Convert first (the next lessons cover `str()` and `int()`) or use a comma in `print`.

### Assignment and augmented assignment

The **assignment operator** `=` stores the value of the right-hand side under the name on the left. An **augmented assignment** combines an operation with the assignment: `x += 5` means `x = x + 5`. The same shape exists for every arithmetic operator: `-=`, `*=`, `/=`, `//=`, `%=` and `**=`. They also work with strings: `log += "ok"` extends the string and `line *= 2` repeats it.

### Unary and binary operators

The number of operands decides the kind. A **binary operator** has two operands, one on each side: `a + b`, `a // b`. A **unary operator** has one operand. The unary minus (`-x`) and unary plus (`+x`) are written in front of a value, and `not x` is also unary. The minus sign is therefore two different operators depending on its position: in `5-3` it is binary subtraction, in `-3` it is unary negation.

### Precedence, associativity and binding

When an expression has several operators, **precedence** decides which one goes first. For the arithmetic operators, from the highest to the lowest priority:

1. `**`
2. unary `+` and `-`
3. `*`, `/`, `//`, `%`
4. binary `+` and `-`

Parentheses override everything. When two operators have the same precedence, **associativity** decides the order. Most binary operators are **left-associative**, meaning they are evaluated from left to right: `100 / 5 * 2` is `(100 / 5) * 2`, which is `40.0`. Exponentiation is the exception. It is **right-associative**, so `2 ** 3 ** 2` is `2 ** (3 ** 2)`, which is `512`, not `64`.

**Binding** is how strongly an operator holds on to its neighbors. The unary minus binds less tightly than `**` on its right, so `-2 ** 2` means `-(2 ** 2)` and gives `-4`. But `2 ** -2` is `0.25`, because a unary operator on the right-hand side of `**` is taken as part of the exponent. The reference page for expressions contains the full precedence table.

## How it works in practice

Now the capacity calculator from the scenario:

```python
disk_gb = 1000
backup_gb = 48

full_backups = disk_gb // backup_gb
leftover_gb = disk_gb % backup_gb
percent_used = backup_gb / disk_gb * 100

print(full_backups)
print(leftover_gb)
print(percent_used)
```

The output is:

```
20
40
4.8
```

`1000 // 48` is the whole number of backups, 20. The remainder `1000 % 48` is 40, and indeed `20 * 48 + 40` is 1000. The percentage uses `/`, so it is a float. The expression `backup_gb / disk_gb * 100` is evaluated left to right: first `48 / 1000` is `0.048`, then `0.048 * 100` is `4.8`.

Compare the two expressions from the colleague's fix:

```python
print(1000 // 48 * 100 / 1000)
print(1000 // (48 * 100 / 1000))
```

In the first line `//`, `*` and `/` have the same precedence and go from left to right: `1000 // 48` is 20, `20 * 100` is 2000, and `2000 / 1000` is `2.0`. In the second line the parentheses go first: `48 * 100 / 1000` is `4.8`, and then `1000 // 4.8` is `208.0`, because one operand is a float. The two lines differ only in the position of parentheses and give very different results.

Augmented assignment keeps a running total:

```python
used = 0
used += 48
used += 48
used *= 2
print(used)
```

The value goes from 0 to 48, to 96 and then to 192. The output is `192`. Strings use the same operators:

```python
banner = "=" * 10
banner += "> start"
print(banner)
```

This prints `==========> start`.

### Operator results at a glance

| Expression | Result | Why |
|---|---|---|
| `9 / 3` | `3.0` | `/` is always float |
| `9 // 2` | `4` | Floor division of two integers is an integer |
| `-9 // 2` | `-5` | Rounds down, not toward zero |
| `9 % 4` | `1` | Remainder |
| `2 ** 3 ** 2` | `512` | Right-associative power |
| `-3 ** 2` | `-9` | Power binds more tightly than unary minus |
| `2 + 3 * 4` | `14` | Multiplication first |
| `"ab" * 3` | `"ababab"` | String repetition |

## Common pitfalls

- **Expecting `/` to return an integer.** Use `//` when you need a whole number, or convert with `int()` when truncation is what you want.
- **Assuming `//` truncates toward zero.** It rounds down. `-7 // 2` is `-4`. This matters for negative values such as temperature differences or offsets.
- **Reading `2 ** 3 ** 2` from left to right.** Powers are right-associative and the answer is 512.
- **Forgetting parentheses when mixing operators.** `a + b / 2` is not the average of `a` and `b`. Write `(a + b) / 2`.
- **Adding text and numbers.** `"Items: " + 3` is a `TypeError`. Convert the number to text first, or print the pieces separately.
- **Confusing `=` with `+=`.** `total = 5` replaces the value. `total += 5` adds to what was there.

## Exam focus

- Compute the result and the type of expressions that use `**`, `*`, `/`, `%`, `//`, `+` and `-`, including negative operands.
- Use `+` and `*` with strings, and recognize the `TypeError` when text meets a number.
- Rewrite and trace augmented assignments such as `x -= 3` and `x //= 2`.
- Distinguish unary from binary operators by the number of operands.
- Apply precedence, associativity and parentheses to evaluate a mixed expression by hand, including the right-associative power.

## Summary

- `+`, `-`, `*`, `/`, `//`, `%` and `**` are the arithmetic operators. `/` always returns a float.
- `//` rounds down and `%` returns the matching remainder, with the sign of the right operand.
- `+` joins strings and `*` repeats them, and neither mixes text with numbers.
- Augmented assignment such as `x += 1` updates a name using its own value.
- Unary operators take one operand and binary operators take two.
- Precedence puts `**` first, then unary signs, then `*`, `/`, `//`, `%`, then `+` and `-`. Powers group from right to left.
