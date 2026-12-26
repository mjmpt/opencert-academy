---
id: pcet-l-013
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.3
lang: en
title: Readable Python conventions as a quality control
summary: Apply a consistent team style so reviewers can spot risky logic and maintain code without confusing formatting changes with behavioral changes.
origin: ai-draft
sources:
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-13'
  expect:
  - This document gives coding conventions for the Python code comprising the standard library
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - supports test automation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A small payment operations team owns a Python script that imports daily settlement files and flags mismatched totals. A support engineer has added a quick fix under pressure, but reviewers now struggle to see which branch handles missing values and which variable contains the adjusted amount. The team needs consistent conventions that make review safer while preserving the script’s behavior.
:::

## What you need to know

### Standards serve readers and maintenance

A coding standard is a shared set of conventions for names, layout, comments, and structure. It helps another person predict where to find a function, how to read a conditional, and what a value represents. Python’s PEP 8 describes conventions used for the standard library, while also recognizing that a project can define its own guide. A team should follow its own documented guide consistently. Adopting PEP 8 selectively is reasonable when the project records the choice and applies it consistently.

Style is not the same as correctness. Code can follow every spacing rule and still calculate a fee incorrectly. Conversely, an older module may work correctly while using conventions that differ from current guidance. A refactor should have a clear scope: improve readability while retaining behavior, or change behavior under a separately reviewed requirement. Mixing the two makes regressions harder to diagnose.

### Names communicate intent

Choose names that reveal a value’s role. `settlement_rows` is more informative than `x`; `parse_amount` tells a reader that a function converts input, while `amount` alone could mean text, cents, or a decimal. Use the project’s conventions for variables, functions, classes, and constants. In Python, PEP 8 recommends lowercase words separated by underscores for function and variable names, and CapWords for class names. A good name does not need to narrate every line. It should distinguish important concepts and avoid misleading claims.

Prefer a name that preserves units and meaning. `amount_cents` is safer than `amount` when the value is an integer number of cents. `invalid_rows` says what the collection contains. Avoid names that shadow built-ins such as `list` or `sum`, because this can make later code surprising. Names should also match the object’s actual role: a function that returns a new filtered list should not be named `delete_rows` if it leaves the input untouched.

### Layout makes control flow visible

Consistent indentation lets a reviewer see which statements belong to a branch or loop. Python uses indentation to define suites, so whitespace errors can change syntax or control flow, not just appearance. PEP 8 recommends four spaces per indentation level. Keep related expressions visually grouped, and break long expressions at natural boundaries using parentheses. A reviewer should be able to identify the condition, its body, and the next branch without tracing ambiguous spacing.

Imports belong near the top of a module and should be organized in a predictable order. Avoid wildcard imports in application code because they obscure where a name came from. Use blank lines to separate top-level definitions and related blocks. Comments should explain a decision, constraint, or non-obvious reason. A comment that merely translates the next line into English becomes stale when the code changes.

### Functions and documentation

A function should have a coherent responsibility and a name that communicates its effect. Split a block when it has separate decisions or can be understood and tested independently. Do not split every two lines into a helper: excessive indirection also makes a small program harder to follow. Use parameters and return values to make dependencies visible. A function that silently reads global state is harder to reason about than one that accepts the input it needs.

Docstrings explain a public function, class, or module to callers and maintainers. They are useful for contract details such as accepted formats, return meaning, and raised exceptions. They should not repeat implementation trivia that changes whenever the body changes. For a small private helper with an obvious name and body, a docstring may add little. Follow the project’s chosen convention and keep documentation consistent with behavior.

### Consistency has limits

A style guide is a default, not a reason to break compatibility or make a clear expression worse. Existing code may have a stable local convention. A change that touches one function can reasonably follow the surrounding module unless the team has agreed to migrate the module. Large-scale formatting changes mixed with a functional fix increase review noise. Separate formatting-only commits or keep the diff focused so a reviewer can see the behavior-sensitive lines.

| Decision | Useful convention | Review question |
|---|---|---|
| Variable name | Include domain meaning or units | Could a second engineer distinguish this from nearby values? |
| Function shape | One coherent operation with explicit inputs | Can its result and side effects be predicted? |
| Layout | Consistent indentation and grouping | Is branch ownership clear at a glance? |
| Comment | Explain why a constraint exists | Will this remain true after the next edit? |
| Existing style | Follow the documented project guide | Is changing conventions necessary for this ticket? |

## How it works in practice

The reviewer begins with a test that captures the current settlement behavior, then asks the author to make the amount units explicit and isolate the parsing step. The example uses only Python 3 standard library features. It treats malformed input as a reported error instead of silently turning it into zero.

```python
from decimal import Decimal, InvalidOperation


def parse_amount_cents(raw_amount: str) -> int:
    """Convert a decimal amount string to an integer number of cents."""
    try:
        amount = Decimal(raw_amount)
    except InvalidOperation as error:
        raise ValueError(f"Invalid settlement amount: {raw_amount!r}") from error

    cents = amount * 100
    if cents != cents.to_integral_value():
        raise ValueError(f"Amount has fractions of a cent: {raw_amount!r}")
    return int(cents)


def summarize_settlement(rows: list[dict[str, str]]) -> int:
    """Return the total amount in cents for valid settlement rows."""
    total_cents = 0
    for row in rows:
        total_cents += parse_amount_cents(row["amount"])
    return total_cents
```

The reviewer can now see the unit in the function name and local variable. `parse_amount_cents` has one conversion responsibility. It rejects invalid decimal syntax and values that cannot be represented as whole cents. `summarize_settlement` handles aggregation and delegates conversion. The code still needs tests for missing keys, negative amounts, and business rules about rounding. A readable function does not establish that the policy is correct.

The team runs its tests before and after the change. It compares results for representative settlement rows, including a malformed value, and reviews the diff for unexpected behavior changes. For a larger codebase, the team can run a formatter and linter in continuous integration. Those tools should use a checked-in configuration, so a developer’s local defaults do not decide the project standard. Tool output is evidence for review, not a substitute for understanding the changed logic.

The team should record exceptions. For example, an external file format may require a particular field name that differs from Python naming conventions. Preserve the external contract at the boundary, then translate it into clear internal names. Avoid renaming a public function casually if other modules import it. Search its callers and use a compatibility plan when the interface is shared.

:::predict A settlement refactor renames `amount` to `amount_cents` and also changes rounding. The tests now show a one-cent difference for one row. What review action best separates style evidence from behavior evidence?

**Answer:** Treat the rounding change as a functional change, compare it with the approved settlement rule, and test it separately. The clearer name does not authorize a new calculation.
:::

:::warning Common pitfalls
- **Renaming while changing calculations.** Separate the readability change from a new fee rule so test failures point to one cause.
- **Treating a formatter as a correctness checker.** Formatting can standardize layout, but it does not prove that totals are correct.
- **Using vague names for units.** Include terms such as `cents` or `seconds` when the distinction affects calculations.
- **Adding comments that restate code.** Document business constraints and reasons that cannot be inferred from the expression.
- **Applying a style rule that breaks compatibility.** Preserve stable interfaces and record a migration before changing callers.
- **Reformatting an entire repository in a small fix.** Keep review focused or use a separate formatting change.
:::

:::exam-lens Exam focus
- Explain how consistent conventions support code review and maintenance.
- Distinguish style improvement from a functional change.
- Select clear names and function boundaries for a Python example.
- Recognize when project-specific guidance or compatibility justifies an exception.
:::

## Summary

- Coding conventions make intent and control flow easier to review.
- PEP 8 is a useful reference, while a project’s documented guide governs its own code.
- Explicit names for roles and units reduce avoidable interpretation errors.
- A readability refactor should preserve behavior and be supported by tests.
- Formatter output does not establish functional correctness.

## Sources

- [PEP 8, Style Guide for Python Code](https://peps.python.org/pep-0008/), checked 2026-12-13. Visible phrase: “This document gives coding conventions for the Python code comprising the standard library”.
- [Python `unittest` documentation](https://docs.python.org/3/library/unittest.html), checked 2026-12-13. Visible phrase: “supports test automation”.
