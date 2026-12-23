---
id: pcap-l-1.2.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-1.2.1]
lang: en
title: "Creating and using user-defined modules"
summary: "Writing your own module file, controlling what it exports with underscores and __all__, and guarding script code with the __name__ check."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Executing modules as scripts"]
  - url: https://docs.python.org/3/library/__main__.html
    title: "__main__ (Python Library Reference)"
    checked: 2026-12-23
    expect: ["__main__"]
  - url: https://docs.python.org/3/tutorial/modules.html#more-on-modules
    title: "More on Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["__all__"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## One file for the team's capacity helpers

A small operations team keeps a set of helper functions for converting disk sizes. Each engineer copies the same code into every script, and a bug fix only reaches half of the scripts. The team lead asks for one shared file, `sizes.py`, that every script imports. The lead also wants the file to be safe to import: a test block at the bottom must not run each time a script loads the helper. This lesson shows how to build that kind of user-defined module, decide what it exports, and let the same file work both as a library and as a command-line tool.

## Module exports and the script entry point

### A source file can provide a module

A Python file placed on the import search path can provide a source module. The file name, without the extension, is the module name. A file called `sizes.py` is imported as `sizes`. A module can define functions, classes, constants and variables. It can also contain statements that run when the module is loaded, such as `print` calls or assignments that read the environment.

The module is run once, at its first import, from top to bottom. Names defined by `def`, `class` and assignment statements are bound in the module's own namespace. Code in the module does not run again when another file imports it again, because the module object is cached in `sys.modules`.

### Deciding what the module exports

Python has no `private` keyword. It uses two conventions.

- **Leading underscore.** A name such as `_parse_unit` is a private helper by convention. A star import, `from sizes import *`, does not bind names that start with an underscore. A caller can still write `sizes._parse_unit`, but the author marks it as internal.
- **The `__all__` list.** A module can define `__all__`, a list of strings with the public names. A star import binds exactly the names in that list, even when other names do not start with an underscore.

The two conventions work together. Use `__all__` to publish the public interface, and underscores to mark everything else. A reader of the module can then see the public interface at a glance, without reading every function body. Star imports still make a script harder to read, because a reader cannot tell where a name came from. Import the module by name when the code uses many of its names.

### The module as a script

Each module has a `__name__` attribute. When Python imports the file, `__name__` is the module name, for example `"sizes"`. When you run the file directly, for example with `python sizes.py`, Python sets `__name__` to `"__main__"`. The usual pattern is:

```python
if __name__ == "__main__":
    # code that runs only when the file is run as a script
```

The block runs for direct execution and does not run when another file imports the module. This lets one file act as a library and as a tool.

### Writing a module that is safe to import

Keep module-level code small. Put function definitions and constants at the top level. Move anything that reads files, asks for input or prints output into functions, or into the `__main__` block. An import should have no visible effect, so that tests and other scripts can load the module without side effects.

## Share the conversion table without startup output

The team creates a module called `sizes.py`. It exports two public functions and keeps a parsing helper private.

```python
# sizes.py
__all__ = ["to_bytes", "human"]

UNITS = {"K": 1024, "M": 1024 ** 2, "G": 1024 ** 3}

def _parse_unit(text):
    # the last character is the unit letter, if present
    if text[-1:].upper() in UNITS:
        return UNITS[text[-1:].upper()], text[:-1]
    return 1, text

def to_bytes(text):
    factor, number = _parse_unit(text)
    return int(number) * factor

def human(size):
    for unit in ["B", "K", "M", "G"]:
        if size < 1024 or unit == "G":
            return f"{size}{unit}"
        size = size // 1024

if __name__ == "__main__":
    print(to_bytes("2M"))    # 2097152
    print(human(4096))       # 4K
```

Some points about this file:

- `UNITS` is a public constant. It is not listed in `__all__`, so a star import does not bind it.
- `_parse_unit` starts with an underscore and is not exported.
- The `__main__` block runs only when the file is executed directly.

Here is a script that uses the module in three ways.

```python
# report.py
import sizes
from sizes import to_bytes
from sizes import *

print(sizes.to_bytes("1K"))   # 1024
print(to_bytes("3K"))         # 3072
print(human(2048))            # 2K
```

Notice the effects of each line:

1. `import sizes` loads the module and binds the name `sizes`. The module code runs once, and the `__main__` block does not run because `__name__` is `"sizes"`.
2. `from sizes import to_bytes` binds only `to_bytes`.
3. `from sizes import *` binds the names in `__all__`, which are `to_bytes` and `human`. The name `UNITS` is not bound, and `_parse_unit` is not bound.

The module can also be run as a tool. Running `python sizes.py` prints `2097152` and `4K`, which are the results of the code in the `__main__` block.

Next, the module's own tests can use the same file without changes. A test file imports `sizes` and checks `to_bytes("10K") == 10240`. The import does not print anything, because the module-level code only defines values.

## Test the import and script contracts separately

The [Python `__main__` documentation](https://docs.python.org/3/library/__main__.html#idiomatic-usage) uses a small main function and a guard to keep script behavior separate from reusable definitions. Adapt the pattern to a report that counts checked units. Save the two blocks as separate files in the same scratch directory.

```python
# check_count.py
__all__ = ["count_checked"]

def count_checked(statuses):
    return sum(value == "checked" for value in statuses)

def main():
    print(count_checked(["checked", "open", "checked"]))

if __name__ == "__main__":
    main()
```

```python
# import_check.py
from check_count import *

assert count_checked(["open", "checked"]) == 1
assert "main" not in globals()
print("import OK")
```

Run `python3 check_count.py` and confirm it prints 2. Run `python3 import_check.py` in another process and confirm the only output is `import OK`. The latter test uses a star import intentionally to demonstrate `__all__`. The function `main` is still available through an explicit module attribute reference. It stays out of the test script's namespace because the export list includes only `count_checked`. If a teammate moves the function call out of the guard, the import test would acquire an unexpected output line even though the returned counts still agree.

For a real application, import a named helper and reserve the separate script invocation for verifying its command-line output. A test that checks only the helper's return value cannot establish that importing the module is quiet.

## Keep imports predictable for callers

- **Forgetting that the module runs on import.** A `print` call at the top level appears every time the module is first imported. Move output into functions or into the `__main__` block.
- **Expecting `__all__` to hide a name from direct access.** `__all__` controls only star imports. The name `sizes.UNITS` is still available to anyone who writes it.
- **Using the wrong name in `__all__`.** A name listed in `__all__` must exist in the module. Listing a missing name causes an `AttributeError` during a star import.
- **Placing `__main__` code without the check.** Without the `if __name__ == "__main__":` guard, the command-line code runs on every import.
- **Naming a module after a standard library module.** Name your file `sizes.py`, not `math.py` or `random.py`, so that it does not hide the standard module.

## Trace exports and execution for the exam

- Create a module file and import it with `import`, `from` and star forms.
- Predict which names a star import binds when the module defines `__all__` and when it does not.
- Explain how an underscore prefix marks a name as private by convention.
- Use the `__name__` check to separate library code from script code.
- Identify module-level statements that run during import.

## Check the import and direct-run contracts

- A module is any `.py` file. Its module-level code runs once, at the first import.
- A name that begins with an underscore is private by convention and is skipped by star imports.
- `__all__` lists the names that a star import binds.
- `__name__` is `"__main__"` when the file is used as the top-level program, and the import name when it is imported.
- Keep module-level code to definitions, so that imports have no visible side effects.
