---
id: pcep-l-2.2.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-2.2.2, pcep-2.2.3]
lang: en
title: "Iterating with for, in and range()"
summary: "Looping over strings, lists and tuples with for, how the loop variable changes, and generating numbers with range() using start, stop and step, including negative steps."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["for Statements", "The range() Function"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["for"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["range", "enumerate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A junior developer is asked to print a numbered list of server names for a change request, and then to print every second port number from 8000 to 8010 for a firewall review. She writes a `while` loop with a counter for each task. It works, but a reviewer asks why she maintains the counters by hand when Python has a loop that does this itself. This lesson covers the `for` loop for visiting every item of a collection, and `range()` for the numbers.

## What you need to know

### The for loop

A `for` loop takes the items of an **iterable** one at a time, stores each in the **loop variable**, and runs its block once per item. An iterable is any object that can hand out its items in turn. Strings, lists and tuples are iterables, and so are sets, dictionaries and `range()` objects.

```python
for item in iterable:
    statement_1
    statement_2
```

Read it as "for each item in the iterable, do this". You do not initialize, test or update anything yourself. The loop ends when the iterable has no more items. This makes `for` the first choice whenever you know what you are iterating over.

The word `in` in this statement is part of the `for` syntax. It is the same word as the membership operator, but here it does not test anything. It connects the loop variable to the source of values.

### What you can iterate over

| Iterable | Items produced | Example |
|---|---|---|
| String | Single characters | `for ch in "abc":` gives `a`, `b`, `c` |
| List | Elements in order | `for host in ["web1", "web2"]:` |
| Tuple | Elements in order | `for n in (1, 2, 3):` |
| `range()` | Integers | `for i in range(3):` gives 0, 1, 2 |
| Dictionary | Keys (by default) | `for key in {"a": 1}:` gives `a` |
| Set | Elements, in no fixed order | `for x in {1, 2}:` |

### The loop variable

On each pass, the loop variable refers to the current item. Assigning to it inside the block changes only the name for that pass, and the next pass assigns the next item. Changing the loop variable does not change the list. After the loop ends, the variable still exists and keeps the **last** value it had. If the iterable was empty, the block never runs and the variable is never created.

To trace a `for` loop, list the values the variable takes, one per iteration, in order.

### The range() function

`range()` produces a sequence of integers without building a whole list in memory. It has three forms.

| Call | Meaning | Values |
|---|---|---|
| `range(stop)` | From 0 up to, **not including**, `stop` | `range(4)` gives 0, 1, 2, 3 |
| `range(start, stop)` | From `start` up to, not including, `stop` | `range(2, 5)` gives 2, 3, 4 |
| `range(start, stop, step)` | Move by `step` each time | `range(0, 10, 3)` gives 0, 3, 6, 9 |

Rules to remember:

- The **stop value is never produced**. `range(5)` has five values and the largest is 4.
- All arguments must be integers. `range(2.5)` raises a `TypeError`.
- The **step** may be negative to count down. Then `start` must be larger than `stop`: `range(5, 0, -1)` gives 5, 4, 3, 2, 1.
- A step of zero raises a `ValueError`.
- If the direction does not lead from `start` to `stop`, the range is **empty**: `range(5, 0)` and `range(0, 5, -1)` produce nothing, and a loop over them does not run.
- `range(n)` produces exactly `n` values, which is why it is the standard way to repeat something `n` times.

`len()` combined with `range()` gives index-based loops: `for i in range(len(names)):` visits the positions 0 to `len(names)-1`. When you only need the items, loop over the list directly. When you need both position and item, the built-in `enumerate()` gives pairs.

## How it works in practice

The numbered server list:

```python
servers = ["web1", "web2", "db1"]

for name in servers:
    print("Server:", name)
```

The output is:

```
Server: web1
Server: web2
Server: db1
```

The loop variable `name` takes the values `"web1"`, `"web2"` and `"db1"`. After the loop, `name` is still `"db1"`.

With numbers, use `enumerate` or `range`:

```python
for number, name in enumerate(servers, 1):
    print(number, name)
```

This prints `1 web1`, `2 web2`, `3 db1`. The second argument says that counting starts at 1.

The firewall review, every second port from 8000 to 8010:

```python
for port in range(8000, 8011, 2):
    print(port, end=" ")
```

The output is `8000 8002 8004 8006 8008 8010 ` on one line. The stop value is 8011 because 8010 must be included and the stop value is excluded. Without a step, the default step is 1.

A countdown with a negative step:

```python
for seconds in range(3, 0, -1):
    print(seconds)
print("Go")
```

This prints `3`, `2`, `1` and `Go`. The value 0 is not printed because the stop value is excluded.

Looping over a string, and totalling a list:

```python
word = "disk"
for letter in word:
    print(letter.upper())

total = 0
for size in [120, 480, 960]:
    total += size
print(total)
```

The first loop prints `D`, `I`, `S`, `K`, one per line. The second prints `1560`. The initial value of `total` is set before the loop, and each pass adds the current item.

What happens when the loop variable is reassigned:

```python
numbers = [1, 2, 3]
for n in numbers:
    n = n * 10
print(numbers, n)
```

This prints `[1, 2, 3] 30`. The list did not change. The last pass assigned `30` to the name `n`, and that name is what stayed after the loop.

### Choosing the loop

| Situation | Use |
|---|---|
| Go through every item of a collection | `for item in collection:` |
| Repeat something a known number of times | `for _ in range(n):` |
| Count with a start, stop and step | `for i in range(start, stop, step):` |
| Repeat until something happens | `while condition:` |
| Need position and item together | `for i, item in enumerate(items):` |

## Common pitfalls

- **Expecting `range(5)` to include 5.** The stop value is excluded. Use `range(1, 6)` for 1 to 5.
- **Using a positive step to count down.** `range(5, 0)` is empty. Write `range(5, 0, -1)`.
- **Passing a float to `range()`.** `range(2.5)` raises a `TypeError`. Convert with `int()` first.
- **Modifying a list while looping over it.** Removing items from the list you are iterating over skips elements. Loop over a copy, or build a new list.
- **Thinking that assigning the loop variable changes the collection.** It only rebinds the name for that pass.
- **Using the loop variable before or after without thinking.** After the loop it keeps the last value, and if the loop never ran it does not exist.

## Exam focus

- Trace a `for` loop and list the values the loop variable takes.
- Iterate over strings, lists and tuples and process each element.
- Predict the values produced by `range(stop)`, `range(start, stop)` and `range(start, stop, step)`, including negative steps and empty ranges.
- Choose between `for` and `while`.
- Know what the loop variable contains after the loop finishes.

## Summary

- `for item in iterable:` runs its block once per item and needs no manual counter.
- Strings, lists, tuples, sets, dictionaries and `range()` objects are iterable.
- The loop variable holds the current item, and keeps the last item after the loop.
- `range(start, stop, step)` produces integers from `start` up to, but excluding, `stop`.
- A negative step counts down, and a range that cannot reach the stop value is empty.
- Use `while` when the number of repetitions is not known in advance.
