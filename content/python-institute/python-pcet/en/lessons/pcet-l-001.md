---
id: pcet-l-001
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.1
lang: en
title: Testing gives evidence about behavior, not proof of perfection
summary: Use requirements, checks, and risk to learn what software does while recognizing the limits of finite tests.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - Define software testing as the process of verifying that software meets its intended requirements
  - impossibility of proving the absence of all defects
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - test case is the individual unit of testing
  - test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - executes those sessions to verify that they work exactly as shown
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
A regional food distributor changes the Python service that calculates delivery fees. A release passed its usual examples, but an order just outside the tested distance range was charged incorrectly. The service owner asks the test analyst to explain what the existing checks establish, what they missed, and what evidence should be added before the next release.
:::

## What you need to know

### Testing compares observed behavior with a criterion

Software testing is a set of activities used to evaluate a work product and determine whether it satisfies stated requirements. The work product may be a running program, a component, a configuration file, or documentation. A test supplies conditions or inputs, observes a result, and compares that result with a criterion. For the delivery service, a requirement might say that a local order under a stated distance threshold receives a fixed fee. A test can calculate the result for a chosen order and compare it with the expected fee.

The criterion matters. If an analyst writes an expected value from the implementation rather than from the approved fee policy, the test may preserve the same mistake as the code. A test can execute perfectly and still provide weak evidence when the expected result is wrong, the relevant requirement is absent, or the input does not represent a meaningful boundary. Test design therefore starts by understanding the intended behavior and identifying how the result can be observed.

A defect is a flaw in a work product. A failure is an observed event in which a system does not perform as expected. Testing can reveal defects by causing a failure, but not every defect causes a visible failure in every execution. A defect may require a particular input, sequence, environment, or timing condition. A passing run means that the selected checks passed under the conditions exercised. It does not mean every possible state was examined.

### Testing supports decisions and reduces uncertainty

Testing informs decisions such as whether a change is ready for release, a fix addresses a reported problem, or more investigation is needed. It can reveal mismatches and provide feedback about quality. Repeating checks after a change can expose regressions, where working behavior breaks.

Testing also has a preventive role. A team that clarifies requirements, reviews examples, and tests a small change before integration may discover ambiguity or a faulty assumption before it reaches customers. This does not make testing a guarantee against failure. It makes feedback arrive earlier, when diagnosis and correction can be less disruptive. The value comes from relevant checks and action, not raw test counts.

Python's `unittest` provides test cases for specific responses to particular inputs. Fixtures can prepare shared conditions and perform cleanup. Suites group checks, and runners execute them and report results. These roles organize repeatable evidence. A green summary reports only the tests run, not undescribed behavior.

### Finite testing has clear limits

Programs often accept many possible inputs and can interact with different data, users, devices, and external services. Even a small function may have far more possible input combinations than a team can test individually. Testing every possible input is usually impractical, and testing cannot prove the absence of all defects. That limitation is not a reason to skip tests. It is a reason to select cases based on requirements, risk, boundaries, and likely usage.

A test suite is also limited by its oracle, the way it decides what result is correct. If an expected result is copied from a faulty spreadsheet, automated checks may consistently confirm the wrong fee. If a check only asserts that the function does not crash, it may miss a plausible but incorrect amount. Analysts should ask both whether the program ran and whether the observed behavior met a trustworthy criterion.

Tests can be too narrow, stale, or poorly isolated. A test that passes only because another test initialized global state may fail when run alone. A test using a live payment or dispatch service may be slow and unpredictable. A test for one successful case may not explore invalid data, threshold values, or failure responses. Good test evidence records relevant scope and conditions so readers do not overgeneralize a passing result.

### Use risk to select useful checks

When time is limited, prioritize behavior whose failure would have the largest impact or is more likely to fail. For a delivery fee service, overcharging every customer has a direct financial and trust impact. A rare formatting defect in an internal debug message may have lower immediate impact. Consider impact, likelihood, exposure, and the cost of detecting a problem after release. These factors help select high-value tests; they do not mathematically prove that untested areas are safe.

Testing can be static or dynamic. Static testing examines a work product without running the program, for example by reviewing a requirement or reading code. Dynamic testing executes software and observes behavior. Both provide different evidence. A review may catch an unclear formula before execution, while a test run can demonstrate the actual output for a selected input. Neither method alone covers every risk.

| Activity | What it examines | Example evidence | Main limit |
|---|---|---|---|
| Requirement review | Intended behavior before implementation | Ambiguous distance threshold identified | Does not show the running code behaves correctly |
| Code review | Source and implementation choices | Incorrect rounding expression spotted | May not reveal runtime interactions |
| Dynamic test | Executed behavior under selected conditions | Fee for a boundary order matches policy | Covers only chosen conditions and inputs |
| Production monitoring | Real service behavior after release | Unexpected fee distribution detected | Usually observes impact after exposure begins |

## How it works in practice

The analyst first obtains the approved fee policy and records the relevant boundaries. Suppose a local route up to and including 10 km costs 5 units, and a longer local route costs 8 units. The function receives a numeric distance and returns a fee. The examples below use `unittest` and can be saved as `test_fees.py` beside `fees.py`.

```python
import unittest
from fees import delivery_fee

class DeliveryFeeTests(unittest.TestCase):
    def test_short_route(self):
        self.assertEqual(delivery_fee(4.0), 5)

    def test_threshold_is_included(self):
        self.assertEqual(delivery_fee(10.0), 5)

    def test_just_over_threshold(self):
        self.assertEqual(delivery_fee(10.1), 8)

if __name__ == "__main__":
    unittest.main()
```

Run the file with `python3 test_fees.py`. The runner discovers methods beginning with `test`, executes each case, and reports failures against the assertions. The exact-threshold and just-over-threshold cases matter because a condition such as `distance < 10` differs from `distance <= 10`. One ordinary value such as 4 km would not distinguish those implementations.

Before trusting the suite, confirm that the policy really says “up to and including 10 km.” If that wording is unresolved, record the question and get a product owner to decide. Do not silently choose an interpretation in the expected result. The test should encode an accepted criterion, and the requirement should remain traceable to the check.

A useful development sequence is to identify the requirement, choose representative and boundary inputs, define expected results independently, run the checks, investigate failures, and repeat relevant tests after a correction. For a reported overcharge, preserve the failing input and expected fee as a regression case. Then add nearby values on both sides of the boundary. This gives durable evidence that the specific defect no longer appears in those conditions.

Note what was not covered. The three checks do not test negative distances, nonnumeric inputs, currency conversion, database availability, or concurrent orders. Those may be important, but their priority depends on the system contract and risk. A summary such as “three fee rules passed for numeric local routes” is more accurate than “the service is defect-free.”

### Worked diagnostic: the boundary case contradicts the approved fee rule

The approved policy says a local route up to and including 10 km costs 5 units. A release check for 4 km passes, but a reproduced order at exactly 10 km returns 8. The likely defect is a strict comparison such as `distance < 10` where the criterion requires `distance <= 10`. The test failure is the observed mismatch between actual and expected behavior. Before editing code, verify that the policy wording is approved and that the input uses the same units and route category. Then preserve the exact-threshold case as a regression check and add a nearby case on the other side. The two results provide stronger evidence than a single ordinary route, but they still do not cover invalid distances, currency conversion, or unrelated delivery rules.

:::predict The approved rule assigns 5 units to local routes at or below 10 km. A reproduced input of exactly 10 km returns 8, while a 4 km check passes. What should the analyst verify and test next?
Confirm the approved inclusive boundary and that the input is a numeric local distance in kilometres. Preserve 10 km as a regression case, then test just above the threshold, such as 10.1 km, against the independently stated 8-unit result. The ordinary 4 km pass does not distinguish `<` from `<=`.
:::

:::warning Common pitfalls
- **Treating a passing suite as proof.** State which behavior and conditions were checked, then identify material gaps.
- **Writing expected values from the implementation.** Derive expectations from an approved requirement or independent calculation.
- **Testing only typical inputs.** Include boundaries and representative invalid or unusual inputs when the contract defines them.
- **Counting cases as a quality score.** Review relevance, independence, and expected results instead of pursuing a large raw count.
- **Ignoring static evidence.** Review requirements and source as well as running checks when each method can find different problems.
:::

:::exam-lens Exam focus
- Explain how testing compares actual or observed behavior with a criterion.
- Recognize testing's feedback, defect-detection, and preventive contributions.
- Explain why passing tests cannot establish that all defects are absent.
- Choose boundary and risk-relevant cases rather than relying only on common inputs.
:::

## Summary

- Testing evaluates behavior or other work products against stated criteria.
- Useful evidence depends on sound requirements, inputs, observations, and expected results.
- Testing supports release and investigation decisions but does not prove defect absence.
- Finite test selection should reflect boundaries, likely use, and potential impact.
- Static review and dynamic execution provide different kinds of evidence.
