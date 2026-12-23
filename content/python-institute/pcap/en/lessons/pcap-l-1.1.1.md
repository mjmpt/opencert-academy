---
id: pcap-l-1.1.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-1.1.1]
lang: en
title: "Import statements and namespace rules"
summary: "The forms of the import statement, which names each form binds in your namespace, and why a name you did not import raises NameError."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["from fibo import"]
  - url: https://docs.python.org/3/reference/simple_stmts.html#the-import-statement
    title: "The import statement (Python Language Reference)"
    checked: 2026-12-23
    expect: ["import"]
  - url: https://docs.python.org/3/reference/import.html
    title: "The import system (Python Language Reference)"
    checked: 2026-12-23
    expect: ["sys.modules"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A lost name after the inventory refactor

A team maintains a small reporting script. Yesterday a colleague split the helper code into a file called `inventory.py`, and the report script was updated to use it. Today the nightly run fails with `NameError: name 'PREFIX' is not defined`. The change ticket says the script "worked before the refactor." The fix is not in the helper file. The fix is in how the report script imports the names it uses. This lesson explains which import form binds which name, and why a name can exist in a module and still be missing in your script.

## Names bound by each import form

### The import statement binds names in your namespace

A **namespace** maps names to objects. A scope tells Python which namespaces to search from a point in the program. When you write `import inventory`, Python loads the module (if it is not loaded yet) and binds one name in the current namespace: `inventory`. That name refers to the module object. The names defined inside the module, such as `label` or `PREFIX`, are not added to your namespace. You reach them through the module name, with a dot, for example `inventory.label`.

The main forms of the statement are:

- `import inventory` binds the name `inventory`.
- `import inventory as inv` binds the name `inv` to the same module object. The name `inventory` is not bound.
- `from inventory import label` binds the name `label` to the function object found in the module. The name `inventory` is not bound.
- `from inventory import label as lbl` binds `lbl` instead of `label`.
- `from inventory import label, PREFIX` binds several names in one statement.
- `from inventory import *` binds every public name of the module. If the module defines a list called `__all__`, the names in that list are used. If it does not, names that begin with an underscore are skipped and all other names are bound.

The reference documentation describes the import process in the import system chapter. The key point for this objective is that the import statement does not copy the whole module into your code. It only binds the names listed or implied by the statement.

### A module runs once per process

When a module is imported for the first time, Python runs its code from top to bottom. The finished module object is stored in `sys.modules`, a dictionary that maps module names to module objects. Ordinary subsequent imports under the same name reuse that object while it remains cached. This is why module-level code such as `print` calls appears only once, even when several files import the module.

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

## Use the inventory helper from the report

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

Now look at what is not bound. The following script raises an error, because this separate script binds `inventory` and never binds `PREFIX` in its global namespace.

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

## Compare two import forms using a standard library module

The [Python tutorial's module example](https://docs.python.org/3/tutorial/modules.html#more-on-modules) compares importing the module object with importing one function directly. Use the same pattern with `math` in a stocking report. The chosen alias and equipment count are course data.

```python
import math as quantities
from math import ceil as round_up

assert round_up is quantities.ceil
assert "math" not in globals()
assert "ceil" not in globals()
print(round_up(17 / 8))
```

Save the example as a standalone file before checking its namespace. The first statement binds `quantities` to the module object. The second binds `round_up` to its `ceil` function. It refers to the same function object accessible through the first alias. Neither original spelling is bound by these two statements alone. Running the code in a fresh process prints 3. In an existing interactive console the names `math` or `ceil` could already exist, so the two assertions assume a fresh namespace.

Use these checks when a team changes a module to an alias. An imported module still has the same Python module name and remains in the import cache. The alias only changes the name used by the current script. If two reviewers choose different aliases in separate scripts, both can use the same module without establishing a shared local alias. That distinction explains why the report ticket raised `NameError` even though the helper imported successfully.

## How imports hide or replace a local name

- **Assuming a plain import brings in the names.** `import inventory` binds one name only. Use `inventory.PREFIX` or add a `from` import.
- **Using a star import in production code.** It fills the namespace with names you did not ask for, and two modules that export the same name silently overwrite each other.
- **Confusing `import x as y` with `from x import y`.** The first binds the module under a new name. The second binds an attribute of the module.
- **Expecting a module to run again.** The code runs at the first import only. Changing a file in a running process has no effect until the process restarts or the module is reloaded.
- **Forgetting that an alias replaces the name.** After `import inventory as inv`, the name `inventory` does not exist unless you bound it somewhere else.

## Trace a module binding for the exam

- Predict the result of an import statement by stating which names it binds in the current namespace.
- Recognize the difference between a name bound to a module and a name bound to an object taken from the module.
- Explain why `NameError` appears for a name that exists inside a module but was never imported.
- Identify when a star import binds names, and which names it skips.
- Explain that a module body runs once and is cached in `sys.modules`.

## Review the namespace after each import

- An import statement binds names in the current namespace. It does not copy the module.
- `import m` binds `m`. `import m as x` binds `x`. `from m import n` binds `n`.
- `from m import *` binds public names, or the names listed in `__all__` when the module defines it.
- A module runs once per process. Later imports reuse the object stored in `sys.modules`.
- A name that was not bound is not visible, and using it raises `NameError`.
