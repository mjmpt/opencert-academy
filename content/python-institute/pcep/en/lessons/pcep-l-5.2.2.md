---
id: pcep-l-5.2.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-5.2.2]
lang: en
title: "The math module"
summary: "ceil, floor, trunc and their behavior with negative numbers, sqrt, constants such as pi, the domain error, and how these differ from round() and int()."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/math.html
    title: "math module (Python Library Reference)"
    checked: 2026-12-05
    expect: ["ceil", "floor", "trunc", "sqrt", "pi"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["round", "int"]
  - url: https://docs.python.org/3/tutorial/floatingpoint.html
    title: "Floating-Point Arithmetic (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Floating-Point Arithmetic"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An infrastructure team sizes storage. A 1,000 GB disk must hold 48 GB backups, and the planner needs the number of disks to buy for 21 backups of that size, always rounded up, never down. Another script computes the radius of a circular chart from its area. Rounding up, rounding down and square roots are all in the `math` module, and the three rounding functions give different answers for the same number, especially a negative one.

## What you need to know

### Using the module

The module is part of the standard library. Load it with `import math` and call the functions with the prefix, for example `math.sqrt(16)`. You may also import single names: `from math import ceil, floor`.

### Rounding up with ceil()

`math.ceil(x)` returns the **smallest integer greater than or equal to** `x`. It rounds **up**, toward positive infinity. The result is an `int`.

- `math.ceil(2.1)` is `3`.
- `math.ceil(2.0)` is `2`.
- `math.ceil(-2.5)` is `-2`, because `-2` is the smallest integer that is not below `-2.5`.

### Rounding down with floor()

`math.floor(x)` returns the **largest integer less than or equal to** `x`. It rounds **down**, toward negative infinity, and returns an `int`.

- `math.floor(2.9)` is `2`.
- `math.floor(-2.5)` is `-3`.

### Removing the fraction with trunc()

`math.trunc(x)` cuts off the fractional part and keeps the integer part. It rounds **toward zero**.

- `math.trunc(2.9)` is `2`.
- `math.trunc(-2.5)` is `-2`.

For positive numbers `floor` and `trunc` agree. For negative numbers they differ, and this is a favorite exam topic.

| `x` | `ceil(x)` | `floor(x)` | `trunc(x)` |
|---|---|---|---|
| `2.1` | `3` | `2` | `2` |
| `2.9` | `3` | `2` | `2` |
| `-2.5` | `-2` | `-3` | `-2` |
| `-2.0` | `-2` | `-2` | `-2` |

### Square root with sqrt()

`math.sqrt(x)` returns the square root as a **float**, always: `math.sqrt(16)` is `4.0`, and `math.sqrt(2)` is `1.4142135623730951`. A negative argument raises `ValueError` (the message says that a nonnegative input is expected), because the result would not be a real number. The same result is available as `x ** 0.5`.

### Constants

`math.pi` is the ratio of a circle's circumference to its diameter, `3.141592653589793`, and `math.e` is the base of natural logarithms, `2.718281828459045`. They are variables, so they are written without parentheses.

### How these relate to round() and int()

The built-in `int(x)` truncates toward zero, like `math.trunc`. The built-in `round(x)` rounds to the nearest integer, and when the fraction is exactly one half it picks the **even** neighbor: `round(2.5)` is `2`, `round(3.5)` is `4`, and `round(-2.5)` is `-2`. `round(x, n)` keeps `n` decimals. The `math` functions never round to a nearest value, they always go in one direction.

### Why rounding direction matters in practice

Rounding is not a cosmetic choice. When you plan capacity, round **up**: a server that needs 2.1 CPU cores needs 3, because three cores is the smallest whole number that is enough. When you count complete units that fit into a space, round **down**: 20.83 backups on a disk means 20 backups. When you only want to drop decimals from a measurement, `trunc` keeps the integer part. Choosing the wrong direction gives a plan that is too small or a count that is too large, and the error is easy to miss because the code runs without complaint.

### Integer division as an alternative

The floor division operator `//` also rounds down, and for two positive integers `a // b` equals `math.floor(a / b)`, without the conversion to a float in between. For negative numbers it also rounds toward minus infinity, as `floor` does. Rounding up can be written with integers only as `-(-a // b)`, but `math.ceil(a / b)` is clearer to read. For very large integers the float division may lose precision, so integer operators are the safer choice there.

### Checking results

When you test a rounding rule, try at least one value just below a whole number, one exactly on it and one negative value. For example `2.9`, `3.0` and `-2.5` separate `ceil`, `floor` and `trunc` clearly. Writing the expected results beside the code, as in the table above, catches a swapped function name quickly.

## How it works in practice

Sizing the storage:

```python
import math

backups = 21
backup_gb = 48
disk_gb = 1000

total_gb = backups * backup_gb
disks = math.ceil(total_gb / disk_gb)
per_disk = math.floor(disk_gb / backup_gb)

print(total_gb)
print(disks)
print(per_disk)
```

The output is `1008`, `2` and `20`. The total needs 1.008 disks, so it is rounded **up** to 2, because a disk cannot be bought in part. One disk holds 20.83 backups, rounded **down** to 20, because a backup cannot be stored in part. The `ceil` and `floor` choices follow the meaning of the problem.

Negative numbers show the difference between the three functions:

```python
print(math.ceil(-2.5), math.floor(-2.5), math.trunc(-2.5))
print(math.ceil(2.1), math.floor(2.9), math.trunc(2.9))
```

The output is `-2 -3 -2` and `3 2 2`.

The circle:

```python
import math

area = 78.5
radius = math.sqrt(area / math.pi)
print(round(radius, 2))
print(math.sqrt(144), math.sqrt(2))
```

The first print shows `5.0`. The second shows `12.0 1.4142135623730951`, so even a perfect square gives a float.

A circle area, with a rounded display:

```python
r = 5
print(math.pi * r ** 2)
print(round(math.pi * r ** 2, 2))
```

The output is `78.53981633974483` and `78.54`.

A domain error, handled:

```python
try:
    print(math.sqrt(-4))
except ValueError:
    print("negative input")
```

The output is `negative input`.

Comparing with the built-ins:

```python
print(int(-2.5), round(-2.5), round(2.5), round(3.5))
print(type(math.ceil(2.1)), type(math.sqrt(16)))
```

The first line prints `-2 -2 2 4`. The second prints `<class 'int'> <class 'float'>`.

### Which function for which job

| Need | Function |
|---|---|
| Enough containers for N items (never fewer) | `math.ceil(n / size)` |
| Whole units that fit completely | `math.floor(n / size)` or `n // size` |
| Drop the decimals, keep the sign | `math.trunc(x)` |
| Nearest value, fixed decimals | `round(x, 2)` |
| Square root | `math.sqrt(x)` |

## Common pitfalls

- **Mixing up `floor` and `trunc` for negatives.** `floor(-2.5)` is `-3`, and `trunc(-2.5)` is `-2`.
- **Using `round()` where the direction matters.** For capacity you need `ceil`, because `round` may go down.
- **Calling `sqrt` on a negative number.** It raises `ValueError`.
- **Forgetting the `math.` prefix.** After `import math`, a bare `sqrt(16)` is a `NameError`.
- **Expecting `sqrt(16)` to return an integer.** It returns `4.0`.
- **Writing `math.pi()`.** `pi` is a value, not a function.

## Exam focus

- Import the module and call its functions with the right prefix.
- Predict `ceil()`, `floor()` and `trunc()` for positive and negative values.
- Calculate square roots with `sqrt()` and know the result type and the domain error.
- Use `math.pi` in a formula.
- Choose between `math` functions and the built-ins `round()` and `int()`.

## Summary

- `ceil` rounds up, `floor` rounds down and `trunc` rounds toward zero. All three return integers.
- For negative numbers `floor` and `trunc` differ.
- `sqrt` always returns a float and raises `ValueError` for negative input.
- `math.pi` and `math.e` are constants.
- `round()` goes to the nearest value, and halves go to the even number.
- Pick the function that matches the meaning of the problem, such as `ceil` for the number of disks.
