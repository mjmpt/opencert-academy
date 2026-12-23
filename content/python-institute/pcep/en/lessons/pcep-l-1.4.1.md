---
id: pcep-l-1.4.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.4.1]
lang: en
title: "Numeric operators, assignment and precedence"
summary: "The seven numeric operators, plus and times with strings, assignment and augmented assignment, unary and binary operators, and the precedence and associativity rules."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-23
    expect: ["precedence", "unary", "binary"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Numeric Types", "Boolean Operations"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Numbers", "floor division"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: Fractional Backup Counts & Precedence Drift
An operations analyst builds a capacity script for a 1,000 GB backup disk where each archive uses 48 GB. Version 1 prints `20.833333333333332` backups instead of a whole count plus leftover GB, and a teammate's follow-up expression `1000 // 48 * 100 / 1000` evaluates to `2.0` instead of `208.0`. Knowing exact operator return types, negative floor/modulo rules, and Python's precedence hierarchy eliminates both errors permanently.
:::

## Python's seven arithmetic operators

| Operator | Name | Example | Result | Return type & special rules |
|---|---|---|---|---|
| `+` | Addition | `7 + 2` | `9` | Also concatenates `str` (`"disk" + "01"`) |
| `-` | Subtraction | `7-2` | `5` | Unary `-x` negates a single operand |
| `*` | Multiplication | `7 * 2` | `14` | Also repeats `str` (`"=" * 5` -> `"====="`) |
| `/` | True division | `8 / 2` | **`4.0`** | **Always returns `float`**, even when exact |
| `//` | Floor division | `7 // 2`, `-7 // 2` | `3`, **`-4`** | Rounds toward **minus infinity**; `7 // 2.0` -> `3.0` |
| `%` | Modulo (remainder) | `7 % 2`, `-7 % 3` | `1`, **`2`** | Satisfies `(a // b) * b + a % b == a`; takes sign of right operand |
| `**` | Exponentiation | `7 ** 2`, `2 ** -1` | `49`, `0.5` | **Right-associative**; negative exponent produces `float` |

Mixing `int` with `float` always promotes the result to `float`. Mixing `str` with numbers using `+` (`"Total: " + 5`) or `"5" * "5"` always raises **`TypeError`**.

### Augmented assignment and unary vs binary operators

- **Augmented assignment** (`+=`, `-=`, `*=`, `/=`, `//=`, `%=`, `**=`) updates a variable in place (`used += 48` behaves like `used = used + 48`; `log += "ok"` appends to a string).
- **Unary vs binary**: binary operators take two operands (`5-3`), whereas unary operators take one operand (`-3`, `+3`, `not flag`).

## Operator precedence, associativity, and binding

From highest to lowest arithmetic priority (parentheses `(...)` override everything):

1. `**` (**right-associative**: `2 ** 3 ** 2` = `2 ** (3 ** 2)` = **`512`**, not `64`)
2. Unary `+x`, `-x` (note: binds **looser** than `**` on its right, so **`-2 ** 2`** = `-(2 ** 2)` = **`-4`**, while `2 ** -2` = `0.25`)
3. `*`, `/`, `//`, `%` (**left-associative**: `100 / 5 * 2` = `(100 / 5) * 2` = `40.0`)
4. Binary `+`, `-` (left-associative)

| Tricky expression | Evaluated result | Rule that decided it |
|---|---|---|
| `9 / 3` | `3.0` | `/` always returns `float` |
| `-9 // 2` | `-5` | Floor division rounds down toward minus infinity |
| `2 ** 3 ** 2` | `512` | `**` groups right-to-left |
| `-3 ** 2` | `-9` | `**` binds tighter than leading unary `-` |
| `1000 // 48 * 100 / 1000` | `2.0` | Equal-precedence `//`, `*`, `/` run left-to-right |
| `1000 // (48 * 100 / 1000)` | `208.0` | Parentheses evaluate `4.8` first; float operand yields `float` |

## Interactive Python 3 workbench: fix `backup_calc.py`

Fix the starter code below so it computes whole full backups (`//`), leftover gigabytes (`%`), and prints `20 40` cleanly in the browser Python runtime:

```oca-lab
{
  "id": "pcep-l-1-4-1-ops-code",
  "type": "code",
  "lang": "python",
  "file": "backup_calc.py",
  "title": "Fix Floor Division and Modulo in backup_calc.py",
  "prompt": "Replace '/' with floor division '//' for full_backups, compute leftover_gb with '%', and print full_backups and leftover_gb so output is '20 40'.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "disk_gb = 1000\nbackup_gb = 48\nfull_backups = disk_gb / backup_gb\nleftover_gb = 0\nprint(full_backups, leftover_gb)",
  "hint": "Use full_backups = disk_gb // backup_gb and leftover_gb = disk_gb % backup_gb.",
  "diagnostics": [
    { "match": "disk_gb\\s*/\\s*backup_gb", "why": "Single '/' performs true division and returns float 20.8333... Use '//' for whole backups." }
  ],
  "tests": [
    {
      "name": "Uses // and % and prints '20 40'",
      "mustMatch": "//",
      "expectOutput": "20 40",
      "okMsg": "Exact match: 20 full 48 GB backups fit with 40 GB leftover (20 * 48 + 40 = 1000).",
      "failMsg": "Script must use // and % so stdout prints exactly: 20 40"
    }
  ]
}
```

## Tracing augmented assignment in practice

```python
used = 0
used += 48
used += 48
used *= 2
print(used)        # 192

banner = "=" * 10
banner += "> start"
print(banner)      # ==========> start
```

:::predict Predict before running: what does `print(-7 // 2, -7 % 2, 2 ** 3 ** 2)` output?
It prints **`-4 1 512`**. `-7 // 2` rounds down to `-4`, `-7 % 2` is `1` because `(-4) * 2 + 1 == -7`, and `2 ** 3 ** 2` groups from right to left as `2 ** 9 == 512`.
:::

## Reconcile a capacity change with quotient and remainder

In [Using Python as a Calculator](https://docs.python.org/3/tutorial/introduction.html#numbers), the Python tutorial divides 17 by 3. It shows a whole quotient of 5 with `//`, a remainder of 2 with `%`, and the reconstruction `5 * 3 + 2`. Start there to confirm how the operators relate. The following change-window check uses the same relationship with backup sizes.

```python
capacity = 1000
reserved = 40
copy_size = 48
available = capacity - reserved
copies = available // copy_size
unused = available % copy_size
assert copies * copy_size + unused == available
assert 0 <= unused < copy_size
print(copies, unused)
```

This revision subtracts the storage reserve before estimating how many copies fit. Its available capacity is 960, so the script prints `20 0`. The original workbench capacity of 1000 gives 20 copies and 40 remaining when there is no separate reserve. That makes these two cases especially useful in review: the copy count stays the same, and the remainder is the value that reveals whether the reserve was applied correctly.

Check a capacity just under the boundary. With a capacity of 999, 40 reserved, and copies of 48, the available total is 959. The quotient is 19 and the remainder is 47. If the code rounds the result of `/` to the nearest integer, it may propose a copy that cannot fit. A zero-capacity plan should return zero copies and zero remainder. A zero copy size is an invalid planning input because the divisor would be zero. Check the divisor before using either operator in the production planner.

Document where the reserve is applied. The formula `capacity-reserved // copy_size` divides only the reserve because floor division runs before subtraction. This computes a numeric result of the wrong kind and still runs. Write `(capacity-reserved) // copy_size` or assign the subtraction to a named intermediate as above. The intermediate can be printed during troubleshooting without duplicating arithmetic in two places.

| Capacity scenario | Expression to check | Correct result |
|---|---|---|
| Exactly 960 available | `960 // 48`, `960 % 48` | 20 copies, 0 remaining |
| One unit under a boundary | `959 // 48`, `959 % 48` | 19 copies, 47 remaining |
| Reserve was omitted | `1000 // 48`, `1000 % 48` | 20 copies, 40 remaining |
| Unrestricted division | `959 / 48` | A float between 19 and 20 |

The [Python expression reference](https://docs.python.org/3/reference/expressions.html#binary-arithmetic-operations) specifies the quotient and remainder relationship for numbers. For signed adjustments, remember that floor means rounding down. An adjustment of negative one divided by 48 has a quotient of negative one and a positive remainder of 47 under Python's integer rules. A signed adjustment is different from usable capacity. The planner can reject negative available capacity to avoid presenting a count of negative copies. Use the signed case when practicing operator semantics and the nonnegative cases when testing whether a backup fits.

Before the change goes in, write down the input field names and units. If the billing or storage export reports bytes and the capacity line uses gigabytes, a clean quotient can still describe the wrong number of copies. Convert to one unit before applying the calculation. Save the exact boundary inputs and expected remaining capacity in the ticket so the next reviewer can reproduce the result. A separate reserve case also confirms that it is subtracted once.

Assignment itself stores the computed object under a name. Using `available -= copy_size` in a loop would intentionally change the amount tracked by the next iteration. For a one-time estimate, keeping `available` stable makes it easier to verify the reconstruction.

:::warning Common numeric operator pitfalls on PCEP-30-03
- **Assuming `/` returns `int` when numbers divide evenly**: `8 / 2` is always `4.0` (`float`).
- **Thinking `//` truncates toward zero like `int()`**: `-7 // 2` is `-4`, whereas `int(-7 / 2)` is `-3`.
- **Evaluating `2 ** 3 ** 2` left-to-right as `64`**: exponentiation is the lone right-associative arithmetic operator (`512`).
- **Computing average as `a + b / 2`**: division runs before addition; always write `(a + b) / 2`.
- **Reading `-3 ** 2` as `9`**: exponentiation binds tighter than unary minus (`-(3 ** 2) == -9`); write `(-3) ** 2` for `9`.
:::

:::exam-lens PCEP objective 1.4.1 numeric operators checklist
- Compute exact values and types for `+`, `-`, `*`, `/`, `//`, `%`, and `**`, including negative operands and mixed `int`/`float`.
- Apply `+` and `*` to strings and spot `TypeError` when combining strings with numbers.
- Trace augmented assignments (`+=`, `*=`, `//=`), distinguish unary from binary operators, and apply full precedence and right-associative `**` rules by hand.
:::
