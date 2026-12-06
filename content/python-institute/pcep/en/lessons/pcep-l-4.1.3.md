---
id: pcep-l-4.1.3
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-4.1.3, pcep-4.1.4]
lang: en
title: "Parameters, arguments and variable argument lists"
summary: "Parameters versus arguments, positional and keyword arguments, default values, print() with sep and end, call errors, and collecting extra arguments with *args and **kwargs."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Default Argument Values", "Keyword Arguments", "Arbitrary Argument Lists"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python Library Reference)"
    checked: 2026-12-05
    expect: ["print", "sep", "end"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["parameter", "argument"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A platform engineer writes a function that creates a backup job. The first version has five parameters, and callers keep mixing up the order: the retention days end up in the place of the target path. A reviewer suggests keyword arguments and sensible defaults. A second function, a logging helper, must accept any number of values, and a third must accept named options that the team has not decided on yet. The ticket is a tour of how Python passes data into functions.

## What you need to know

### Parameters and arguments

The two words are easy to mix up. A **parameter** is a name in the function **definition**. An **argument** is a value in the function **call**. In `def power(base, exp):`, `base` and `exp` are parameters. In `power(2, 10)`, the values `2` and `10` are arguments. When the function runs, each parameter becomes a local variable that holds the matching argument.

### Positional and keyword arguments

- **Positional arguments** are matched to parameters by **position**: the first argument goes to the first parameter, and so on.
- **Keyword arguments** are matched by **name**, written as `name=value`. Their order does not matter.

```python
def power(base, exp):
    return base ** exp

power(2, 10)
power(exp=10, base=2)
power(2, exp=10)
```

All three calls give `1024`. You can mix both styles, but **positional arguments must come first**. `power(base=2, 10)` is a `SyntaxError`. A parameter cannot receive a value twice, so `power(2, base=3)` raises a `TypeError`.

### Default values

A parameter can have a **default value**, written in the definition as `name=value`. If the caller leaves the argument out, the default is used. If the caller provides one, it replaces the default.

```python
def connect(host, port=22):
    return f"{host}:{port}"
```

`connect("web1")` gives `web1:22`, and `connect("web1", 2222)` gives `web1:2222`. In the definition, parameters **with** defaults must come **after** parameters without defaults. `def connect(port=22, host):` is a `SyntaxError`. A good default is a safe, common choice. Avoid mutable defaults such as `[]`, because the same list is reused in every call.

### Built-in functions with keyword arguments

`print()` is a good example. Its `sep` and `end` parameters can only be given by keyword:

```python
print("a", "b", sep="-", end="!")
```

This prints `a-b!` without a line break.

### Invalid calls

| Call | Problem | Error |
|---|---|---|
| `power(2)` | Missing argument for `exp` | `TypeError` |
| `power(2, 3, 4)` | Too many arguments | `TypeError` |
| `power(2, base=3)` | `base` given twice | `TypeError` |
| `power(2, size=3)` | Unknown keyword | `TypeError` |
| `power(base=2, 10)` | Positional after keyword | `SyntaxError` |

### Collecting extra positional arguments: *args

A parameter written with one star, usually `*args`, collects **all additional positional arguments** into a **tuple**:

```python
def total(*args):
    result = 0
    for n in args:
        result += n
    return result
```

`total(1, 2, 3)` gives `6`, and `total()` gives `0`, because `args` is an empty tuple. Inside the function, `args` is an ordinary tuple, so you can loop over it, index it and use `len(args)`. The name `args` is a convention. The star is what matters.

### Collecting extra keyword arguments: **kwargs

A parameter with two stars, usually `**kwargs`, collects all additional **keyword** arguments into a **dictionary**. The keys are the names, and the values are the values:

```python
def describe(**kwargs):
    for key, value in kwargs.items():
        print(key, "=", value)
```

`describe(host="web1", port=22)` prints `host = web1` and `port = 22`.

### Combining everything

When a definition uses several kinds of parameters, the order is fixed: ordinary parameters, then parameters with defaults, then `*args`, then `**kwargs`.

```python
def job(name, retries=3, *args, **kwargs):
    ...
```

A call such as `job("backup", 5, "a", "b", level="high")` gives `name="backup"`, `retries=5`, `args=("a", "b")` and `kwargs={"level": "high"}`.

## How it works in practice

The backup job with defaults and keywords:

```python
def backup(target, days=7, compress=True):
    return f"{target}: keep {days} days, compress={compress}"

print(backup("/data"))
print(backup("/data", 30))
print(backup("/data", compress=False))
print(backup(days=14, target="/logs"))
```

The output is:

```
/data: keep 7 days, compress=True
/data: keep 30 days, compress=True
/data: keep 7 days, compress=False
/logs: keep 14 days, compress=True
```

The second call overrides `days` by position. The third skips `days` and sets `compress` by name, which keeps the default for `days`. The fourth gives both arguments by keyword in a different order.

A logging helper that accepts any number of values:

```python
def log(level, *messages):
    for message in messages:
        print(level + ":", message)

log("INFO", "started", "ready")
log("WARN")
```

The first call prints `INFO: started` and `INFO: ready`. The second call has no extra arguments, so `messages` is `()`, and the loop prints nothing.

Named options:

```python
def options(**kwargs):
    print(kwargs)
    return len(kwargs)

count = options(color="red", size=3)
print(count)
```

The first print shows `{'color': 'red', 'size': 3}`, and the second shows `2`.

Mixing all kinds and checking the types:

```python
def show(a, b=2, *args, **kwargs):
    print(a, b, args, kwargs)

show(1)
show(1, 9, 8, 7, x=5)
```

The output is:

```
1 2 () {}
1 9 (8, 7) {'x': 5}
```

An invalid call:

```python
def need_two(a, b):
    return a + b

need_two(1)
```

raises `TypeError`, because the argument for `b` is missing.

### Parameter kinds at a glance

| Form | Collects | Type inside the function |
|---|---|---|
| `a` | One required argument | Any |
| `b=2` | One optional argument | Any |
| `*args` | Extra positional arguments | `tuple` |
| `**kwargs` | Extra keyword arguments | `dict` |

## Common pitfalls

- **Mixing up parameter and argument.** Parameters are in the `def` line, and arguments are in the call.
- **Putting a parameter without a default after one with a default.** It is a `SyntaxError`.
- **Using a mutable default value.** `def add(item, bucket=[]):` shares one list between calls. Use `None` and create the list inside.
- **Writing a positional argument after a keyword argument.** It is a `SyntaxError`.
- **Forgetting that `*args` is a tuple and `**kwargs` is a dictionary.** You cannot append to `args`, and you read `kwargs` by key.
- **Giving a value twice.** `f(1, a=2)` when `a` is the first parameter raises `TypeError`.

## Exam focus

- Distinguish parameters from arguments, and positional from keyword arguments.
- Define functions with default values and call them with the defaults or with overrides.
- Use `sep` and `end` with `print()`.
- Recognize which calls are invalid because of missing, duplicated or misordered arguments.
- Use `*args` and `**kwargs`, state what type they have, and write a valid combined parameter list.

## Summary

- Parameters are names in the definition, and arguments are values in the call.
- Positional arguments match by order, and keyword arguments match by name. Positional ones come first.
- Default values make parameters optional and must follow the required parameters.
- `*args` gathers extra positional arguments in a tuple, and `**kwargs` gathers extra keyword arguments in a dictionary.
- The order in a definition is ordinary parameters, defaults, `*args`, `**kwargs`.
- A call with missing, extra or duplicated arguments raises `TypeError`.
