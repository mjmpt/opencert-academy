---
id: pcet-l-012
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.2
lang: en
title: Exercise behavior with focused Python tests
summary: Run controlled tests against actual Python behavior, choose assertions that expose failures, and use doctests
  when executable examples are part of the contract.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - The setUp() and tearDown() methods allow you to define instructions
- url: https://docs.python.org/3/library/doctest.html
  title: doctest module documentation
  checked: '2026-12-13'
  expect:
  - The doctest module searches for pieces of text
  - doctest then examines docstrings in module M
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

A help desk team changed a Python function that classifies incoming service tickets by priority. The code imports cleanly, but a recent update may treat a missing impact field as “low” and allow an urgent ticket to enter the normal queue. The team needs repeatable tests that execute the function with controlled values and make failures visible in the build report.

## What you need to know

### Dynamic testing observes execution

Dynamic testing runs software with selected inputs and compares observed results with expected behavior. A test can reveal a failure for the path it exercises. It cannot prove that every possible input is correct, so the quality of the test set depends on the risks and boundaries it covers. For a priority classifier, include ordinary values, missing data, invalid values, and combinations that affect the routing decision.

A useful test has a clear arrangement of inputs, an action, and an assertion about an observable result. Keep the setup controlled. A unit test for classification should not contact a production ticket system. If a function depends on time, network access, or a database, isolate that dependency or replace it with a test double when the objective is to check the function's decision logic.

### `unittest` cases and assertions

Python's standard `unittest` framework organizes tests as test cases, suites, fixtures, and runners. A test case commonly subclasses `unittest.TestCase`; test methods begin with `test`. The runner discovers and executes those methods and reports their outcomes. Assertions such as `assertEqual`, `assertTrue`, and `assertRaises` provide clearer failure reports than relying on a bare `assert` statement inside a test method.

Use the most specific assertion that expresses the contract. `assertEqual(actual, expected)` makes a mismatch explicit. `assertRaises(ValueError)` checks that invalid input produces the documented exception. A test should fail when the behavior is wrong and pass when it matches the requirement. Avoid assertions that merely confirm the test ran, such as checking that a result is not `None` when the required queue name is known.

Fixtures establish conditions shared by one or more tests. `setUp` can create a fresh object before each test method, and `tearDown` can release resources afterward. Use cleanup for resources that the test creates. A fixture should not hide important input details; a reader must still be able to tell what conditions the test exercises.

### Test boundaries and determinism

Boundary-value tests target edges where behavior often changes. If a score of 80 or higher is urgent, test 79, 80, and 81. If an optional field may be absent, test the absent case separately from an empty string. Equivalence partitioning groups inputs expected to behave alike, then selects representatives from each group. These techniques help choose cases, but a test remains an example rather than a mathematical proof of all inputs.

Keep tests repeatable. A test that relies on current time, random ordering, an external API, or a shared database can fail for reasons unrelated to the code under test. Freeze or inject those dependencies when appropriate. Do not repair a failing test by weakening the expected result without checking the requirement. A failure is evidence that the actual output differs from the specified output; it may indicate a defect in the program, the test, or the requirement interpretation.

### Executable examples with `doctest`

The `doctest` module finds interactive Python examples in docstrings or text files and executes them, checking that the displayed output matches. This is useful when a short example is part of a function's user-facing documentation. It can detect drift between an example and current behavior. It is less suitable for tests whose expected output is unstable, verbose, or dependent on the environment.

`doctest` and `unittest` answer different maintenance needs. Doctests keep concise examples executable. Unit tests can express richer setup, multiple assertions, and detailed edge cases. A project may use both, but avoid duplicating a large suite in documentation. Treat output matching carefully because incidental whitespace or representation changes can create noise.

| Approach | Strong fit | Example assertion | Main limitation |
|---|---|---|---|
| `unittest` | Behavioral contracts and edge cases | Result equals the required queue | Only selected executions are covered |
| `doctest` | Short examples that should stay accurate | Example output matches exactly | Output formatting can make tests brittle |
| Manual exploratory run | Unexpected behavior and discovery | Operator observes a surprising route | Hard to repeat consistently |

## How it works in practice

The ticket policy says a priority score of 80 or more goes to the urgent queue. Missing scores must be rejected. Write the function so it has an explicit contract, then exercise the threshold and invalid input with Python 3's standard library:

```python
# routing.py
def queue_for(score):
    if score is None:
        raise ValueError("score is required")
    if not isinstance(score, int):
        raise TypeError("score must be an integer")
    return "urgent" if score >= 80 else "normal"
```

```python
# test_routing.py
import unittest
from routing import queue_for


class QueueTests(unittest.TestCase):
    def test_below_threshold_uses_normal_queue(self):
        self.assertEqual(queue_for(79), "normal")

    def test_threshold_uses_urgent_queue(self):
        self.assertEqual(queue_for(80), "urgent")

    def test_missing_score_is_rejected(self):
        with self.assertRaises(ValueError):
            queue_for(None)


if __name__ == "__main__":
    unittest.main()
```

Run the test file from the directory containing both modules:

```sh
python3 -m unittest -v test_routing.py
```

The boundary cases distinguish the two expected outcomes, while the exception assertion checks input validation. Add a case for 81 if the ticket or risk analysis makes above-threshold behavior important. Add tests for booleans or non-integer numeric values if the interface can receive them. Python treats `bool` as a subclass of `int`, so the type policy should be explicit if a Boolean must not be accepted as a score. A test should follow the agreed contract rather than inventing one after observing implementation details.

Review failures from the assertion outward. Confirm the test input, expected result, and requirement first. Then inspect the function path and any fixture that might alter the input. If the test imports a different module than expected, verify the working directory and package layout. Preserve a minimal failing case because it helps another maintainer reproduce the issue. After a fix, rerun the focused test and the wider relevant suite.

A team can put a concise example in a docstring and verify it with `doctest`, but use examples that remain stable. For example, a small pure formatting function may document one input and output. A test suite should still cover missing and boundary inputs independently. The reporting system should retain which test command ran, the interpreter version, and whether the suite completed, failed, or was skipped. “No failures reported” is meaningful only if the intended tests actually ran.

## Common pitfalls

- **Testing only the usual input.** Include boundary and invalid classes that match the requirement's risks.
- **Using weak assertions.** Assert the exact result or expected exception when the contract is precise.
- **Letting tests call real services by accident.** Isolate external dependencies for unit-level checks.
- **Sharing mutable fixture state.** Give each test a clean setup or explicit cleanup.
- **Changing an expected result to silence failure.** Recheck the requirement before modifying the test.
- **Treating a green run as proof of all behavior.** It establishes results only for executed cases.

## Exam focus

- Explain how dynamic tests compare actual and expected behavior.
- Choose boundary and invalid inputs from a stated contract.
- Recognize `unittest` test cases, assertions, fixtures, and runner reports.
- Select doctests for stable interactive examples and understand output matching.

## Summary

- Dynamic tests execute code and observe selected behavior.
- Assertions should state the contract precisely enough to expose a mismatch.
- Fixtures and isolated dependencies improve repeatability.
- Boundary cases probe decision edges, while invalid cases test rejection behavior.
- A passing suite is evidence for its executed cases, not every possible input.
