---
id: pcep-l-4.1.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-4.1.1, pcep-4.1.2]
lang: en
title: "Defining functions and returning values"
summary: "Why functions exist, def and call syntax, function names and bodies, the order of definitions and calls, return versus print, returning several values, and the implicit None."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Defining Functions"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["def", "Function definitions"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["return"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Ticket: Duplicated Disk Conversions and an Unexpected `None`
A 300-line storage script copies the same gigabyte-to-megabyte arithmetic into four places, and one copy uses `1000` instead of `1024`. During refactoring into a single reusable function, a junior engineer writes `print(gb * 1024)` instead of `return gb * 1024`, causing the caller's addition `gb_to_mb(1) + gb_to_mb(3)` to crash with `TypeError: unsupported operand type(s) for +: 'NoneType' and 'NoneType'`. Understanding `def`, call timing, and `return` vs `print` prevents this entire class of bugs.
:::

## Why functions matter: decomposition, reuse, and maintainability

A **user-defined function** packages a cohesive task under a single name using `def`:

1. **Decomposition**: breaks a complex script into small, readable building blocks.
2. **Reuse**: write and verify the formula once, then call it from anywhere instead of copy-pasting.
3. **Maintainability**: a bug fix or unit test happens in one isolated place.

```python
def gb_to_mb(gb):
    return gb * 1024
```

Function names follow the exact same identifier rules as variables (letters, digits, underscores; cannot start with a digit; cannot be a Python keyword) and use lowercase `snake_case` by PEP 8 convention. A function body cannot be empty; place `pass` as a stub when sketching an interface.

## Definition order vs execution timing

Python executes top-level statements **from top to bottom**:

- Running a `def` statement **creates the function object and binds its name**, but does **not** execute the body.
- Writing `greet` without parentheses only references the function object; writing **`greet()`** actually invokes it.
- The `def` statement must execute **before** the first runtime call, or Python raises **`NameError`**. However, function `first()` may call `second()` even if `def second():` appears lower in the file, **provided** both `def` statements have already executed before `first()` is called at runtime:

```python
def first():
    second()          # Legal! Looked up when first() is CALLED, not when defined
    print("first")

def second():
    print("second")

first()               # Prints: second, then first
```

## `return` vs `print()` and the implicit `None`

| Aspect | `print(x)` | `return x` |
|---|---|---|
| Primary role | Displays text to stdout for a human | Hands value `x` back to the caller expression |
| Stops function execution? | No, execution continues to next line | **Yes**, immediately exits the call (any lines after it are unreachable) |
| Value received by caller | `None` (if no `return` runs) | `x` (can be assigned, added, tested, or passed onward) |
| Multi-value syntax | Prints values space-separated | `return a, b` packs and returns a **`tuple`** `(a, b)` |

### Every return form at a glance

| Statement inside `def` | Exact value caller receives |
|---|---|
| `return 42` | `42` (`int`) |
| `return low, high` | `(low, high)` (`tuple`, ready for `a, b = fn()`) |
| `return` (bare) | `None` (exits early) |
| No `return` reached (falls off end) | `None` (implicit) |
| `return x > 0` | `True` or `False` (`bool`) |

## Interactive Python 3 workbench: fix `print()` vs `return` in `convert_disk.py`

Run `convert_disk.py` below first to observe the `TypeError` caused by `print()` returning `None`. Then replace `print(gb * 1024)` with `return gb * 1024` so the caller computes `gb_to_mb(1) + gb_to_mb(3)` and prints `4096`:

```oca-lab
{
  "id": "pcep-l-4-1-1-return-code",
  "type": "code",
  "lang": "python",
  "file": "convert_disk.py",
  "title": "Return Values Instead of Printing Inside a Function",
  "prompt": "Fix gb_to_mb(gb) in convert_disk.py so it returns gb * 1024 instead of printing it, allowing total = gb_to_mb(1) + gb_to_mb(3) to print 4096.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "def gb_to_mb(gb):\n    print(gb * 1024)\n\ntotal = gb_to_mb(1) + gb_to_mb(3)\nprint(total)",
  "hint": "Replace print(gb * 1024) inside gb_to_mb with: return gb * 1024",
  "diagnostics": [
    { "match": "print\\(gb\\s*\\*\\s*1024\\)", "why": "print() writes to stdout and leaves gb_to_mb returning None, so None + None raises TypeError. Use return gb * 1024." }
  ],
  "tests": [
    {
      "name": "Returns gb * 1024 and prints 4096",
      "mustMatch": "return\\s+gb\\s*\\*\\s*1024",
      "expectOutput": "4096",
      "okMsg": "gb_to_mb now returns an integer that callers can combine cleanly: 1024 + 3072 = 4096.",
      "failMsg": "Return gb * 1024 from gb_to_mb so stdout prints exactly 4096."
    }
  ]
}
```

## Early return, multi-value tuple returns, and execution traces

```python
def min_max(values):
    if len(values) == 0:
        return None, None       # early exit: next return never runs
    return min(values), max(values)

low, high = min_max([7, 3, 9])
print(low, high)                # 3 9
print(min_max([]))              # (None, None)

# Tracing top-down execution order
print("A")
def show():
    print("B")
print("C")
show()
print("D")                      # Output order: A, C, B, D
```

Notice how `def show():` runs between `"A"` and `"C"` without printing `"B"`; `"B"` only executes when `show()` is invoked after `"C"`.

:::predict Predict before running: what does this snippet print?
```python
def check(n):
    if n > 0:
        return "pos"
        print("unreachable")

res = check(-2)
print(check(5), res)
```
It prints **`pos None`**. For `check(5)`, `return "pos"` exits immediately, so `print("unreachable")` never executes. For `check(-2)`, the `if` condition is `False` and the function reaches the end without hitting a `return`, implicitly returning `None`.
:::

:::warning Common function definition and return traps on PCEP-30-03
- **Calling `fn` without `()`**: evaluates to the function object itself and never runs the body.
- **Calling a function before its `def` has executed**: raises `NameError`.
- **Printing instead of returning**: caller receives `None`, causing `TypeError` when used in arithmetic (`None + 1`).
- **Placing statements after an unconditional `return`**: code after `return` is dead code and never runs.
- **Mismatched unpacking on multi-value return**: `a, b = fn()` raises `ValueError` if `fn()` returns a 3-tuple.
:::

:::exam-lens PCEP objectives 4.1.1 & 4.1.2 function checklist
- Explain decomposition, reuse, and maintainability, and define valid functions with `def` and indented bodies.
- Trace exact execution order between top-level code, `def` statements, and nested function calls.
- Contrast `return` (terminates call, yields value or tuple, defaults to `None`) with `print()` (writes to stdout, does not pass data back).
:::
