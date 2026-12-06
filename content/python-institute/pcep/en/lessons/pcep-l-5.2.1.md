---
id: pcep-l-5.2.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-5.2.1]
lang: en
title: "Importing and using modules"
summary: "What a module is, why reuse beats copying, import, import as and from import, using names from a module with dot notation, the standard library, and common import errors."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Modules", "import", "from"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["module"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["import"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A developer needs the square root of a number, a random pick from a list and the current date. Her first idea is to write the algorithms herself. A reviewer stops her: Python ships with a large standard library, and each piece of it sits in a module that you load with one line. In the same week another developer creates a file called `random.py` for his own helper code, and every script in the folder that imports the standard `random` module starts to fail. Both stories are about what a module is and how an import finds it.

## What you need to know

### What a module is

A **module** is a file that contains Python code: functions, variables and more. The module name is the file name without `.py`. A module lets you **reuse** code written by someone else, or by you in another file, without copying it. This brings the same benefits as functions at a larger scale: less duplicated code, fewer mistakes, easier updates. Python's **standard library** is the collection of modules installed with Python, for example `math`, `random`, `csv`, `datetime` and `os`. Third-party modules are installed separately.

### The import statement

`import` loads a module and makes its name available. The module's contents are reached with **dot notation**: `module.name`.

```python
import math
print(math.sqrt(25))
```

The line prints `5.0`. Without the prefix, `sqrt(25)` raises `NameError`, because only the name `math` was added to your namespace.

### Other import forms

| Form | Effect | Use |
|---|---|---|
| `import math` | Adds `math` | Call `math.sqrt(x)` |
| `import math as m` | Adds the short alias `m` | Call `m.sqrt(x)` |
| `from math import sqrt` | Adds only `sqrt` | Call `sqrt(x)` directly |
| `from math import sqrt, pi` | Adds several names | Call `sqrt(x)`, use `pi` |
| `from math import *` | Adds every public name | Avoid it |

The star form can overwrite your own names without warning and makes it hard to tell where a name comes from. The plain `import` form keeps the origin visible, which helps readers.

### Where imports go

By convention, imports are written at the **top** of the file, one per line, before the code that uses them. A module is **loaded only once**, even if several files import it. Importing does not make the contents visible in other places. Each file needs its own `import` lines.

### Exploring a module

`dir(module)` lists the names the module defines. `help(module.function)` shows its documentation in the console. The official library reference describes every standard module with all its functions. You can also print `module.__name__`, which is the module name.

### Import errors

A name that does not exist raises an error at import time.

- `import nosuchmod` raises **`ModuleNotFoundError`** with the message `No module named 'nosuchmod'`. Causes are a typo, a module that is not installed, or a wrong file location.
- `from math import sqroot` raises **`ImportError`**, because the module exists but has no such name.

Python looks for the module in the folder of the running script first and then in the library folders. A file in your folder with the same name as a standard module, such as `random.py` or `math.py`, is found **first** and hides the real one. Name your own files differently.

### Your own modules

Any `.py` file is a module. If `tools.py` defines `def size_mb(x): ...`, another file in the same folder can write `import tools` and call `tools.size_mb(5)`.

## How it works in practice

The three imports from the scenario in one script:

```python
import math
import random
from datetime import date

print(math.sqrt(144))
print(random.choice(["a", "b", "c"]) in ["a", "b", "c"])
print(type(date.today()).__name__)
```

The first line prints `12.0`. The second prints `True`, because the pick always comes from the list. The third prints `date`. Each name is used through the module (`math.sqrt`) or imported directly (`date`).

Alias and selective import:

```python
import math as m
from math import sqrt as root, pi

print(m.sqrt(9), root(9))
print(round(pi, 2))
```

The first line prints `3.0 3.0`. The second prints `3.14`. Both forms call the same function. The alias is only a shorter label.

A missing module, handled:

```python
try:
    import nosuchmod
except ModuleNotFoundError as error:
    print("Missing:", error)
```

The output is `Missing: No module named 'nosuchmod'`. This pattern is used to offer an alternative when an optional library is absent.

Namespace behavior:

```python
import math

pi = 3
print(math.pi)
print(pi)
```

The output is `3.141592653589793` and `3`. The module keeps its own `pi`, and your variable lives in your namespace, so there is no conflict. With `from math import pi` followed by `pi = 3`, your assignment replaces the imported name.

Your own module:

```python
# file: tools.py
def size_mb(gb):
    return gb * 1024
```

```python
# file: main.py
import tools
print(tools.size_mb(2))
```

Running `main.py` prints `2048`. If `tools.py` were in another folder, Python would raise `ModuleNotFoundError`.

### Choosing the import form

| Situation | Choice |
|---|---|
| Several functions from one module | `import math` |
| One or two names used often | `from math import sqrt, pi` |
| Long module name | `import module as short` |
| Wish to see where a name comes from | `import module` |
| Quick experiment only | `from module import *` is still discouraged |

## Common pitfalls

- **Calling a function without the module prefix after `import math`.** Write `math.sqrt(x)`.
- **Using the prefix after `from math import sqrt`.** Then `math.sqrt` raises `NameError`, because `math` was not imported.
- **Naming your own file like a standard module.** A local `random.py` hides the real one.
- **Using `import *`.** It hides where names come from and may overwrite yours.
- **Placing imports in the middle of the code.** The convention is the top of the file.
- **Importing a module that is not installed.** `ModuleNotFoundError` means the name or the installation is wrong.

## Exam focus

- Explain the purpose of modules and why importing existing code beats rewriting it.
- Use `import`, `import as` and `from import`, and call the names correctly for each form.
- Access objects in an imported module with dot notation.
- Recognize `ModuleNotFoundError` and `ImportError` and their causes.
- Explain how a local file can hide a standard module.

## Summary

- A module is a Python file, and the standard library is a set of ready-made modules.
- `import module` makes `module.name` available through dot notation.
- `from module import name` brings the name in directly, and `as` gives an alias.
- A module loads only once, and imports belong at the top of the file.
- A missing module raises `ModuleNotFoundError`, and a missing name raises `ImportError`.
- A file named like a standard module hides it, so choose different names.
