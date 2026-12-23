---
id: pcep-l-1.4.1b
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.4.1]
lang: en
title: "Relational and Boolean operators"
summary: "Comparing values with the six relational operators, combining conditions with not, and and or, short-circuit evaluation, chained comparisons and Boolean expressions."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-23
    expect: ["Comparisons", "Boolean operations"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Boolean Operations", "Comparisons"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["bool"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Postmortem: Maintenance-Mode Server Still Paged On-Call
A monitoring rule was supposed to silence **all** alerts while a host is in maintenance mode, yet a server with `cpu = 95`, `mem = 40`, and `maint = True` still paged the on-call engineer at 03:00. The code read `alert = cpu >= 90 or mem > 80 and not maint`. Understanding relational comparisons, `not`/`and`/`or` precedence, and short-circuit evaluation shows immediately why `and` bound tighter than `or` and how parentheses fix the gate.
:::

## Relational operators and chained comparisons

Python's six relational operators (`==`, `!=`, `>`, `>=`, `<`, `<=`) compare two values and return `bool` (`True` or `False`):

- **Never confuse `=` (assignment) with `==` (equality test)**.
- **String ordering uses Unicode code points**: `"apple" < "banana"` is `True`, and uppercase ASCII letters (`A`=65..`Z`=90) sort **before** lowercase letters (`a`=97..`z`=122), so `"Zebra" < "apple"` is `True`.
- **Cross-type comparisons**: `1 == 1.0` is `True` (numeric equality), `"1" == 1` is `False` (different incompatible types), and `"1" < 2` raises `TypeError`.
- **Chained comparisons**: `1024 <= port <= 65535` is idiomatic Python equivalent to `1024 <= port and port <= 65535` (evaluating `port` only once).

## Boolean precedence (`not` -> `and` -> `or`) and truthiness

Every Python object has a truth value returned by `bool(obj)`. **Falsy values** are `False`, `None`, numeric zeros (`0`, `0.0`), and empty sequences/collections (`""`, `[]`, `()`, `{}`); everything else is **truthy**.

| Precedence tier | Operator | Meaning | Grouping example (`a < 5 or not b and c`) |
|---|---|---|---|
| 1 (highest) | `==`, `!=`, `<`, `<=`, `>`, `>=` | Relational comparisons | `a < 5` |
| 2 | `not` | Unary negation | `not b` |
| 3 | `and` | True only if both operands are truthy | `(not b) and c` |
| 4 (lowest) | `or` | True if at least one operand is truthy | `(a < 5) or ((not b) and c)` |

### Short-circuit evaluation and returned values

Python evaluates `and` and `or` strictly left-to-right and **stops the instant the outcome is known**, returning the **deciding operand itself**:

- **`and`**: if left is falsy, returns left immediately without evaluating right (`count != 0 and total / count > 10` safely prevents `ZeroDivisionError` when `count == 0`).
- **`or`**: if left is truthy, returns left immediately (`"" or "default"` returns `"default"`; `0 or 5` returns `5`).

That explains the 03:00 page: in `cpu >= 90 or mem > 80 and not maint`, `and` bound tighter than `or`, grouping as `(cpu >= 90) or ((mem > 80) and (not maint))`. Because `cpu >= 90` was `True`, `or` short-circuited and returned `True` without ever checking `not maint`.

## Interactive Python 3 workbench: fix `alert_gate.py`

Fix the Boolean precedence bug below using parentheses so **no alert fires during maintenance** (`maint = True`) even when `cpu = 95`, while non-maintenance breaches still alert:

```oca-lab
{
  "id": "pcep-l-1-4-1b-bool-code",
  "type": "code",
  "lang": "python",
  "file": "alert_gate.py",
  "title": "Fix Boolean Precedence in alert_gate.py",
  "prompt": "Add parentheses around the cpu/mem threshold condition so 'and not maint' applies to BOTH conditions, making the script print False.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "cpu = 95\nmem = 40\nmaint = True\nalert = cpu >= 90 or mem > 80 and not maint\nprint(alert)",
  "hint": "Group the OR pair with parentheses: alert = (cpu >= 90 or mem > 80) and not maint",
  "diagnostics": [
    { "match": "alert\\s*=\\s*False", "why": "Do not hard-code False! Fix the Boolean expression with parentheses around (cpu >= 90 or mem > 80)." }
  ],
  "tests": [
    {
      "name": "Groups OR before AND and prints False",
      "mustMatch": "\\(.*cpu\\s*>=\\s*90\\s+or\\s+mem\\s*>\\s*80.*\\)\\s+and\\s+not\\s+maint",
      "expectOutput": "False",
      "okMsg": "Fixed precedence: maintenance mode now suppresses both CPU and memory alerts cleanly.",
      "failMsg": "Wrap (cpu >= 90 or mem > 80) in parentheses before 'and not maint' so output is False."
    }
  ]
}
```

## Short-circuit guards and chained checks in practice

```python
# Guarding against ZeroDivisionError with short-circuit 'and'
count = 0
total = 100
print(count != 0 and total / count > 10)   # False (right side never runs)

# Chained comparison for the example's allowed TCP port range
port = 8080
print(1024 <= port <= 65535)               # True
print(port < 1024 or port > 65535)         # False
```

Another useful truth-table habit is applying De Morgan's laws when simplifying negated compound checks: `not (a and b)` is equivalent to `(not a) or (not b)`, and `not (a or b)` is equivalent to `(not a) and (not b)`. For example, checking that a host is neither in maintenance nor drained reads cleanly as `not maint and not drained`, which evaluates identically to `not (maint or drained)` with zero ambiguity.

:::predict Predict before running: what does `print(x == 1 or 2)` evaluate to when `x = 99`?
It prints **`2`** (truthy!), **not** `False`. Because `==` binds tighter than `or`, Python evaluates `(x == 1) or 2` -> `False or 2` -> `2`. Always write `x == 1 or x == 2` (or `x in (1, 2)`).
:::

## Verify both alert signals at their boundaries

The [Python expression reference](https://docs.python.org/3/reference/expressions.html#comparisons) defines chained comparisons and illustrates their equivalent pair of comparisons joined with `and`. It also specifies that the middle expression is evaluated once. The same reference describes the left operand check for Boolean operations. Apply those rules to a maintenance ticket with two independent alert thresholds.

```python
def should_page(cpu, memory, maintenance):
    return (cpu >= 90 or memory > 80) and not maintenance

assert should_page(90, 80, False) is True
assert should_page(89, 80, False) is False
assert should_page(89, 81, False) is True
assert should_page(90, 80, True) is False
assert should_page(89, 81, True) is False
print(should_page(89, 80, False))
```

Read each comparison with its boundary. At precisely 90, the CPU expression is true because its operator includes equality. At precisely 80, the memory expression is false because its operator excludes equality. If neither condition is met, Python can skip evaluating `not maintenance`. If CPU already meets the threshold, the `or` expression has its result before checking memory, but the outer `and` must still check maintenance. That arrangement lets maintenance suppress both alert paths.

Test each threshold with maintenance enabled and disabled. A single high-memory case would allow the incorrect version `cpu >= 90 or memory > 80 and not maintenance` to pass maintenance suppression for memory. Testing high CPU under maintenance isolates which predicate escaped the maintenance check. Include one value at each threshold and one next to it. A correct test suite distinguishes `>` from `>=`, as well as a grouping error from an inverted flag.

| Inputs | CPU signal | Memory signal | Page during maintenance? |
|---|---|---|---|
| CPU 90, memory 80 | True | False | No |
| CPU 89, memory 81 | False | True | No |
| CPU 89, memory 80 | False | False | No |

Read a chained range check such as `0 <= cpu <= 100` separately from the alert rule. The range is a data validation assumption for this ticket. It admits the endpoints zero and one hundred. The alert threshold is a decision applied only after validation. If a developer moves an expensive sensor read into the chain, the middle operand is evaluated once per check. Two explicit comparisons can repeat the read if they each call a function. Store the measured value once when you need the exact same observation for logging and decision making.

Validate the data type used for each flag. An input field containing the text `"False"` is a nonempty string, and `not "False"` evaluates to `False`. That would suppress alerts even when the operator intends maintenance to be off. Convert the field to a Boolean under an agreed input contract, with invalid text reported as an error. If a metric is unavailable, state whether the source uses `None`, a missing field, or another sentinel. A comparison such as `None >= 90` raises `TypeError`. A guard such as `cpu is not None and cpu >= 90` can skip that comparison, after the alert policy has decided how to handle missing telemetry.

:::warning Common relational and Boolean traps
- **Writing `if x == 1 or 2:`**: evaluates `False or 2` -> `2` (always truthy); write `if x == 1 or x == 2:`.
- **Forgetting that `and` binds tighter than `or`**: `a or b and c` always parses as `a or (b and c)`; add parentheses whenever mixing `and` and `or`.
- **Comparing `"Zebra" < "apple"` expecting alphabetical order**: uppercase ASCII letters sort before lowercase (`"Z" < "a"` is `True`); normalize with `.lower()` for case-insensitive text comparisons.
- **Placing a side-effecting function on the right side of `and`/`or`**: short-circuiting skips evaluating the right operand whenever the left operand decides the result.
:::

:::exam-lens PCEP objective 1.4.1 relational & Boolean checklist
- Evaluate `==`, `!=`, `<`, `<=`, `>`, `>=` across numbers, strings (Unicode code point order), and chained range checks (`a < x < b`).
- Apply exact Boolean precedence (**comparisons -> `not` -> `and` -> `or`**), truthiness rules (`0`, `""`, `None`, empty collections are falsy), and short-circuit return values.
:::
