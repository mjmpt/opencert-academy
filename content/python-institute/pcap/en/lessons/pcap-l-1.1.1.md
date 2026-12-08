---
id: pcap-l-1.1.1
exam: pcap
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCAP-31-03; retirement date of 31-03 to confirm)"
objective_ids: [pcap-1.1.1]
lang: en
title: "Import statements and namespace rules"
summary: "The forms of the import statement, which names each form binds in your namespace, and why a name you did not import raises NameError."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-08
    expect: ["from fibo import"]
  - url: https://docs.python.org/3/reference/simple_stmts.html#the-import-statement
    title: "The import statement (Python Language Reference)"
    checked: 2026-12-08
    expect: ["import"]
  - url: https://docs.python.org/3/reference/import.html
    title: "The import system (Python Language Reference)"
    checked: 2026-12-08
    expect: ["sys.modules"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A team maintains a small reporting script. Yesterday a colleague split the helper code into a file called `inventory.py`, and the report script was updated to use it. Today the nightly run fails with `NameError: name 'PREFIX' is not defined`. The change ticket says the script "worked before the refactor." The fix is not in the helper file. The fix is in how the report script imports the names it uses. This lesson explains which import form binds which name, and why a name can exist in a module and still be missing in your script.

## What you need to know

### The import statement binds names in your namespace

A **namespace** is the set of names that are visible at a given point in your code. When you write `import inventory`, Python loads the module (if it is not loaded yet) and binds one name in the current namespace: `inventory`. That name refers to the module object. The names defined inside the module, such as `label` or `PREFIX`, are not added to your namespace. You reach them through the module name, with a dot, for example `inventory.label`.

The main forms of the statement are:

- `import inventory` binds the name `inventory`.
- `import inventory as inv` binds the name `inv` to the same module object. The name `inventory` is not bound.
- `from inventory import label` binds the name `label` to the function object found in the module. The name `inventory` is not bound.
- `from inventory import label as lbl` binds `lbl` instead of `label`.
- `from inventory import label, PREFIX` binds several names in one statement.
- `from inventory import *` binds every public name of the module. If the module defines a list called `__all__`, the names in that list are used. If it does not, names that begin with an underscore are skipped and all other names are bound.

The reference documentation describes the import process in the import system chapter. The key point for this objective is that the import statement does not copy the whole module into your code. It only binds the names listed or implied by the statement.

### A module runs once per process

When a module is imported for the first time, Python runs its code from top to bottom. The finished module object is stored in `sys.modules`, a dictionary that maps module names to module objects. Every later import of the same name finds the object in that dictionary and does not run the code again. This is why module-level code such as `print` calls appears only once, even when several files import the module.

Because of this cache, the two names `inventory` and `again` in the example below point to the same object. The identity is confirmed with the `is` operator.

### Names that are not bound are invisible

A name exists only if some statement has bound it in the current scope. If you use `import inventory` and then write `PREFIX`, Python looks for `PREFIX` in the current scope and the built-in scope, finds nothing, and raises `NameError`. The correct form is `inventory.PREFIX`. The same rule explains why a script can work after `from inventory import *` and fail after `import inventory`: the star import bound extra names, and the plain import did not.

### Dotted module names

A package is imported with dots. The statement `import shop.orders` loads the package `shop`, then its submodule `orders`. It binds only the name `shop` in your namespace. You then reach the submodule as `shop.orders`. The statement `from shop import orders` binds the submodule itself as `orders`. Both forms load the same module. The difference is only which name lands in your namespace.

### Comparison of the forms

| Statement | Name bound in your namespace | How you use it |
|---|---|---|
| `import inventory` | `inventory` | `inventory.label(7)` |
| `import inventory as inv` | `inv` | `inv.label(7)` |
| `from inventory import label` | `label` | `label(7)` |
| `from inventory import PREFIX as P` | `P` | `P` |
| `from inventory import *` | every public name | `label(7)` and `PREFIX` |

## How it works in practice

Start with the helper module. It is a normal file named `inventory.py` in the same folder as the report script.

```python
# inventory.py
PREFIX = "INV"

def label(item_id):
    return f"{PREFIX}-{item_id:05d}"
```

The report script uses three different import forms. Each line states which names it binds.

```python
# report.py
import inventory
from inventory import label
from inventory import PREFIX as P

print(inventory.label(7))   # INV-00007
print(label(8))             # INV-00008
print(P)                    # INV
print(inventory.PREFIX)     # INV
```

Now look at what is not bound. The following script raises an error, because only `P` and `label` and `inventory` exist in the namespace.

```python
# broken_report.py
import inventory

print(inventory.label(9))   # INV-00009
print(PREFIX)               # NameError: name 'PREFIX' is not defined
```

The fix is one of two lines. Either write `inventory.PREFIX`, or add `from inventory import PREFIX`.

To confirm the cache behaviour, the next script imports the same module twice under two names.

```python
# cache_check.py
import sys
import inventory
import inventory as again

print(again is inventory)                        # True
print(sys.modules["inventory"] is inventory)     # True
```

The module code runs at the first import only. Both names refer to one object in `sys.modules`.

Finally, a star import shows the default rule for public names.

```python
# star_check.py
from inventory import *

print(label(10))    # INV-00010
print(PREFIX)       # INV
```

If `inventory.py` later defined a helper called `_checksum`, the star import would not bind it. Names with a leading underscore are treated as private to the module.

## Common pitfalls

- **Assuming a plain import brings in the names.** `import inventory` binds one name only. Use `inventory.PREFIX` or add a `from` import.
- **Using a star import in production code.** It fills the namespace with names you did not ask for, and two modules that export the same name silently overwrite each other.
- **Confusing `import x as y` with `from x import y`.** The first binds the module under a new name. The second binds an attribute of the module.
- **Expecting a module to run again.** The code runs at the first import only. Changing a file in a running process has no effect until the process restarts or the module is reloaded.
- **Forgetting that an alias replaces the name.** After `import inventory as inv`, the name `inventory` does not exist unless you bound it somewhere else.

## Exam focus

- Predict the result of an import statement by stating which names it binds in the current namespace.
- Recognize the difference between a name bound to a module and a name bound to an object taken from the module.
- Explain why `NameError` appears for a name that exists inside a module but was never imported.
- Identify when a star import binds names, and which names it skips.
- Explain that a module body runs once and is cached in `sys.modules`.

## Summary

- An import statement binds names in the current namespace. It does not copy the module.
- `import m` binds `m`. `import m as x` binds `x`. `from m import n` binds `n`.
- `from m import *` binds public names, or the names listed in `__all__` when the module defines it.
- A module runs once per process. Later imports reuse the object stored in `sys.modules`.
- A name that was not bound is not visible, and using it raises `NameError`.
