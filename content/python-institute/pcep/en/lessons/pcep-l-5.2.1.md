---
id: pcep-l-5.2.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-5.2.1]
lang: en
title: "Importing and using modules"
summary: "What a module is, why reuse beats copying, import, import as and from import, using names from a module with dot notation, the standard library, and common import errors."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Modules", "import", "from"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["module"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["import"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Incident: The Local `random.py` File That Broke Every Script
A developer starts implementing her own square-root and date logic until a reviewer points her to Python's standard library (`math`, `random`, `datetime`, `csv`). The same week, a teammate saves a quick scratch script named `random.py` inside the project folder, and suddenly every script in that directory crashes with `AttributeError: module 'random' has no attribute 'choice'`. Understanding how Python structures, searches, and imports modules eliminates reinvented wheels and mysterious shadowing bugs.
:::

## What a module is and why reuse matters

A **module** is simply any `.py` file containing Python functions, classes, and constants; its module name is the filename without `.py`. Organizing logic into modules delivers reuse, clean separation of namespaces, and single-point maintenance across files:
- **Standard library modules** ship with every Python installation (`math`, `random`, `csv`, `datetime`, `os`, `sys`, `json`).
- **Third-party packages** are installed separately (for example via `pip`).
- **User-defined modules** are your own `.py` files (if `tools.py` defines `def size_mb(gb): return gb * 1024`, a sibling script can `import tools` and call `tools.size_mb(2)`).

## The five import forms compared

| Import syntax | Names added to your namespace | How you call `sqrt` | Recommendation |
|---|---|---|---|
| `import math` | `math` only | `math.sqrt(25)` | **Best default**: origin stays explicit, zero name collisions |
| `import math as m` | `m` only (`math` is NOT bound) | `m.sqrt(25)` | Helpful for long module names |
| `from math import sqrt` | `sqrt` only (`math` is NOT bound) | `sqrt(25)` | Good for 1 to 3 heavily used items |
| `from math import sqrt as root, pi` | `root` and `pi` | `root(25)` | Resolves local naming conflicts cleanly |
| `from math import *` | Every public name in `math` | `sqrt(25)` | **Avoid**: silently overwrites local names and hides origins |

### Namespace isolation vs overwriting

```python
import math
pi = 3
print(math.pi, pi)    # 3.141592653589793 3  (separate namespaces, no collision)
```

With `from math import pi` followed by `pi = 3`, your local assignment replaces the imported `pi` inside your file.

## Import mechanics, search order, and module introspection

1. **Top of file & single load**: PEP 8 places imports at the top of each file, one per line. Python caches loaded modules in `sys.modules`, so importing `math` in three files executes the module's code **once** per program run. Still, every file that references `math` needs its own `import math` statement.
2. **Search path (`sys.path`) & local shadowing**: when you run `import random`, Python searches the **directory of the running script first**, before checking standard library directories. Naming your own file `random.py`, `math.py`, or `csv.py` hides the standard library module of the same name and breaks imports for every script in that folder.
3. **Introspection helpers**: **`dir(math)`** returns a sorted list of attribute names defined inside `math`; **`help(math.sqrt)`** displays its documentation; **`math.__name__`** holds the module's name (`'math'`).

## Distinguishing `ModuleNotFoundError` vs `ImportError`

| Failing import | Exception raised | Why |
|---|---|---|
| `import nosuchmod` | **`ModuleNotFoundError`** (subclass of `ImportError`) | Module file/package does not exist on `sys.path` or is misspelled/uninstalled |
| `from math import sqroot` | **`ImportError`** | Module `math` was found, but it defines no attribute named `sqroot` |
| `import math; sqrt(9)` | **`NameError`** | Only `math` was bound; forgot `math.` prefix |
| `from math import sqrt; math.sqrt(9)` | **`NameError`** | Only `sqrt` was bound; `math` itself was never imported |

## Importing standard and custom modules in practice

```python
import math
import random
from datetime import date
from math import sqrt as root

print(math.sqrt(144), root(144))                   # 12.0 12.0
print(random.choice(["a", "b", "c"]) in "abc")     # True
print(type(date.today()).__name__)                 # date

# Graceful fallback for an optional module
try:
    import optional_fast_parser
except ModuleNotFoundError as err:
    print("Fallback active:", err)
```

### Guarding reusable custom modules (`__name__ == "__main__"`)

When Python executes a file directly (`python tools.py`), its built-in `__name__` variable is set to `"__main__"`. When another file executes `import tools`, Python runs top-level code in `tools.py` with `__name__ == "tools"`. Wrapping test prints inside `if __name__ == "__main__":` ensures importing your module does not trigger side-effect output inside callers.

:::predict Predict before running: what happens when this snippet executes?
```python
from math import sqrt as root
print(root(16))
print(math.sqrt(16))
```
Line 2 prints **`4.0`**, and line 3 raises **`NameError: name 'math' is not defined`**. Using `from math import sqrt as root` binds only the alias `root` in your namespace; neither `sqrt` nor `math` is bound.
:::

## Separate a reusable import from a command-line entry point

The [Python tutorial's modules chapter](https://docs.python.org/3/tutorial/modules.html#more-on-modules) defines functions in a module, then imports that module and calls one of its functions by its qualified name. Its [modules-as-scripts example](https://docs.python.org/3/tutorial/modules.html#executing-modules-as-scripts) uses `__name__` to decide whether to run command-line code. The capacity helper below uses the same vendor pattern in two files saved in an empty scratch directory. The function and numeric inputs are course examples.

```python
# capacity_tools.py
def remaining(capacity, used):
    return capacity - used

if __name__ == "__main__":
    print(remaining(100, 25))
```

```python
# report.py
import capacity_tools

assert capacity_tools.remaining(80, 14) == 66
print(capacity_tools.remaining(80, 14))
```

Run `python3 capacity_tools.py` from that directory to see 75. Running `python3 report.py` produces one output line, 66. During the second run, Python executes the module definition and defines its function. The `__name__` comparison inside the imported module is false because the module's name is `capacity_tools`. Its sample 75 does not print while importing. A report that printed both totals could mislead a reader even if only one count is current.

| Action | Name used in the caller | Output in this exercise |
|---|---|---|
| Run `capacity_tools.py` | `__main__` within that run | 75 |
| `import capacity_tools` | `capacity_tools.remaining` | No print from the helper module |
| `from capacity_tools import remaining` | `remaining` | No print from the helper module |

If the import fails, check the file name and the interpreter's module search path before changing the function. If the module loads but the requested function name does not exist, the diagnosis differs from a missing module. A qualified reference can make the origin of a name obvious in a large report. If an imported result is surprising, confirm which file supplied the module. Giving a local file the same name as a standard library module can change what an import resolves to. The [module search path section](https://docs.python.org/3/tutorial/modules.html#the-module-search-path) explains the inputs to that search.

Keep code that prints output under the entry-point guard when other scripts may import your functions. A quick test of both entry points protects the helper's use on its own and the importer's single-line report.

:::warning Common module import traps on PCEP-30-03
- **Using `math.sqrt` after `from math import sqrt`**: raises `NameError` because `math` itself was never imported.
- **Using bare `sqrt` after `import math`**: raises `NameError` because only `math` was bound; use `math.sqrt`.
- **Naming a local script `random.py` or `math.py`**: shadows the standard library module because Python searches the script's directory first.
- **Confusing `ModuleNotFoundError` with `ImportError`**: unknown module name raises `ModuleNotFoundError`; valid module with unknown symbol (`from math import nope`) raises `ImportError`.
- **Using `from module import *` in production code**: pollutes the local namespace and silently overwrites variables.
:::

:::exam-lens PCEP objective 5.2.1 module import checklist
- Explain what a module is, how Python's standard library promotes reuse, and how local `.py` files act as modules.
- Trace exact bound names for `import m`, `import m as a`, `from m import x`, `from m import x as y`, and why `from m import *` is discouraged.
- Diagnose `ModuleNotFoundError`, `ImportError`, `NameError` (wrong prefix), and local filename shadowing (`random.py`).
:::
