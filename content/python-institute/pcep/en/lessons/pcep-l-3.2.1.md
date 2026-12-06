---
id: pcep-l-3.2.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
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

## Scenario

A monitoring script stores the address of each service as a pair: a host name and a port. A teammate keeps them in lists, and a bug report arrives: somewhere in the code, a function changed `service[1]` from 443 to 80, and an alert pointed at the wrong port for a whole day. The team decides that a service address is a fixed record that must never be edited by accident, and that is exactly the job of a tuple. This lesson explains how tuples are written, what they allow, and when to use them instead of lists.

## What you need to know

### Creating tuples

A **tuple** is an ordered collection of values, like a list, but **immutable**: once created, it cannot be changed. It is written with commas, and usually with round brackets:

```python
service = ("web1", 443)
empty = ()
numbers = (1, 2, 3)
mixed = ("router", 4, 2.5, True)
```

Three forms need attention.

- The **empty tuple** is `()`, or `tuple()`.
- A tuple with **one element** needs a trailing comma: `(5,)`. Without the comma, `(5)` is just the number 5 in parentheses. The comma is what makes the tuple, not the brackets.
- The brackets are optional in many places. `point = 3, 4` creates the tuple `(3, 4)`. This is called **packing**.

`tuple(iterable)` converts another iterable: `tuple([1, 2])` is `(1, 2)` and `tuple("ab")` is `("a", "b")`.

### Access and slicing

Tuples are **sequences**, so everything about reading a list also applies. `service[0]` is `"web1"`, `service[-1]` is `443`, and slices such as `numbers[1:]` return a new tuple, `(2, 3)`. The functions `len()`, `in` and `not in` work as well. Tuples have only two methods: `count(x)` and `index(x)`. Methods that change content, such as `append`, do not exist.

### Immutability

Trying to change a tuple fails:

```python
service = ("web1", 443)
service[1] = 80
```

This raises a `TypeError`, because a tuple does not support item assignment. To "change" a tuple, build a new one: `service = (service[0], 80)`. The elements keep their identity, and the name now refers to the new tuple.

There is one subtlety. A tuple is immutable, but if an element is itself a **mutable object** such as a list, that inner object can still change. The tuple only guarantees that it keeps referring to the same objects.

```python
record = ("web1", [80, 443])
record[1].append(8080)
```

This is legal, and the tuple now displays as `('web1', [80, 443, 8080])`. The tuple still points at the same list.

### Tuples compared with lists

| Feature | List | Tuple |
|---|---|---|
| Brackets | `[ ]` | `( )` or none |
| Changeable | Yes | No |
| Methods | Many (`append`, `sort`, ...) | Only `count` and `index` |
| Typical content | Many similar items | A fixed record of different parts |
| Can be a dictionary key | No | Yes, if its elements are also immutable |
| Memory and speed | Slightly more | Slightly less |

Use a **list** when the collection grows, shrinks or is sorted. Use a **tuple** for a record with a fixed meaning for each position (a coordinate, an address, a date), for values that must not change, and as a dictionary key or set element.

### Packing and unpacking

**Unpacking** assigns the elements to separate names in one statement: `host, port = service`. The number of names must match the number of elements, otherwise a `ValueError` is raised. Unpacking also gives the simple swap `a, b = b, a`. Functions often return several values as a tuple, which the caller unpacks.

### Nested tuples and lists

Collections can contain other collections. A tuple of tuples is a fixed table, and a list of tuples is a common shape for rows of data. Reading uses one index per level: if `routes = (("web1", 80), ("db1", 5432))`, then `routes[1][0]` is `"db1"` and `routes[0][1]` is `80`. A tuple can hold lists, and a list can hold tuples.

## How it works in practice

The service address, now safe from accidental edits:

```python
service = ("web1", 443)
host, port = service
print(host)
print(port)
print(service[1])

try:
    service[1] = 80
except TypeError:
    print("tuples cannot be changed")
```

The output is `web1`, `443`, `443` and `tuples cannot be changed`. The `try` and `except` lines show the error without stopping the script. They are covered in a later lesson.

Making a modified version:

```python
service = ("web1", 443)
service = service[:1] + (80,)
print(service)
```

The slice `service[:1]` is `("web1",)`, and adding `(80,)` creates `("web1", 80)`. The output is `('web1', 80)`. The original tuple was not modified. A new tuple was created and the name was moved to it.

The single element trap:

```python
a = (5)
b = (5,)
print(type(a), type(b))
```

This prints `<class 'int'> <class 'tuple'>`.

A list of tuples as a table:

```python
inventory = [("cable", 40), ("switch", 6), ("router", 2)]

for item, qty in inventory:
    print(item, qty)

print(inventory[1][0])
```

The loop unpacks each tuple into two names and prints `cable 40`, `switch 6` and `router 2`. The last line prints `switch`.

Swap and counting:

```python
a, b = 1, 2
a, b = b, a
print(a, b)
print((1, 2, 2, 3).count(2))
```

This prints `2 1` and then `2`.

### Quick checks

| Expression | Result |
|---|---|
| `type((1))` | `<class 'int'>` |
| `type((1,))` | `<class 'tuple'>` |
| `(1, 2) + (3,)` | `(1, 2, 3)` |
| `(0,) * 3` | `(0, 0, 0)` |
| `len(())` | `0` |
| `(1, 2, 3)[1:]` | `(2, 3)` |
| `x, y = (1, 2, 3)` | `ValueError` |

## Common pitfalls

- **Forgetting the comma in a one-element tuple.** `(7)` is an `int`. Write `(7,)`.
- **Trying to assign to an element.** `t[0] = 1` raises `TypeError`. Create a new tuple instead.
- **Assuming a tuple with a list inside is fully frozen.** The list can still be changed.
- **Unpacking into the wrong number of names.** The counts must match.
- **Looking for list methods.** There is no `append`, `sort` or `remove` on a tuple. Use `sorted()` to get a sorted list from it.
- **Using a tuple when the data must grow.** If you keep rebuilding the tuple, a list is the better choice.

## Exam focus

- Create empty, one-element and multi-element tuples, and recognize the trailing comma rule.
- Access elements and slices with positive and negative indexes.
- Explain that tuples are immutable and predict the error when someone tries to change one.
- Compare tuples and lists, and choose the right one for a described case.
- Read nested tuples and lists with multiple indexes.

## Summary

- A tuple is an ordered, immutable sequence. The comma makes the tuple.
- A one-element tuple needs a trailing comma, and an empty tuple is `()`.
- Indexing, slicing, `len()`, `in`, `+` and `*` work as for lists.
- Changing an element raises `TypeError`. Create a new tuple instead.
- A tuple that contains a mutable object lets that object change.
- Tuples suit fixed records, return values and dictionary keys, and lists suit changing collections.
