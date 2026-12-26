---
id: pcet-l-008
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.4
lang: en
title: Run a structured testing process from risk to report
summary: Turn a change request into traceable test conditions, executable checks, defect decisions, and a concise
  completion report.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - sharing of setup and shutdown code for tests
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - executes those sessions to verify that they work exactly as shown
  - regression testing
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
A city library is changing its Python job that imports nightly membership updates from branch offices. The change adds a rule that suspended accounts must not receive renewal notices, while malformed dates must be reported for correction. The release manager needs evidence that the requirement was understood, the right cases ran, failures were handled, and the release decision can be reconstructed later.
:::

## What you need to know

### Start with a test basis

A structured testing process begins with something that can be checked. The test basis may be a requirement, interface contract, design, code change, or operational risk. Read it and resolve ambiguity before writing expected results. “Do not contact suspended members” needs a definition of suspended status, a decision about records that omit status, and a clear point at which the notice is suppressed. A test cannot settle a policy question that the requirement leaves open.

From the test basis, derive test conditions. A condition is a behavior or characteristic that needs examination. For the library import, conditions include valid active membership, suspended membership, a missing status, a malformed date, duplicate input, and a file with no records. Select data that makes each condition observable. Expected outcomes should be explicit, including whether the job imports a record, skips it, emits a validation message, or fails the batch.

Then design and implement the checks. A test case records the setup, input, action, expected result, and actual result. In Python, `unittest.TestCase` methods can check concrete inputs and outputs. Fixtures provide preparation and cleanup when needed, such as a temporary input directory. A test suite groups cases for a related run, while a test runner executes them and reports outcomes. Those framework concepts support a process, but they do not replace the human decisions about scope, priority, and acceptable risk.

### Execute, compare, and report

Run tests in a controlled environment and preserve enough context to reproduce failures. Record the code revision, relevant test command, environment assumptions, and outcome. Compare actual behavior with the expected result. A failure is evidence of a mismatch, not automatically proof that the implementation is wrong. The expected result may be stale, the fixture may be invalid, or the environment may differ from the documented setup. Investigate and record the disposition rather than silently changing the expectation to make the run green.

When a check finds a defect, describe its impact, reproducible inputs, and observed result. Assign a decision through the team's issue or release workflow. After correction, rerun the failing test and relevant regression checks. A regression test should preserve the behavior that previously failed so that the same defect is more likely to be detected if it returns. A passing test run provides evidence for the tested conditions; it does not prove that no defect exists in untested behavior.

### Use risk and coverage deliberately

Testing has limits. Time is finite, combinations of inputs can be large, and tests operate on models of expected behavior. Prioritize conditions by impact and likelihood. A wrong renewal notice may expose private information and harm trust, so suppression behavior deserves direct checks. A cosmetic ordering difference in an internal report may be lower priority. Risk priority influences selection and depth, but high risk does not make an untested requirement safe.

Coverage can help identify code that was not exercised, but execution coverage is not the same as requirement coverage or correctness. A test can execute a line while asserting the wrong result. Traceability links requirements or risks to conditions and test cases, then links results and defects back to them. This makes gaps visible during review and supports a defensible release decision.

### Keep test evidence useful

Documentation should be concise enough to maintain and specific enough to act on. Keep test names aligned with behavior. Separate expected results from observed results. Link a failure to its input, revision, and defect record. Avoid maintaining a second manual test record that contradicts the executable test suite. For exploratory checks, record the goal, data used, observations, and issues found because they may not be represented by a repeatable automated test.

Python's `doctest` is useful when examples in docstrings or text are part of the promised behavior. It executes interactive examples and checks that observed output matches the displayed result. It can provide regression protection for published usage examples. It is not a general substitute for tests of database state, security boundaries, concurrency, or all possible inputs. Choose a method because it answers the test condition, not because it is easy to automate.

## How it works in practice

For the membership change, first confirm with the service owner that missing status means “do not send” or another explicit rule. Suppose the approved rule is that only active members receive notices; suspended or unknown status is suppressed, and malformed dates are rejected into a review report. Create a compact table of conditions and outcomes, then implement representative cases.

```python
import unittest


def should_send_notice(record: dict) -> bool:
    return record.get("status") == "active"


def parse_joined_on(value: str):
    from datetime import date
    return date.fromisoformat(value)


class TestRenewalRules(unittest.TestCase):
    def test_active_member_can_receive_notice(self):
        self.assertTrue(should_send_notice({"status": "active"}))

    def test_suspended_member_is_suppressed(self):
        self.assertFalse(should_send_notice({"status": "suspended"}))

    def test_unknown_status_is_suppressed(self):
        self.assertFalse(should_send_notice({}))

    def test_malformed_date_is_rejected(self):
        with self.assertRaises(ValueError):
            parse_joined_on("31/13/2026")


if __name__ == "__main__":
    unittest.main()
```

This example tests a narrow decision rule and Python's date parser behavior. The production import job still needs checks for reading the file, producing a review report, and interacting with the notice service. Do not infer that a `ValueError` automatically creates the correct report. Add a test at the importer boundary that supplies a bad row and checks the actual reported record, and a controlled integration check that verifies a suppressed member never reaches the notification adapter.

A practical sequence for the release is:

1. Review the approved requirement and list assumptions that need an owner decision.
2. Identify risk-bearing conditions and expected outcomes before implementation.
3. Prepare independent test data for active, suspended, missing-status, duplicate, empty, and malformed-date records.
4. Run focused unit checks, then importer and adapter integration checks, then the agreed full import path.
5. Compare actual with expected results, investigate failures, and create defect records with reproduction details.
6. Rerun corrected cases and the relevant regression set on the release candidate.
7. Report the revision, commands, environment, outcomes, known limitations, unresolved risks, and release decision.

### Compare process artifacts

| Artifact | Question it answers | Example for this change |
|---|---|---|
| Requirement or test basis | What behavior is expected? | Only active members may receive notices |
| Test condition | What behavior needs examination? | Missing status is suppressed |
| Test case and data | How is the condition exercised? | A record without `status` produces no notice |
| Result and defect record | What happened and what needs action? | Importer forwarded an unknown status |
| Completion report | What evidence supports the decision? | Candidate revision, test run, failures, open risks |

### Decide when evidence is sufficient

A completion report should state scope rather than claim absolute quality. If a test remains blocked, identify the affected behavior and the mitigation or decision owner. The release decision may accept residual risk, postpone deployment, or require another check. Preserve the reasoning and command for later review.

:::predict The approved library rule suppresses notices for suspended or unknown members. In the run record, the unknown-status case is marked passed, but the adapter log shows a call for that member. What should the release reviewer conclude and request next?

**Answer:** The case failed despite its “passed” label. Preserve the log and revision, correct the expected-versus-actual record, and investigate the importer-to-adapter path before accepting the release.
:::

:::warning Common pitfalls
- **Starting with test code before clarifying the rule.** Resolve missing or conflicting requirements with the owner, then record the expected outcome.
- **Treating a green run as proof of correctness.** Report the conditions exercised and the limits of the evidence.
- **Changing an expected result after a failure without review.** Confirm whether the requirement or implementation changed and preserve the decision.
- **Recording only pass or fail.** Include revision, scope, command, environment, and failure references needed to reproduce the result.
- **Counting executed lines as requirement coverage.** Map tests to behaviors and risks, then use code coverage only as a separate diagnostic.
- **Putting real personal records in test fixtures.** Use synthetic data unless a controlled process explicitly requires otherwise.
:::

:::exam-lens Exam focus
- Move from requirements and risks to conditions, cases, execution, evaluation, and reporting.
- Distinguish expected results from observed results and investigate mismatches.
- Explain how defect retesting and regression testing support a changed build.
- Use traceability and coverage as aids while recognizing their limits.
- Select `unittest` or `doctest` according to the behavior that needs evidence.
:::

## Summary

- A test process turns a test basis into conditions, cases, execution, evaluation, and a report.
- Clear expected outcomes depend on resolving ambiguous requirements before execution.
- A test runner reports results, while people prioritize risk and decide what evidence is adequate.
- Retesting checks a correction; regression checks look for unintended effects on existing behavior.
- Coverage and passing results support a decision but cannot establish absence of defects.
- Useful records connect the requirement, revision, test data, result, and any defect disposition.
