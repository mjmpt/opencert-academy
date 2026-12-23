---
id: pcep-l-4.1.5
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-4.1.5]
lang: en
title: "Variable scope: local and global names"
summary: "Local and global scopes, how Python resolves a name, shadowing, the global keyword, the UnboundLocalError trap and why too many globals cause bugs."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/executionmodel.html
    title: "Execution model (Python Language Reference)"
    checked: 2026-12-23
    expect: ["scope", "Naming and binding"]
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "Classes (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Python Scopes and Namespaces", "global"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["global"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Debugging Ticket: The Counter Stuck at Zero and Sudden `UnboundLocalError`
A file-processing script calls `process()` ten times to increment `count`, yet `print(count)` at the end still outputs `0`. In a second function, reading global `limit` worked fine yesterday, yet adding a single line `limit += 1` makes the function crash with `UnboundLocalError` before even reaching the increment. Both bugs stem directly from Python's **LEGB scope and compile-time local binding rules**.
:::

## Scopes, namespaces, and the LEGB resolution order

A **scope** is the textual region of a program where a name is directly accessible; a **namespace** is the runtime dictionary mapping names to objects. Whenever Python evaluates a bare name inside a function, it searches four scopes in strict **LEGB** order and stops at the first hit:

```oca-walkthrough
{
  "id": "pcep-l-4-1-5-legb-flow",
  "mode": "flow",
  "title": "Python LEGB Name Lookup and Compile-Time Local Binding",
  "caption": "How Python resolves bare names across Local, Enclosing, Global, and Built-in scopes, and why assigning anywhere in a function locks a name to Local scope.",
  "trademark": "Original OpenCert Academy instructional diagram based on Python 3 Execution Model documentation. Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    { "id": "local", "label": "1. Local (L)", "sub": "Function params & assigned names" },
    { "id": "encl", "label": "2. Enclosing (E)", "sub": "Outer nested def scopes" },
    { "id": "glob", "label": "3. Global (G)", "sub": "Module top-level names" },
    { "id": "built", "label": "4. Built-in (B)", "sub": "len, print, range, int" },
    { "id": "err", "label": "NameError / UnboundLocal", "sub": "Lookup miss or unassigned local" }
  ],
  "edges": [
    { "from": "local", "to": "encl" },
    { "from": "encl", "to": "glob" },
    { "from": "glob", "to": "built" },
    { "from": "built", "to": "err" }
  ],
  "steps": [
    {
      "active": ["local"],
      "label": "Step 1: Search Local scope first",
      "note": "Python checks the current function frame (parameters and any name assigned anywhere inside this def). A local name shadows any global with the same spelling."
    },
    {
      "active": ["local", "encl"],
      "label": "Step 2: Check Enclosing functions",
      "note": "If the function is nested inside another def, Python walks outward through enclosing function frames before checking module globals."
    },
    {
      "active": ["glob"],
      "label": "Step 3: Fall back to module Global scope",
      "note": "Reading a module-level variable works automatically with no global declaration as long as the function never assigns to that name."
    },
    {
      "active": ["built"],
      "label": "Step 4: Check Built-in names last",
      "note": "Built-ins like len, sum, and print live in the outermost scope, which is why naming a local variable len = 5 shadows the built-in len()."
    },
    {
      "active": ["local", "err"],
      "label": "Step 5: UnboundLocalError vs NameError",
      "note": "If the function contains limit += 1 without global limit, Python marks limit as Local at compile time. Reading limit before binding raises UnboundLocalError; a total miss across LEGB raises NameError."
    }
  ]
}
```

## Shadowing, `global`, and the `UnboundLocalError` trap

### Shadowing without modifying the global

Any assignment (`x = ...`) inside a function creates a **brand-new local variable** that exists only until the function returns, leaving any same-named global completely untouched:

```python
level = "global"

def show():
    level = "local"     # shadows global 'level'; does NOT modify it
    print(level)        # local

show()
print(level)            # global
```

### Why `limit += 1` raises `UnboundLocalError`

Python decides which names are **local** when it **compiles** the function body, before line 1 executes. If a name is assigned **anywhere** in the function body (`limit += 1` is shorthand for `limit = limit + 1`), Python treats `limit` as **local throughout the entire function**. When execution tries to read `limit` on the right-hand side before any local value has been stored, Python raises **`UnboundLocalError`** (a subclass of `NameError`):

```python
limit = 10

def read_only():
    return limit + 1          # OK: only reads global limit -> 11

def broken():
    limit += 1                # UnboundLocalError! Assignment makes 'limit' local
    return limit

def fixed():
    global limit              # Tells Python to bind directly to module global
    limit += 1
    return limit              # 11 (and global limit is now 11)
```

## Parameters, rebinding vs mutating shared objects

Function parameters are ordinary **local variables** initialized with references to the caller's argument objects:

- **Rebinding a parameter** (`value = 0`) changes only the local name; the caller's variable is untouched.
- **Mutating a shared mutable object** (`items.append("new")` on a global or passed-in `list` or `dict`) modifies the object in place **without** needing `global`, because `.append()` calls a method rather than rebinding the variable name:

```python
def reset(value):
    value = 0                 # rebinds local name only

n = 5
reset(n)
print(n)                      # 5

def enqueue(items):
    items.append("new")       # mutates caller's list in place (no 'global' needed)

q = ["a"]
enqueue(q)
print(q)                      # ['a', 'new']
```

### Quick scope behavior reference

| Action inside a function | Result / Exception |
|---|---|
| Read a global name (no assignment in function) | Succeeds via Global scope |
| Assign `x = 1` where global `x` exists | Creates local `x` (shadows global; global unchanged) |
| Read global `x` then assign `x = 2` (or `x += 1`) | **`UnboundLocalError`** |
| Declare `global x` then assign `x += 1` | Updates module-level global `x` |
| Mutate global list `items.append(5)` | Updates global list (**no `global` needed**) |
| Reference a function's local variable outside `def` | **`NameError`** |

### Why clean code avoids mutable globals

Functions that mutate global variables create hidden coupling: calling the same function twice with the same arguments produces different results depending on global history, making unit testing fragile. Prefer passing values in as parameters and returning updated results (`count = process(count)`), reserving module globals for read-only constants (`MAX_RETRIES = 3`).

:::predict Predict before running: what happens when this snippet runs?
```python
x = 10

def f():
    print(x)
    x = 20

f()
```
It raises **`UnboundLocalError`** on `print(x)`. Even though `x = 20` appears **after** `print(x)`, Python compiles the whole function first, sees the assignment to `x`, marks `x` as local for the entire body, and fails when `print(x)` tries to read local `x` before assignment.
:::

## Compare recalculating a count with mutating a shared log

The [Python tutorial's scope example](https://docs.python.org/3/tutorial/classes.html#python-scopes-and-namespaces) demonstrates normal assignment, `nonlocal` assignment, and `global` assignment using different bindings of one name. The [execution model](https://docs.python.org/3/reference/executionmodel.html#resolution-of-names) explains how any binding in a function block can make the name local throughout that block. The following ticket sample uses distinct names and passes current state explicitly, which makes the effect at the caller visible.

```python
def count_reviewed(reviewed):
    reviewed += 1
    return reviewed

def record_note(notes, note):
    notes.append(note)

reviewed = 0
notes = []
assert count_reviewed(reviewed) == 1
assert reviewed == 0
reviewed = count_reviewed(reviewed)
assert reviewed == 1
record_note(notes, "checked")
assert notes == ["checked"]
print(reviewed, len(notes))
```

The first call passes the integer currently bound to `reviewed`. Adding one in the function rebinds its local parameter to a new integer result, and the return gives that value back to the caller. The outer name continues to refer to zero until the caller assigns the return. In the note case, the local parameter refers to the same list object as the caller's name. Appending changes the object's contents without assigning a new object to either name. The script prints `1 1`.

| Statement | Goes through a local binding? | Observable effect outside |
|---|---|---|
| `reviewed += 1` on the integer parameter | Yes | Caller sees a new count only if it uses the return |
| `notes.append(note)` on the list parameter | Uses the local reference | Caller sees the list change |
| `notes = []` inside the function | Creates or rebinds a local reference | Caller still has its original list |

When a count breaks before any assignment, inspect the entire function body for an assignment to that name. A function without a parameter named `reviewed` can still make `reviewed` local by assigning to it later. If it reads that local name before initialization, Python raises `UnboundLocalError` even if a module-level name has the same spelling. This is different from a bad count caused by ignoring a valid return. Verify the exception class and line before changing scope declarations.

An enclosing function can supply another binding when there is no local assignment and the name is free in the inner function. The vendor scope example shows how `nonlocal` explicitly allows the inner function to rebind an existing enclosing function variable. It is not a request to create a global. For the ticket above, passing state and receiving a return lets tests provide their own initial count. Passing a list establishes a separate contract: the caller accepts an in-place mutation. Test both contracts without relying on what a previous test left in the module.

An integration test may inspect whether a change really reached the caller's data rather than only testing local variables inside the function. For example, a different implementation could build a new list with concatenation and bind it locally. That implementation would need to return the new list for the caller to use it. A caller that expects an in-place append would see an unchanged list.

:::warning Common scope and namespace traps on PCEP-30-03
- **Thinking `print(x)` before `x = 20` reads the global `x` first**: any assignment to `x` inside `def` makes `x` local for the **entire** function, raising `UnboundLocalError` on the earlier read.
- **Forgetting `global` when intending to increment a module counter**: `count = 1` creates a short-lived local variable while the global stays `0`.
- **Thinking `global` is needed to call `my_list.append(1)`**: mutation does not rebind the name, so `global` is unnecessary.
- **Shadowing built-ins (`list = [1, 2]`, `sum = 0`, `len = 5`)**: breaks subsequent calls to `list()`, `sum()`, or `len()` in that scope.
- **Reading a local variable after the function returns**: local frames are destroyed on return, raising `NameError`.
:::

:::exam-lens PCEP objective 4.1.5 scope checklist
- Trace name resolution across **L**ocal, **E**nclosing, **G**lobal, and **B**uilt-in (LEGB) scopes accurately.
- Predict shadowing, `UnboundLocalError` (including assignment after a read), `NameError`, and `global` rebinding behavior.
- Contrast local parameter rebinding (`x = 0`) against in-place mutation of shared mutable arguments (`items.append(1)`), and explain why passing arguments and returning results beats mutable globals.
:::
