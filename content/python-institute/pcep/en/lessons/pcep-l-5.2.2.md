---
id: pcep-l-5.2.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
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

:::brief Capacity Sizing Ticket: Buying Enough Disks Without Under-Provisioning
An infrastructure planner must store 21 backups of 48 GB each (`1,008 GB` total) onto 1,000 GB disks. Dividing `1008 / 1000` gives `1.008`: rounding to the nearest integer (`round(1.008) == 1`) under-provisions storage and causes nightly backups to fail, whereas `math.ceil()` guarantees 2 whole disks. Meanwhile, computing how many complete 48 GB backups fit onto one 1,000 GB disk (`20.83`) requires rounding down (`math.floor()` -> `20`). Knowing exact rounding directions, especially on **negative numbers**, is a core PCEP-30-03 skill.
:::

## Directional rounding: `ceil()`, `floor()`, and `trunc()`

All three functions in `import math` return an **`int`** (never a `float`) and move in a fixed direction rather than toward the nearest neighbor:

- **`math.ceil(x)`**: smallest integer `>= x` (rounds **up**, toward $+\infty$).
- **`math.floor(x)`**: largest integer `<= x` (rounds **down**, toward $-\infty$).
- **`math.trunc(x)`**: drops the fractional part (rounds **toward zero**, identical to `int(x)`).

### Positive vs negative number comparison (high-frequency exam table)

| Input `x` | `math.ceil(x)` (toward $+\infty$) | `math.floor(x)` (toward $-\infty$) | `math.trunc(x)` / `int(x)` (toward `0`) | Built-in `round(x)` (nearest, ties to even) |
|---|---|---|---|---|
| `2.1` | `3` | `2` | `2` | `2` |
| `2.5` | `3` | `2` | `2` | **`2`** (even neighbor) |
| `2.9` | `3` | `2` | `2` | `3` |
| `3.5` | `4` | `3` | `3` | **`4`** (even neighbor) |
| `-2.0` | `-2` | `-2` | `-2` | `-2` |
| **`-2.5`** | **`-2`** | **`-3`** | **`-2`** | **`-2`** (even neighbor) |
| **`-2.9`** | **`-2`** | **`-3`** | **`-2`** | **`-3`** |

Notice the key exam pattern:
- For **positive** numbers, `floor(x)` and `trunc(x)` always agree (`2.9` -> `2`).
- For **negative** non-integers, `ceil(x)` and `trunc(x)` agree (`-2.5` -> `-2`), while **`floor(x)` goes one step more negative (`-3`)** because `-3 < -2.5 < -2`.

## Square roots (`math.sqrt`) and mathematical constants

- **`math.sqrt(x)`** **always returns a `float`**, even for perfect squares: `math.sqrt(16)` returns `4.0` (`<class 'float'>`), `math.sqrt(0)` returns `0.0`.
- Passing any **negative number** (`math.sqrt(-4)`) raises **`ValueError`** (`math domain error`), because real square roots require $x \ge 0$.
- **`math.pi`** (`3.141592653589793`) and **`math.e`** (`2.718281828459045`) are float **constants** (module attributes), **not functions**; calling `math.pi()` raises `TypeError: 'float' object is not callable`.

## Comparing `math` functions with built-in `round()`, `int()`, and `//`

- **`round(x)`** uses **banker's rounding (round half to even)**: exact `.5` midpoints pick the nearest **even** integer (`round(2.5) == 2`, `round(3.5) == 4`, `round(-2.5) == -2`). Passing a second argument (`round(3.14159, 2)`) returns a `float` rounded to 2 decimal places (`3.14`).
- **Floor division (`a // b`)** behaves like `math.floor(a / b)` on exact quotients (rounding toward $-\infty$, so `-5 // 2 == -3`), while staying in arbitrary-precision integer arithmetic without float precision loss on huge numbers. Ceiling division with pure integers can be written `-(-a // b)`.

## Sizing storage and handling domain errors in practice

```python
import math

backups = 21
backup_gb = 48
disk_gb = 1000

total_gb = backups * backup_gb            # 1008
disks_needed = math.ceil(total_gb / disk_gb)     # 2 (never under-provision)
fits_per_disk = math.floor(disk_gb / backup_gb)  # 20 (complete backups only)
print(total_gb, disks_needed, fits_per_disk)     # 1008 2 20

# Circle radius from area
area = 78.5
radius = math.sqrt(area / math.pi)
print(round(radius, 2), type(math.sqrt(16)))     # 5.0 <class 'float'>

# Guarding domain errors
try:
    print(math.sqrt(-9))
except ValueError:
    print("Cannot take real square root of negative input")
```

### Selecting the right function by problem requirement

| Operational requirement | Right tool |
|---|---|
| Minimum containers/servers to cover capacity (never round down) | `math.ceil(total / unit)` |
| Maximum whole items fitting inside fixed capacity | `math.floor(cap / item)` or `cap // item` |
| Strip decimals while keeping sign toward zero | `math.trunc(x)` or `int(x)` |
| Nearest value (or N decimals for display) | `round(x)` or `round(x, 2)` |
| Principal square root | `math.sqrt(x)` |

:::predict Predict before running: what does this snippet print?
```python
import math
print(math.ceil(-3.1), math.floor(-3.1), math.trunc(-3.1), round(4.5))
```
It prints **`-3 -4 -3 4`**. On the number line, `-4 < -3.1 < -3`: `ceil` moves right to `-3`, `floor` moves left to `-4`, `trunc` drops `.1` to `-3`, and `round(4.5)` rounds half to the even integer `4`.
:::

:::warning Common `math` module traps on PCEP-30-03
- **Assuming `math.floor(-2.5)` equals `-2`**: floor moves toward $-\infty$, giving **`-3`**; `trunc(-2.5)` gives `-2`.
- **Expecting `math.sqrt(16)` to return integer `4`**: `sqrt()` always returns a **`float`** (`4.0`).
- **Calling `math.sqrt(-1)` expecting `None` or complex output**: raises **`ValueError`** (`math domain error`).
- **Calling `math.pi()` with parentheses**: `pi` is a float constant, not a function (`TypeError`).
- **Expecting `round(2.5)` to be `3`**: Python uses round-half-to-even, so `round(2.5) == 2` and `round(3.5) == 4`.
:::

:::exam-lens PCEP objective 5.2.2 `math` module checklist
- Predict exact `int` outputs of `math.ceil()`, `math.floor()`, and `math.trunc()` on both positive and negative floats.
- Use `math.sqrt()` (always returns `float`; raises `ValueError` for `< 0`) and module constants `math.pi` and `math.e` (without parentheses).
- Contrast directional `math` rounding against built-in `int()`, `round()` (round half to even), and floor division `//`.
:::
