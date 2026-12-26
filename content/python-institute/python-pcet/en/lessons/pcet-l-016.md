---
id: pcet-l-016
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.6
lang: en
title: Refactor tests around stable behavior
summary: Improve test and production code structure in small steps while preserving observable behavior.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest documentation
  checked: '2026-12-13'
  expect:
  - sharing of setup and shutdown code for tests
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-13'
  expect:
  - Readability counts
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
A logistics company has a Python test module that creates a database connection in every test and repeats the same shipment setup. The suite is slow to understand, and a recent cleanup changed a rounding rule without anyone noticing. The maintainer wants simpler tests and production code while keeping the behavior protected.
:::

## What you need to know

### Refactoring changes structure, not intended behavior

Refactoring is a controlled change to code organization that preserves externally observable behavior. It can reduce duplication, give a function one clear job, improve names, or make dependencies easier to substitute in tests. It is not a license to change a business rule at the same time. If the old behavior is wrong, first capture the correction as an explicit requirement and test change. Keeping the two kinds of change separate makes review and diagnosis easier.

In Python, a small function with explicit inputs and a return value is often easier to test than a large function that reads global state, opens files, and sends network requests. Separate calculation from side effects. Keep the boundary that performs I/O visible, and pass the data or collaborator that the calculation needs. This does not require making every function tiny. A refactor is useful when it clarifies a meaningful responsibility or reduces the cost of future changes.

### Tests are executable descriptions of behavior

The `unittest` framework organizes tests as cases, suites, fixtures, and runners. A test case should communicate one behavior through its name, setup, action, and assertion. When many tests repeat the same preparation, shared setup can reduce noise. Use `setUp()` for state needed independently by each test and `tearDown()` for cleanup that must run after each test. The scope should match the resource lifetime. Shared mutable state across tests can make results depend on execution order.

Tests should assert public behavior rather than private implementation details when possible. A test that checks a function's returned value can survive a harmless internal rename. A test that inspects a specific helper call may break when the implementation is reorganized, even if a user sees no change. There are cases where interaction is the behavior, such as ensuring a notification is sent exactly once. In that case, verify the observable contract, not incidental call ordering.

Use descriptive names and consistent formatting to lower the effort of reviewing changes. PEP 8 frames readability as a goal and says consistency within a project matters. The project's local conventions take precedence when they are established. Renaming a variable from `x` to `shipment_total` may make a calculation easier to audit. Reformatting an unrelated module while changing a rounding rule creates review noise and should be avoided.

### Build a safety net before restructuring

Before moving code, identify the behavior that must remain stable. Read tests, requirements, issue reports, and recent failures. Add a characterization test when important existing behavior has no clear check. A characterization test records what the program currently does. If that behavior is incorrect, do not silently bless it as a permanent requirement. Clarify the intended rule with the owner, then distinguish a behavior correction from a structural change.

Choose a seam around side effects. A shipment pricing calculation can accept weight and zone, then return a charge. A separate caller can load the zone rate and store the result. Tests can pass small in-memory values to the calculation without opening a database. When an external service is involved, a narrow interface or injected callable makes the dependency replaceable. Avoid building a complicated test framework for one simple function.

Refactor in small steps. Rename a local variable, run focused tests, extract a calculation, run tests again, and then adjust the wider suite. If a step changes behavior unexpectedly, revert or inspect that step before layering more changes. Small diffs help identify whether a failure came from the refactor or from a new requirement. If `calculate_charge(2.5, 1.20)` passes, that confirms the arithmetic seam only; it does not show that `database.get_rate(zone)` returns the requested shipment-zone rate. Keep a separate integration check for that boundary.

### Choose the right amount of shared setup

Repeated setup is a maintenance cost, but abstraction has a cost too. A helper is useful when it names a meaningful operation, such as `make_shipment()` with sensible defaults. It is less useful when it hides the values that determine the assertion or accepts many flags for unrelated cases. Keep important case-specific data near the test that uses it. A reader should not have to trace through several helper layers to find why a test expects a particular total.

Fixture cleanup protects later tests and local environments. If a test creates a temporary file or starts a process, ensure cleanup occurs even when an assertion fails. Prefer standard `unittest` mechanisms such as cleanup registration or context managers where appropriate. Avoid relying on one test to undo state created by another. Each case should be repeatable in isolation, as well as when the whole suite runs.

## How it works in practice

Suppose the existing code mixes rate lookup and arithmetic:

```python
def charge_for_shipment(database, weight, zone):
    rate = database.get_rate(zone)
    if weight <= 0:
        raise ValueError("weight must be positive")
    return round(weight * rate, 2)
```

Keep the external lookup at the boundary and extract the pure calculation:

```python
def calculate_charge(weight, rate):
    if weight <= 0:
        raise ValueError("weight must be positive")
    return round(weight * rate, 2)


def charge_for_shipment(database, weight, zone):
    rate = database.get_rate(zone)
    return calculate_charge(weight, rate)
```

The refactor gives the calculation a direct test seam. The wrapper still performs the lookup and delegates the arithmetic. First write tests that pin down the current valid and invalid behavior. Then extract the function and run them. If the company policy says half-cent values round differently, establish that rule separately because changing the rounding behavior is not a structural refactor.

```python
import unittest
from shipping import calculate_charge


class ChargeTests(unittest.TestCase):
    def test_calculates_charge(self):
        self.assertEqual(calculate_charge(2.5, 1.20), 3.0)

    def test_rejects_nonpositive_weight(self):
        with self.assertRaises(ValueError):
            calculate_charge(0, 1.20)
```

Run the focused module with `python -m unittest tests.test_shipping`. Once it passes, run the broader suite that covers callers and database integration. A unit test of the extracted calculation does not prove that the wrapper retrieves the right zone rate. Keep or add a separate integration test for that responsibility. The two test levels protect different contracts.

For repetitive per-test setup, put only the common independent arrangement in the fixture:

```python
class ChargeTests(unittest.TestCase):
    def setUp(self):
        self.rate = 1.20

    def test_calculates_charge(self):
        self.assertEqual(calculate_charge(2.5, self.rate), 3.0)
```

This is reasonable for a tiny value. A large shared object or database session may need explicit cleanup and isolation instead. Review whether the helper makes each test clearer. If a test hides its key input in a default, put the input back in the test body.

| Change | Useful when | Check during review |
|---|---|---|
| Extract a pure function | Calculation is mixed with I/O | Inputs, result, and error behavior stay stable |
| Add a test helper | Repeated setup has one clear meaning | Case-specific values remain visible |
| Use a fixture | Each test needs fresh common resources | Cleanup runs after failures and state is isolated |
| Rename or reformat | Names or layout obscure intent | The diff avoids unrelated behavior changes |

### Worked diagnostic: the extracted calculation passes but the wrapper selects the wrong rate

A refactor moves shipment arithmetic into `calculate_charge(weight, rate)`. Its focused test passes for 2.5 units of weight at a rate of 1.20 and returns 3.0. In the application, a shipment for zone `north` still receives a charge based on the `south` rate. The evidence separates the functions: the pure calculation has the expected result for the supplied rate, while the wrapper's lookup or argument mapping remains suspect. Keep the arithmetic test focused and add an integration check with distinct rates for `north` and `south`. Assert which zone the wrapper requests and what charge it returns. A structural refactor should preserve the approved behavior; if the rate policy also changes, specify and test that requirement as a separate behavior change.

:::predict `calculate_charge(2.5, 1.20)` returns 3.0, but a `north` shipment is billed using the `south` rate after refactoring. Which boundary should the next test examine?
Keep the pure calculation check and inspect the wrapper-to-database boundary. Use distinct synthetic rates for `north` and `south`, verify the requested zone, and assert the resulting charge. The passing arithmetic test does not prove that the wrapper retrieves or passes the correct rate.
:::

```oca-lab
{
  "id": "pcet-l-016-preserve-shipment-behavior-refactor",
  "type": "branch",
  "title": "Preserve shipment behavior during refactoring",
  "prompt": "Separate a pure calculation from its data lookup and keep each contract testable.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`charge_for_shipment(database, 2.5, 'north')` looks up the rate and calculates the charge. The team extracts `calculate_charge(weight, rate)`. Where should the arithmetic test focus?",
      "choices": [
        {
          "label": "Keep the calculation pure and assert `calculate_charge(2.5, 1.20) == 3.0` with an in-memory rate.",
          "verdict": "best",
          "outcome": "This checks the extracted arithmetic without requiring database state.",
          "explain": "The rate lookup remains a different responsibility at the wrapper boundary.",
          "next": "second"
        },
        {
          "label": "Use a live production database so the unit test has realistic rates.",
          "verdict": "avoid",
          "outcome": "The test becomes dependent on external state and can change the charge for reasons unrelated to arithmetic.",
          "explain": "Use a controlled value for the unit rule and test lookup separately."
        },
        {
          "label": "Mock `calculate_charge` and assert that it returns the configured result.",
          "verdict": "avoid",
          "outcome": "The test replaces the behavior it is supposed to verify.",
          "explain": "Keep the central calculation real in its unit check."
        }
      ]
    },
    "second": {
      "prompt": "The arithmetic test passes, but a north shipment still receives the south-zone rate. What evidence should the separate integration test capture?",
      "choices": [
        {
          "label": "Assert only that the wrapper returned a number.",
          "verdict": "avoid",
          "outcome": "A numeric result can still use the wrong zone's rate.",
          "explain": "Check the lookup input and a distinguishable expected charge."
        },
        {
          "label": "Use distinct synthetic north and south rates, verify the wrapper requests north, and assert the resulting charge.",
          "verdict": "best",
          "outcome": "The test distinguishes the correct zone mapping from a rate-selection defect.",
          "explain": "Make the fixture values different so the wrong lookup cannot pass unnoticed."
        },
        {
          "label": "Delete the wrapper test because the pure calculation already passed.",
          "verdict": "avoid",
          "outcome": "The calculation test does not exercise database lookup or argument mapping.",
          "explain": "Retain evidence for each responsibility at its boundary."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Combining cleanup with a rule change.** Separate structural edits from corrected behavior and make the requirement explicit.
- **Overfitting tests to private calls.** Prefer outputs and documented interactions unless an interaction is the contract.
- **Sharing mutable fixture state.** Give each test an independent setup and reliable cleanup.
- **Hiding key values in helpers.** Keep inputs that explain an assertion visible near the test.
- **Extracting abstractions without a clear responsibility.** Refactor only when the new boundary makes behavior easier to understand or verify.
:::

:::exam-lens Exam focus
- Recognize refactoring as a structural improvement intended to preserve behavior.
- Use tests to capture current or required behavior before changing organization.
- Select setup and cleanup scope that prevents tests from affecting one another.
- Distinguish a pure calculation from code that performs external I/O.
:::

## Summary

- Refactoring improves structure while preserving the agreed behavior.
- Characterization tests can expose behavior that existing tests do not describe.
- Small steps make unexpected changes easier to locate.
- Keep side effects at clear boundaries so core logic is easy to test.
- Use fixtures and helpers only when they clarify setup without hiding intent.
