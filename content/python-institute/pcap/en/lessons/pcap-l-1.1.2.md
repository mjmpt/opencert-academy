---
id: pcap-l-1.1.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-1.1.2]
lang: en
title: "Inspecting module contents and resolving module search paths"
summary: "Using dir(), __name__, __file__ and importlib to see what a module defines, and sys.path to see where Python looks for it."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["sys.path"]
  - url: https://docs.python.org/3/library/sys.html
    title: "sys (Python Standard Library)"
    checked: 2026-12-23
    expect: ["sys.path"]
  - url: https://docs.python.org/3/library/importlib.html
    title: "importlib (Python Standard Library)"
    checked: 2026-12-23
    expect: ["find_spec"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A batch job loads the wrong module

A support engineer reports that a batch job imports the wrong `json` module on a build server. The job prints output that does not match the local laptop. The team lead asks for the evidence before anyone changes the server. The engineer must show three things: which names the module defines, which file Python loaded, and which folders Python searched on the way. This lesson covers the tools that answer those questions, all of them from the standard library and none of them requiring changes to the code.

## Inspect module names, identity, and search locations

### Listing what a module defines

The built-in function `dir()` returns a sorted list of names. Called with a module object, it lists the names the module defines, including metadata attributes provided for many modules. Those helpers begin and end with two underscores, for example `__name__`, `__file__` and `__doc__`. When you want only the names the author wrote, filter out the names that start with an underscore.

Called with no argument, `dir()` lists the names in the current scope. This is useful when you want to check which names your script has bound, for example after a star import.

### Identifying the module

Three attributes describe a module:

- `__name__` holds the module's name in the import system. For a module imported as `inventory`, the value is the string `"inventory"`. When a file is run directly as a script, its `__name__` is `"__main__"`.
- `__file__` holds the path of the file Python loaded. Built-in modules, such as `sys`, have no `__file__` attribute because they are compiled into the interpreter.
- `__doc__` holds the module docstring, or `None` when the module has no docstring.

### The module search path

When you import a name that is not already in `sys.modules`, the interpreter looks for it in an ordered list of locations. The list is stored in `sys.path`. The tutorial describes the order. The interpreter first checks for a built-in module with that name. If none exists, it searches the directories in `sys.path` in order. The first match wins.

In a normal script invocation, the first entry of `sys.path` is the directory that holds the script being run. When you run code interactively, the first entry is an empty string, which means the current directory. After that come the entries from the `PYTHONPATH` environment variable, then the installation default, which includes the `site-packages` folder for third-party packages.

Because the search stops at the first match, a file in the script's own folder can hide a module with the same name in the standard library. A file called `random.py` next to your script will be imported instead of the standard `random` module. This is one of the most common causes of "works on my machine" problems.

### Finding a module without importing it

The `importlib.util.find_spec()` function returns a module specification for a name without running the module. The specification has an `origin` attribute describing its origin where supplied, for example a file path or a built-in marker. If the name is not found at all, `find_spec()` returns `None` and does not raise an error. This makes it safe for checks such as "is the package installed?".

### Comparison of the tools

| Question | Tool | Example result |
|---|---|---|
| Which names does the module define? | `dir(module)` | `['PREFIX', 'label', ...]` |
| Which name did this module get? | `module.__name__` | `'inventory'` |
| Which file was loaded? | `module.__file__` | a path ending in `inventory.py` |
| Where does Python search? | `sys.path` | a list of directories |
| Where would a name be found? | `importlib.util.find_spec(name).origin` | a path, or `None` |

## Identify the file Python resolved

The first example uses the helper module from the previous lesson. It lists the public names in the module.

```python
# inspect_inventory.py
import inventory

public = [name for name in dir(inventory) if not name.startswith("_")]
print(public)                  # ['PREFIX', 'label']
print(inventory.__name__)      # inventory
print(inventory.label.__name__)  # label
```

The list comprehension skips every name that starts with an underscore, so the output shows only the author's names. The sorted order is alphabetical by code point, which places `PREFIX` before `label`.

The second example shows where the module was loaded from, and where the search begins.

```python
# locate_inventory.py
import sys
import importlib.util
import inventory

print(inventory.__file__)     # the full path to inventory.py
print(sys.path[0])            # the folder that holds the script
spec = importlib.util.find_spec("inventory")
print(spec.origin == inventory.__file__)   # True
```

The two values agree in this example. For a module already in the import cache, `find_spec()` returns the loaded module's `__spec__`, rather than searching again. A fresh process is needed to test a different search path.

The third example checks whether a package can be found. It never imports the package, so it is safe to run on a machine where the package is missing.

```python
# check_packages.py
import importlib.util

for name in ["json", "inventory", "not_a_real_package"]:
    spec = importlib.util.find_spec(name)
    if spec is None:
        print(name, "not found")
    else:
        print(name, "found")
```

The output is `json found`, `inventory found` when the file is in the same folder, and `not_a_real_package not found`. The standard `json` module is found because it is part of the standard library.

The last example demonstrates shadowing. Suppose the script folder holds a file called `json.py` with this content:

```python
# json.py (a shadowing file by mistake)
def dumps(value):
    return "shadowed"
```

Running `import json` from the same folder now loads the local file, because `sys.path[0]` comes before the standard library. You can confirm this with `print(json.__file__)`, which shows the local path. The fix is to rename the local file.

## Collect discovery and load evidence in a clean process

The [importlib utility reference](https://docs.python.org/3/library/importlib.html#importlib.util.find_spec) documents that a spec can locate a top-level module before it is imported. It also distinguishes a dotted lookup, which imports the parent package. This incident check applies the documented behavior to `fractions`, using CPython in a fresh process.

```python
import importlib.util
import sys

assert "fractions" not in sys.modules
candidate = importlib.util.find_spec("fractions")
assert candidate is not None
assert "fractions" not in sys.modules

import fractions

assert fractions.__spec__ is not None
assert candidate.origin == fractions.__spec__.origin
print(fractions.Fraction(6, 8))
```

The script prints `3/4`. Its fresh-process assertions distinguish discovery from import. In a long-running job that already loaded a module, `find_spec()` uses the cached module's `__spec__`. Moving files or changing the search paths afterward will not establish what a fresh process would choose. Capture both the loaded module's metadata and the environment when diagnosing a discrepancy. Use the [search path initialization reference](https://docs.python.org/3/library/sys_path_init.html) to check which invocation determines the first path entry. For a dotted example, the parent can execute initialization before discovery locates the child. Avoid using a dotted probe as proof that no Python package code ran.

## Avoid misleading search-path evidence

- **Expecting `dir()` to show only your names.** Module helpers such as `__name__` and `__file__` also appear. Filter them out when you need the author's names only.
- **Reading `__file__` for a built-in module.** Built-in modules such as `sys` have no file path, so the attribute is missing.
- **Assuming `sys.path` is fixed.** You can change it at run time, and a change affects later imports only. Modules already in `sys.modules` are not searched again.
- **Naming a local file after a standard module.** The local file shadows the standard library module. Check `__file__` when a standard module behaves strangely.
- **Treating `find_spec()` as a full import.** It finds the module but does not run it. Code that depends on side effects needs a real import.

## Trace discovery for the exam

- Read `dir()` output and identify which names are defined by the module and which are added by the system.
- Use `__name__` and `__file__` to decide which module was loaded and from where.
- Explain the order in which the interpreter searches for a module, starting with `sys.path[0]`.
- Predict when a local file hides a standard library module.
- Recognize that `find_spec()` returns `None` for a missing module instead of raising an error.

## Check loaded metadata before changing imports

- `dir(module)` lists the names a module defines, including system names that begin with underscores.
- `__name__` gives the module name, and `__file__` gives the path of the loaded file.
- `sys.path` is the ordered list of search locations. The first match wins.
- `sys.path[0]` is the script folder, so a local file can shadow a standard module.
- `importlib.util.find_spec()` can locate a top-level module before import, and returns `None` when it cannot find that top-level name.
