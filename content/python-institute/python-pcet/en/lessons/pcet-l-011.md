---
id: pcet-l-011
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.1
lang: en
title: Review Python source before execution
summary: Use structured review and syntax inspection to find defects before a program runs, while recognizing what
  static checks cannot prove.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/ast.html
  title: ast module documentation
  checked: '2026-12-13'
  expect:
  - The ast module helps Python applications to process trees
  - An abstract syntax tree can be compiled into a Python code object
- url: https://docs.python.org/3/library/compileall.html
  title: compileall module documentation
  checked: '2026-12-13'
  expect:
  - This module provides some utility functions
  - Positional arguments are files to compile or directories
- url: https://peps.python.org/pep-0008/
  title: PEP 8 style guide
  checked: '2026-12-13'
  expect:
  - A Foolish Consistency is the Hobgoblin of Little Minds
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
A small billing team is preparing a Python change that parses a nightly export. The pull request changes several conditions and adds a helper, but the normal test environment is temporarily unavailable. The reviewer wants to catch syntax mistakes, risky constructs, and unclear control flow before execution, while recording which risks still need runtime tests.
:::

## What you need to know

### Static review answers specific questions

Static testing examines a work product without running the program. A peer can read a diff, compare it with a ticket, inspect names and branches, and ask whether each path handles its stated inputs. A syntax parser or linter can automate parts of that inspection. These methods are useful early because they do not need a database, credentials, or production-like data. They also do not demonstrate that a program returns correct results for actual values.

For a billing parser, define the review target before looking at style. The ticket might require rejecting a missing account identifier, preserving leading zeroes in invoice numbers, and reporting malformed amounts. The reviewer can trace each requirement to a branch and identify an absent case. This is a more useful review than scanning every line for personal preferences. Keep findings actionable: name the line or behavior, describe the risk, and suggest a check that can confirm the correction.

### Syntax trees and source inspection

Python's `ast` module parses source into an abstract syntax tree. The tree represents language structure, such as function definitions, calls, comparisons, and branches. A reviewer can use it to inspect code in a structured way without executing the source. For example, a small policy check could flag calls to `eval` or ensure a module contains a function with a required name. The AST describes syntax, not the result of running the code. It does not tell whether a value returned from a database is trustworthy or whether a condition matches the business rule.

`ast.parse` can fail when source is syntactically invalid. A successful parse only means the text fits the grammar understood by that Python interpreter. It cannot confirm imports are available, names are defined along every runtime path, or a request has the intended meaning. The grammar may also change across Python releases, so run checks under the same supported interpreter versions used by the application.

### Compilation checks and style checks

`python -m compileall` recursively compiles Python source files in specified directories by default. It can identify syntax errors across a package without importing and executing the package's application logic. It is a useful quick gate after a broad edit. A successful run does not mean tests pass. Compilation does not exercise ordinary control flow, call external services, or validate output data.

Style guidance serves another purpose. PEP 8 recommends conventions that make code easier to read across a team. Consistent indentation and clear names help a reviewer spot an unexpected branch. Style compliance is not correctness: a cleanly formatted function can still calculate the wrong tax, and a justified local exception can be clearer than mechanical conformity. Agree on the project's formatter and lint settings so reviewers focus on meaningful differences instead of repeating subjective comments.

### Reviews need evidence and boundaries

A useful review record separates observed facts from assumptions. Record the input cases considered, the static tools run, their versions, and warnings that remain. If the code calls a payment API, static inspection can confirm that the exception branch exists, but only a controlled runtime test can establish how the client behaves on timeout. Likewise, a review can detect a hard-coded test credential but cannot prove that a live secret has never been exposed.

Static tools can report false positives and miss defects. A warning is a prompt to inspect context, not an automatic verdict. Suppressing a finding should include a reason that future maintainers can revisit. A reviewer's independent reading also matters because automated checks only encode the patterns they were configured to recognize.

| Method | What it examines | Useful evidence | What it cannot establish alone |
|---|---|---|---|
| Peer review | Diff, requirements, and likely paths | Rationale and overlooked cases | Actual runtime behavior |
| AST inspection | Parsed language structure | Presence of selected syntax patterns | Business meaning or output correctness |
| `compileall` | Source compilation | Syntax validity across files | Successful imports or correct results |
| Style checker | Configured conventions | Readability and selected suspicious patterns | Conformance to the ticket |

## How it works in practice

Suppose `billing.py` should reject a missing customer code and preserve an invoice identifier as text. First inspect the patch against those requirements. Then compile the package and parse a selected file to inspect a structural property. The following commands run under Python 3 and write no application data:

```sh
python3 -m compileall -q billing
python3 - <<'PY'
import ast
from pathlib import Path

source = Path("billing/parser.py").read_text(encoding="utf-8")
tree = ast.parse(source, filename="billing/parser.py")
functions = {
    node.name
    for node in ast.walk(tree)
    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef))
}
if "parse_invoice" not in functions:
    raise SystemExit("required parser function is missing")
print("source parses and required function exists")
PY
```

This check is deliberately narrow. It verifies parsing and the presence of a function definition. It does not prove that `parse_invoice` validates customer codes. The reviewer should read the function and ask what happens for `None`, an empty string, whitespace, and a value beginning with zero. Then add or run dynamic tests for the expected outcomes once the test environment is available.

For a code review, start from the smallest changed behavior. Trace one ordinary input, one boundary value, and one invalid input through the new branches. Check whether a broad `except Exception` hides a useful failure or whether a conversion turns an identifier into an integer. Search the surrounding module for callers before changing a helper's contract. Review the diff, not only the final file, because removed validation can be as significant as added code.

A useful review note might say: “The code converts `invoice_id` to `int`, which drops leading zeroes. Keep the identifier as text and add a case for `00042`.” That statement identifies a concrete risk and an observable check. Avoid vague comments such as “this looks wrong.” If a linter raises an unrelated warning, assess whether it exposes a project rule or merely a configured preference. Fix the issue or document a narrow suppression with its reason.

When a finding is fixed, rerun the same static check and review the new diff. A changed line can introduce a different syntax or maintainability problem. Preserve the command output or CI result with the review record, but do not label a clean static check as full validation. The final change still needs dynamic tests for behavior, including the service boundary when it is safe to use a controlled test system.

:::predict A source check parses `billing/parser.py` and finds `parse_invoice`, while review shows the code casts invoice ID `00042` to an integer. Does a successful AST check establish that the identifier requirement is met?

**Answer:** No. The AST check establishes syntax and function presence only. The reviewer should flag the leading-zero loss and request a runtime case that preserves `00042` as text.
:::

:::warning Common pitfalls
- **Treating a successful parse as proof of correctness.** Parsing checks grammar. Test behavior with representative inputs.
- **Reviewing style before requirements.** Begin with the ticket and observable outcomes, then discuss readability.
- **Assuming compile checks import every dependency.** Compilation does not execute normal module initialization paths.
- **Ignoring the interpreter version.** Use the supported Python versions because syntax and AST details can vary.
- **Accepting every tool warning as a defect.** Inspect context and record justified exceptions narrowly.
- **Making vague review comments.** State the risk and the input or check that demonstrates it.
:::

:::exam-lens Exam focus
- Distinguish static review and analysis from execution-based testing.
- Explain what syntax parsing and byte compilation can reveal.
- Identify limits of automated findings and style conformance.
- Use requirements and concrete input classes to guide a source review.
:::

## Summary

- Static techniques inspect source or artifacts without running the target behavior.
- AST parsing exposes code structure but not business correctness.
- `compileall` checks whether source files can compile under the selected interpreter.
- Peer review should connect requirements to branches and document unresolved risk.
- Dynamic tests remain necessary for behavior that static checks cannot observe.
