---
id: pcep-l-4.1.3
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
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

:::brief API Design Ticket: Fixing Swapped Backup Parameters and Variadic Loggers
A platform engineer writes `backup(target, days, compress, region, verify)` and callers keep swapping `days` with `target`. Refactoring with keyword arguments and safe defaults eliminates positional mix-ups. In the same sprint, she builds a logging helper accepting any number of messages (`*args`) and a tagging helper accepting arbitrary named flags (`**kwargs`). Mastering Python's parameter-matching rules lets you predict both valid calls and exact `SyntaxError` vs `TypeError` failures.
:::

## Parameters vs arguments, positional vs keyword matching

- A **parameter** is a variable name listed in the **`def`** header (`def power(base, exp):`).
- An **argument** is a concrete value supplied in the **call** (`power(2, 10)`).

Python supports two ways to pass arguments (and mixing both in a single call):
- **Positional arguments** bind left-to-right by position: `power(2, 10)` sets `base=2, exp=10`.
- **Keyword arguments** bind by parameter name regardless of order: `power(exp=10, base=2)` sets `base=2, exp=10`.
- **Mixed calls** are valid only when **all positional arguments come before all keyword arguments**: `power(2, exp=10)` works, whereas `power(base=2, 10)` is a **`SyntaxError`**.

Built-in `print()` uses keyword-only parameters `sep` (default `" "`) and `end` (default `"\n"`): `print("a", "b", sep="-", end=".")` writes `a-b.` with no trailing newline.

## Default parameter values and the mutable-default trap

Adding `=value` in the `def` header makes a parameter optional:

```python
def backup(target, days=7, compress=True):
    return f"{target}: keep {days}d, compress={compress}"

print(backup("/data"))                        # /data: keep 7d, compress=True
print(backup("/data", 30))                    # /data: keep 30d, compress=True
print(backup("/data", compress=False))        # /data: keep 7d, compress=False
print(backup(days=14, target="/logs"))        # /logs: keep 14d, compress=True
```

### Ordering rule in `def`

Parameters **without** defaults (required) must appear **before** parameters **with** defaults. Writing `def connect(port=22, host):` is an immediate **`SyntaxError`**.

### The mutable default argument trap (`[]` or `{}`)

Default expressions are evaluated **exactly once, at `def` time**, not fresh on every call. Never write `def add_item(x, bucket=[]):`: every call without an explicit `bucket` mutates and shares the exact same list object across calls. Use `None` as the sentinel default instead, and create a fresh empty list inside the function body whenever `bucket is None`:

```python
def add_item(x, bucket=None):
    if bucket is None:
        bucket = []
    bucket.append(x)
    return bucket
```

With `bucket=None`, calling `add_item("web1")` followed by `add_item("db1")` returns two independent one-element lists (`['web1']` and `['db1']`), while callers who still want to append into an existing list can pass it explicitly via `add_item("db2", existing_list)`. This pattern also applies to mutable dictionaries (`config=None`) and sets (`seen=None`).

## Exact call error matrix (`SyntaxError` vs `TypeError`)

| Invalid code | Why it fails | Exception raised |
|---|---|---|
| `def f(a=1, b):` | Required parameter after defaulted parameter | **`SyntaxError`** (compile time) |
| `power(base=2, 10)` | Positional argument after keyword argument | **`SyntaxError`** (compile time) |
| `power(2)` | Missing required positional argument `exp` | **`TypeError`** (runtime) |
| `power(2, 3, 4)` | Too many positional arguments | **`TypeError`** (runtime) |
| `power(2, base=3)` | Parameter `base` received multiple values | **`TypeError`** (runtime) |
| `power(2, size=3)` | Unexpected keyword argument `size` | **`TypeError`** (runtime) |

## Variable-length arguments: `*args` and `**kwargs`

| Parameter syntax | Collects | Container type inside function | Empty call value |
|---|---|---|---|
| `a` | One required argument | Any | Raises `TypeError` |
| `b=2` | One optional argument | Any | Default value `2` |
| `*args` | Any extra **positional** arguments | **`tuple`** | `()` |
| `**kwargs` | Any extra **keyword** arguments | **`dict`** | `{}` |

The names `args` and `kwargs` are strong conventions, not keywords; the single `*` and double `**` carry the meaning. Inside the function, `*args` is an immutable `tuple` (supports indexing, `len()`, iteration, but not `.append()`), and `**kwargs` is a standard `dict` mapping string parameter names to argument values.

### Required declaration order when combining all four kinds

When a single function combines every parameter kind, Python enforces one strict order:
**required positional -> defaulted -> `*args` -> `**kwargs`**

```python
def show(a, b=2, *args, **kwargs):
    print(a, b, args, kwargs)

show(1)                       # 1 2 () {}
show(1, 9, 8, 7, env="prod")  # 1 9 (8, 7) {'env': 'prod'}
```

Notice that passing `show(1, 9, 8, 7)` overrides `b` with `9` first, and only the remaining positional values `(8, 7)` spill into `args`. Also remember **call-site unpacking** (the mirror image of `*args`/`**kwargs`): calling `power(*[2, 10])` unpacks a sequence into positional arguments, and `power(**{"base": 2, "exp": 10})` unpacks a dictionary into keyword arguments.

:::predict Predict before running: what does this snippet print?
```python
def collect(x, bucket=[]):
    bucket.append(x)
    return bucket

print(collect(1), collect(2))
```
It prints **`[1, 2] [1, 2]`** (actually first call returns `[1]`, second call appends `2` to the **exact same list**, so by the time `print()` runs both expressions evaluate to the shared mutated list `[1, 2]`). Always default mutable parameters to `None`.
:::

:::warning Common parameter and argument traps on PCEP-30-03
- **Confusing `SyntaxError` with `TypeError`**: bad ordering in `def` (`def f(a=1, b):`) or in a call (`f(a=1, 2)`) is a **`SyntaxError`**; missing, extra, unknown, or duplicate arguments raise **`TypeError`**.
- **Using `bucket=[]` as a default**: shares one mutable list across every call; use `bucket=None`.
- **Treating `*args` as a mutable list**: `*args` is a **`tuple`** (calling `args.append()` raises `AttributeError`).
- **Passing a parameter both positionally and by keyword (`power(2, base=3)`)**: raises `TypeError: got multiple values for argument 'base'`.
- **Mixing up parameter vs argument**: parameter = variable name in `def`; argument = value passed in the call.
:::

:::exam-lens PCEP objectives 4.1.3 & 4.1.4 parameter checklist
- Distinguish parameters from arguments, positional from keyword calls, and `SyntaxError` vs `TypeError` call violations.
- Write default values in valid parameter order, explain the mutable default `[]` pitfall, and use `print(..., sep=..., end=...)`.
- Trace `*args` (`tuple`), `**kwargs` (`dict`), and combined signatures `(a, b=2, *args, **kwargs)` accurately.
:::
