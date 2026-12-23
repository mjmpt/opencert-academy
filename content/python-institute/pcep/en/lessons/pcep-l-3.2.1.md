---
id: pcep-l-3.2.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.2.1]
lang: en
title: "Tuples"
summary: "Creating empty, single-element and multi-element tuples, indexing and slicing, immutability, tuples versus lists, unpacking, and nested tuples and lists."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Tuples and Sequences"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Sequence Types", "immutable"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["immutable", "sequence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Accidental Port Mutation on a Service Endpoint Record
A monitoring script stored `(host, port)` endpoints in mutable lists. A helper function accidentally mutated `service[1] = 80` on a TLS endpoint (`443`), firing false alarms for 24 hours. Switching fixed records to **tuples** lets Python itself block accidental item reassignments with `TypeError` while keeping sequence indexing, slicing, and clean tuple unpacking.
:::

## Creating tuples: the comma makes the tuple

A **`tuple`** is an **ordered, immutable** sequence. Pay close attention to the three creation forms tested heavily on PCEP:

```python
empty = ()                   # or tuple() -> len == 0
single = (5,)                # trailing comma REQUIRED! (5) is just int 5
not_a_tuple = (5)            # <class 'int'>
packed = "web1", 443         # parentheses optional: tuple packing -> ('web1', 443)
converted = tuple([1, 2])    # (1, 2); tuple("ab") -> ('a', 'b')
```

Like lists, tuples support zero-based and negative indexing (`service[0]`, `service[-1]`), slicing (`service[1:]` returns a new tuple), `len()`, `in` / `not in`, `+` concatenation (`(1, 2) + (3,)` -> `(1, 2, 3)`), and `*` repetition (`(0,) * 3` -> `(0, 0, 0)`). Tuples expose only **two methods**: `.count(x)` and `.index(x)`.

## Immutability and the nested-mutable-object subtlety

Attempting to reassign an element raises **`TypeError: 'tuple' object does not support item assignment`**:

```python
service = ("web1", 443)
# service[1] = 80           # TypeError!
service = service[:1] + (80,)   # OK: binds 'service' to a brand-new tuple ('web1', 80)
```

**Exam nuance**: immutability means the tuple's **object references** cannot be replaced. If one of those elements is itself a **mutable object** such as a `list`, mutating that inner list is completely legal:

```python
record = ("web1", [80, 443])
record[1].append(8080)       # Legal! record is now ('web1', [80, 443, 8080])
```

Note also that a tuple containing a mutable list (`("web1", [80])`) is **not hashable** and cannot be used as a dictionary key or set element, whereas a tuple containing only immutable elements (`("web1", 443)`) **is hashable**.

## Tuples vs lists at a glance

| Property | `list` | `tuple` |
|---|---|---|
| Syntax | `[1, 2, 3]` | `(1, 2, 3)` or `1, 2, 3` (`(1,)` for 1 item) |
| Mutable? | Yes (`append`, `remove`, `sort`, `del`) | **No** (only `count`, `index`) |
| Dictionary key / set member? | Never (unhashable) | **Yes**, if all elements are immutable |
| Typical role | Homogeneous growing/sortable collection | Heterogeneous fixed record, multi-value function return |
| Memory & overhead | Slightly higher | Slightly lower |

## Packing, unpacking, swaps, and nested collections

**Tuple unpacking** assigns every element to separate variables in one line (counts must match exactly, or Python raises `ValueError`):

```python
service = ("web1", 443)
host, port = service         # host = "web1", port = 443

# Pythonic variable swap (no temporary variable needed)
a, b = 1, 2
a, b = b, a                  # a = 2, b = 1

# Unpacking a list of tuples directly in a for loop
inventory = [("cable", 40), ("switch", 6), ("router", 2)]
for item, qty in inventory:
    print(item, qty)
print(inventory[1][0])       # switch
```

### Returning multiple values and star-unpacking

Whenever a Python function executes `return host, port, status`, Python automatically **packs** those values into a single `tuple` (`("web1", 443, "up")`). Callers can either capture the tuple as one object (`res = check_endpoint()`) or unpack all three values directly (`host, port, state = check_endpoint()`).

When a tuple has variable length, a single starred target (`*rest`) collects any remaining elements into a **`list`** (even if zero elements remain, yielding `[]`):

```python
first, *middle, last = (10, 20, 30, 40, 50)
print(first, middle, last)   # 10 [20, 30, 40] 50
```

### Hashability and composite dictionary keys

Because an immutable tuple whose elements are all immutable (`("10.0.1.5", 443)`) has a stable hash, you can use it directly as a **dictionary key** or **set element**, something a mutable `list` can never do:

```python
service_owner = {
    ("web1", 443): "frontend-team",
    ("db1", 5432): "data-team",
}
print(service_owner[("web1", 443)])   # frontend-team
```

If you need to inspect or transform a tuple's order, call `sorted(t)` (which always returns a new `list`), or `tuple(sorted(t))` when the caller strictly expects a tuple back. Keep in mind that `t += (8080,)` works on a tuple variable not because the tuple mutated, but because Python allocates a **new** tuple object and rebinds `t` to it; any other variable aliasing the original tuple continues to see the unmodified original.

| Quick expression check | Result / Behavior |
|---|---|
| `type((7))` vs `type((7,))` | `<class 'int'>` vs `<class 'tuple'>` |
| `len(())` | `0` |
| `(1, 2, 3)[1:]` | `(2, 3)` |
| `x, y = (1, 2, 3)` | `ValueError: too many values to unpack` |
| `sorted((3, 1, 2))` | `[1, 2, 3]` (returns a **`list`**, not a tuple) |

:::predict Predict before running: what does this snippet print?
```python
t = (10, [20, 30])
t[1].append(40)
print(t, type((99)), type((99,)))
```
It prints **`(10, [20, 30, 40]) <class 'int'> <class 'tuple'>`**. Mutating the inner list inside `t` is valid because `t[1]` still references the same list object, and `(99)` without a trailing comma is plain `int`.
:::

:::warning Common tuple pitfalls on PCEP-30-03
- **Forgetting the trailing comma on a 1-element tuple**: `(5)` is `int`; write `(5,)`.
- **Trying `t[0] = 1` or `t.append(1)`**: tuples raise `TypeError` on item assignment and `AttributeError` on missing list methods.
- **Assuming a tuple freezes mutable lists inside it**: `t[1].append(x)` still mutates the nested list.
- **Unpacking with mismatched variable counts**: `a, b = (1, 2, 3)` raises `ValueError`.
- **Assuming `sorted(my_tuple)` returns a tuple**: `sorted()` **always** returns a **`list`**.
:::

:::exam-lens PCEP objective 3.2.1 tuple checklist
- Create empty `()`, single-element `(x,)`, packed `a, b`, and converted `tuple(...)` tuples and verify types.
- Index, slice, concatenate (`+`), repeat (`*`), unpack, and traverse nested tuples/lists cleanly.
- Explain immutability (`TypeError` on assignment vs mutating nested lists), hashability for dict keys, and when to choose a tuple over a list.
:::
