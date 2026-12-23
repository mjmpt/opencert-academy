---
id: pcap-l-6.1.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.1.1]
lang: en
title: "Unit tests with test cases and assertions"
summary: "Test cases built with unittest.TestCase, assertEqual, assertTrue, assertRaises and the assert statement, with typical, boundary and invalid inputs and isolated tests."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python documentation)"
    checked: 2026-12-23
    expect: ["A test case is created by subclassing unittest.TestCase", "The crux of each test is a call to assertEqual()"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python language reference)"
    checked: 2026-12-23
    expect: ["Assert statements are a convenient way to insert debugging assertions into a"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Apply unit testing concepts using test cases and assertions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A validation change needs a regression test

A billing team changes the function that reads the quantity of an order line. The input comes from a web form as text. The new rule says that the quantity must be a whole number of at least 1. Before the change window, a developer must show that the function returns the right values for normal input, accepts the smallest valid value, and rejects zero, negative numbers and words. The team has no tests for this function, so each release is checked by hand. This lesson shows how to write unit tests with `unittest`, how assertions compare the actual result with the expected one, and how to design the inputs.

## Test cases, assertions, and expected failures

### Unit tests and their vocabulary

The `unittest` reference defines a **test case** as the individual unit of testing. It checks for a specific response to a particular set of inputs. A **test suite** is a collection of test cases, test suites, or both. A **unit test** is a test of one small part of the program, such as one function or one method.

The expected result is what the test says the function should return. The actual result is what the function really returns. An assertion compares the two. When they differ, the test fails. When the code raises an exception that the test did not expect, the test is an error.

### The unittest.TestCase class

The reference says that a test case is created by subclassing `unittest.TestCase`. Each method whose name starts with `test` is run as one test. The test runner finds these methods by name, so a method named `check_quantity` is not run automatically.

The reference says that the crux of each test is a call to `assertEqual()` to check for an expected result, a call to `assertTrue()` or `assertFalse()` to verify a condition, or a call to `assertRaises()` to verify that a specific exception is raised. These methods are used instead of the `assert` statement, so that the test runner can collect all results and produce a report.

### The assert statement

The language reference describes the `assert` statement as a convenient way to insert debugging assertions into a program. The simple form `assert expression` raises `AssertionError` when the expression is false. The extended form `assert expression1, expression2` uses the second expression as the message. The reference also says that the code generator emits no code for an assert statement when optimization is requested at compile time. Do not use `assert` as the only check in production code, and do not use it for input validation.

### Designing test inputs

A good test set covers three kinds of input:

- **Typical values**: the ordinary case that the feature is built for, such as `"3"`.
- **Boundary values**: the smallest and largest valid values, and the values just outside them. For the quantity rule, `"1"` is the boundary, and `"0"` is just outside.
- **Invalid values**: input that must be rejected, such as text, an empty string or a negative number.

Each test should focus on one behaviour. When one test checks four things, a failure does not tell you which rule broke. Keep tests independent: a test must not depend on the order in which other tests run. The reference explains that test cases are designed to be run either in isolation or in arbitrary order.

## Exercise typical, boundary, and invalid inputs

The function under test converts text to an integer, and it rejects values below 1. The test module below checks it with typical, boundary and invalid inputs.

```python
import unittest

def parse_quantity(text):
    value = int(text)
    if value < 1:
        raise ValueError("quantity must be at least 1")
    return value

class TestParseQuantity(unittest.TestCase):
    def test_typical_value(self):
        self.assertEqual(parse_quantity("3"), 3)

    def test_boundary_one(self):
        self.assertEqual(parse_quantity("1"), 1)

    def test_zero_is_rejected(self):
        with self.assertRaises(ValueError):
            parse_quantity("0")

    def test_text_is_rejected(self):
        with self.assertRaises(ValueError):
            parse_quantity("three")

if __name__ == "__main__":
    unittest.main()
```

Trace each test:

1. `test_typical_value`: `parse_quantity("3")` calls `int("3")`, which gives 3. The value is not below 1, so the function returns 3. `assertEqual(3, 3)` passes.
2. `test_boundary_one`: `int("1")` gives 1. The check `1 < 1` is false, so the function returns 1. The assertion passes.
3. `test_zero_is_rejected`: `int("0")` gives 0. The check `0 < 1` is true, so `ValueError` is raised. The `assertRaises` context manager catches it, and the test passes.
4. `test_text_is_rejected`: `int("three")` raises `ValueError` before the comparison. The context manager catches it, and the test passes.

When all four tests pass, the runner prints a line for each dot and a summary. The summary says that four tests ran and the result is OK.

A failing test looks like this. Suppose the expected value in the first test is wrong:

```python
self.assertEqual(parse_quantity("3"), 4)
# AssertionError: 3 != 4
```

The message shows the actual value first and the expected value second. Read the message, find the test name in the report, and decide whether the code or the test is wrong. After you change the code, rerun the whole module, not only the failing test. That catches regressions, which are old tests that start to fail because of a new change.

Finally, compare the two assertion styles:

```python
value = parse_quantity("5")
assert value >= 1, "quantity must be at least 1"    # stops the program on failure
```

Outside a test, the `assert` statement stops the program with `AssertionError`. Inside a test method, a failing `assert` is still reported, but the message only shows that the condition was false. It does not show the actual and expected values the way `assertEqual` does. For tests, use `assertEqual`, `assertTrue` and `assertRaises`.

## Comparison: assert statement versus unittest assertions

| Feature | `assert` statement | `self.assertEqual` and related methods |
|---|---|---|
| Where it is used | any code, including production code | inside a `TestCase` subclass |
| Result when false | raises `AssertionError` and stops | recorded as a failure, the run continues |
| Report | a traceback | a summary with counts and messages |
| Disabled by | optimization at compile time | not disabled by optimization |
| Typical use | internal invariants | expected results in tests |

## Distinguish the limit from the first rejected value

The [unittest basic example](https://docs.python.org/3/library/unittest.html#basic-example) subclasses TestCase and uses a context manager for `assertRaises()`. The fixture applies that pattern to a batch handler with a defined capacity.

```python
import unittest

def batch_size(count):
    if not 0 <= count <= 4:
        raise ValueError("count out of range")
    return count

class BatchTests(unittest.TestCase):
    def test_limit_is_inclusive(self):
        self.assertEqual(batch_size(4), 4)

    def test_above_limit_is_rejected(self):
        with self.assertRaises(ValueError):
            batch_size(5)

if __name__ == "__main__":
    unittest.main()
```

Running the file executes both tests. The inputs intentionally straddle a boundary. A change to a strict upper comparison would fail the first test, and removing the check would fail the second. The tests use named assertions whose failures explain what differed. Add a check at zero or negative one when reviewing the lower boundary. A lone successful typical input would miss an incorrect boundary even when every assertion about that one input passes.

```oca-walkthrough
{
  "id": "pcap-l-6-1-1-flow",
  "mode": "flow",
  "platform": "Python language and tools",
  "title": "Check an accepted boundary and its rejected neighbor",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "event0",
      "label": "Test exactly four"
    },
    {
      "id": "event1",
      "label": "Test five"
    },
    {
      "id": "event2",
      "label": "Read the suite result"
    }
  ],
  "edges": [
    {
      "from": "event0",
      "to": "event1",
      "label": "next"
    },
    {
      "from": "event1",
      "to": "event2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Test exactly four",
      "note": "The capacity limit is inclusive and the accepted value returns four.",
      "activeNodes": [
        "event0"
      ]
    },
    {
      "label": "Test five",
      "note": "The value exceeds the configured limit, so assertRaises expects ValueError.",
      "activeNodes": [
        "event1"
      ]
    },
    {
      "label": "Read the suite result",
      "note": "Both test cases must pass for the upper-bound contract to be verified.",
      "activeNodes": [
        "event2"
      ]
    }
  ]
}
```

## Check a behavior contract instead of internal details

1. **Naming a test method without the test prefix.** The runner only finds methods whose names start with `test`.
2. **Using assertTrue for equality.** `assertTrue(a == b)` gives a poor message. Use `assertEqual(a, b)`.
3. **Testing only the typical value.** Boundary and invalid inputs find most of the defects.
4. **Writing dependent tests.** A test that relies on a value set by another test fails when the order changes.
5. **Trusting assert in production code.** Optimization can remove assert statements, so validation must use `if` and a proper exception.

## Trace test cases, assertions, and expected failures for the exam

- Identify the expected result and the actual result in a failing assertion message.
- Choose the assertion method that matches the check: equality, a condition, or an exception.
- Design a small set of typical, boundary and invalid inputs for a stated rule.
- Explain why each test should be independent, and why tests are rerun after a change.

## Review the test cases, assertions, and expected failures contract

- A unit test checks one small part of a program with a `TestCase` subclass.
- Test methods start with `test`, and each one checks one behaviour.
- `assertEqual` compares an expected value with the actual result.
- `assertTrue`, `assertFalse` and `assertRaises` check conditions and exceptions.
- The `assert` statement is a debugging aid, and it can be disabled by optimization.
- Test typical, boundary and invalid inputs, keep tests independent, and rerun the module after each change.
