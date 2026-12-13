---
id: pcet-l-004
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.4
lang: en
title: Prioritize tests by product risk
summary: Compare failure likelihood and impact to direct limited test effort toward consequential behavior.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET Exam Syllabus (Python Institute)
  checked: '2026-12-13'
  expect:
  - high-risk areas
  - prioritizes early testing
- url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
  title: Certified Tester Foundation Level (ISTQB)
  checked: '2026-12-13'
  expect:
  - Risk Management
  - impact of risk on testing
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - specific response to a particular set of inputs
  - test case
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A small clinic uses a Python scheduling service to assign appointments. A recent update touched both a rarely used report heading and the code that prevents two patients from receiving the same room at the same time. The team has one day for regression testing and must decide which behavior to examine first and what evidence is enough to release safely.

## What you need to know

### Risk is a reason to prioritize

A product risk is a possibility that a product may fail in a way that matters to users or the organization. Testing cannot examine every input and environment in unlimited detail. Risk-based testing uses an understanding of potential harm and the chance of a problem to select and order test work. A likely defect with minor consequences can matter. A less likely failure with severe consequences can also deserve attention.

A practical discussion considers at least two dimensions: likelihood and impact. Likelihood asks how plausible a failure is in context. Recent code changes, complex logic, unclear requirements, and a history of defects can raise concern. Impact asks what happens if the behavior fails. Patient safety, privacy, missed appointments, financial loss, and service interruption are examples of consequences that an organization may weigh. These judgments depend on the product and its users. Avoid presenting a simple numeric score as an objective truth when its inputs are estimates.

### Turn risks into test conditions

A risk statement should describe a possible failure and its consequence. “Scheduling is risky” is too broad to guide a test. “Two appointments can be assigned to the same room in overlapping time intervals, causing patients to be turned away” identifies behavior and impact. The team can then define conditions: same start time, partial overlap, adjacent appointments, different rooms, and a cancellation followed by reuse.

A risk can also involve a requirement or environment. If daylight-saving changes affect appointment times, include the relevant timezone transition in the test design. If only one clinic uses a particular room type, review whether test data includes it. The purpose is to make the reasoning visible enough for another person to question assumptions and identify gaps.

Prioritization does not mean testing only the highest-ranked feature. It means sequencing work so that severe, plausible failures receive attention early, while preserving enough time for broad checks and known release requirements. A lower-impact report can still have a contractual acceptance criterion. Record deferred testing and its reason rather than letting an untested area disappear from the handoff.

### Risk changes as the product changes

Risk is contextual and can change after new evidence. A defect report may reveal that a supposedly rare path is common. A redesign may reduce one failure mode and introduce another. New users, integrations, data sources, or legal obligations can change the impact of a defect. Therefore, a test strategy should be revisited rather than copied unchanged from an earlier release.

Testing also has limits. Passing selected checks cannot establish that no defect exists. The team can reduce uncertainty by choosing informative cases and reviewing the evidence, but unknown interactions remain possible. Monitoring, support feedback, incident review, and exploratory testing can reveal issues not anticipated by the original test set. When a defect is found, the team should ask whether the same underlying condition exists elsewhere and whether an additional regression check is useful.

### Balance evidence and effort

Test effort includes more than execution time. Preparing accounts, creating realistic data, coordinating with a clinical user, and diagnosing a failure all consume resources. A simple test may provide strong evidence cheaply; a broad end-to-end test may be slower but validate important component interactions. The team should select a mix that fits the risk and release context.

For Python code, a `unittest` case can make a specific input and expected response repeatable. Unit tests are useful for rules such as interval overlap. They do not alone prove that the database transaction, API request, and user interface preserve that rule together. Higher-level checks can address those interactions. Risk determines which behaviors need which level of evidence; it does not prescribe one test type for every system.

| Risk characteristic | Example in scheduling | Testing response |
|---|---|---|
| High impact, plausible | Conflicting room assignments | Prioritize boundary and overlap cases, then integration behavior |
| High impact, less common | Time change alters appointment order | Add targeted timezone scenarios and review date handling |
| Lower impact, frequent | Report heading is truncated | Check representative output and keep the result visible |
| Unknown or changing | New clinic data format | Explore realistic data and update risk assumptions |

## How it works in practice

The clinic team records its concern before selecting cases. The overlap rule is that two appointments in the same room cannot occupy overlapping intervals. Adjacent appointments are permitted. A compact helper expresses the interval condition, assuming valid start and end values:

```python
def overlaps(start_a, end_a, start_b, end_b):
    return start_a < end_b and start_b < end_a
```

A focused Python 3 test covers an overlap and an adjacent boundary:

```python
import unittest

from scheduling import overlaps

class OverlapTests(unittest.TestCase):
    def test_partial_overlap_is_rejected(self):
        self.assertTrue(overlaps(9, 10, 9.5, 10.5))

    def test_adjacent_appointments_do_not_overlap(self):
        self.assertFalse(overlaps(9, 10, 10, 11))

if __name__ == "__main__":
    unittest.main()
```

These tests evaluate the helper for selected numeric intervals. The scheduling service must still validate inputs and apply the result consistently when it reserves a room. The team identifies additional cases from the risk statement: equal start times, one interval contained in another, different rooms, and a cancellation before reassignment. The first release check should focus on the severe collision risk because it can deny care and the touched logic is central to room assignment.

Next, the tester asks how the helper is used. An integration test can submit two appointments through the service and confirm that the second conflicting reservation is rejected, while an adjacent reservation succeeds. Test data should use an isolated database or a controlled test fixture, not live patient records. The test should also verify the outcome that users see, such as a clear conflict message. A lower-level passing test does not show that the API or persistence layer handles the same decision correctly.

The report heading receives a proportionate check. The change is small and the impact is limited, so a representative output check may be enough, unless an accessibility or contractual requirement raises its importance. The team records that decision. If the heading is used in a legally required patient notice, the impact assessment changes and a more formal review may be warranted.

Before release, the team reviews what ran, what failed, what was blocked, and what remains untested. If the overlap integration environment was unavailable, the release decision should state that evidence gap and who accepted it. Do not mark the risk resolved because a test was written but never executed. If a collision defect appears in production later, examine similar paths, update the risk assessment, and add tests that represent the observed behavior without using confidential incident data.

Risk prioritization is not a substitute for the product's required acceptance criteria or safety process. It is a way to make finite test effort deliberate. A short list of documented risks, selected conditions, results, and remaining gaps is more useful than an unexplained claim that “regression passed.” Reassess the list when requirements, code, deployment context, or incident evidence changes.

## Common pitfalls

- **Ranking by code size alone.** Consider user and business consequences alongside complexity and change history.
- **Treating a score as precise measurement.** Explain assumptions and use the score to support discussion, not hide judgment.
- **Testing only the top risk.** Keep required acceptance checks and a sensible breadth of regression coverage.
- **Calling a risk closed after writing a test.** Confirm execution and interpret the result in context.
- **Reusing last release's priorities automatically.** Review risks when features, users, data, or operational conditions change.

## Exam focus

- Distinguish likelihood of failure from impact if failure occurs.
- Convert a broad concern into a specific failure condition and consequence.
- Prioritize test effort while recording deferred checks and remaining uncertainty.
- Explain why a passing set of selected tests cannot prove the absence of all defects.

## Summary

- Risk-based testing directs early effort toward plausible failures with meaningful consequences.
- Clear risk statements help testers derive useful test conditions.
- Test level and depth should match the behavior and evidence needed.
- Priorities change as code, context, requirements, and incident evidence change.
- Record what was tested and what remains uncertain so release decisions are informed.
