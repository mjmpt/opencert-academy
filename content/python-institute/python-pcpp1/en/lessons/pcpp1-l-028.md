---
id: pcpp1-l-028
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-2.2
lang: en
title: Layout, indentation, and readable expressions
summary: Apply PEP 8 guidance to indentation, line breaks, blank lines, and whitespace while preserving clear Python
  3 control flow.
origin: ai-draft
sources:
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-23'
  expect:
  - Use 4 spaces per indentation level
  - Limit all lines to a maximum of 79 characters
  - The preferred way of wrapping long lines is by using Python’s implied line continuation
- url: https://docs.python.org/3/tutorial/
  title: The Python Tutorial
  checked: '2026-12-23'
  expect:
  - This tutorial introduces the reader informally to the basic concepts
  - after reading it, you will be able to read and write Python modules
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A long condition hides the report's actual policy

A healthcare software team must review a Python 3 maintenance script before an overnight import job runs. Its nested conditions use inconsistent indentation, long lines wrap differently in each editor, and a hurried change has mixed tabs with spaces. The script still parses on one workstation but fails on another. You need to make the structure unambiguous and the expressions easy to review before the change window.

## Continuation lines, indentation, and expression layout

### Indentation is part of Python syntax

Unlike languages that mark blocks with braces, Python uses indentation to delimit suites. The body of a function, conditional, loop, and class is determined by its leading whitespace. A visual indentation problem can therefore be a syntax problem or a logic problem. If one line is indented to the wrong level but remains syntactically valid, it may run in a different branch than the author intended.

PEP 8 specifies four spaces per indentation level and prefers spaces over tabs. Do not mix tabs and spaces. Editors can display a tab at different widths, so a block that looks aligned on one system may be interpreted differently elsewhere. Configure the editor to insert spaces and enable visible whitespace while repairing a legacy file. Convert a block carefully, then run Python's parser and the tests.

Continuation lines are different from block indentation. When an expression is long, place it inside parentheses, brackets, or braces so Python can continue it across lines. Align the continuation visually with the opening expression or use a hanging indent. The continuation should look distinct from the statement's suite. Avoid a backslash where implicit continuation works because the backslash makes formatting fragile if a trailing space or comment is introduced.

### Line length supports code review

PEP 8 sets 79 characters as the usual maximum for code lines and recommends 72 for comments and docstrings. The point is practical: a reviewer should be able to compare files side by side without constant wrapping. Teams may agree to a longer limit, up to 99 characters in the PEP's guidance, but should document and apply that decision consistently.

Do not shorten a meaningful name solely to fit a line. Break the expression at a logical boundary instead. With parentheses, a multiline condition can show each test separately. For long arithmetic or boolean expressions, breaking before operators can keep each operator visually attached to the value it combines. Consistency within a file matters more than alternating styles.

### Blank lines expose structure

Blank lines separate top-level definitions and create visual groups without changing program behavior. PEP 8 recommends two blank lines around top-level function and class definitions, and one blank line between methods in a class. A few blank lines inside a function can separate distinct phases, such as parsing input and writing a report. Too many empty lines fragment a short sequence and make the reader scroll.

Whitespace around operators and delimiters also affects readability. Use spaces around binary operators and after commas. Do not insert spaces immediately inside parentheses, brackets, or braces. The expression `retry_count = attempts + 1` is easier to scan than a compact string of punctuation. In a function call, `send_notice(email, message)` follows the same convention.

Whitespace around a keyword argument's equals sign differs from assignment. Use `timeout=5.0` in a call and `timeout = 5.0` in an assignment. In a type annotation, use `name: str = ""` for a variable assignment. These forms visually distinguish parameter binding from a statement assigning a value.

### Formatting choices compared

| Situation | Clear convention | Why it helps |
|---|---|---|
| Nested block | Four spaces per level | Block ownership is consistent |
| Long call | Parentheses and aligned arguments | No fragile explicit line join |
| Long condition | Parenthesized lines with visible tests | Reviewers can inspect each decision |
| Class or function boundary | Blank lines at top level | Definitions are easy to locate |
| Operators | Spaces around binary operators | Tokens are visually distinct |

## Run a clearly grouped multiline predicate

The import job reads rows, validates that a due date is present, and selects records requiring a notice. The first example is intentionally difficult to review because its condition is compressed and its logical structure is not apparent. The corrected example uses ordinary Python 3 syntax and exposes each test without changing the intended decision.

```python
def should_send_notice(record, now):
    if record.get("enabled") and record.get("due_at") and record["due_at"] <= now: return True
    return False
```

This code has a one-line suite after the `if`, so the early return is easy to miss. Its long condition also forces horizontal scrolling. A more readable version makes the decision explicit:

```python
def should_send_notice(record, now):
    due_at = record.get("due_at")
    is_enabled = record.get("enabled", False)

    if (
        is_enabled
        and due_at is not None
        and due_at <= now
    ):
        return True

    return False
```

The code records intermediate values with names that describe what they mean. The parenthesized condition allows implicit continuation. Each boolean operator begins a continuation line, making the separate requirements easy to compare. Four spaces indent the function body, and another four spaces indent the conditional body. There is one blank line between the setup and decision, and another before the final return.

This function assumes that `due_at` and `now` are comparable values, such as consistently timezone-aware `datetime` instances. Formatting cannot validate that contract. A production function should either enforce the expected type and timezone policy or rely on a clearly documented caller contract. Tests should include a disabled record, a missing due date, a future due date, and an eligible record. The team should also decide what malformed input means rather than silently treating every data error as a valid negative result.

Suppose the condition grows to include approval status and a maintenance-window flag. Keep each requirement on its own line and group related tests only if the grouping makes the policy clearer. If the expression becomes difficult to name, extract a helper such as `is_approved_window(record)`. A helper is useful when it gives a coherent concept a name; splitting every boolean into a separate function adds navigation without improving understanding.

When repairing a file that mixes tabs and spaces, first inspect the actual whitespace. Configure the editor to show tabs, then convert indentation in a focused diff. Avoid changing string contents or data files while doing so. Python can reject inconsistent indentation with `TabError`, but a file can also parse and still express an unintended nesting level. Run a syntax check, then targeted tests that exercise branches near the edit.

Review the line-length policy before applying an automatic formatter. Formatter defaults may not match the repository. A formatter can consistently wrap calls and conditions, but it cannot identify a semantically misleading grouping or decide whether a helper name captures the business rule. Keep formatting changes local to the task where possible. If an entire module needs reformatting, separate that mechanical change from behavior changes so reviewers can assess each clearly.

For code review, inspect both source and diff. Confirm every body remains under its intended control statement, the condition retains its truth behavior, and no branch moved. Run the script with Python 3 in a safe environment and use the repository tests. A clean parser result establishes syntax only. It does not show that the logic selected the right records or that a date comparison is valid.

## Verify that multiline layout preserves the intended condition

[PEP 8's indentation examples](https://peps.python.org/pep-0008/#indentation) show implicit continuation inside delimiters and alignment of wrapped content. Its [line-break discussion](https://peps.python.org/pep-0008/#should-a-line-break-before-or-after-a-binary-operator) addresses long operator expressions. The following fixture keeps a two-part acceptance condition readable.

```python
def ready(state, size, maximum):
    return (
        state == "ready"
        and 0 < size <= maximum
    )

assert ready("ready", 4, 4)
assert not ready("pending", 4, 4)
assert not ready("ready", 5, 4)
print(ready("ready", 4, 4))
```

The parentheses allow the condition to continue across physical lines. The first test confirms both predicates must succeed, and the next two each isolate one condition. When a formatting change splits a longer expression, compare the actual grouping with the original contract and rerun those same cases. A layout that looks balanced is not evidence that the logic is unchanged.

## Preserve semantic grouping when reformatting

- **Mixing tabs and spaces.** Configure spaces, normalize the affected block, and test the resulting control flow.
- **Breaking a line with a backslash by default.** Prefer parentheses or another implicit continuation context.
- **Writing a compressed one-line suite.** Put the body on its own indented line when reviewability matters.
- **Treating a formatter as a semantic reviewer.** Inspect the diff and run tests for the changed branches.
- **Following a line limit by abbreviating names.** Wrap at a logical expression boundary instead.
- **Adding blank lines between every statement.** Separate conceptual phases without fragmenting a short sequence.

## Read PEP 8 layout guidance for the exam

- Apply four-space indentation and recognize why tabs and spaces should not be mixed.
- Select implicit continuation for a long expression and keep its structure clear.
- Use line breaks and whitespace to expose operators, arguments, and conditions.
- Distinguish layout guidance from Python syntax and runtime behavior.
- Review formatting changes for unintended movement of statements between blocks.

## Use tests to verify a formatting-only change

- Python indentation defines suites, so whitespace can change behavior.
- Four spaces per indentation level and spaces instead of tabs are the PEP 8 defaults.
- Parentheses, brackets, and braces provide clear implicit line continuation.
- Consistent line breaks and whitespace make conditions easier to audit.
- A formatter helps consistency, while tests verify behavior.
