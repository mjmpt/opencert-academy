---
id: pcet-l-015
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.5
lang: en
title: Read coverage as evidence about tested paths
summary: Use statement coverage to find unexecuted code, then judge whether tests cover meaningful decisions and
  risks.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/trace.html
  title: trace module documentation
  checked: '2026-12-13'
  expect:
  - generate annotated statement coverage listings
- url: https://docs.python.org/3/library/unittest.html
  title: unittest documentation
  checked: '2026-12-13'
  expect:
  - test case is the individual unit of testing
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
A small online retailer is preparing a release of its Python order service. The build report says statement coverage is 92 percent, but a recent refund defect escaped. The release owner needs to identify what the number says, what it omits, and which extra tests can reduce the concrete risk.
:::

## What you need to know

### Coverage measures execution

Code coverage records which parts of a program ran while a chosen set of tests executed. It is an observation about those test runs, not a direct measure of correctness. A line can run while its result is never checked. A test can assert the wrong thing and still exercise every line. High coverage therefore does not prove that the program meets its requirements or that its tests would detect a defect.

Statement coverage asks whether executable statements ran. Python's standard-library `trace` module can produce annotated statement coverage listings. A line marked as executed has been reached during the measured run. A line with no recorded hit is a prompt to investigate: perhaps a test case is missing, perhaps the code is obsolete, or perhaps the line is intentionally restricted to a rare operational condition.

Coverage percentage depends on the measurement tool and its denominator. One tool may report executable statements, while another may include branches or apply filters to files. Before comparing numbers, confirm the tool, command, source selection, exclusions, and test suite. A report for the application package cannot be compared fairly with one that includes generated files and test helpers.

### Execution is not a strong assertion

Suppose a test calls `calculate_refund()` and checks only that the call does not raise an exception. The function may execute all of its lines while returning the wrong amount. A useful test checks an outcome that matters, such as the exact refund for an eligible order and the defined rejection for an ineligible one. Coverage shows where execution happened; assertions show what behavior the test expects.

Line coverage also hides decision gaps. Consider a conditional with two outcomes. A test may execute the condition and the accepted path, leaving the rejected path untouched. The statement containing the conditional is covered, so a line-only report can look reassuring. Add an input for each meaningful outcome. If the selected tool supports branch coverage, use that report to make unvisited outcomes visible. Python's built-in `trace` documentation describes statement coverage, so do not claim that its report alone measures branches.

Coverage is most useful as a navigation aid. A low result can point to untouched code that handles money, access checks, or data conversion. Review the uncovered region, compare it with requirements and failure modes, and add tests for important behavior. Do not write a meaningless test merely to turn a report green. If a line is unreachable by design, document the reason and consider whether the code should remain.

### Use a denominator that supports a decision

The team should agree on which production modules matter and which files are outside the measurement. Test files, generated clients, migration snapshots, and vendored code may distort the figure if mixed into the application denominator. Exclusions should be explicit and stable. Removing difficult modules from measurement just to raise the percentage makes the number less useful to reviewers.

Coverage over a changed module can help a reviewer spot newly added code with no test execution. Full-project coverage gives a broader view, but it can hide a risky new branch inside a large mature codebase. Track both only when the team knows what each figure includes. A trend is meaningful when the command, file selection, environment, and test suite remain comparable.

Coverage does not rank the business importance of code. An uncovered formatting helper may be harmless, while a single uncovered authorization branch may be critical. Combine the report with change scope, impact, likelihood, and the cost of failure. Then ask whether the proposed tests would fail if the defect you fear were present. This question turns a percentage into a test design discussion.

## How it works in practice

For a small module, run the standard-library tool from the project root and place its report in a dedicated output directory:

```console
python -m trace --count --missing -C coverage-out tests/test_refund.py
```

The `--count` option creates annotated listings. `--missing` marks lines not executed, and `-C` chooses where report files go. This command executes the named test program. It does not decide whether the assertions are adequate, and a single test file may not represent the complete suite. Run the same intentional suite before and after a change when comparing results.

Consider this behavior and its tests:

```python
def refund_cents(total_cents, returned):
    if total_cents < 0:
        raise ValueError("total must not be negative")
    if returned:
        return total_cents
    return 0
```

```python
import unittest
from refunds import refund_cents


class RefundTests(unittest.TestCase):
    def test_returned_order(self):
        self.assertEqual(refund_cents(2500, True), 2500)

    def test_kept_order(self):
        self.assertEqual(refund_cents(2500, False), 0)
```

These tests exercise the normal returned and retained outcomes. They do not execute the negative-total error path. Add a focused test that checks the exception, then examine the report again:

```python
    def test_negative_total_is_rejected(self):
        with self.assertRaises(ValueError):
            refund_cents(-1, True)
```

This example makes the distinction visible. The test runner reports whether expected outcomes occurred. The coverage listing shows whether the corresponding statements ran. A strong review checks both outputs and asks whether the cases reflect the business rule. If zero is a valid order total, include it deliberately. If very large values create a separate boundary risk, define and test that rule instead of assuming ordinary values represent it.

### Compare measures before acting

| Measure or signal | What it can show | What it cannot establish alone |
|---|---|---|
| Statement coverage | Which executable statements ran | That outputs were checked correctly |
| Branch coverage | Which decision outcomes ran, when the tool supports it | That the decision rules are complete |
| Test assertion result | Whether a stated expectation held for an input | That all relevant inputs were tried |
| Coverage trend | Whether comparable runs exercise more or less code | Whether the new tests are valuable |

When a report falls, first check whether the test suite or measured file set changed. A new module with no tests can lower a percentage, while a broader exclusion can raise it without improving safety. Use source control to review both the code and the measurement configuration. Record the command used in the team guide so another maintainer can reproduce the figure.

:::predict Refund tests execute both returned and retained branches, producing 92% statement coverage, but no assertion checks a negative total. Which evidence gap remains?

**Answer:** The invalid-total path is untested. Add a case asserting `ValueError` for a negative total; the 92% statement figure neither checks that contract nor proves correct refund amounts.
:::

:::warning Common pitfalls
- **Treating a high percentage as proof of quality.** Inspect assertions and ask whether plausible wrong results would fail a test.
- **Confusing executed lines with decision outcomes.** Add cases for important true and false paths, and use branch reporting when available.
- **Comparing reports with different denominators.** Record tool, files, exclusions, and suite before interpreting a change.
- **Testing only the happy path.** Include errors and boundaries that affect refunds, permissions, or stored data.
- **Adding tests solely to hit a target.** Choose cases from requirements and risk, then use coverage to find remaining blind spots.
:::

:::exam-lens Exam focus
- Explain coverage as a measure of execution during a defined test run.
- Distinguish statement execution from branch outcomes and checked behavior.
- Interpret uncovered code as a prompt for investigation, not an automatic defect verdict.
- Identify why stable scope and exclusions matter when comparing percentages.
:::

## Summary

- Coverage describes what ran for a particular suite and measurement scope.
- The `trace` module can produce annotated statement coverage listings.
- Executing a line does not prove that its output was asserted correctly.
- Decision branches and meaningful boundary cases need deliberate tests.
- Use uncovered code to guide risk review, not to chase an isolated percentage.
