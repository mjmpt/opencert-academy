---
id: pcpp1-l-027
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-2.2
lang: en
title: Imports and names that reveal intent
summary: Organize imports and choose conventional names so a maintenance team can locate dependencies and understand
  each symbol's role.
origin: ai-draft
sources:
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-23'
  expect:
  - Imports should usually be on separate lines
  - Imports should be grouped in the following order
  - Function names should be lowercase, with words separated by underscores
- url: https://docs.python.org/3/tutorial/
  title: The Python Tutorial
  checked: '2026-12-23'
  expect:
  - This tutorial introduces the reader informally to the basic concepts
  - This tutorial introduces the reader informally to the basic concepts
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A module's imports obscure which names are local

A regional operations team inherits a Python 3 service that reads maintenance windows and pages the on-call engineer. During an incident, responders cannot tell which modules provide the scheduling logic, and a variable named `l` is mistaken for the number one in a log review. You are assigned a small cleanup before the next change window. The task is to make dependencies and responsibilities easy to scan without changing behavior.

## PEP 8 import ordering and naming conventions

### Imports establish visible dependencies

An import statement binds a name in the current module. That name is part of the module's working vocabulary. When imports appear at the top, a reader can identify dependencies before following the implementation. PEP 8 generally places imports on separate lines, then groups them in a predictable order: standard library, related third-party packages, and local application modules. A blank line separates each group.

This arrangement helps both humans and maintenance tools. A responder can distinguish Python facilities such as `datetime` from an installed dependency such as `httpx`, and from an internal module such as `maintenance.calendar`. A deployment failure caused by a missing third-party package is easier to diagnose when that dependency is explicit. A future maintainer can also see whether an apparent helper is local or imported.

Prefer importing a module or the specific names you need. `from datetime import datetime, timezone` makes the used symbols visible and avoids repeatedly spelling a module path when it is useful. `import datetime` keeps ownership explicit at each use, as in `datetime.datetime.now()`. Choose one approach that suits the module, then apply it consistently. Avoid wildcard imports because they make it difficult to identify where a name came from and can overwrite an existing binding.

Imports usually belong at module scope. A function-local import can be reasonable for an optional dependency or a genuine import cycle. It should not conceal a dependency. A local import can surprise readers because execution and import errors now depend on reaching that function.

### Names communicate category and purpose

Python naming conventions encode a useful visual distinction. Use `lowercase_with_underscores` for functions, methods, variables, and module names. Use `CapWords` for class names, such as `MaintenanceWindow`. Constants at module scope conventionally use `UPPERCASE_WITH_UNDERSCORES`, such as `DEFAULT_NOTICE_MINUTES`. These conventions are not type declarations. They help a reader recognize how a name is intended to be used.

Choose a name that records the value's role in this module. `window_start` is more informative than `x`; `recipient_email` is clearer than `value`. Avoid single-character names except for short-lived conventional indices or mathematical notation where the meaning is obvious. Do not use lowercase `l`, uppercase `O`, or uppercase `I` as isolated names because they resemble digits. Names also should not collide with built-ins such as `list` or `id`; shadowing one can make later code confusing or break a call that expects the built-in.

Boolean names should read naturally in a condition, such as `is_current` or `has_approval`. A function name usually describes an action, such as `load_schedule`. A class name describes a thing or concept. The name is not a substitute for documentation, but it can reduce the amount of explanation needed to understand each branch.

### Consistency is a team decision

PEP 8 is a style guide, not a license to rewrite a stable module mechanically. It recognizes that project conventions can take precedence and that consistency within a project, module, or function matters. When a team already has a documented naming rule, follow it unless the task includes an intentional migration. A mixed file with alternating conventions creates more review work than a coherent file that differs from one idealized example.

Style changes should preserve semantics. Renaming a local variable is usually straightforward, but renaming a public function may affect callers, tests, and plugins. Search for call sites and decide whether compatibility support is needed. The objective is maintainable code, not cosmetic churn.

### Import forms compared

| Form | Reader sees | Useful when | Main concern |
|---|---|---|---|
| `import package.module` | Module ownership at each call | Several names from one module are used | Repeated qualified names can be long |
| `from module import Name` | Exact imported symbol | One or a few stable names are needed | The defining module is less visible at use |
| `from module import *` | Names are implicit | Rarely suitable for application modules | Collisions and unclear provenance |

## Separate names by source and purpose

The service has a local schedule parser, uses the standard library for dates and imports an HTTP client for notification delivery. This refactor keeps those categories visible and uses names that match their roles. The example is ordinary Python 3 and can be saved as `notify.py` after installing the project's declared `httpx` dependency.

```python
from datetime import datetime, timezone

import httpx

from maintenance.schedule import load_windows

DEFAULT_NOTICE_MINUTES = 15


def should_notify(window_start: datetime, now: datetime) -> bool:
    """Return whether a window is within the notice period."""
    minutes_until_start = (window_start - now).total_seconds() / 60
    return 0 <= minutes_until_start <= DEFAULT_NOTICE_MINUTES


def send_notice(recipient_email: str, message: str) -> None:
    """Send a notice through the configured notification endpoint."""
    response = httpx.post(
        "https://notify.example.invalid/messages",
        json={"to": recipient_email, "body": message},
        timeout=5.0,
    )
    response.raise_for_status()


def main() -> None:
    now = datetime.now(timezone.utc)
    for window in load_windows():
        if should_notify(window.start, now):
            send_notice(window.owner_email, window.summary)


if __name__ == "__main__":
    main()
```

The ordering tells the reader that `datetime` is built in, `httpx` is external, and `maintenance.schedule` belongs to this application. A reviewer can compare the external import with declared dependencies. If notification delivery is disabled, its dependency is easy to locate.

`DEFAULT_NOTICE_MINUTES` signals a module-level constant by convention. The code does not freeze the value; Python still permits rebinding. The uppercase spelling communicates that callers should treat it as a stable configuration default rather than routine mutable state. A value that varies by customer should instead be passed as configuration, not hidden behind a constant that implies universal policy.

The function names start with verbs and describe decisions or actions. `should_notify` can be read directly in the conditional. `send_notice` describes its side effect. Parameters identify the email address, message, start time, and current time. A name such as `dt` might be acceptable in a narrow calculation, but it would be less useful at a boundary where values come from another module.

The `main` guard allows the module to be imported by tests without immediately contacting the endpoint. Running the file directly invokes `main`; importing it exposes the functions without executing that call. This is a behavior choice, not merely a naming convention. Keeping the guard and imports clear makes this distinction visible to a reviewer.

Before committing, check semantics as well as appearance. The timestamps must be compatible, and `window.start` should follow the timezone policy. A naming cleanup cannot make naive and aware datetimes interchangeable. Test future, in-range, and past windows. Test notification error handling separately, where retry and credential behavior are defined.

If the codebase uses a formatter or linter, configure it to match the project's accepted rules and apply it consistently. A formatter can enforce mechanical layout, but it cannot decide whether `owner_email` is accurate or whether a public method can safely be renamed. Review the diff for unexpected movement and ensure the change did not alter imports with side effects. Run the existing unit tests and a focused test of the notification decision.

## Use a standard-library namespace at the call site

[PEP 8's import section](https://peps.python.org/pep-0008/#imports) describes grouping imports and generally preferring absolute imports. The [Python module tutorial](https://docs.python.org/3/tutorial/modules.html) demonstrates referring to a member through the imported name. The exercise keeps the origin of path and text operations visible.

```python
import os.path
from pathlib import PurePosixPath

REPORT_SUFFIX = ".csv"

def report_name(path):
    name = PurePosixPath(path).name
    return os.path.splitext(name)[0] + REPORT_SUFFIX

assert report_name("reports/daily.txt") == "daily.csv"
print(report_name("reports/daily.txt"))
```

Both imports in this fixture are from the standard library, so they belong to the same group. The module qualification makes the origin of splitext visible. The constant and function names follow convention and provide different cues about purpose. When an application has local and third-party imports as well, separate the groups and avoid reusing an imported name for unrelated data in the same scope.

## Keep imports explicit and avoid shadowing

- **Combining unrelated imports on one line.** Keep separate imports so each dependency is easy to identify.
- **Using wildcard imports.** Import explicit names to preserve provenance and avoid accidental collisions.
- **Naming a class like a function.** Use `CapWords` for classes and lowercase words with underscores for functions and variables.
- **Using an ambiguous one-letter name.** Prefer names that remain readable in logs, reviews, and incident notes.
- **Renaming a public API without checking callers.** Search the repository and plan compatibility before changing an interface.

## Recognize common import and naming conventions

- Recognize the conventional grouping and separation of imports.
- Choose an import form that keeps a name's origin understandable.
- Match class, function, variable, and constant names to PEP 8 conventions.
- Apply consistency while respecting an existing project's documented style.
- Distinguish a style-only refactor from a change that alters a public interface.

## Verify what name the caller actually resolves

- Imports make module dependencies visible and should be grouped consistently.
- Explicit imports help readers trace where a name originates.
- Naming conventions distinguish classes, functions, variables, and constants.
- Descriptive names are especially valuable at module and service boundaries.
- Preserve behavior and check callers before changing public names.
