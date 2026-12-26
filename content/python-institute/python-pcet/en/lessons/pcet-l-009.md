---
id: pcet-l-009
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.5
lang: en
title: Build test documentation that supports a release decision
summary: Turn a test basis into traceable cases, execution records, and a clear defect report.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/unittest.html#organizing-test-code
  title: Organizing test code (Python unittest)
  checked: '2026-12-13'
  expect:
  - setUp()
  - tearDown()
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
A regional utility is replacing a meter-reading import used by its billing team. The release ticket says the import must reject malformed dates and preserve valid readings, but the test report only says “all checks passed.” The release manager needs evidence showing what was tested, with which data, and what happened when a check failed.
:::

## What you need to know

### Documentation starts with a test basis

A test basis is information used to derive tests. It can include a requirement, interface contract, risk assessment, design note, or defect history. A test condition is a behavior or property that needs examination. A test case makes that condition executable by stating setup, inputs, actions, and expected results. A test procedure orders cases or describes how a tester carries them out. These terms describe different levels of detail, even when a small team records them in one file.

For the meter import, “reject malformed dates” is too broad to reproduce a result. Break it into conditions such as an impossible day, an absent date, and an accepted leap day. Give each condition a case identifier and link it to the requirement or risk that motivated it. A useful case states the input row, any required account setup, the operation to run, the expected response, and the expected persistent effect. A tester should not have to infer whether rejection means an error message, a skipped row, or a failed batch.

### Traceability and useful records

Traceability connects test basis items to conditions, cases, and results. It supports impact analysis: when the date parser changes, the team can find related checks. It also exposes requirements with no test evidence and cases that have no clear purpose. Traceability does not prove quality by itself. A link can point to a weak case, so reviewers still judge whether the test challenges meaningful behavior.

An execution record captures the case version, build or source revision, environment, test data reference, actual result, status, timestamp, and tester or automation run. Record failures with enough detail to reproduce them. Include relevant input values, observed output, and a sanitized log excerpt. Do not copy real customer records or secrets into a report. A defect report should identify the mismatch between expected and actual behavior, the conditions under which it occurred, impact, and evidence. Avoid presenting a guess about root cause as a confirmed fact.

Keep identifiers stable when a case is revised, and retain the revision history so a report can be interpreted later. If the expected behavior changes because a requirement was clarified, record that decision and update the case before the next run. Otherwise, a result can look like a regression when the oracle itself changed. Where a spreadsheet or test management system stores these records, agree on required fields and status meanings so teams do not use “blocked,” “not run,” and “failed” interchangeably.

### Test cases, fixtures, and runners in Python

Python's `unittest` framework separates a test case from the runner that executes and reports it. A test case commonly subclasses `unittest.TestCase`; methods beginning with `test` are discovered as checks. A fixture prepares shared conditions and may clean them up. `setUp()` runs before each test method and `tearDown()` runs afterward. This can prevent a failed assertion from leaving temporary state behind, provided cleanup is placed in the right lifecycle method.

Assertions express the expected result in a form the runner can report. `assertEqual` compares values, while `assertRaises` checks that a particular exception occurs. A plain `assert` in test code may stop execution, but framework assertions generally provide clearer test reporting. Keep one primary behavior per test so that a failure points to a specific expectation. Names such as `test_rejects_impossible_day` communicate the case condition better than `test_4`.

### Comparing common records

| Record | Main question it answers | Useful contents |
|---|---|---|
| Test case | What should be checked and how? | Preconditions, input, action, expected result |
| Execution record | What happened in this run? | Build, environment, actual result, status |
| Defect report | What failed and how can it be reproduced? | Impact, steps, evidence, expected versus actual |
| Test summary | What does the release owner need to decide? | Scope, results, open risks, recommendation |

A summary should distinguish completed checks from planned or blocked checks. “Passed” has meaning only when scope is stated. If a third-party billing endpoint was unavailable, report the limitation and the compensating evidence. Do not silently count a skipped integration test as a pass.

## How it works in practice

Suppose the import function accepts a sequence of rows and returns accepted readings. A focused test can document one boundary condition:

```python
import unittest
from datetime import date


def parse_day(value):
    year, month, day = (int(part) for part in value.split("-"))
    return date(year, month, day)


class TestMeterDate(unittest.TestCase):
    def test_rejects_impossible_day(self):
        with self.assertRaises(ValueError):
            parse_day("2026-02-30")


if __name__ == "__main__":
    unittest.main()
```

The case is reproducible because it names the input and expected exception. A companion case should cover a valid date and check the returned value. The ticket link belongs in the case record or test management system, not in an assertion message that can drift. If parsing requires a temporary database, create the fixture in `setUp()` and close it in `tearDown()` or a context manager so cleanup still happens after a failure.

Run the test module from the project root and retain its output with the revision identifier:

```text
python -m unittest -v test_meter_dates.py
```

The verbose runner names each discovered method and reports failures. The command alone is not a complete record. Capture the Python version, relevant configuration, and test data version in the pipeline metadata. If the run depends on a service, note whether it was real, local, or simulated. A clean local run cannot establish that the production database has the same schema.

For each requirement, keep a small traceability row such as `REQ-DATE-04 -> TC-DATE-07 -> run 1842`. The case description holds the input and expected result; the execution record holds what build 1842 actually did. If a run fails, open a defect with the exact input and sanitized output. When the fix arrives, rerun the failing case and the related boundary cases. Preserve the earlier failed result rather than overwriting it, because the history explains why the fix was made.

:::predict Meter case `TC-DATE-07` expects `2024-02-29` to be accepted, but run 1842 records only “passed” and omits the build revision and actual value. Can this record support traceability, and what must be added?

**Answer:** Not yet. Link the case to its requirement, record the build and environment, and capture the actual accepted value so another reviewer can interpret and reproduce run 1842.
:::

:::warning Common pitfalls
- **Writing vague cases.** State a concrete input, action, and observable expected result.
- **Recording only a pass count.** Preserve scope, build, environment, and failure evidence.
- **Treating a requirement link as proof.** Review the case quality and its actual execution.
- **Marking blocked tests as passed.** Report skipped coverage and the release risk plainly.
- **Putting sensitive data in evidence.** Use synthetic inputs and sanitized logs.
:::

:::exam-lens Exam focus
- Distinguish test conditions, cases, procedures, results, and summaries.
- Explain why traceability helps evaluate coverage and change impact.
- Identify the evidence needed to reproduce a test failure.
- Recognize how `unittest` cases, fixtures, assertions, and runners contribute to execution records.
:::

## Summary

- Derive cases from a test basis and make each expected result observable.
- Trace requirements or risks to cases and execution records.
- Record revision, environment, actual result, and failure evidence.
- Keep defects factual, reproducible, and free of sensitive data.
- Report scope and blocked work so a release decision reflects real evidence.
