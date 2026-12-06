---
id: pcep-l-1.4.1b
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.4.1]
lang: en
title: "Relational and Boolean operators"
summary: "Comparing values with the six relational operators, combining conditions with not, and and or, short-circuit evaluation, chained comparisons and Boolean expressions."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Comparisons", "Boolean operations"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Boolean Operations", "Comparisons"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["bool"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A monitoring script must raise an alert when CPU usage is at least 90 percent, or when memory usage is above 80 percent and the host is not in maintenance mode. A teammate wrote `if cpu >= 90 or mem > 80 and not maint:`. In testing, a host in maintenance with 95 percent CPU still alerts, and another test with `cpu = 50` and `mem = 85` alerts only when maintenance is off. Both results are correct, and the teammate wants to know why. To explain it, you need to know how comparisons produce Booleans and in what order `not`, `and` and `or` are evaluated.

## What you need to know

### Relational operators

A **relational operator** compares two values and returns a `bool`: `True` or `False`.

| Operator | Meaning | Example | Result |
|---|---|---|---|
| `==` | Equal to | `5 == 5` | `True` |
| `!=` | Not equal to | `5 != 5` | `False` |
| `>` | Greater than | `7 > 3` | `True` |
| `>=` | Greater than or equal to | `3 >= 3` | `True` |
| `<` | Less than | `2 < 1` | `False` |
| `<=` | Less than or equal to | `2 <= 2` | `True` |

The most common beginner error is to write `=` where `==` is needed. A single `=` is an assignment, and Python rejects it as a condition in an `if` line. Comparison also works on other types. Strings compare **alphabetically by character code**, so `"apple" < "banana"` is `True`, and all capital letters sort before all lowercase letters: `"Zebra" < "apple"` is `True`. An integer and a float with the same value are equal (`1 == 1.0` is `True`), but a string never equals a number (`"1" == 1` is `False`).

Comparisons can be **chained**. `1 < x < 10` means `1 < x and x < 10`, with `x` evaluated only once. It reads like a math range check and is the idiomatic way to test whether a value is between two limits.

### Boolean values and expressions

A **Boolean expression** is any expression whose value is `True` or `False`. Comparisons are Boolean expressions, and so are combinations of them. The built-in `bool()` function converts any value to a Boolean. The values that count as false in a condition include `0`, `0.0`, the empty string `""`, empty collections and `None`. Everything else counts as true. That is why `if name:` is a short way to check that a string is not empty. The exam focuses on comparisons and the three Boolean operators.

### The Boolean operators

| Operator | Meaning | `True` when |
|---|---|---|
| `not` | Negation (unary) | Its operand is false |
| `and` | Conjunction | Both operands are true |
| `or` | Disjunction | At least one operand is true |

The truth table for the two binary operators:

| `a` | `b` | `a and b` | `a or b` |
|---|---|---|---|
| `True` | `True` | `True` | `True` |
| `True` | `False` | `False` | `True` |
| `False` | `True` | `False` | `True` |
| `False` | `False` | `False` | `False` |

**Precedence** among them is `not` first, then `and`, then `or`. All of them have lower precedence than comparisons, so `a > 1 and b < 5` needs no parentheses around the comparisons. Parentheses still help readers: `(a and b) or c` is clearer than `a and b or c`, even though both mean the same.

### Short-circuit evaluation

Python evaluates `and` and `or` from left to right and **stops as soon as the result is known**. In `False and anything`, the answer is already `False`. In `True or anything`, the answer is already `True`. The right-hand side is not evaluated at all. This is useful for guarding an operation: `count != 0 and total / count > 10` never divides by zero, because when `count` is `0` the left side is `False` and the division is skipped.

The result of `and` and `or` is actually the **value of the operand that decided the outcome**, not always a `bool`. `0 or 5` gives `5`, and `"" or "default"` gives `"default"`. For the exam it is enough to know that when both operands are Booleans, the result is a Boolean.

## How it works in practice

Evaluate the alert condition from the scenario step by step:

```python
cpu = 50
mem = 85
maint = False

alert = cpu >= 90 or mem > 80 and not maint
print(alert)
```

First the comparisons: `cpu >= 90` is `False` and `mem > 80` is `True`. Then `not maint` is `True`. Because `and` has higher precedence than `or`, the grouping is `False or (True and True)`, which is `True`. The output is `True`.

Now the maintenance case:

```python
cpu = 95
mem = 40
maint = True
print(cpu >= 90 or mem > 80 and not maint)
```

`cpu >= 90` is `True`. The `or` is short-circuited, and the answer is `True` even though maintenance is on. If the rule says "no alert at all during maintenance", the condition is wrong, and the fix needs parentheses:

```python
alert = (cpu >= 90 or mem > 80) and not maint
print(alert)
```

Now the output is `False`, because `not maint` is `False`. The expression has the same words and different parentheses, and the meaning changed. Chained comparisons make range checks short:

```python
port = 8080
print(1024 <= port <= 65535)
print(port < 1024 or port > 65535)
```

This prints `True` and then `False`. A guard with short-circuiting:

```python
count = 0
total = 100
print(count != 0 and total / count > 10)
```

This prints `False` and does not raise `ZeroDivisionError`, because the division is never evaluated.

### Evaluation order

| Step | Operators | Example inside `a < 5 or not b and c` |
|---|---|---|
| 1 | Comparisons | `a < 5` |
| 2 | `not` | `not b` |
| 3 | `and` | `(not b) and c` |
| 4 | `or` | `(a < 5) or ((not b) and c)` |

## Common pitfalls

- **Using `=` instead of `==`.** One compares and one assigns. A condition needs a comparison.
- **Writing `x == 1 or 2`.** The right side is the number `2`, which is always true. Write `x == 1 or x == 2`, or use `x in (1, 2)`.
- **Relying on precedence without parentheses.** `a or b and c` groups as `a or (b and c)`. Add parentheses when the meaning matters.
- **Comparing floats for exact equality.** After arithmetic, `0.1 + 0.2 == 0.3` is `False`. Compare a rounded value or a small tolerance.
- **Comparing strings of different case.** `"Admin" == "admin"` is `False`. Convert with `.lower()` before comparing user input.
- **Forgetting that short-circuiting skips the right side.** If the right side has a side effect, such as a function call, it may not run.

## Exam focus

- Evaluate a comparison and name the result type, `bool`.
- Build and evaluate Boolean expressions with `not`, `and` and `or`, applying the precedence `not`, then `and`, then `or`.
- Use chained comparisons for range checks.
- Explain short-circuit evaluation and use it as a guard.
- Distinguish `=` from `==` and recognize `!=` as the negation of `==`.

## Summary

- Relational operators `==`, `!=`, `>`, `>=`, `<` and `<=` return `True` or `False`.
- Strings compare by character code, and a number never equals a string.
- `not` goes first, then `and`, then `or`. Parentheses make intent clear.
- Python stops evaluating `and` and `or` as soon as the answer is known.
- A chained comparison such as `1 < x < 10` checks a range.
- Values such as `0`, `""`, empty collections and `None` count as false in conditions.
