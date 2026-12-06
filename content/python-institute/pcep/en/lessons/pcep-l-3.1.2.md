---
id: pcep-l-3.1.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.1.2]
lang: en
title: "Changing, searching, sorting and looping over lists"
summary: "append, insert, remove, pop and del, index and count, sort versus sorted, in and not in, iterating while updating totals, and the methods that return None."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["More on Lists", "append", "insert", "sort"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["sorted", "len"]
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

A team keeps a list of open ticket numbers. During the day tickets are added, a few are closed, an urgent one must jump to the front, and at the end of the shift the manager wants the list sorted and a count of how many tickets are above a threshold. The developer's first attempt prints `None` instead of the sorted list. Everything in this ticket is covered by a handful of list operations. The key is to know which ones change the list in place and which ones return a new value.

## What you need to know

### Adding elements

| Method | What it does | Example | List afterwards |
|---|---|---|---|
| `append(x)` | Adds `x` at the end | `[1, 2].append(3)` | `[1, 2, 3]` |
| `insert(i, x)` | Inserts `x` before index `i` | `[1, 3].insert(1, 2)` | `[1, 2, 3]` |
| `extend(items)` | Adds every element of another iterable | `[1].extend([2, 3])` | `[1, 2, 3]` |

`append` adds exactly one object, so `append([2, 3])` adds a list as one element. If `i` in `insert` is larger than the length, the element goes to the end.

### Searching

- `x in items` is `True` when the value is present, and `x not in items` is its opposite. Both read the list from the start until a match.
- `items.index(x)` returns the position of the **first** match. If the value is not in the list, it raises a **`ValueError`**, so check with `in` first when the value may be missing.
- `items.count(x)` returns how many times `x` appears.
- `len(items)` returns the number of elements.

### Removing elements

| Tool | Effect | Notes |
|---|---|---|
| `remove(x)` | Removes the first element equal to `x` | `ValueError` if absent |
| `pop()` | Removes and returns the last element | `IndexError` if the list is empty |
| `pop(i)` | Removes and returns the element at index `i` | |
| `del items[i]` | Removes the element at index `i` | A statement, returns nothing |
| `del items[a:b]` | Removes a slice | |
| `clear()` | Removes everything | |

`del` is a keyword and a statement, not a method, so it is written `del items[0]`.

### Sorting

There are two ways, and the difference is the most tested point in this topic.

- `items.sort()` sorts the list **in place** and returns **`None`**. The original order is lost. The argument `reverse=True` sorts from high to low.
- `sorted(items)` builds a **new sorted list** and leaves the original unchanged. It works on any iterable and also accepts `reverse=True`.

`items.reverse()` reverses the list in place, which is different from sorting in descending order. Sorting numbers and sorting text both work, but a list that mixes numbers and strings cannot be sorted and raises a `TypeError`. Text sorts by character code, so capital letters come before lowercase ones.

### Methods that return None

The methods `append`, `insert`, `extend`, `remove`, `sort`, `reverse` and `clear` change the list and return `None`. A line such as `tickets = tickets.sort()` replaces the list with `None`. This is the cause of the "printed `None`" bug in the scenario.

### Iterating and updating while processing

A `for` loop reads each element. You can compute running values at the same time, such as a sum, a count or a maximum. Initialize the result before the loop, and update it inside. To change the elements themselves, loop over the indexes with `range(len(items))`, because assigning to the loop variable does not change the list.

## How it works in practice

The shift of the ticket team:

```python
tickets = [4301, 4302, 4305]

tickets.append(4310)
tickets.insert(0, 4399)
print(tickets)

tickets.remove(4302)
last = tickets.pop()
print(tickets, last)
```

After `append` the list is `[4301, 4302, 4305, 4310]`. After `insert(0, 4399)` the urgent ticket is at the front: `[4399, 4301, 4302, 4305, 4310]`. The first `print` shows that list. `remove(4302)` takes out that value, and `pop()` removes the last element, 4310, and returns it. The second `print` shows `[4399, 4301, 4305] 4310`.

At the end of the shift, sort the list and count the tickets above 4300:

```python
tickets = [4399, 4301, 4305]

wrong = tickets.sort()
print(wrong)
print(tickets)

ordered = sorted([4399, 4301, 4305], reverse=True)
print(ordered)

high = 0
for number in tickets:
    if number > 4300:
        high += 1
print(high)
```

The first `print` shows `None`, because `sort()` returns `None`. The second shows `[4301, 4305, 4399]`, because the list itself was sorted in place. `sorted(..., reverse=True)` returns `[4399, 4305, 4301]`. The loop counts three tickets above 4300, so the last line prints `3`.

Searching safely:

```python
queue = ["a", "b", "c", "b"]
print("b" in queue, "z" in queue)
print(queue.index("b"), queue.count("b"))
if "z" in queue:
    print(queue.index("z"))
```

The first line prints `True False`. The second prints `1 2`, because `index` finds the first `"b"` and `count` finds two. The `if` is false, so `queue.index("z")`, which would have raised `ValueError`, never runs.

Deleting by index and by slice:

```python
nums = [10, 20, 30, 40, 50]
del nums[0]
del nums[1:3]
print(nums)
```

After the first `del` the list is `[20, 30, 40, 50]`. The slice `1:3` removes `30` and `40`, so the output is `[20, 50]`.

Updating elements while iterating by position:

```python
prices = [10, 20, 30]
for i in range(len(prices)):
    prices[i] = prices[i] * 2
print(prices)
```

The output is `[20, 40, 60]`. A loop that used `for p in prices: p = p * 2` would leave the list unchanged.

### Which tool for which job

| Goal | Tool |
|---|---|
| Add to the end | `append(x)` |
| Add at a position | `insert(i, x)` |
| Add many | `extend(items)` |
| Remove by value | `remove(x)` |
| Remove by position | `del items[i]` or `pop(i)` |
| Sorted copy, keep original | `sorted(items)` |
| Sort the list itself | `items.sort()` |
| Position of a value | `items.index(x)` |
| Is it there? | `x in items` |

## Common pitfalls

- **Assigning the result of `sort()`, `append()` or `reverse()`.** They return `None`. Call them on their own line.
- **Calling `index()` or `remove()` for a missing value.** Both raise `ValueError`. Test with `in` first.
- **Using `append` with a list when you mean `extend`.** `a.append([2, 3])` adds one nested list, while `a.extend([2, 3])` adds two elements.
- **Removing elements while looping over the same list.** The loop skips the element after each removal. Loop over a copy.
- **Sorting a mix of numbers and text.** It raises a `TypeError`. Convert to one type first.
- **Using `sort()` when the original order is still needed.** Use `sorted()` to keep the original.

## Exam focus

- Add elements with `append()` and `insert()`, and predict the resulting list.
- Remove elements with `remove()`, `pop()` and `del`, and know the errors.
- Locate elements with `index()` and test membership with `in` and `not in`.
- Choose between `sort()` and `sorted()`, and state what each returns.
- Count elements with `len()` and update values while iterating.

## Summary

- `append` adds one element at the end, `insert` adds at a position and `extend` adds many.
- `remove` deletes by value, `pop` and `del` delete by position.
- `index` raises `ValueError` for a missing value, so guard it with `in`.
- `sort()` changes the list and returns `None`, and `sorted()` returns a new list.
- `len()` counts the elements, and `in` and `not in` test membership.
- Use the index in a `range(len(...))` loop to change elements in place.
