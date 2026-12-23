---
id: pcep-l-3.1.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.1.1]
lang: en
title: "Creating lists, indexing and slicing"
summary: "Building lists, mixing data types, positive and negative indexes, slices with start, stop and step, copying a list with a slice, and the difference between a copy and a second name."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Lists", "slice"]
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-23
    expect: ["More on Lists"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit Script Bug: Modifying `hosts` Corrupted the Audit Snapshot
A sysadmin stores five production hostnames in a Python list (`hosts`). A compliance ticket asks for three outputs: the first and last hostnames, the middle three hosts, and an independent audit snapshot before renaming `hosts[0]`. Writing `audit = hosts` unexpectedly mutated `audit` too whenever `hosts` changed. Understanding zero-based indexing, forgiving slice bounds, and reference aliasing vs shallow copying prevents subtle shared-state bugs.
:::

## Creating ordered, mutable lists

A Python **`list`** is an **ordered, mutable** sequence written with square brackets (`[...]`). Lists allow duplicates, can start empty (`[]` or `list()`), and can hold mixed types (including nested lists). Passing any iterable to `list()` unpacks it into a list (`list("abc")` -> `['a', 'b', 'c']`), and `len(hosts)` returns element count.

Lists also support sequence operators without mutating the originals:
- `+` concatenates two lists into a new list (`[1, 2] + [3]` -> `[1, 2, 3]`).
- `*` repeats elements into a new list (`[0] * 3` -> `[0, 0, 0]`).

## Positive and negative indexing (and `IndexError`)

Python indexes start at **`0`**, and negative indexes count backward from **`-1`** (the final element):

| Element | `"web1"` | `"web2"` | `"db1"` | `"db2"` | `"cache1"` |
|---|---|---|---|---|---|
| Positive index | `0` | `1` | `2` | `3` | `4` |
| Negative index | `-5` | `-4` | `-3` | `-2` | `-1` |

Valid indexes span `0` through `len(hosts)-1` (or `-len(hosts)` through `-1`). Indexing outside that range (`hosts[5]` or `hosts[-6]`) raises **`IndexError: list index out of range`**. Because lists are mutable, you can overwrite any valid slot directly: `hosts[0] = "web9"`.

## Slicing with `[start:stop:step]`

A **slice** extracts a subsequence and always returns a **brand-new list**:

- `start` (inclusive; defaults to `0`, or the end when `step` is negative)
- `stop` (**exclusive**; defaults to the end of the list)
- `step` (stride; defaults to `1`; `-1` walks right-to-left)

Unlike single-element indexing, **slices never raise `IndexError`** when bounds overshoot: Python silently trims out-of-range bounds (`nums[4:100]` -> `[50, 60]`), and impossible ranges return `[]` (`nums[3:1]` -> `[]`).

For `nums = [10, 20, 30, 40, 50, 60]`:

| Slice expression | Result | Meaning |
|---|---|---|
| `nums[1:4]` | `[20, 30, 40]` | Indexes `1, 2, 3` (stops before `4`) |
| `nums[:3]` | `[10, 20, 30]` | First three items |
| `nums[3:]` | `[40, 50, 60]` | From index `3` to the end |
| `nums[-3:]` | `[40, 50, 60]` | Last three items |
| `nums[::2]` | `[10, 30, 50]` | Every second item |
| `nums[::-1]` | `[60, 50, 40, 30, 20, 10]` | Reversed copy |
| `nums[-1:-3:-1]` | `[60, 50]` | Last two items in reverse order |
| `nums[:]` | `[10, 20, 30, 40, 50, 60]` | Independent **shallow copy** |

## Aliasing (`b = a`) vs shallow copying (`a[:]`)

Assigning `audit = hosts` creates a **second reference (alias) to the exact same list object in memory**. Any mutation through `hosts` (`hosts[0] = "web9"` or `hosts.append(...)`) is instantly visible through `audit`.

To create a separate outer list object, copy explicitly using **`hosts[:]`**, **`hosts.copy()`**, or **`list(hosts)`**:

```python
hosts = ["web1", "web2", "db1", "db2", "cache1"]

print(hosts[0], hosts[-1])   # web1 cache1
print(hosts[1:4])            # ['web2', 'db1', 'db2']

audit = hosts[:]             # independent shallow copy
hosts[0] = "web9"
print(hosts)                 # ['web9', 'web2', 'db1', 'db2', 'cache1']
print(audit)                 # ['web1', 'web2', 'db1', 'db2', 'cache1']
```

Remember that `hosts[:]`, `hosts.copy()`, and `list(hosts)` all produce a **shallow copy**: for flat lists of immutable strings or integers, the copy is completely independent; for nested lists of lists, inner sublists remain shared between original and copy.

### Slice assignment to replace or delete spans

Because lists are mutable, Python even supports assigning a new sequence to a slice (`nums[1:3] = [200, 300, 350]` replaces elements 1 and 2 with three items, changing list length dynamically, and `nums[1:3] = []` deletes that span). Knowing how slice reads always return a brand-new list while slice assignment mutates the list in place completes your mental model of Python list mechanics.

### How `del` behaves with single indexes, slices, and full references

The `del` statement can remove a single element (`del hosts[0]`), remove an entire contiguous span (`del hosts[1:3]`), empty the list while keeping the same list object alive (`del hosts[:]`), or unbind the variable name completely (`del hosts`). Notice the subtle difference between `del hosts[:]` and `hosts = []`: if another variable `backup` aliases `hosts`, `del hosts[:]` empties both references in place, whereas `hosts = []` merely points `hosts` at a fresh empty list while `backup` retains all original elements. Similarly, `len(hosts)` updates immediately after any slice replacement or deletion.

:::predict Predict before running: what does this snippet print?
```python
a = [10, 20, 30]
b = a
c = a[:]
b[1] = 99
print(a[1], c[1], a[5:10])
```
It prints **`99 20 []`**. `b` aliases `a`, so updating `b[1]` updates `a[1]` to `99`. `c` is a separate slice copy, so `c[1]` remains `20`. Finally, out-of-range slice `a[5:10]` safely trims to `[]` without raising `IndexError`.
:::

## Move an escalation to a preview queue

The [Python tutorial's list example](https://docs.python.org/3/tutorial/introduction.html#lists) shows a list slice producing a separate list and shows two assigned names referring to the same mutable list. Adapt the separate-list example to a help desk preview whose order can change before approval. The ticket labels are course data.

```python
queue = ["B42", "A15", "D12", "C19"]
preview = queue[:3]
preview[0] = "E30"
assert queue[0] == "B42"
assert preview == ["E30", "A15", "D12"]
assert queue[3:9] == ["C19"]
print(preview[-1])
```

The slice takes positions zero, one, and two. It excludes position three, so the preview initially has three items. After assigning `"E30"` to position zero of the preview, the original still starts with `"B42"`. Position negative one refers to the last item in the preview and the script prints `D12`. Replacing a preview entry affects the preview's list slots. If the preview was declared as `preview = queue`, both names would refer to the same slots and the first assertion would fail.

The slice ending beyond the queue is valid because sequence slicing clips those bounds to the available positions. An individual access at position nine would raise `IndexError`. Test with a queue of one item and with an empty queue. The preview slice stays valid for both. The expression `preview[-1]` itself needs a nonempty preview, so a report that prints the last pending item should check the list before indexing. An empty preview and a missing required position are different states.

For this ticket each entry is an immutable string. If the tickets become mutable lists of fields, a slice still copies only the outer slots. Updating a shared inner record in place could affect both views. Decide whether the preview should be allowed to change order only or should also change ticket fields before approving the use of a shallow slice. The [standard sequence operations reference](https://docs.python.org/3/library/stdtypes.html#common-sequence-operations) is the place to verify the meaning of the index and bounds when you make that decision.

:::warning Common list indexing and slicing pitfalls
- **Assuming `hosts[1:4]` includes index `4`**: stop is always exclusive (returns `4-1 = 3` items: indexes `1, 2, 3`).
- **Confusing index bounds with slice bounds**: `hosts[5]` raises `IndexError` on a 5-item list, whereas `hosts[5:6]` safely returns `[]`.
- **Expecting `b = a` to copy a list**: both names point to the same mutable list; use `a[:]`, `a.copy()`, or `list(a)`.
- **Assuming `a[:]` deep-copies nested lists**: slice copies are shallow and still share inner sublists.
- **Using `hosts[-6]` on a 5-element list**: negative indexes below `-len(hosts)` raise `IndexError`.
:::

:::exam-lens PCEP objective 3.1.1 list indexing & slicing checklist
- Create empty, mixed-type, and iterable-converted lists (`[]`, `list()`), measure with `len()`, and combine with `+` and `*`.
- Evaluate positive and negative indexes accurately and recognize out-of-range `IndexError`.
- Trace `[start:stop:step]` slices (including omitted defaults, out-of-range trimming, and `[::-1]` reversal) and distinguish aliasing (`b = a`) from shallow copying (`a[:]`).
:::
