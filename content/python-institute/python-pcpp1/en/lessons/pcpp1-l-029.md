---
id: pcpp1-l-029
exam: python-pcpp1
objective_ids:
- python-pcpp1-2.3
lang: en
title: Write useful module and API docstrings
summary: Apply PEP 257 conventions to module, class, and function documentation so maintainers can find behavior,
  requirements, and limits.
origin: ai-draft
sources:
- url: https://peps.python.org/pep-0257/
  title: PEP 257 Docstring Conventions
  checked: '2026-12-23'
  expect:
  - A docstring is a string literal that occurs as the first statement
  - Multi-line docstrings consist of a summary line
- url: https://docs.python.org/3/library/inspect.html
  title: inspect, Inspect live objects
  checked: '2026-12-23'
  expect:
  - "Get the documentation string for an object"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
---

## A docstring does not state the behavior of a public helper

A regional utility's Python team owns a command-line tool that imports meter readings and opens support tickets for rejected records. An on-call engineer can see function names but cannot tell whether a function mutates a file, what a returned count means, or which errors callers must handle. The team needs documentation that survives handoffs and can be inspected by help tools without reading implementation details.

## PEP 257 structure and executable documentation

### What Python recognizes as a docstring

A docstring is a string literal placed as the first statement in a module, class, function, or method. Python makes that string available through the object's `__doc__` attribute. A comment beginning with `#` may help a reader in the source file, but it does not become the documented object's `__doc__` value. A string placed after an assignment or after executable code is also not that object's docstring.

This placement rule matters for public APIs. Documentation generators, `help()`, IDEs, and inspection tools can retrieve a docstring from the object. If a team stores the explanation in a nearby comment, the source may look documented while users of the imported module see nothing. Put stable explanations next to the object they describe, in the first statement position.

PEP 257 is informational guidance. It describes conventions rather than syntax requirements. Python will run a function with a terse or missing docstring. Consistency still matters because maintainers scan the same locations and tools consume the same attributes. Use triple double quotes for docstrings, including one-line forms. A raw triple-quoted string is appropriate when the docstring needs backslashes that should remain literal.

### One-line and multi-line forms

Use a one-line docstring when the behavior is obvious and can be described accurately in one short imperative sentence. The sentence should end with a period and describe the effect, such as “Return the number of rejected rows.” Avoid repeating the function signature. Parameter names and defaults already appear in the signature, while the purpose and meaning of results usually do not.

Use a multi-line form when a short summary needs operational detail. Start with a summary line, leave a blank line, then describe details such as units, side effects, accepted formats, return semantics, and failure cases. Keep the summary useful when shown alone in an index. A function docstring should address arguments, returned values, side effects, exceptions, and call restrictions when those details apply. It need not recite obvious mechanics or narrate each line of code.

For classes, document the role and invariants of instances. Public methods, including `__init__`, deserve their own documentation when they establish behavior callers rely on. A class docstring should be followed by a blank line before the first method. A module docstring belongs before imports and should describe the module's purpose and its public surface. For a small package, the package's `__init__.py` docstring can identify exported submodules and types.

### Document contracts, not implementation trivia

A useful API docstring defines the contract a caller can depend on. If `load_readings(path)` returns the number of imported rows, say whether that count includes skipped headers. If it writes a rejection report, say where the report goes and whether an existing file is replaced. If malformed input raises `ValueError`, document that exception when callers can reasonably handle it. Do not promise an exception that the function does not raise, or list every exception that can arise from an unrelated interpreter failure.

A docstring is not a security boundary or input validator. If a function accepts an export directory, documenting that it expects a trusted path does not make an unsafe path safe. Validate at runtime and document the resulting behavior. Likewise, documentation saying “read-only” must match actual behavior. A reviewer can compare the prose with tests and code, but Python does not enforce that promise.

### Inspection and maintenance

At runtime, `help(object)` presents available documentation, while `inspect.getdoc(object)` returns a cleaned documentation string or `None` when no documentation is available. `inspect.getdoc` can inherit documentation from a parent class in some cases, which is useful when subclasses retain the parent's contract. It does not infer a meaningful description from a signature. The API author must supply the contract.

Docstrings also create maintenance work. Update them when behavior changes, and use precise words for units, side effects, and error conditions. A stale promise is worse than a brief but correct description because callers may build on it. During code review, check both the implementation and the public documentation. Tools can display a perfect-looking docstring even when it describes an obsolete interface.

## Test a docstring's example against the current function

The utility team splits parsing from file output. The parser is deterministic and does not write files. The report writer creates a new UTF-8 CSV and returns the number of rejected rows. Their first version uses docstrings to make that distinction visible to callers.

```python
from pathlib import Path


def parse_meter_rows(text: str) -> list[dict[str, str]]:
    """Parse meter rows from a UTF-8 CSV string."""


def write_rejections(rows: list[dict[str, str]], destination: Path) -> int:
    """Write rejected rows to a new UTF-8 CSV file.

    The destination must not already exist. Return the number of rows written.
    Raise FileExistsError when the destination exists.
    """
```

The first docstring is concise because its behavior is narrow. The second documents the side effect, overwrite policy, return meaning, and a caller-relevant error. It avoids claiming that Python's type annotations enforce the input types. The team should still implement and test the no-overwrite behavior.

A module docstring can introduce public entry points before imports:

```python
"""Import meter readings and create rejection reports.

Public functions: parse_meter_rows and write_rejections.
"""

from pathlib import Path
```

A developer can inspect the imported objects without executing the command-line workflow:

```python
import inspect
from meter_import import write_rejections

print(inspect.getdoc(write_rejections))
```

That separation helps a support engineer confirm behavior before selecting a destination. It also makes an absent docstring visible as `None` rather than relying on a comment hidden in a source review.

| Documentation target | Put the string | Useful content |
|---|---|---|
| Module | First statement in the module | Purpose and public entry points |
| Class | First statement in the class body | Role, invariants, lifecycle |
| Public function | First statement in the function body | Behavior, arguments, result, effects, errors |
| Private helper | First statement when complexity warrants it | Non-obvious assumptions or algorithm contract |

## Exercise an API docstring with a published example style

[PEP 257](https://peps.python.org/pep-0257/#one-line-docstrings) describes conventions for a concise summary, and the [doctest documentation](https://docs.python.org/3/library/doctest.html#simple-usage-checking-examples-in-docstrings) shows executing an interactive-looking example in a docstring. This fixture uses that documented verification pattern for a display helper.

```python
import doctest

def label(number):
    '''Return a ticket label for an integer number.

    >>> label(14)
    'R14'
    '''
    return f"R{number:02d}"

assert doctest.testmod().failed == 0
assert label(4) == "R04"
print(label(4))
```

The first line states the action. The example verifies a common call and its exact result. The separate assertion covers the padding boundary that the docstring example does not exercise. Executable documentation can catch drift in the demonstrated case, while the rest of the test suite should still cover invalid inputs and other caller-visible rules.

## Describe observable behavior and error contracts

- **Putting a comment above the function and calling it a docstring.** The comment is not available in `__doc__`; use a string literal as the first statement.
- **Writing a signature as prose.** Repeating parameter names adds little. Explain what the result represents and what effects occur.
- **Hiding details after the summary without a blank line.** A multi-line docstring needs a distinct summary and body for readers and indexing tools.
- **Documenting intended behavior instead of actual behavior.** Confirm overwrite, mutation, and error claims against implementation and tests.
- **Overloading a short helper with a history of every code change.** Document stable caller expectations, not a diary of implementation edits.

## Recognize docstring structure for the exam

- Identify which string literal becomes `__doc__` based on its location.
- Select a concise one-line form or a summary plus detail form for the API.
- Distinguish a docstring from a comment or an ordinary string expression.
- Explain what `help()` and `inspect.getdoc()` can retrieve.
- Recognize that conventions guide documentation but do not validate runtime behavior.

## Verify documentation examples when code changes

- A docstring is the first string statement in a module, class, function, or method.
- Triple double quotes are the consistent form, even for one-line documentation.
- Multi-line docstrings separate a short summary from additional detail with a blank line.
- Document caller-visible results, side effects, constraints, and meaningful exceptions.
- `__doc__` and inspection tools expose documentation, but they do not prove it is accurate.
