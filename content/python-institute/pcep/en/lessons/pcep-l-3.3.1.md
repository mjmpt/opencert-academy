---
id: pcep-l-3.3.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.3.1]
lang: en
title: "Sets"
summary: "Sets as unordered collections of unique values, creating them correctly, adding and removing elements, membership tests, why sets have no index, and removing duplicates."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Sets"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Set Types", "hashable"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["hashable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security Triage Task: Deduplicating 12,000 Login IP Addresses
A security analyst exports 12,000 authentication log lines containing thousands of repeated client IPs and needs two fast answers: how many **unique** IP addresses hit the login portal, and whether suspicious IP `10.0.0.9` appeared at all. Linear scans over a list grow slow as logs scale. Python's **`set`** deduplicates automatically and performs hash-backed membership checks in near-constant time.
:::

## Core properties and creating sets correctly

A **`set`** is an **unordered, mutable** collection of **unique, hashable** elements:

- **Unique**: duplicates are discarded silently (`len({"a", "a", "b"}) == 2`).
- **Unordered & unindexed**: sets have **no positional index**; `s[0]` and `s[:2]` both raise **`TypeError: 'set' object is not subscriptable`**. Wrap in `sorted(s)` whenever you need a deterministic sorted `list`.
- **Hashable elements only**: elements must be immutable/hashable (`int`, `float`, `str`, `bool`, immutable `tuple`). Attempting `s.add([1, 2])` or putting a `dict` inside a set raises **`TypeError: unhashable type: 'list'`**.

### The empty-set trap (`{}` vs `set()`)

```python
a = {}          # <class 'dict'> (empty DICTIONARY, NOT a set)
b = set()       # <class 'set'>  (empty SET)
c = {"a", "b"}  # <class 'set'>  (non-empty set literal)
d = set("hello") # {'h', 'e', 'l', 'o'} -> len == 4
```

## Mutating sets and comparing `remove()` vs `discard()`

| Method | Action | Behavior if element is absent |
|---|---|---|
| `s.add(x)` | Inserts single hashable element `x` | Duplicate ignored silently |
| `s.update(iterable)` | Inserts every element from `iterable` | Duplicates ignored silently |
| `s.remove(x)` | Deletes `x` | Raises **`KeyError`** |
| `s.discard(x)` | Deletes `x` | **Does nothing** (safe when absence is expected) |
| `s.pop()` | Removes and returns an **arbitrary** element | Raises **`KeyError`** on empty set |
| `s.clear()` | Empties all elements | Safe on empty set |

## Fast membership checks and set algebra overview

Unlike a list (which scans elements sequentially one by one), a set locates values via their **hash**, making `x in s` and `x not in s` fast even across millions of entries. Sets also support mathematical operators (and equivalent named methods):
- **Union**: `a | b` (`a.union(b)`) -> elements in either set
- **Intersection**: `a & b` (`a.intersection(b)`) -> elements in both sets
- **Difference**: `a-b` (`a.difference(b)`) -> elements in `a` not in `b`
- **Symmetric difference**: `a ^ b` (`a.symmetric_difference(b)`) -> elements in exactly one set

```python
allow = {"10.0.0.5", "10.0.0.7", "10.0.0.9"}
seen = {"10.0.0.7", "10.0.0.9", "10.0.0.42"}

print(sorted(seen - allow))   # ['10.0.0.42'] -> unexpected clients
print(sorted(allow & seen))   # ['10.0.0.7', '10.0.0.9'] -> active allowed clients
print(sorted(allow | seen))   # ['10.0.0.42', '10.0.0.5', '10.0.0.7', '10.0.0.9']
print(sorted(allow ^ seen))   # ['10.0.0.42', '10.0.0.5'] -> only in one set
```

### Checking subsets, supersets, and disjoint sets

When auditing firewall rules or role memberships, you often verify whether every observed entry belongs to an approved baseline rather than inspecting individual differences. Python provides both method calls and comparison operators for subset/superset relations:

- `a.issubset(b)` or `a <= b` returns `True` if every element of `a` is present in `b` (`a < b` checks **proper subset**, meaning `a <= b` and `a != b`).
- `a.issuperset(b)` or `a >= b` returns `True` if `a` contains every element of `b`.
- `a.isdisjoint(b)` returns `True` when `a` and `b` share **zero** elements (`len(a & b) == 0`).

### Hashability rule and `frozenset`

Why does Python reject `s.add([1, 2])` with `TypeError: unhashable type: 'list'`? Because a set stores each element in a hash bucket derived from its value; if a mutable list changed after insertion, its hash would no longer match its bucket and lookup would break. Immutable values (`int`, `float`, `str`, `bool`, and tuples whose elements are themselves hashable) have stable hashes. If you ever need a **set of sets** or a set as a dictionary key, wrap the inner set in **`frozenset(["read", "write"])`**, which is an immutable, hashable set variant. Note also that `1 == True == 1.0` share the same hash in Python, so `{1, True, 1.0}` collapses to a single-element set `{1}` (length `1`).

## Analyzing login IPs and deduplicating cleanly

```python
hits = ["10.0.0.5", "10.0.0.7", "10.0.0.5", "10.0.0.9", "10.0.0.7"]

unique = set(hits)
print(len(hits), len(unique))    # 5 3
print("10.0.0.9" in unique)      # True
print("10.0.0.1" in unique)      # False

blocked = {"10.0.0.5"}
blocked.add("10.0.0.7")
blocked.add("10.0.0.7")          # duplicate ignored; len stays 2
blocked.discard("10.0.0.99")     # silent no-op (remove() would raise KeyError)
blocked.remove("10.0.0.5")
print(sorted(blocked))           # ['10.0.0.7']

# Deduplicate + sort into a deterministic list
ports = [80, 443, 80, 22, 443, 8080]
print(sorted(set(ports)))        # [22, 80, 443, 8080]
```

| Task requirement | Best Python collection |
|---|---|
| Preserve order and keep duplicates | `list` |
| Count distinct items / deduplicate | `set` (plus `sorted(set(...))` if ordered output needed) |
| High-frequency `x in items` membership lookups | `set` |
| Store mutable sub-lists as elements | `list` (sets reject unhashable lists) |
| Access items by numeric position | `list` or `tuple` |

:::predict Predict before running: what happens when this snippet runs?
```python
s = {}
s.add(10)
```
It raises **`AttributeError: 'dict' object has no attribute 'add'`**. `{}` creates an empty **`dict`**, not a `set`. Initialize an empty set with **`s = set()`**.
:::

## Compare a planned list of devices with a scan report

The [Python tutorial's sets example](https://docs.python.org/3/tutorial/datastructures.html#sets) starts with duplicate entries in a basket and then demonstrates set differences and intersections. The device names below are course data. Use the same operators to reconcile observed devices against a planned inventory.

```python
planned = {"edge-a", "edge-b", "edge-c"}
observed = set(["edge-a", "edge-a", "edge-c", "edge-d"])
missing = planned - observed
unexpected = observed - planned
confirmed = planned & observed
assert missing == {"edge-b"}
assert unexpected == {"edge-d"}
assert confirmed == {"edge-a", "edge-c"}
print(sorted(confirmed))
```

Repeated observations of edge-a become one set member. That fits a question of whether a device was seen, even if the source produced more than one observation. The left operand of difference defines the starting set. Starting from the plan surfaces omissions, while starting from observations surfaces additions. Intersection keeps devices seen in both. The assertion compares membership, and sorting the confirmed members gives a repeatable display order. The set itself makes no promise about the order in which you will encounter members during iteration.

| Question | Set expression | Result for this report |
|---|---|---|
| Planned but absent | `planned.difference(observed)` | edge-b |
| Observed but outside the plan | `observed.difference(planned)` | edge-d |
| Planned and observed | `planned.intersection(observed)` | edge-a and edge-c |
| Present in either list | `planned.union(observed)` | edge-a, edge-b, edge-c, and edge-d |

If the scanner stops partway through a shift, the observed set can be empty, and every planned device appears missing. That is correct for the collection comparison but does not by itself diagnose an outage. Record scan completeness separately before interpreting the result. If the report requires counts of repeated observations, keep those counts in a dictionary or preserve the original list. The conversion does not retain duplicates or their original positions.

Run a second check with identical inventories and expect both directional differences to be empty. Test a new device that is already planned before using `remove()` to process it again. The [set types reference](https://docs.python.org/3/library/stdtypes.html#set-types-set-frozenset) distinguishes `remove()`, which raises `KeyError` for an absent member, from `discard()`, which leaves an absent member alone. Choose the one that matches whether a duplicate operation should be treated as an error.

For the same reason, avoid validating a set by comparing its printed braces to a fixed text fixture. Compare membership or sort first when the members are comparable and display order matters.

:::warning Common set pitfalls on PCEP-30-03
- **Initializing an empty set with `{}`**: creates a `dict`; always write `set()`.
- **Indexing or slicing a set (`s[0]`)**: raises `TypeError`; sets are unordered.
- **Calling `s.remove(x)` when `x` may not exist**: raises `KeyError`; use `s.discard(x)` for safe removal.
- **Adding a list (`[1, 2]`) into a set**: raises `TypeError: unhashable type: 'list'`; convert to an immutable tuple `(1, 2)` instead.
- **Expecting `set("balloon")` to preserve order or duplicates**: yields 5 unique characters (`b, a, l, o, n`) in arbitrary order.
:::

:::exam-lens PCEP objective 3.3.1 set checklist
- State core set properties (unordered, unique, hashable elements, unindexed) and create sets with `{...}` and `set()` (never `{}`).
- Use `add`, `update`, `remove` (`KeyError`), `discard` (silent), `pop`, `clear`, `len()`, `in`, and `not in`.
- Deduplicate iterables cleanly with `set(items)` and `sorted(set(items))`.
:::
