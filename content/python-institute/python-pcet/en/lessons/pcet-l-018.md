---
id: pcet-l-018
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.2
lang: en
title: Using assertions to check expected conditions
summary: Separate development invariants from always-active input checks, and verify behavior with unittest.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/simple_stmts.html#the-assert-statement
  title: The assert statement (Python language reference)
  checked: '2026-12-13'
  expect:
  - debugging assertions
  - no code for an assert statement
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python documentation)
  checked: '2026-12-13'
  expect:
  - assertEqual
  - more specific methods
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
A regional food distributor changes a function that validates quantities in an order file. The function now returns a plausible total even when a row contains a negative quantity, and the nightly report accepts it. The team needs executable checks for the function's contract, plus a clear distinction between assertions used during development and checks that must remain active in production.
:::

## What you need to know

### An assertion states an expected condition

The Python `assert` statement checks an expression while the program runs. If the expression is true, execution continues. If false, Python raises `AssertionError`, optionally carrying a message expression. This is useful for documenting and checking assumptions during development, such as an internal invariant that should hold after a calculation.

An assertion is not a general input-validation mechanism. Python can omit assert statements when optimization is requested with `-O`. Therefore, a program must not rely on `assert` to reject untrusted input, enforce authorization, validate a payment, or protect data integrity. Those checks need ordinary conditional logic that runs in every mode and produces an intentional error or result. Assertions describe programmer expectations, not a security boundary.

A condition should be specific and cheap to understand. `assert total >= 0` says what must hold. A message such as `assert total >= 0, 'negative order total'` can add context. Avoid expensive expressions or function calls inside an assertion, because optimized execution may omit the entire statement and its expression. If the call performs necessary work, assign its result first, then validate it with normal logic.

### Assertions in tests are different tools

A test framework provides assertion methods that report structured failures. In `unittest`, methods such as `assertEqual`, `assertIsNone`, `assertIn`, and `assertRaises` express common checks and produce useful diagnostics. These are methods on a test case, not Python's language-level `assert` statement. They remain part of the test execution under the ordinary test runner and should be used to verify outcomes.

Prefer a specific test assertion when one exists. `self.assertEqual(actual, expected)` communicates both values and gives a clearer failure report than `self.assertTrue(actual == expected)`. `assertRaises` checks that an operation raises the intended exception. A passing test confirms only the input and behavior it exercised; it does not prove that every possible input is correct.

### Preconditions, invariants, and postconditions

A precondition describes what a caller must provide. An invariant is a property that should remain true inside a component. A postcondition describes what a function promises after it completes. Assertions can make internal invariants visible during development. Public input requirements should be enforced using ordinary code, since callers can provide invalid or hostile values.

For example, a quantity parser may reject a negative number with `ValueError`. Its tests should verify both accepted and rejected cases. After processing valid rows, an internal assertion may check that the subtotal is nonnegative, if that property is guaranteed by the domain. Do not assert a property that legitimate input can violate. A bad assertion can stop valid work and disguise a missing business rule.

| Check | Suitable mechanism | Why |
| --- | --- | --- |
| Reject invalid external input | `if` plus a deliberate exception or result | Remains active under optimization |
| Verify an internal development invariant | `assert condition` | Concisely documents programmer assumptions |
| Compare actual output with a test expectation | `self.assertEqual(actual, expected)` | Reports values on mismatch |
| Confirm an operation raises | `self.assertRaises(ExpectedError)` | Tests exception behavior explicitly |

## How it works in practice

The distributor's parser rejects invalid data explicitly. Tests then cover normal quantities, zero, and negative input. A development assertion checks an invariant after validated rows have been summed. The guard that rejects the external value is ordinary code, so it remains effective when Python runs with optimization.

```python
def line_total(quantity, unit_price):
    if quantity < 0:
        raise ValueError("quantity must not be negative")
    total = quantity * unit_price
    assert total >= 0, "validated line total must be nonnegative"
    return total
```

A test module can make the contract executable:

```python
import unittest

from orders import line_total


class LineTotalTests(unittest.TestCase):
    def test_valid_quantity(self):
        self.assertEqual(line_total(3, 4.50), 13.50)

    def test_zero_quantity(self):
        self.assertEqual(line_total(0, 4.50), 0.0)

    def test_negative_quantity_is_rejected(self):
        with self.assertRaises(ValueError):
            line_total(-1, 4.50)


if __name__ == "__main__":
    unittest.main()
```

Run the module with `python -m unittest -v test_orders.py`. The named tests reveal the behavior covered. The negative-input test verifies the explicit validation path. It does not merely check that some assertion failed, because the intended public behavior is a `ValueError`. If the team later runs the application with optimization, that contract remains intact.

Now consider a risky alternative: `assert quantity >= 0` at the start of `line_total`. With ordinary execution, invalid input raises `AssertionError`. Under `python -O`, that statement is omitted, so the function continues and returns a negative total. That is why the input guard uses `if` and `raise`. The later assertion checks a condition expected to follow from validated input and multiplication rules. If a business rule permits negative prices, the invariant itself must be revised rather than blindly retained.

Make each assertion explain a meaningful contract. A test that checks only `assertTrue(result)` may pass for many wrong values, because any nonempty string, nonzero number, or nonempty collection is truthy. Compare the exact expected value or use a more specific method. When checking floating point calculations, define an appropriate tolerance rather than assuming every arithmetic result is exactly representable. Test inputs should cover boundaries that matter to the requirement, such as zero, the smallest valid quantity, and invalid negative values.

### Worked diagnostic: optimization removes an assertion used as input validation

A quantity endpoint rejects `-1` during development because its first line is `assert quantity >= 0`. Under `python -O`, the same function accepts the value and returns a negative line total because Python omits assert statements in optimized execution. The caller's input is external, so rejection is part of the public contract and must use ordinary conditional logic. Replace that guard with `if quantity < 0: raise ValueError(...)`, then keep a separate assertion only for a documented internal invariant that follows from validated data. Run the invalid-input test both normally and with optimization to verify the API contract survives. A `unittest` assertion such as `assertRaises` is test code and is not removed by Python's optimization of application `assert` statements.

:::predict A function begins with `assert quantity >= 0`; `line_total(-1, 4)` raises during a normal run but returns a negative value under `python -O`. What correction preserves the input contract?
Use an explicit `if quantity < 0` check that raises the documented `ValueError`, then test the invalid input under both normal and optimized execution. Reserve `assert` for an internal invariant. Python may omit application assert statements under `-O`.
:::

```oca-lab
{
  "id": "pcet-l-018-validate-input-with-explicit-guard",
  "type": "branch",
  "title": "Validate input with an explicit guard",
  "prompt": "Keep public input checks active and use assertions for internal expectations.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A quantity function begins with `assert quantity >= 0`. It rejects `-1` normally, but under `python -O` it returns a negative total. Which change enforces the public input contract in both modes?",
      "choices": [
        {
          "label": "Keep the assert and add a comment that callers should avoid negative values.",
          "verdict": "avoid",
          "outcome": "A comment does not enforce the contract when optimized execution omits the assertion.",
          "explain": "Reject invalid external values in executable conditional logic."
        },
        {
          "label": "Replace the guard with `if quantity < 0: raise ValueError(...)` and test that documented exception.",
          "verdict": "best",
          "outcome": "Ordinary conditional code remains active under optimization and rejects the invalid quantity deliberately.",
          "explain": "Application assert statements may be removed by `python -O`.",
          "next": "second"
        },
        {
          "label": "Catch every exception around the calculation and return zero.",
          "verdict": "avoid",
          "outcome": "This hides invalid input and unrelated defects behind a plausible total.",
          "explain": "Raise the specific documented error for this invalid value."
        }
      ]
    },
    "second": {
      "prompt": "After the explicit guard, validated quantity and a nonnegative unit price imply a nonnegative total. What is an appropriate role for `assert total >= 0`?",
      "choices": [
        {
          "label": "Treat it as the only rejection mechanism for untrusted quantity input.",
          "verdict": "avoid",
          "outcome": "The assertion occurs after calculation and may be removed under optimization.",
          "explain": "It cannot replace the public input guard."
        },
        {
          "label": "Use it as a documented internal invariant, while `unittest.assertRaises` checks the public invalid-input behavior.",
          "verdict": "best",
          "outcome": "The internal expectation and the test's contract assertion have separate purposes.",
          "explain": "Test methods remain ordinary test code; application asserts are the optimized statements at issue."
        },
        {
          "label": "Move the total calculation inside the assert expression so it runs only for the check.",
          "verdict": "avoid",
          "outcome": "Optimization could remove work required to produce the returned value.",
          "explain": "Compute required values before checking an internal invariant."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using `assert` to validate external input.** Use explicit conditionals and deliberate exceptions for data that must be checked in every run mode.
- **Placing required work inside the expression.** Optimization may remove the expression. Compute necessary values before the assertion.
- **Confusing language assertions with test methods.** Use `unittest` assertion methods to verify test outcomes and report failures.
- **Checking only truthiness.** Compare exact values or use a method that matches the property being tested.
- **Asserting an unverified business rule.** Confirm the requirement first, then encode the invariant it actually guarantees.
- **Treating one passing test as proof of correctness.** Add boundary and invalid-input cases based on the function contract.
:::

:::exam-lens Exam focus
- Explain when a Python `assert` raises `AssertionError`.
- Recognize that optimization can remove language-level assert statements.
- Choose explicit input validation for conditions that must always be enforced.
- Use a specific `unittest.TestCase` assertion to describe expected behavior.
:::

## Summary

- The `assert` statement checks a programmer expectation and may raise `AssertionError`.
- Python's `-O` option can remove assert statements and their expressions.
- Never depend on `assert` for security, input validation, or required side effects.
- Test frameworks provide assertion methods designed to report failed expectations.
- Encode public behavior with explicit code and cover it with focused tests.
