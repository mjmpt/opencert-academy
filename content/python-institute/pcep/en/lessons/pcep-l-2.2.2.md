---
id: pcep-l-2.2.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.2.2, pcep-2.2.3]
lang: en
title: "Iterating with for, in and range()"
summary: "Looping over strings, lists and tuples with for, how the loop variable changes, and generating numbers with range() using start, stop and step, including negative steps."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-23
    expect: ["for Statements", "The range() Function"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["for"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["range", "enumerate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Suggestion: Replace Manual Counters with `for` and `range()`
A developer wrote two manual `while` loops with index variables to print a numbered server list and enumerate every even firewall port from `8000` through `8010`. During code review, a senior engineer asks why manual counters are being maintained when Python's `for ... in` loop, `range()`, and `enumerate()` eliminate off-by-one counter bugs cleanly.
:::

## Iterating over any Python iterable with `for ... in`

A **`for`** loop pulls items one by one from any **iterable** without manual initialization or counter updates:

| Iterable | Items yielded per pass | Example |
|---|---|---|
| `str` | Individual 1-char strings | `for ch in "disk":` -> `"d"`, `"i"`, `"s"`, `"k"` |
| `list` / `tuple` | Elements in sequence order | `for host in ["web1", "web2"]:` |
| `range(...)` | Lazy sequence of integers | `for i in range(3):` -> `0`, `1`, `2` |
| `dict` | Keys (by default) | `for k in {"a": 1, "b": 2}:` -> `"a"`, `"b"` |
| `set` | Unique elements (unordered) | `for x in {1, 2}:` |

### Three subtle facts about the loop variable

1. **Reassigning the loop variable does not mutate the collection**: `for n in numbers: n = n * 10` rebinds only the local name `n` for that pass; `numbers` remains unchanged.
2. **Persists after the loop**: after `for name in ["web1", "db1"]:`, `name` still exists and holds `"db1"`.
3. **Empty iterable creates no variable**: if `servers = []`, the loop runs zero times and `name` is never defined.

When you need both a counter and each item, prefer **`enumerate(servers, 1)`** (starts numbering at `1`) over `range(len(servers))`.

## Mastering `range(start, stop, step)`

`range()` generates integers lazily without allocating a list in memory. Its single most important rule: **`stop` is ALWAYS excluded**:

| Call shape | Meaning | Produced sequence |
|---|---|---|
| `range(stop)` | `0` up to `stop-1` | `range(4)` -> `0, 1, 2, 3` |
| `range(start, stop)` | `start` up to `stop-1` | `range(2, 5)` -> `2, 3, 4` |
| `range(start, stop, step)` | Advance by `step` while heading toward `stop` | `range(8000, 8011, 2)` -> `8000, 8002, 8004, 8006, 8008, 8010` |
| Negative `step` | Count **down** (`start > stop`) | `range(5, 0, -1)` -> `5, 4, 3, 2, 1` |
| Wrong direction | Unreachable `stop` -> **empty** (0 passes, no error) | `range(5, 0)` -> empty; `range(0, 5, -1)` -> empty |

Type and error rules on `range()`:
- Every argument must be an `int`: `range(2.5)` raises **`TypeError`**.
- A step of `0` (`range(0, 5, 0)`) raises **`ValueError`**.

## Interactive Python 3 workbench: enumerate firewall ports with `range()`

Fix `port_scan.py` below so it uses a `for` loop with `range()` to sum all even ports from `8000` through `8010` inclusive (`8000 + 8002 + 8004 + 8006 + 8008 + 8010 = 48030`) and prints the exact total `48030`:

```oca-lab
{
  "id": "pcep-l-2-2-2-range-code",
  "type": "code",
  "lang": "python",
  "file": "port_scan.py",
  "title": "Sum Even Firewall Ports 8000..8010 Using range(start, stop, step)",
  "prompt": "Fix the range() arguments in port_scan.py so it steps by 2 from 8000 through 8010 inclusive and prints 48030.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "total = 0\nfor port in range(8000, 8010, 2):\n    total += port\nprint(total)",
  "hint": "Remember range() excludes the stop value! Use range(8000, 8011, 2) (or 8012) so 8010 is included.",
  "diagnostics": [
    { "match": "range\\(8000,\\s*8010", "why": "range(8000, 8010, 2) stops at 8008 because stop is exclusive. Raise stop to 8011 (or 8012) to include 8010." }
  ],
  "tests": [
    {
      "name": "Includes 8010 via range() step 2 and prints 48030",
      "mustMatch": "range\\(8000,\\s*801[12],\\s*2\\)",
      "expectOutput": "48030",
      "okMsg": "Exact sum 48030: 8000, 8002, 8004, 8006, 8008, and 8010 all included.",
      "failMsg": "Adjust range() stop so 8010 is included and output prints exactly 48030."
    }
  ]
}
```

## Comparing idiomatic `for` patterns in practice

```python
servers = ["web1", "web2", "db1"]

# Numbered output with enumerate()
for idx, name in enumerate(servers, 1):
    print(idx, name)

# Countdown with negative step
for sec in range(3, 0, -1):
    print(sec)
print("Go")

# Reassigning loop variable does NOT alter the list
numbers = [1, 2, 3]
for n in numbers:
    n = n * 10
print(numbers, n)   # [1, 2, 3] 30
```

When you actually want to update elements inside a list in place, iterate over index positions with `for i in range(len(numbers)): numbers[i] *= 10` so each assignment writes directly back into the list slot rather than rebinding a temporary loop variable.

:::predict Predict before running: how many times does `for i in range(5, 1): print(i)` print anything?
**Zero times.** Because the default `step` is `+1` and `start` (`5`) is already greater than `stop` (`1`), `range(5, 1)` is completely empty and raises no error. Counting down requires an explicit negative step: `range(5, 1, -1)` (producing `5, 4, 3, 2`).
:::

## Generate the scheduled steps and compare their endpoints

The [Python tutorial's range example](https://docs.python.org/3/tutorial/controlflow.html#the-range-function) shows how a start, an exclusive stop, and a negative step select items in a numeric progression. It also distinguishes a range object from a materialized list. The maintenance schedule below adapts that same example for a change report. Its step numbers and labels are course data. The `enumerate()` call follows the [built-in function reference](https://docs.python.org/3/library/functions.html#enumerate).

```python
forward = list(range(2, 11, 2))
reverse = list(range(10, 1, -2))
assert forward == [2, 4, 6, 8, 10]
assert reverse == [10, 8, 6, 4, 2]
for position, step in enumerate(forward, start=1):
    print(position, step)
```

The first range begins at 2 and adds 2 each time. The condition for the ascending progression excludes values at or above 11, so 10 is the last value yielded. The reverse range begins at 10 and subtracts 2 each time. In the descending case the progression only yields values above the stop, so the stop of 1 allows the final 2. Passing a negative step to a range whose start is below the stop yields no values. A step of zero raises `ValueError` when the range is created.

The `list()` calls expose all the small example's values for verification. A plain `for step in range(2, 11, 2)` would visit the same steps without building that list. Use `enumerate()` when an ordinal is required alongside each item. Its `start=1` makes human-facing positions start at one while leaving the underlying step values unchanged. Here position 1 refers to step 2. The position and the value are separate, even when both are integers.

| Request | Expression | Produced values |
|---|---|---|
| Steps 2 through 10, by two | `range(2, 11, 2)` | 2, 4, 6, 8, 10 |
| Stop at 10, exclusive | `range(2, 10, 2)` | 2, 4, 6, 8 |
| Reverse through step 2 | `range(10, 1, -2)` | 10, 8, 6, 4, 2 |
| Same start and stop | `range(2, 2)` | No items |

Ask the change owner whether a stated ending step is included before writing the range. If a sequence must end exactly at a requested value, verify that the value lies on the progression. For example, starting at two and adding two will never reach nine. An exclusive stop of ten still yields only 2, 4, 6, and 8. The review should compare both endpoints and the spacing. The browser workbench checks output for its particular start, stop, and step inputs. The examples here broaden the same check to descending, empty, and invalid ranges in CPython.

If a report should list selected names rather than their positions, iterate directly over the selected strings. A range is a sequence of integers, so looping over the range and indexing a list introduces a second input with its own length. An index is useful when your test must modify a position or record its location.

:::warning Common `for` and `range()` pitfalls on PCEP-30-03
- **Assuming `range(1, 5)` includes `5`**: stop is always exclusive (`1, 2, 3, 4`).
- **Forgetting `-1` on countdown ranges**: `range(5, 0)` is empty; write `range(5, 0, -1)`.
- **Passing a float or zero step to `range()`**: `range(2.5)` raises `TypeError`; `range(0, 5, 0)` raises `ValueError`.
- **Mutating a list while iterating over it directly**: deleting items mid-loop shifts indices and skips elements; iterate over a copy (`items[:]`) or build a new list.
- **Assuming `n = n * 10` edits elements inside `numbers`**: it only rebinds the local loop variable `n`.
:::

:::exam-lens PCEP objectives 2.2.2 & 2.2.3 iteration checklist
- Trace `for ... in` across strings, lists, tuples, dicts (keys), sets, and `range()`, and state the loop variable's final value after the loop ends.
- Evaluate 1-, 2-, and 3-argument `range()` calls including negative steps, empty ranges, `TypeError` (float), and `ValueError` (zero step).
- Choose `for` vs `while` and use `enumerate()` when both index and value are needed.
:::
