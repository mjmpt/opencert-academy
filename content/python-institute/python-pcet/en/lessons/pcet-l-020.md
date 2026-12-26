---
id: pcet-l-020
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.4
lang: en
title: Measure statement and branch coverage
summary: Use coverage measurements to find untested paths and interpret limits in the reported percentages.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/trace.html
  title: trace, Trace or track Python statement execution
  checked: '2026-12-13'
  expect:
  - The trace module allows you to trace program execution, generate annotated statement coverage listings
  - popular third-party coverage tool that provides HTML output along with advanced features such as branch coverage
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - TestCase
  - Test discovery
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
A small billing service has tests for successful invoice creation. A change window exposed a defect when a customer had no active plan, even though the test report showed high coverage. The team must understand what its coverage report measured, identify the missing decision path, and add tests that exercise the risk without treating a percentage as proof of correctness.
:::

## What you need to know

### White-box testing examines internal structure

White-box testing uses knowledge of a program's implementation to design or assess tests. A tester may inspect statements, conditions, branches, loops, and exception paths. Coverage measurement is one way to see which executable parts ran during a test suite. It helps expose unvisited code, but it does not determine whether an assertion checked the right result.

Coverage.py runs Python code while a test command executes and records which parts of the measured program ran. Its default measurement is line or statement coverage. A report compares measured statements with those that were not executed. Branch measurement adds information about control-flow choices, such as both the true and false outcomes of a conditional. These measures answer different questions, so a report should identify which one was enabled.

### Statement coverage has limits

Suppose a function returns a discount only when an account is active. A test that passes an active account executes the condition and return statement. The test may achieve statement coverage for that function while never checking the inactive outcome. Statement coverage records execution, not whether every possible decision outcome was considered.

Branch coverage helps reveal this gap by tracking alternatives in control flow. It still does not prove that the expected values, error messages, or side effects are correct. A test can execute both sides of a branch and contain a weak assertion that accepts an incorrect result. Review the test intent and its expected behavior alongside the report.

Coverage also has a denominator. If the measured source is misconfigured, generated or irrelevant files may inflate the total, while important modules may be excluded. Start by confirming which files the tool measures. Then read missing-line or missing-branch locations and decide whether each represents meaningful behavior, dead code, or a deliberate exclusion that is documented.

### Use coverage to guide test design

An uncovered line is a question for the tester, not an instruction to write a test at any cost. Determine what input reaches that code and what behavior should occur. If it is a meaningful error path, add a test that asserts the observable outcome. If it is obsolete code, remove it safely. If it is unreachable defensive code, document the reason and evaluate whether it belongs in the design.

Prioritize by risk. A missed branch that rejects unauthorized billing changes is more important than a rarely used debug formatting helper. Coverage can show where tests did not go, but risk analysis tells the team which gaps matter first. Keep tests focused so a failure identifies the behavior that changed.

### Interpret percentages carefully

A high percentage is not a quality certificate. It can coexist with incorrect expectations, missing edge cases, untested integrations, or assertions that check only that no exception occurred. A lower percentage does not automatically mean the test suite is useless. The location and consequence of uncovered behavior matter more than a single aggregate figure.

Coverage is also not a substitute for black-box testing. White-box test design derives cases from internal structures. Black-box techniques derive cases from specified behavior and input partitions without relying on code paths. A sound suite can use both: requirements identify expected behavior, while coverage review helps locate unvisited implementation choices.

### Keep the measurement repeatable

Run the test suite under coverage using the same interpreter and test command used in development. Coverage.py supports invoking a script or module through `coverage run`, including `coverage run -m unittest`. Then inspect the report and, when needed, produce annotated HTML to see missed locations in context. Record the command and configuration so another engineer can reproduce the result.

Do not compare percentages from incompatible runs. A changed source selection, test subset, branch setting, or generated file exclusion changes the measurement. When a report drops, first confirm the same tests and measurement settings ran. Then inspect the new gaps rather than attempting to restore the previous number mechanically.

## How it works in practice

The billing function has a branch for an account without a plan. The initial suite checks only a paid account.

```python
def amount_due(account, subtotal):
    if not account["active"]:
        raise ValueError("account is inactive")
    if account["plan"] == "partner":
        return subtotal * 0.9
    return subtotal
```

Run the tests and measure both statements and branches with Coverage.py installed in the project environment:

```console
python3 -m coverage run --branch -m unittest
python3 -m coverage report -m
python3 -m coverage html
```

The initial test can execute the active account path and the partner comparison, while leaving the inactive exception path and standard-plan return untested. The report's missed locations point back to the source. Add focused tests for each business rule rather than manufacturing inputs solely to raise the total.

```python
import unittest
from billing import amount_due

class AmountDueTests(unittest.TestCase):
    def test_partner_account_receives_discount(self):
        account = {"active": True, "plan": "partner"}
        self.assertEqual(amount_due(account, 100), 90)

    def test_standard_account_pays_subtotal(self):
        account = {"active": True, "plan": "standard"}
        self.assertEqual(amount_due(account, 100), 100)

    def test_inactive_account_is_rejected(self):
        account = {"active": False, "plan": "standard"}
        with self.assertRaisesRegex(ValueError, "account is inactive"):
            amount_due(account, 100)
```

The tests now cover the condition that raises, the discounted result, and the ordinary result. The assertions check behavior, not merely execution. If a business requirement changes, these expected values should be reviewed against that requirement before altering the implementation.

| Measure or review | What it tells you | What it does not prove |
|---|---|---|
| Statement coverage | Which measured statements ran | That their results were asserted correctly |
| Branch coverage | Which tracked control-flow alternatives ran | That every input or combination was tested |
| Missing-line report | Locations not executed in this run | That every uncovered line is a defect |
| Risk review | Which gaps could cause meaningful harm | Whether the implementation behaves correctly |

### Worked diagnostic: a high percentage misses the inactive-account branch

A coverage report shows 92 percent statement coverage for `amount_due`, but the inactive-account exception branch has not run. The report also shows that partner and standard plan returns were exercised. The percentage is not the decision; the uncovered branch controls whether an inactive account can be billed. Add a focused test that expects `ValueError` for an inactive account, then rerun the same test command and coverage settings. Keep the existing partner and standard cases because they exercise separate outcomes. If the exception branch is intentionally unreachable under a documented upstream invariant, record that evidence and review whether the branch belongs. Do not add a weak test just to increase a percentage or claim that a high percentage proves the billing behavior is correct.

:::predict Coverage reports 92 percent statements for `amount_due`; partner and standard plans ran, but the inactive-account exception branch did not. What test decision follows from the uncovered behavior?
Add a focused case with an inactive account and assert the documented `ValueError`, because that branch protects a billing rule. Rerun with the same coverage configuration and retain the other outcome tests. Treat the percentage as a pointer to evidence, not as a quality verdict.
:::

:::warning Common pitfalls
- Reporting statement coverage as if it proved both outcomes of every conditional. Enable branch measurement and inspect the decisions that matter.
- Adding tests that execute code but make no meaningful assertions. Assert outputs, exceptions, or side effects tied to the requirement.
- Chasing a target percentage by testing trivial lines first. Prioritize untested behavior by impact and likelihood.
- Comparing reports from different test selections or source scopes. Keep commands and measurement configuration consistent.
- Assuming every uncovered line needs a test. Decide whether it is meaningful behavior, obsolete code, or justified defensive logic.
- Treating coverage as a replacement for requirement-based cases. Combine structural insight with black-box test design.
:::

:::exam-lens Exam focus
- Distinguish statement coverage from branch coverage.
- Explain what a coverage report can reveal and what it cannot establish.
- Use uncovered locations to identify missing behavior-focused tests.
- Relate white-box analysis to black-box expected behavior.
- Interpret a percentage in the context of scope, risk, and assertion quality.
:::

## Summary

- Coverage records which measured code ran during a test execution.
- Statement coverage and branch coverage describe different execution properties.
- An uncovered path is a prompt to investigate expected behavior and risk.
- Tests need meaningful assertions in addition to execution.
- Reproducible commands and source scope make reports comparable.
- Coverage supports review but does not prove correctness.
