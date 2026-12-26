---
id: pcet-l-021
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.5
lang: en
title: Designing black-box tests from observable behavior
summary: Derive equivalence classes and boundary tests from a public input contract, then check outputs without
  relying on implementation details.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - assertEqual()
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - then executes those sessions to verify that they work exactly as shown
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
A small payroll provider receives a ticket after a customer reports that a shift exactly eight hours long was charged the overtime rate. The function is maintained by another team, and the tester has its published rules but not its internal design. The task is to expose the behavior defect with tests that remain useful if the implementation is rewritten.
:::

## What you need to know

### Start with the contract

Black-box testing selects inputs and evaluates externally visible results. The design begins with a contract: accepted input domain, output meaning, error behavior, and relevant side effects. A contract may come from a requirements page, API schema, user story, or approved business rule. Do not infer a requirement from what the current code happens to do. That would make a defect part of the test oracle.

For the payroll example, assume the approved rule is: a non-negative number of hours earns the base rate through eight hours, and hours above eight earn overtime at 1.5 times the base rate. The input is a number of hours and a base hourly rate. The observable result is gross pay rounded to cents. Invalid negative values are rejected with `ValueError`. These statements define what to test. They do not dictate whether the code uses a loop, a conditional, or a decimal library.

The expected result is called the oracle. An oracle can be an independently calculated value, a documented invariant, a reference implementation, or an explicitly approved expected error. If expected values are copied from the program under test, the test may simply confirm the same defect twice. Keep calculations transparent and small enough for a reviewer to verify.

### Partition the input space

Equivalence partitioning groups inputs expected to follow the same rule. A representative from each class can reveal a class-wide error, but one sample does not prove every member behaves correctly. For hours, useful classes include negative hours, values between zero and eight, exactly eight, and values greater than eight. Rates may also need classes if the contract constrains them, such as zero or negative rates. Do not invent restrictions absent from the contract.

Boundary value analysis focuses on transitions between classes. The important points are just below a boundary, at it, and just above it. For the eight-hour cutoff, test 7.99, 8, and 8.01 hours when the system supports hundredths of an hour. If input is limited to whole minutes, choose the nearest valid minute on each side instead. Boundary tests find off-by-one comparisons such as `>` replaced by `>=`.

Combinations matter too. A zero rate with overtime hours may be valid and should still yield zero pay. A very large input may reveal overflow or an undocumented limit, but only test values inside the supported range unless robustness beyond the contract is explicitly required. Pairwise testing can reduce combinations when many independent fields exist, but it does not replace tests for critical interactions.

### Choose techniques deliberately

Decision table testing is useful when several conditions combine. For example, a discount may depend on membership and purchase amount. List the conditions and expected action for each meaningful combination. State transition testing is more appropriate for a workflow whose next valid action depends on its current status. Classification trees or pairwise combinations can help when input dimensions multiply. Each technique is still grounded in the requirement and a test oracle.

A test case should be specific enough to diagnose failure: name the input, expected result, and requirement it covers. `test_overtime_starts_above_eight_hours` tells a maintainer what rule failed. A test named `test_pay_3` does not. Keep tests independent where practical so one failed setup does not obscure results for unrelated cases. Python's `unittest` describes a test case as checking a specific response to particular inputs and provides assertion methods to express expected results.

Black-box tests do not mean testers must avoid reading source in every situation. They mean the expected behavior is selected from external requirements, not from code structure. Source inspection can help identify missing scenarios or explain a failure, while the tests remain valid after refactoring.

## How it works in practice

The payroll team exposes a small function. The following example implements the assumed contract. Its tests use representative equivalence classes and values around the threshold. Run the file with Python 3; `unittest` discovers methods whose names begin with `test`.

```python
import unittest


def gross_pay(hours, rate):
    if hours < 0 or rate < 0:
        raise ValueError("hours and rate must be non-negative")
    regular = min(hours, 8)
    overtime = max(hours - 8, 0)
    return round(regular * rate + overtime * rate * 1.5, 2)


class GrossPayTests(unittest.TestCase):
    def test_below_threshold(self):
        self.assertEqual(gross_pay(7, 20), 140.00)

    def test_at_threshold(self):
        self.assertEqual(gross_pay(8, 20), 160.00)

    def test_above_threshold(self):
        self.assertEqual(gross_pay(10, 20), 220.00)

    def test_negative_hours_are_rejected(self):
        with self.assertRaises(ValueError):
            gross_pay(-1, 20)


if __name__ == "__main__":
    unittest.main()
```

The above-threshold result is independently checkable: eight regular hours produce 160, and two overtime hours produce 60. The test at exactly eight is especially important. A defect that applies overtime at eight could still pass a test using only six and ten hours if the latter calculation happens to be implemented with an independent error that masks the transition. Tests should isolate rules as much as possible.

For a real defect report, retain the input, expected result, actual result, environment, and reproduction steps. A concise report might say that `hours=8, rate=20` should produce `160.00` under policy PAY-17 but returned `170.00` on Python 3. Include the test output, not a guess about which line caused the issue. The developer can then investigate the implementation while the requirement remains clear.

### Compare test design choices

| Technique | Useful when | Example in this case | Main limitation |
|---|---|---|---|
| Equivalence partitioning | Inputs follow distinct rules by class | Negative, regular, overtime hours | Representatives do not cover every value |
| Boundary value analysis | Behavior changes at a threshold | 7.99, 8, and 8.01 hours | Depends on valid input granularity |
| Decision table | Several conditions jointly choose an outcome | Rate category plus shift type | Can grow quickly with many conditions |
| State transition testing | Valid actions depend on current state | Submitted, approved, paid payroll run | Does not focus on numeric input boundaries |

### Worked diagnostic: a threshold contract needs representatives on both sides

A payroll rule pays regular hours through 8 and applies an overtime multiplier above 8. The current tests use 7 and 10 hours but omit exactly 8. Those cases cover two broad partitions yet do not establish which side owns the boundary. Add a test at 8 and derive its expected amount from the approved rule; for a rate of 20, eight regular hours produce 160. Then retain the 10-hour case, where eight regular hours produce 160 and two overtime hours produce 60, for a total of 220. If hours can be fractional, the supported precision determines whether 8.01 is a valid boundary representative. Do not infer input granularity from the implementation alone.

:::predict The approved rule applies overtime only above 8 hours, but current tests cover 7 and 10 and omit exactly 8. At a rate of 20, what boundary evidence is missing?
Add the exactly-8 case and expect 160 for eight regular hours. Keep the 10-hour case with expected total 220 to verify the above-boundary rule. Confirm supported fractional-hour precision before using 8.01 as another representative.
:::

:::warning Common pitfalls
- **Testing only typical inputs.** Include class representatives and transitions where the rule changes.
- **Treating the implementation as the specification.** Confirm expected behavior from an approved contract or owner.
- **Using vague expected results.** Write exact values, units, and error types so the test can fail clearly.
- **Selecting an impossible boundary.** Respect the input precision and validation rules of the interface.
- **Combining too many conditions in one test.** Separate cases so a failure points to one behavior.
- **Assuming a passing sample proves an entire class.** It provides evidence, not proof; add risk-based cases for likely exceptions.
:::

:::exam-lens Exam focus
- Identify input partitions that should produce the same kind of result.
- Select values immediately around a business rule boundary.
- Distinguish an expected result from an implementation detail.
- Choose decision tables for interacting conditions and state tests for workflows.
:::

## Summary

- Black-box tests derive expectations from observable requirements.
- Equivalence partitions reduce the input space while preserving meaningful rule groups.
- Boundary tests probe just below, at, and just above a transition.
- A clear oracle and diagnostic test name make failures useful to maintainers.
- Python `unittest` expresses expected values and expected exceptions in runnable tests.
