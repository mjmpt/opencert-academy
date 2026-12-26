---
id: pcet-l-005
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.1
lang: en
title: Selecting test types for a maintenance release
summary: Match manual, automated, functional, and non-functional tests to the risk and evidence needed for a maintenance
  release.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - supports test automation
  - A test case is the individual unit of testing
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - then executes those sessions to verify that they work exactly as shown
  - To perform regression testing
- url: https://docs.python.org/3/library/typing.html
  title: typing, Support for type hints
  checked: '2026-12-13'
  expect:
  - The Python runtime does not enforce function and variable type annotations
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
A small payroll provider is preparing a maintenance release that changes how overtime is rounded. A reviewer finds that the calculation has automated unit tests, but a clerk still needs to confirm that the revised payslip is understandable and that a large monthly import completes within the service target. The release manager asks the test analyst to choose evidence for each concern without treating one kind of test as a substitute for all the others.
:::

## What you need to know

### Functional and non-functional questions

A functional test asks whether the system produces the behavior required by a rule or user task. For overtime, examples include whether 1.25 hours at a given rate produces the expected amount and whether a missing employee identifier is rejected. The expected behavior should be traceable to a requirement, ticket, or accepted business rule. A test that merely runs without crashing does not establish that the result is correct.

A non-functional test examines a quality attribute such as response time, capacity, usability, reliability, or security. These attributes still need observable acceptance criteria. “Fast” is not measurable; “the import of 20,000 rows completes within the agreed window on the release environment” can be measured. A performance result depends on environment, data, concurrency, and measurement method, so record those conditions. A test may exercise correct functionality while also measuring a non-functional property.

### Manual and automated execution

Manual testing means a person performs or evaluates test activities without a test script controlling every step. It is useful when judgment matters, when the interface has changed, or when a new workflow is difficult to predict in advance. A payroll clerk can notice that a payslip label is confusing even when every displayed number is mathematically correct. Manual work can be exploratory, scripted, or a mixture. It is not automatically more realistic, and repeated manual checks can be slow or inconsistent.

Automated testing uses tools or code to execute checks and report results. Automation is useful for repeatable cases, regression checks, and frequent runs. Python's `unittest` supports automated test execution, shared setup and cleanup, and collections of tests. `doctest` executes examples written in documentation and checks their displayed results. Automation has a maintenance cost: brittle tests can fail after harmless changes, while weak assertions can pass despite a defect. Choose automation when repeated reliable execution is valuable and the expected result can be stated clearly.

These categories describe different dimensions. A functional test can be manual or automated. A non-functional test can also include manual observation or automated measurement. A unit test is commonly automated, but “unit” describes its scope, not how it is run. Do not force a test into only one label when several accurately describe it.

### Evidence and limitations

Testing can show that selected examples behaved as expected under recorded conditions. It cannot prove the absence of every defect. A passing test set may omit boundary values, unusual states, or interactions with other systems. Test design should therefore use risk, requirements, prior defects, and operational impact to select cases. A high-impact payroll calculation deserves stronger independent evidence than a cosmetic internal report.

Static checks and runtime tests also answer different questions. Python type annotations can help tools such as type checkers and IDEs, but the Python runtime does not enforce those annotations. A passing type check does not demonstrate that a calculation is correct, and a runtime test does not guarantee that annotations are accurate. Combine evidence deliberately instead of describing any single check as complete assurance.

## How it works in practice

The analyst first separates the release risks. The overtime rule is a functional requirement. The import duration is a performance concern. The wording and layout of the payslip are usability concerns. The analyst then chooses tests whose results can be reviewed and reproduced. A concise Python test can cover the calculation boundaries:

```python
import unittest
from decimal import Decimal


def overtime_pay(hours, hourly_rate):
    if hours < 0 or hourly_rate < 0:
        raise ValueError("values must be non-negative")
    return (Decimal(str(hours)) * Decimal(str(hourly_rate))).quantize(
        Decimal("0.01")
    )


class OvertimeTests(unittest.TestCase):
    def test_fractional_hours(self):
        self.assertEqual(overtime_pay(1.25, 20), Decimal("25.00"))

    def test_negative_hours_are_rejected(self):
        with self.assertRaises(ValueError):
            overtime_pay(-1, 20)
```

This is an automated functional check of a small unit. It checks one representative result and one invalid input. The test does not establish that the whole payroll service is correct. The analyst should add cases from the rounding rule, such as values just below and above a rounding boundary, and confirm the expected decimal policy with the product owner. Tests should encode a decision already made by an authoritative requirement, not invent the business rule.

For user-facing behavior, a clerk follows a controlled manual scenario using a prepared test account and synthetic payroll data. The clerk checks whether the overtime line is visible, the label is understandable, and totals can be reconciled. The analyst records the build, browser, test data identifier, steps, observed result, and any deviation. This is functional and usability evidence. Another analyst should be able to repeat the important steps without access to real employee data.

For capacity, the team runs an automated test against a representative non-production environment. It uses a fixed synthetic dataset, records the machine size and concurrent load, and reports elapsed time and errors. If the run misses the agreed service target, the result is a defect or a decision for release ownership, not a reason to silently change the target after seeing the measurement. Repeat runs can help distinguish a stable bottleneck from environmental noise.

| Test choice | Main question | Suitable evidence | Important limitation |
|---|---|---|---|
| Manual functional | Can a person complete the required workflow? | Observed steps and expected outputs | Repeatability depends on clear procedure and tester judgment |
| Automated functional | Does a defined input produce the required result? | Test report and assertions | Only checks the cases and assertions that were written |
| Manual non-functional | Is the experience usable or understandable? | Notes from representative users | Subjective findings need context and consistent prompts |
| Automated non-functional | Does performance or capacity meet a threshold? | Timings, load profile, environment record | Results may not transfer to a different environment |

### Worked diagnostic: a manual check and a load result answer different questions

A receptionist completes one reminder workflow and confirms that the message wording is understandable. Separately, an automated run sends 200 synthetic requests and reports a 1.8-second 95th-percentile response time against an agreed 1.0-second target. The manual check gives useful evidence about human interpretation for one workflow; it does not establish capacity or response time under load. The automated measurement addresses a non-functional performance criterion, but it does not prove that the reminder text is clear or that every functional branch is correct. Preserve the request count, environment, measured percentile, and target with the result. If the run misses the target, repeat under a controlled profile and investigate before comparing environments or claiming a product-wide performance defect.

:::predict One receptionist approves the reminder wording, but an automated run of 200 synthetic requests measures 1.8 seconds at the 95th percentile against a 1.0-second target. What does each result establish?
The manual review provides usability or wording evidence for the tested workflow. The automated load run shows that the measured performance criterion was missed in its recorded environment. Keep the two findings separate and repeat the performance run under a controlled profile; neither result proves the other's question.
:::

:::warning Common pitfalls
- **Calling every automated check a functional test.** Automation describes execution; inspect the purpose to decide whether it checks behavior or a quality attribute.
- **Treating a manual walkthrough as proof of performance.** A person checking one record cannot represent a large concurrent workload.
- **Using a green test run as proof that no defects exist.** Record the scope and uncovered risks, then select additional cases based on impact.
- **Automating an unstable expectation.** Agree the expected behavior first, especially for rounding, dates, and locale-sensitive output.
- **Confusing type annotations with runtime validation.** Use explicit input checks when the application must reject invalid values.
:::

:::exam-lens Exam focus
- Distinguish the purpose of functional tests from non-functional tests.
- Select manual evaluation when human judgment about a workflow or presentation matters.
- Select automation for repeatable checks with clear expected results.
- Recognize that execution mode and test purpose are separate classifications.
- State what a test result demonstrates and what its scope leaves untested.
:::

## Summary

- Functional testing checks required behavior; non-functional testing checks a quality attribute.
- Manual and automated describe ways to execute or evaluate tests, not the behavior under test.
- Use measurable criteria for performance and other non-functional attributes.
- Python's `unittest` and `doctest` support repeatable automated checks for different kinds of evidence.
- A passing test applies only to the cases, data, environment, and assertions that were exercised.
