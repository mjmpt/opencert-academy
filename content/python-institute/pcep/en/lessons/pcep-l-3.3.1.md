---
id: pcep-l-3.3.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.3.1]
lang: en
title: "Sets"
summary: "Sets as unordered collections of unique values, creating them correctly, adding and removing elements, membership tests, why sets have no index, and removing duplicates."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Sets"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Set Types", "hashable"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["hashable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An analyst exports the IP addresses that hit the login page during a night: 12,000 lines, with many repeats. The security team asks one question first: how many different addresses were there? And a second one: was a specific address among them? Counting by hand with a list and a loop works, but it is slow and repetitive. A set keeps each value once and answers membership questions fast, which makes it the right tool for both questions.

## What you need to know

### What a set is

A **set** is an **unordered** collection of **unique** values. Three properties define it.

- **Unique**: adding a value that is already there does nothing. A set never holds duplicates.
- **Unordered**: elements have no position. The order in which you see them printed is not something to rely on.
- **Mutable**: you can add and remove elements. The elements themselves must be **hashable**, which in practice means immutable values such as numbers, strings and tuples. A list or a dictionary cannot be a set element, and trying to add one raises a `TypeError`.

### Creating sets

Curly braces with values create a set: `{"web1", "web2"}`. The **empty set** is a special case. `{}` creates an empty **dictionary**, not a set, so the empty set is written `set()`. The `set()` function also converts any iterable and drops the duplicates:

```python
ips = set(["10.0.0.5", "10.0.0.7", "10.0.0.5"])
print(len(ips))
```

This prints `2`. A set made from a string contains its distinct characters, so `set("hello")` has four elements: `h`, `e`, `l` and `o`.

### No indexing

Because a set has no order, it has no positions. `ips[0]` raises a `TypeError`, and slicing is not available either. To look at all elements, use a `for` loop, whose order is not guaranteed. To get a predictable order, call `sorted(ips)`, which returns a list.

### Adding and removing

| Method | Effect | If the element is missing |
|---|---|---|
| `add(x)` | Adds `x` | Not applicable. A duplicate is ignored |
| `remove(x)` | Removes `x` | Raises `KeyError` |
| `discard(x)` | Removes `x` | Does nothing |
| `pop()` | Removes and returns an arbitrary element | `KeyError` if the set is empty |
| `clear()` | Removes all elements | |
| `update(items)` | Adds all elements of an iterable | |

Use `discard` when it is fine for the element to be absent, and `remove` when its absence would be a bug that you want to see.

### Membership and size

`x in s` and `x not in s` test membership, and they are fast even for large sets, because a set locates a value by its hash instead of reading every element. A list needs to check element after element. `len(s)` returns the number of unique elements. This is why converting a list to a set is the shortest way to count distinct values.

### Set operations (overview)

Sets support the operations from mathematics: union (`a | b`), intersection (`a & b`), difference (the minus operator) and symmetric difference (`a ^ b`). Each also has a method form, such as `a.union(b)`. The exam objective concentrates on creating, adding, removing and membership, so treat the operators as a bonus.

### Why membership in a set is fast

A list answers `x in items` by comparing `x` with the elements one after another, so a list of 12,000 addresses may need 12,000 comparisons. A set stores each element at a position computed from its **hash**, a number derived from the value. To test membership Python computes the hash of `x` and looks at that place, so the work does not grow noticeably with the size of the set. You do not need to know the details for the exam. What matters is the practical rule: if a program checks "is this value present" thousands of times, store the values in a set. This is also the reason elements must be hashable, and why numbers, strings and tuples of those are allowed while lists are not.

### Sets in a loop

You can iterate over a set with `for`, and you can build a set from a loop by calling `add()` on each pass. A typical pattern collects the distinct values seen in a stream of data: start with `seen = set()`, and for each item call `seen.add(item)`. The final `len(seen)` is the number of distinct items. The loop variable takes the elements in an order that you should not depend on. When the order matters for a report, wrap the set in `sorted()` before looping.

## How it works in practice

The login analysis:

```python
hits = ["10.0.0.5", "10.0.0.7", "10.0.0.5", "10.0.0.9", "10.0.0.7"]

unique = set(hits)
print(len(hits), len(unique))
print("10.0.0.9" in unique)
print("10.0.0.1" in unique)
```

The output is:

```
5 3
True
False
```

The list has five entries, but the set keeps three distinct addresses. The membership tests are answered without any loop.

Adding and removing:

```python
blocked = {"10.0.0.5"}
blocked.add("10.0.0.7")
blocked.add("10.0.0.7")
print(len(blocked))

blocked.discard("10.0.0.99")
blocked.remove("10.0.0.5")
print(sorted(blocked))
```

The first `print` shows `2`, because the second `add` of the same value changed nothing. `discard` of a missing value is silent. `remove` of `"10.0.0.5"` works, and the final output is `['10.0.0.7']`. Writing `blocked.remove("10.0.0.99")` instead would stop the program with a `KeyError`.

The empty-set trap:

```python
a = {}
b = set()
print(type(a), type(b))
```

The output is `<class 'dict'> <class 'set'>`.

Removing duplicates while keeping a sorted result:

```python
ports = [80, 443, 80, 22, 443, 8080]
print(sorted(set(ports)))
```

This prints `[22, 80, 443, 8080]`. The conversion to a set removes the repeats, and `sorted` brings back a list in ascending order. Note that `list(set(ports))` would not promise any particular order.

A set cannot hold a list:

```python
s = set()
s.add((1, 2))
s.add([1, 2])
```

The first `add` works, because a tuple is hashable. The second raises a `TypeError` that mentions an unhashable list.

### Set or list

| Need | Choose |
|---|---|
| Keep order and duplicates | List |
| Count or list the distinct values | Set |
| Fast "is it present" checks on many items | Set |
| Access by position | List or tuple |
| Elements that are lists | List (sets cannot hold them) |

## Common pitfalls

- **Writing `{}` for an empty set.** It is an empty dictionary. Use `set()`.
- **Expecting a fixed order.** Printing or looping over a set can give a different order than the one you typed. Use `sorted()` for a stable order.
- **Indexing a set.** `s[0]` raises `TypeError`. Sets have no positions.
- **Using `remove` for a value that may be missing.** It raises `KeyError`. Use `discard`.
- **Putting a list inside a set.** Lists are not hashable. Use a tuple.
- **Believing that `add` of an existing value creates a second copy.** It is ignored, and the length does not change.

## Exam focus

- State the defining properties of a set: unordered, unique elements, no indexing.
- Create empty and populated sets, and know that `{}` is a dictionary.
- Add elements with `add()`, remove with `remove()` and `discard()`, and predict the errors.
- Test membership with `in` and `not in`.
- Use `set()` to remove duplicates and count distinct values.

## Summary

- A set holds unique, hashable elements in no particular order.
- `{1, 2}` creates a set, and `set()` creates an empty one.
- Sets cannot be indexed or sliced.
- `add` inserts, `remove` raises `KeyError` for a missing value and `discard` does not.
- `in` and `not in` are fast membership tests, and `len()` counts the distinct elements.
- `sorted(set(items))` removes duplicates and returns an ordered list.
