---
id: pcet-l-003
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.3
lang: en
title: Testing through the software development lifecycle
summary: Place useful checks early and repeat them as software moves from requirements to maintenance.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET Exam Syllabus (Python Institute)
  checked: '2026-12-13'
  expect:
  - Shift-Left Testing
  - continuous testing
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - test fixture
  - test runner
- url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
  title: Certified Tester Foundation Level (ISTQB)
  checked: '2026-12-13'
  expect:
  - Testing Throughout the Software Development Lifecycle
  - Waterfall, Agile, DevOps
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
A regional food distributor is replacing a spreadsheet process with a Python service that calculates delivery fees. The first release works for ordinary orders, but a late change to weekend surcharges causes a production billing discrepancy. The team needs a lifecycle in which requirements, code changes, and releases each receive suitable checks, instead of reserving all testing for the release week.
:::

## What you need to know

### Testing belongs throughout development

The software development lifecycle (SDLC) describes work from an initial need through design, construction, evaluation, release, and maintenance. Testing activities can occur throughout those stages. A tester does not need to wait for a finished interface. Reviewing a fee rule while it is written can expose an ambiguous requirement before a developer encodes the wrong interpretation. A small automated check can then protect the implementation while the rest of the service is built.

Testing provides feedback. It can show that a requirement is misunderstood, that a code change breaks prior behavior, or that a release behaves differently in its intended environment. A passing test is evidence about the cases exercised. It does not prove that every possible delivery, customer, time zone, or failure mode is correct. The team uses test results with reviews, monitoring, and operational judgment.

### Lifecycle approaches change timing and feedback

In a sequential or Waterfall approach, work is commonly organized into stages, and a larger formal test phase may follow implementation. This can make approvals and handoffs visible. It can also make a misunderstanding expensive to correct if users and testers see working software late. The PCET syllabus contrasts late-stage testing in Waterfall with continuous testing in Agile and automated testing through DevOps. These are useful distinctions, not claims that every project using a label follows one exact process.

Agile teams deliver in shorter increments and revisit requirements as they learn. Testing can accompany each increment: clarify acceptance examples, implement code, run focused checks, and ask stakeholders to review working behavior. DevOps extends collaboration across development and operations. Automated checks can run on a proposed change and during deployment, while operational feedback informs later changes. Automation makes frequent repetition practical, but people still need to decide which cases matter and interpret failures.

### Shift left without shifting responsibility away

Shift-left testing means introducing suitable testing activities earlier in the lifecycle. It does not mean testing only early. A requirement review may catch a missing rule before implementation. A unit test may catch a calculation boundary defect before integration. A deployment check may still be needed because a correct function can be configured incorrectly in production. Monitoring remains useful because tests cannot reproduce every real environment.

Earlier feedback often reduces rework because fewer downstream decisions depend on a faulty assumption. For example, an agreed example for a holiday surcharge can guide both implementation and later acceptance testing. If the example is wrong, the team can correct the requirement before several modules and reports depend on it. The exact cost of a late defect varies by project, so do not claim a universal multiplier. The practical point is that dependencies and release coordination make late discoveries harder to isolate.

### Test at more than one point

Different lifecycle points answer different questions. During requirements work, ask whether examples and acceptance conditions are clear. During design, examine data flows and failure handling. During implementation, run focused tests on changed functions. Before release, test the integrated service against representative user workflows and configuration. After release, investigate observed incidents and turn important discoveries into regression checks where practical.

A regression test checks that previously working behavior remains correct after a change. It is especially valuable for the weekend fee because a later tax or currency change might accidentally alter the calculation. A test suite should be repeatable enough that developers can run it locally and a team can run it in automation. Python's `unittest` supports test cases, shared fixtures, suites, and runners. Those building blocks help organize checks; they do not decide whether the selected cases cover the business risk.

| Lifecycle point | Example activity | Feedback sought |
|---|---|---|
| Requirement discussion | Review fee examples and exceptions | Is the expected behavior clear? |
| Implementation | Run focused `unittest` cases | Does the changed calculation behave as specified? |
| Integration and release | Exercise an order through the service | Do components and configuration work together? |
| Maintenance | Add a regression case for an incident | Does the fix prevent the observed recurrence? |

## How it works in practice

The team starts by turning the ticket into examples that can be discussed by a product owner, tester, and developer. Assume the approved rule is that weekend delivery adds 8 dollars, while weekday delivery adds no surcharge. A simple function isolates that rule:

```python
def delivery_fee(base_fee, is_weekend):
    if is_weekend:
        return base_fee + 8
    return base_fee
```

A Python 3 test checks both paths. The test name describes the expected behavior so a failure is useful in a test report.

```python
import unittest

from fees import delivery_fee

class DeliveryFeeTests(unittest.TestCase):
    def test_weekend_adds_surcharge(self):
        self.assertEqual(delivery_fee(12, True), 20)

    def test_weekday_has_no_surcharge(self):
        self.assertEqual(delivery_fee(12, False), 12)

if __name__ == "__main__":
    unittest.main()
```

Run the focused file with `python -m unittest`. The runner reports whether each test passed or failed. The team can run the same command after a local edit and automatically on a proposed change. If a later revision changes the function to add the surcharge on every order, the weekday test detects that regression. The test provides evidence for the two specified inputs. It does not establish that the rule covers holidays, refunds, or a fee boundary unless those cases are also discussed and tested.

The team then schedules checks around the lifecycle. A requirements review resolves whether the weekend rule applies to pickup orders. During implementation, the focused unit tests give quick feedback. An integration check exercises the order endpoint and confirms that the calculated fee reaches the invoice. Before release, a tester checks a representative order in the deployment configuration. After release, support staff monitor billing reports and report mismatches. If a production incident reveals that a time-zone conversion classified a local Saturday as Friday, the team records the case, fixes the behavior, and adds a regression test at the appropriate level.

The timing should reflect feedback value and cost. A pure calculation test is fast and can run often. A workflow involving a database or external payment system may take longer and need controlled test data. That does not make it less useful; it means the team chooses an appropriate place and frequency. Keep slow or environment-dependent checks visible so developers know what ran and what did not. A green fast suite should not be described as a complete release verification if integration checks were skipped.

For a sequential project, a formal test plan and final test phase may be important contractual controls. Shift-left work still helps: reviewers can examine requirements and test data before the implementation is declared complete. In an iterative project, a small feedback loop can repeat every increment. In a DevOps workflow, automated checks may be connected to change review and deployment. The same principle applies across approaches: align each check with a question, record its result, and feed discoveries into the next work item.

### Worked diagnostic: a late surcharge change needs feedback at several points

A delivery-fee change adds a weekend surcharge after the ordinary weekday examples were reviewed. The requirement says the surcharge applies only to eligible weekend routes, but the code merges the calendar check with the distance calculation. The team should review the rule and boundary examples before implementation, add focused tests for weekday and weekend inputs during the change, and run integration checks where a route record supplies the date and distance fields. A release-level workflow can confirm configuration and billing output, while monitoring can detect an unexpected post-release pattern. These checks occur at different lifecycle points and answer different questions. Moving a review earlier does not remove the need to verify the integrated release, and a late failure should feed a regression case into the next change.

:::predict The weekend surcharge change passes ordinary weekday unit examples, but the integration record may supply a timezone-aware timestamp and a route distance. What evidence should be added before release?
Review the eligibility rule and boundary examples, test weekday and weekend cases with controlled timestamps, and verify that the integration mapping supplies the intended date and distance. Then run the relevant release workflow and retain monitoring for unexpected billing results. An early unit pass alone does not establish correct field mapping or deployment configuration.
:::

:::warning Common pitfalls
- **Waiting for a feature-complete build.** Review requirements and examples while they are still changeable, then continue testing later.
- **Treating a passing unit suite as release proof.** Check integration, configuration, and user workflows that the unit cases do not exercise.
- **Automating unclear requirements.** Agree on expected examples first so automation does not preserve a mistaken interpretation.
- **Equating Agile with no planning.** Iterations still need explicit goals, test conditions, and review of results.
- **Assuming automation replaces collaboration.** Developers, testers, operations staff, and product owners contribute different context.
:::

:::exam-lens Exam focus
- Compare late-stage testing with continuous testing across lifecycle approaches.
- Explain how early feedback can reduce rework without claiming that testing proves defect absence.
- Select checks that fit requirements, implementation, integration, release, and maintenance work.
- Describe how automation supports repeated feedback while human review remains necessary.
:::

## Summary

- Testing can begin during requirements and design and continue through maintenance.
- Waterfall, Agile, and DevOps commonly organize testing feedback at different points and cadences.
- Shift-left adds earlier feedback; it does not remove later integration or operational checks.
- Python `unittest` provides repeatable test cases and runners for automated checks.
- A test result applies to exercised cases, so teams must choose cases that match their risks.
