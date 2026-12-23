---
id: pcap-l-1.2.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-1.2.2]
lang: en
title: "Creating and organizing packages"
summary: "Grouping modules into regular and namespace packages, using __init__.py, importing submodules and writing relative imports inside a package."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/modules.html#packages
    title: "Packages (Python Tutorial)"
    checked: 2026-12-23
    expect: ["__init__.py"]
  - url: https://docs.python.org/3/reference/import.html#packages
    title: "Packages (Python Language Reference, import system)"
    checked: 2026-12-23
    expect: ["regular package"]
  - url: https://docs.python.org/3/reference/import.html#package-relative-imports
    title: "Package relative imports (Python Language Reference)"
    checked: 2026-12-23
    expect: ["relative"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A pipeline cleaner is missing at import time

A data team has grown from one script to forty files. Their shared code now lives in a folder called `pipeline`, with separate files for reading CSV files, cleaning values and writing reports. A new hire imports the cleaning module with `import clean` and gets `ModuleNotFoundError`, because the cleaning file is inside the package. A reviewer also asks why one folder has an `__init__.py` file and another does not. This lesson explains how to group modules into packages, which files make a folder importable, and how modules inside a package refer to each other.

## Package paths, initializers, and relative imports

### A package is a folder of modules

A **package** is a way to group modules under one dotted name. The folder `pipeline` with the files `reader.py`, `clean.py` and `writer.py` is a package named `pipeline`. Its modules are then imported with the dotted names `pipeline.reader`, `pipeline.clean` and `pipeline.writer`. The dot in the name matches the folder structure. Because of this, `import clean` does not work from outside the package. The name is only valid as `pipeline.clean`, or as `clean` after `from pipeline import clean`.

Packages can contain subpackages. A folder inside `pipeline` that holds its own modules becomes a subpackage, for example `pipeline.io`. The dotted name keeps going, one level per folder.

### Regular packages and the `__init__.py` file

A **regular package** is a folder with an `__init__.py` file. When Python imports the package, it runs the `__init__.py` file first. The file can be empty. It can also define names, so that users can write `pipeline.clean_value` instead of `pipeline.clean.clean_value`. The import system reference describes regular packages in its own section, and it calls them the standard kind of package.

### Namespace packages

A folder without `__init__.py` can still be imported as a **namespace package**. When the import search finds namespace package portions and no regular package or module wins the lookup, it can assemble those portions under one package name. Namespace packages are useful when one organization spreads one package over several separate folders or distributions. For a single project, a regular package with `__init__.py` is clearer, because its contents are obvious and it has one location.

### Importing from packages

The import forms are the same as for modules.

- `import pipeline.clean` binds the name `pipeline`. You then call `pipeline.clean.clean_value`.
- `from pipeline import clean` binds the name `clean` to the submodule.
- `from pipeline.clean import clean_value` binds the function directly.

A name from `__init__.py` is available as an attribute of the package. For example, if `__init__.py` contains `from .clean import clean_value`, then `from pipeline import clean_value` works.

### Relative imports

Inside a package, a module can import a sibling with a **relative import**. A leading dot means the current package, and two dots mean the parent package. `from . import clean` imports the sibling `clean` from the current package. `from .clean import clean_value` imports a name from that sibling. `from ..utils import log` goes up one level and then into `utils`.

Relative imports work only inside a package. A script run directly cannot use them, because it has no parent package. Use absolute imports, starting from the top-level package name, for code that is meant to run as a script.

### Comparison of package structures

| Structure | Importable as | Needs `__init__.py` | Typical use |
|---|---|---|---|
| Single module `clean.py` | `clean` | no | one file of helpers |
| Regular package `pipeline/` | `pipeline` | yes | a project with several modules |
| Subpackage `pipeline/io/` | `pipeline.io` | yes | grouping inside a package |
| Namespace package (no file) | the folder name | no | one package spread over several folders |

## Trace the pipeline package from initializer to writer

The data team uses this layout.

```text
project/
    run_daily.py
    pipeline/
        __init__.py
        reader.py
        clean.py
        io/
            __init__.py
            writer.py
```

The package initializer re-exports the most useful function, so callers do not need the submodule name.

```python
# pipeline/__init__.py
from .clean import clean_value

__all__ = ["clean_value"]
```

The cleaning module uses a relative import to reach the reader module. The reader has no dependencies on the other files and reads a text file in UTF-8.

```python
# pipeline/reader.py
def read_lines(path):
    with open(path, encoding="utf-8") as source:
        return source.readlines()
```

```python
# pipeline/clean.py
from . import reader

def clean_value(text):
    return text.strip().lower()

def read_clean(path):
    return [clean_value(row) for row in reader.read_lines(path)]
```

The writer lives in a subpackage. It uses a parent-level relative import to reach the cleaning module.

```python
# pipeline/io/writer.py
from ..clean import clean_value

def write_clean(rows, out):
    for row in rows:
        out.write(clean_value(row) + "\n")
```

The top-level script uses absolute imports, because it sits outside the package.

```python
# run_daily.py
import pipeline
from pipeline.io import writer

print(pipeline.clean_value("  ABC  "))   # abc
print(writer.write_clean.__name__)       # write_clean
```

Walk through what Python does here:

1. `import pipeline` runs `pipeline/__init__.py`. That file imports `clean` through `from .clean import clean_value`, so `clean` is loaded as well.
2. `pipeline.clean_value` is available because `__init__.py` bound it in the package namespace.
3. `from pipeline.io import writer` loads the subpackage `pipeline.io`, runs its `__init__.py`, and then loads `writer.py`. The relative import `from ..clean import clean_value` goes up from `io` to `pipeline` and then into `clean`.
4. The printed values are `abc` and `write_clean`.

If `run_daily.py` used `import clean`, Python would raise `ModuleNotFoundError`, because `clean` is not a top-level name on the search path. The fix is `from pipeline import clean`.

## Create a working package with a sibling import

The [Python tutorial's sound package example](https://docs.python.org/3/tutorial/modules.html#packages) shows how a top-level package, subpackages, and modules share a dotted namespace. Its [intra-package references section](https://docs.python.org/3/tutorial/modules.html#intra-package-references) demonstrates relative imports. The files below apply those patterns to the report. Place them in a scratch directory with the layout indicated by each file comment.

```python
# reports/__init__.py
from .render import headline
```

```python
# reports/render.py
from .labels import clean

def headline(value):
    return f"Report: {clean(value)}"
```

```python
# reports/labels.py
def clean(value):
    return value.strip().upper()
```

```python
# run_report.py
from reports import headline

assert headline(" lab ") == "Report: LAB"
print(headline(" lab "))
```

With the interpreter started from the scratch directory, `python3 run_report.py` prints `Report: LAB`. First Python initializes `reports`. Its relative import loads `reports.render`, where the relative import of `labels` resolves as `reports.labels`. Once the initializer binds the `headline` function, the top-level script can import that function directly from `reports`.

Running just `python3 reports/render.py` makes that file the main script instead of assigning the package context needed by its relative import. Try the failing command only in the scratch copy and compare the final exception with a misspelled function name. Both can surface as an import error, but one is about package context and the other is about a missing exported name. The package is regular because the directory contains `__init__.py`. A namespace package makes sense when several locations must contribute portions of one name. The regular package here gives the caller an explicit export location.

```oca-walkthrough
{
  "id": "pcap-l-1-2-2-package-flow",
  "mode": "flow",
  "platform": "Python package imports",
  "title": "Resolve the package and its sibling module",
  "caption": "An illustrative trace of the runnable report package above.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {"id": "caller", "label": "run_report.py", "sub": "from reports import headline"},
    {"id": "package", "label": "reports/__init__.py", "sub": "from .render import headline"},
    {"id": "render", "label": "reports/render.py", "sub": "from .labels import clean"},
    {"id": "labels", "label": "reports/labels.py", "sub": "Defines clean"}
  ],
  "edges": [
    {"from": "caller", "to": "package", "label": "initialize reports"},
    {"from": "package", "to": "render", "label": "load reports.render"},
    {"from": "render", "to": "labels", "label": "load reports.labels"}
  ],
  "steps": [
    {"label": "Initialize the package", "note": "The caller imports a name exported by the package initializer.", "activeNodes": ["package"], "activeEdge": "caller->package"},
    {"label": "Load the function's module", "note": "The initializer resolves .render inside reports and prepares the headline binding.", "activeNodes": ["render"], "activeEdge": "package->render"},
    {"label": "Resolve the sibling import", "note": "The render module resolves .labels as reports.labels and obtains clean.", "activeNodes": ["labels"], "activeEdge": "render->labels"},
    {"label": "Call the exported function", "note": "After the imports finish, the caller uses headline and prints Report: LAB.", "activeNodes": ["caller"]}
  ]
}
```

## Resolve module names from the package location

- **Writing `import clean` for a packaged module.** The name must include the package, for example `pipeline.clean`.
- **Running a package module as a script.** A module that uses relative imports fails when executed directly, with an error that the relative import has no known parent package. Run it with `python -m pipeline.clean` from the project folder, or import it from another script.
- **Forgetting `__init__.py` in a regular package.** Without the file, the folder becomes a namespace package. This can work, but it changes the search behaviour and hides mistakes.
- **Confusing the dot levels.** One dot means the same package, and two dots mean the parent package. Count the levels from the current module.
- **Putting heavy work in `__init__.py`.** The initializer runs when the package is first imported, including as a prerequisite to importing one of its submodules. Keep it to imports and small definitions.

## Trace the package hierarchy for the exam

- Build a package with a regular package folder, subpackages and an `__init__.py` file.
- Predict whether an import statement works from a given location in the project.
- Explain the difference between a regular package and a namespace package.
- Write a relative import for a sibling module and for a module in the parent package.
- Recognize that `__init__.py` runs before the modules inside the package are used.

## Check which package names are bound

- A package groups modules under a dotted name that matches the folder structure.
- A regular package has an `__init__.py` file, which runs first when the package is imported.
- A folder without `__init__.py` can be imported as a namespace package.
- Relative imports start with dots and work only inside a package.
- A module inside a package is imported with its full dotted name, such as `pipeline.clean`.
