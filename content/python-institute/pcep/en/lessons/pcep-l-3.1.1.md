---
id: pcep-l-3.1.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.1.1]
lang: en
title: "Creating lists, indexing and slicing"
summary: "Building lists, mixing data types, positive and negative indexes, slices with start, stop and step, copying a list with a slice, and the difference between a copy and a second name."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Lists", "slice"]
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["More on Lists"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A sysadmin keeps the names of her servers in a list: five production hosts, in the order they were installed. A ticket asks three things. Print the first and the last host. Print the three hosts in the middle. Make a separate copy of the list for the audit, so that her later changes do not appear in the audit file. All three tasks are about reading a list by position and about knowing whether two names refer to the same list or to two lists.

## What you need to know

### What a list is

A **list** is an ordered, changeable collection of values. It is written with square brackets and commas:

```python
hosts = ["web1", "web2", "db1", "db2", "cache1"]
empty = []
mixed = ["router", 4, 2.5, True, None]
```

A list can be **empty**, and it can hold values of **different types** in the same list, even other lists. `list()` with no argument also creates an empty list, and `list("abc")` converts any iterable into a list, here `["a", "b", "c"]`. The built-in `len()` returns the number of elements, so `len(hosts)` is `5`. Lists keep the order of insertion, may contain duplicates, and are **mutable**: their content can change after creation.

### Indexes

Each element has a position called an **index**. Python counts from zero.

| Element | `"web1"` | `"web2"` | `"db1"` | `"db2"` | `"cache1"` |
|---|---|---|---|---|---|
| Positive index | 0 | 1 | 2 | 3 | 4 |
| Negative index | -5 | -4 | -3 | -2 | -1 |

`hosts[0]` is `"web1"`. Negative indexes count from the end, so `hosts[-1]` is the last element, `"cache1"`, and `hosts[-2]` is `"db2"`. The valid positive indexes run from 0 to `len(hosts)` minus 1. Asking for a position that does not exist, such as `hosts[5]`, raises an **`IndexError`**. Indexing also reads a position for assignment: `hosts[0] = "web9"` replaces the first element.

### Slicing

A **slice** takes a part of a list and returns a **new list**. The form is `list[start:stop:step]`.

- `start` is the first index included. The default is 0 (or the end, for a negative step).
- `stop` is the first index **not** included. The default is the end of the list.
- `step` is the distance between the indexes taken. The default is 1.

```python
nums = [10, 20, 30, 40, 50, 60]
print(nums[1:4])
print(nums[:3])
print(nums[3:])
print(nums[::2])
print(nums[::-1])
print(nums[-3:])
```

The six lines print `[20, 30, 40]`, `[10, 20, 30]`, `[40, 50, 60]`, `[10, 30, 50]`, `[60, 50, 40, 30, 20, 10]` and `[40, 50, 60]`. Slices are forgiving: an index outside the range does not raise an error, it is trimmed. `nums[4:100]` is `[50, 60]`, and `nums[3:1]` is an empty list. A step of `-1` walks backwards, which reverses the list.

### Copies and references

The assignment `b = a` does **not** copy a list. It gives the same list a second name. A change through one name is visible through the other:

```python
a = [1, 2, 3]
b = a
b.append(4)
print(a)
```

This prints `[1, 2, 3, 4]`. To get an independent copy use a full slice, `a[:]`, or `a.copy()`, or `list(a)`:

```python
a = [1, 2, 3]
c = a[:]
c.append(4)
print(a, c)
```

This prints `[1, 2, 3] [1, 2, 3, 4]`. The slice creates a new list with the same elements. This copy is **shallow**: if the elements are themselves lists, those inner lists are shared. The lesson on multidimensional lists returns to this point.

### Concatenation and repetition

`+` joins two lists into a new one: `[1, 2] + [3]` is `[1, 2, 3]`. `*` repeats: `[0] * 3` is `[0, 0, 0]`. Neither changes the original lists.

## How it works in practice

The three tasks from the scenario:

```python
hosts = ["web1", "web2", "db1", "db2", "cache1"]

print(hosts[0], hosts[-1])
print(hosts[1:4])

audit = hosts[:]
hosts[0] = "web9"
print(hosts)
print(audit)
```

The output is:

```
web1 cache1
['web2', 'db1', 'db2']
['web9', 'web2', 'db1', 'db2', 'cache1']
['web1', 'web2', 'db1', 'db2', 'cache1']
```

`hosts[1:4]` starts at index 1 and stops before index 4, so it returns the three hosts in the middle. The audit list keeps the old first name, because `hosts[:]` is a real copy. If the code had been `audit = hosts`, the audit would show `web9` too.

Reading beyond the end:

```python
print(hosts[5])
```

raises `IndexError: list index out of range`. The list has five elements, with indexes 0 to 4.

A negative-step slice is handy for the last items in reverse order:

```python
print(hosts[-1:-3:-1])
```

The slice starts at the last element, moves left, and stops before index -3, so the result is `['cache1', 'db2']`.

Mixing types and measuring:

```python
record = ["web1", 22, 3.5, True]
print(len(record))
print(type(record[1]), type(record[2]))
```

The first line prints `4`. The second prints `<class 'int'> <class 'float'>`.

### Slicing cheat sheet

For `nums = [10, 20, 30, 40, 50, 60]`:

| Expression | Result | Meaning |
|---|---|---|
| `nums[0]` | `10` | First element |
| `nums[-1]` | `60` | Last element |
| `nums[1:3]` | `[20, 30]` | Index 1 up to, not including, 3 |
| `nums[:2]` | `[10, 20]` | From the start |
| `nums[4:]` | `[50, 60]` | To the end |
| `nums[::3]` | `[10, 40]` | Every third element |
| `nums[::-1]` | `[60, 50, 40, 30, 20, 10]` | Reversed copy |
| `nums[:]` | Copy of the whole list | Shallow copy |

## Common pitfalls

- **Counting from 1.** The first element is index 0, and the last valid index is `len(list)` minus 1.
- **Expecting the slice stop to be included.** `nums[1:3]` has two elements, not three.
- **Confusing a slice with an index.** `nums[5]` can raise `IndexError`, while `nums[5:6]` never does.
- **Assuming `b = a` makes a copy.** Both names point to one list. Use `a[:]` or `a.copy()`.
- **Thinking a shallow copy is fully independent.** Inner lists are still shared between the original and the copy.
- **Using a negative index too large for the list.** `hosts[-6]` on a five-element list raises `IndexError`.

## Exam focus

- Create empty and populated lists, with values of one or several types.
- Predict the result of positive and negative indexes, and recognize `IndexError`.
- Work out the result of slices with start, stop and step, including `[::-1]`, `[:n]` and `[n:]`.
- Make a copy of a list with a slice, and say what happens when you only assign a second name.
- Use `len()` and the operators `+` and `*` on lists.

## Summary

- A list is an ordered, mutable collection written in square brackets. It can be empty and can mix types.
- Indexes start at 0, and negative indexes count from the end.
- An index outside the list raises `IndexError`, but a slice with out-of-range limits is trimmed.
- A slice `list[start:stop:step]` returns a new list, excluding the stop index.
- `b = a` creates a second name, while `a[:]` creates a shallow copy.
- `+` joins lists and `*` repeats them without changing the originals.
