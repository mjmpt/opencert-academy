---
id: pcep-l-3.1.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.1.2]
lang: en
title: "Changing, searching, sorting and looping over lists"
summary: "append, insert, remove, pop and del, index and count, sort versus sorted, in and not in, iterating while updating totals, and the methods that return None."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-23
    expect: ["More on Lists", "append", "insert", "sort"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["sorted", "len"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: `tickets = tickets.sort()` Wiped the Queue with `None`
A helpdesk script maintains a list of open ticket IDs, inserts urgent escalations at the front, removes closed tickets, sorts the queue at shift handover, and counts tickets above threshold `4300`. Right before handover, the developer wrote `tickets = tickets.sort()` and printed `None` instead of the sorted queue. Separating **in-place mutating methods (returning `None`)** from **value-returning functions** is one of the highest-yield PCEP-30-03 skills.
:::

## Adding, searching, and removing list elements

| Operation | Syntax | Mutates list in place? | Return value / Error behavior |
|---|---|---|---|
| Append 1 object at end | `items.append(x)` | Yes | Returns **`None`** (`append([2,3])` adds 1 nested list) |
| Insert before index `i` | `items.insert(i, x)` | Yes | Returns **`None`** (oversized `i` appends to end) |
| Extend by iterable | `items.extend([2, 3])` | Yes | Returns **`None`** (unpacks each item individually) |
| Membership test | `x in items` / `x not in items` | No | `True` / `False` |
| First matching index | `items.index(x)` | No | Integer index; **`ValueError`** if missing (guard with `in`) |
| Occurrence count | `items.count(x)` | No | Integer count (`0` if missing; never raises error) |
| Remove first matching value | `items.remove(x)` | Yes | Returns **`None`**; **`ValueError`** if missing |
| Pop last or index `i` | `items.pop()` / `items.pop(i)` | Yes | **Returns the removed element**; `IndexError` if empty/out-of-range |
| Delete index or slice | `del items[i]` / `del items[a:b]` | Yes | Statement (no return value); `IndexError` on bad index |
| Empty all items | `items.clear()` | Yes | Returns **`None`** |

## Sorting in place (`list.sort()`) vs returning a sorted copy (`sorted()`)

This contrast appears on almost every PCEP exam:

- **`tickets.sort(reverse=False)`**: reorders `tickets` **in place** and returns **`None`**. Writing `tickets = tickets.sort()` destroys your reference to the list and binds `tickets` to `None`.
- **`sorted(iterable, reverse=False)`**: leaves the original untouched and returns a **new sorted `list`** (works on lists, tuples, strings, sets, and dicts).
- **`tickets.reverse()`**: reverses the current order **in place** (returns `None`); note that reversing is **not** sorting descending (`sort(reverse=True)`).
- Sorting heterogeneous types such as `[1, "2"]` raises **`TypeError`**, and strings sort by ASCII/Unicode code point (`"B" < "a"`).

```python
tickets = [4301, 4302, 4305]
tickets.append(4310)        # [4301, 4302, 4305, 4310]
tickets.insert(0, 4399)     # [4399, 4301, 4302, 4305, 4310]
tickets.remove(4302)        # [4399, 4301, 4305, 4310]
last = tickets.pop()        # last = 4310; tickets = [4399, 4301, 4305]

desc = sorted(tickets, reverse=True)   # [4399, 4305, 4301]
tickets.sort()                         # mutates in place; do NOT assign its return value
print(tickets, desc, last)
```

## Interactive Python 3 workbench: count and sum high-priority tickets

Complete `ticket_count.py` below so it loops through `tickets`, counts how many ticket IDs are strictly greater than `4300`, and prints the exact count `3`:

```oca-lab
{
  "id": "pcep-l-3-1-2-list-code",
  "type": "code",
  "lang": "python",
  "file": "ticket_count.py",
  "title": "Iterate Over a Ticket List and Count Matches",
  "prompt": "Complete the for loop in ticket_count.py to count tickets strictly greater than 4300 and print the count (expected output: 3).",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "tickets = [4290, 4301, 4305, 4399, 4250]\nhigh = 0\nfor num in tickets:\n    if num > 4300:\n        high += 0\nprint(high)",
  "hint": "Increment high by 1 inside the if block: high += 1",
  "diagnostics": [
    { "match": "high\\s*\\+=\\s*0", "why": "Adding 0 never increments the counter. Change high += 0 to high += 1." }
  ],
  "tests": [
    {
      "name": "Counts tickets > 4300 and prints 3",
      "mustMatch": "high\\s*\\+=\\s*1|high\\s*=\\s*high\\s*\\+\\s*1",
      "expectOutput": "3",
      "okMsg": "Counted all 3 tickets above 4300 (4301, 4305, 4399) accurately.",
      "failMsg": "Increment high for each ticket > 4300 so output prints exactly 3."
    }
  ]
}
```

## Updating elements cleanly while looping

To modify elements inside a list during iteration, iterate by index (`range(len(prices))`), because rebinding a plain loop variable never mutates the list:

```python
prices = [10, 20, 30]
for i in range(len(prices)):
    prices[i] = prices[i] * 2
print(prices)   # [20, 40, 60]
```

And never call `.remove()` or `del` on the exact list you are iterating over directly: shifting indices skips elements. Iterate over a shallow copy (`for x in items[:]:`) or build a fresh filtered list instead.

### List comprehensions as a concise alternative to append loops

Python supports **list comprehensions**, a readable single-expression pattern that builds a new list from an existing iterable with optional filtering:

```python
tickets = [4290, 4301, 4305, 4399, 4250]
high_tickets = [t for t in tickets if t > 4300]
print(high_tickets)    # [4301, 4305, 4399]

doubled = [n * 2 for n in range(1, 5)]
print(doubled)         # [2, 4, 6, 8]
```

Every list comprehension `[expr for x in seq if cond]` is equivalent to initializing an empty list and running a `for` loop with `if cond: out.append(expr)`, except the comprehension allocates and populates the list in one expression without mutating the source list. On PCEP-30-03, trace comprehensions left to right: read the `for` clause first, check the `if` filter (if present), and evaluate the leftmost expression for each surviving item.

:::predict Predict before running: what does this snippet print?
```python
data = [3, 1, 2]
res = data.append(4)
out = data.sort()
print(res, out, data)
```
It prints **`None None [1, 2, 3, 4]`**. Both `append()` and `sort()` mutate `data` in place and return `None`.
:::

## Maintain an intake record while sorting a handoff copy

The [Python tutorial's list methods](https://docs.python.org/3/tutorial/datastructures.html#more-on-lists) use a list of fruit names to demonstrate `count()`, `index()`, `append()`, `sort()`, and `pop()`. The [built-in sorted reference](https://docs.python.org/3/library/functions.html#sorted) shows how the function returns a new sorted list from an iterable. The following ticket queue adapts those methods and uses the textual labels only for this exercise.

```python
intake = ["queue-C", "queue-A", "queue-B", "queue-A"]
intake.append("queue-D")
handoff = sorted(intake)
assert intake[0] == "queue-C"
assert handoff.count("queue-A") == 2
assert handoff.index("queue-A") == 0
assert handoff.pop() == "queue-D"
assert intake[-1] == "queue-D"
print(handoff)
```

The first append extends the intake record in place. The call to `sorted()` creates a list whose order can differ, which preserves the arrival sequence if a ticket must be traced later. The count returns two occurrences because it tests every item. The index returns zero because it stops at the first matching item in the new order. The pop without an argument removes and returns the last handoff item, so it removes the one with label D from the sorted list, while the last intake item remains D. The printed handoff is `['queue-A', 'queue-A', 'queue-B', 'queue-C']`.

| Need | Operation | What changes |
|---|---|---|
| Add an arrival to intake | `intake.append(label)` | Intake length increases |
| Sort for handoff | `sorted(intake)` | New list is returned |
| Count repeated entries | `handoff.count(label)` | No list slots change |
| Remove and record the last member | `handoff.pop()` | Handoff loses one slot |

A count of zero is a normal result and an index search for a missing label raises `ValueError`. Test for an absent label to confirm the caller has chosen the appropriate operation. Test an empty list before adding a removal. The list still sorts to an empty list, yet popping or indexing a missing position raises `IndexError`.

Decide how duplicate labels should be handled before a handoff action. If two rows carry the same queue name, removing by value removes the first matching row. Additional identifiers can distinguish otherwise equal labels. If your task is to remove every resolved row, build a filtered list from the original entries and check the new length, as in the same tutorial's advice on changing a list during iteration. Removing the current item while iterating can shift the next item into an already visited position. CPython can exercise these method and boundary cases separately from the browser exercise's counting task.

When a handoff needs to return one removed item to the operator, use the value returned by the removal method that matches its location. Calling a method that mutates the list and assigning its result back to the list name can replace a valid list reference with `None`. Check the return value separately from the changed list.

:::warning Common list method pitfalls on PCEP-30-03
- **Assigning `x = x.sort()`, `x = x.append(1)`, or `x = x.reverse()`**: replaces `x` with `None`; call in-place methods as standalone statements.
- **Calling `items.index(x)` or `items.remove(x)` without guarding with `if x in items:`**: raises `ValueError` when `x` is absent.
- **Confusing `append([2, 3])` with `extend([2, 3])`**: `append` inserts one nested list element (`[1, [2, 3]]`), while `extend` appends two flat elements (`[1, 2, 3]`).
- **Sorting mixed `int` and `str` lists**: raises `TypeError: '<' not supported between instances of 'str' and 'int'`.
:::

:::exam-lens PCEP objective 3.1.2 list operations checklist
- Use `append`, `insert`, `extend`, `remove`, `pop`, `del`, `clear`, `index`, `count`, `in`, and `not in`, knowing exact return values (`None` vs popped item) and error types (`ValueError` vs `IndexError`).
- Contrast `list.sort()` (in-place, returns `None`) with `sorted()` (returns new list, preserves original) and `reverse=True`.
- Accumulate totals over lists and modify elements in place via `range(len(items))`.
:::
