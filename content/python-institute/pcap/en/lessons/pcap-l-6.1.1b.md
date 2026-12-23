---
id: pcap-l-6.1.1b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.1.1]
lang: en
title: "Organizing test code with setUp, tearDown and doctest"
summary: "Sharing fixtures with setUp() and tearDown(), keeping tests isolated, running test modules from the command line, and writing executable examples with doctest."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python documentation)"
    checked: 2026-12-23
    expect: ["The setUp() and tearDown() methods allow you", "Test Discovery"]
  - url: https://docs.python.org/3/library/doctest.html
    title: "doctest: Test interactive Python examples (Python documentation)"
    checked: 2026-12-23
    expect: ["The doctest module searches for pieces of text that look like interactive", "regression testing by verifying that interactive examples"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Explain the importance of test isolation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two tests accidentally inherit state from each other

A team maintains a small library that reads customer records from a CSV file. Each test needs a fresh copy of a sample record, and some tests write a temporary file. The first test suite shares one list between all tests. A test that appends to the list passes when run first, and fails when the test runner runs it after another test. The developer who wrote the suite spends a morning looking for a bug in the library. The real problem is shared state between tests. This lesson covers how to prepare each test in its own way, how to clean up after it, how to run a test module from the command line, and how doctest turns short examples into tests.

## Per-test fixtures, cleanup, and executable examples

### Isolation between tests

The syllabus asks you to explain the importance of test isolation. A test is isolated when its result does not depend on other tests. If one test changes a shared list, a global variable or a file, the next test starts from a different state. The result then depends on the order of the tests, which is not a property of the code under test.

The `unittest` reference states that a test case is designed to be contained, so that it can be run either in isolation or in arbitrary order. Build each test's data inside the test, or in a fixture method that runs before each test. Do not rely on values that another test left behind.

### setUp and tearDown

The `unittest` reference says that the `setUp()` and `tearDown()` methods allow you to define instructions that run before and after each test method. `setUp` creates the data for one test, and `tearDown` releases what that test created, such as a temporary file. Each test method gets a new call to `setUp` and `tearDown`, so the work is repeated, but every test starts from the same state.

Use `setUp` for fixtures that many tests need. Use `tearDown` only for cleanup that must happen even when a test fails. The reference notes that `tearDown` runs after each test method, so a failing assertion still runs the cleanup code.

### Running test modules

The reference shows the command `python -m unittest test_module1 test_module2`, which runs the named modules. Without arguments, the command discovers test modules in the current folder. Adding `-v` gives one line per test with its name and result. The test script can also end with `unittest.main()`, which provides a command-line interface when the file is run directly.

### doctest

The `doctest` reference says that the module searches for pieces of text that look like interactive Python sessions, and then executes those sessions to verify that they work exactly as shown. A doctest is a docstring that contains a `>>>` prompt, the code, and the expected output on the following lines. The module is useful for checking that examples in documentation are still correct. The reference lists three common uses: checking that docstring examples are up to date, regression testing, and writing executable documentation.

Calling `doctest.testmod()` runs the examples in the current module. Passing `verbose=True` gives a report for each example. A doctest does not replace unit tests, because it is best for short examples, and it is hard to read when the expected output is long.

## Set up isolated state and verify a documented return

The first example uses `setUp` to create a fresh list of records for each test, and `tearDown` to remove a temporary file.

```python
import os
import unittest

class TestRecordStore(unittest.TestCase):
    def setUp(self):
        self.records = [{"id": 1, "name": "ana"}]
        self.path = "records_test.txt"
        with open(self.path, "w", encoding="utf-8") as f:
            f.write("1,ana\n")

    def tearDown(self):
        os.remove(self.path)

    def test_add_record(self):
        self.records.append({"id": 2, "name": "ben"})
        self.assertEqual(len(self.records), 2)

    def test_start_state(self):
        self.assertEqual(len(self.records), 1)

if __name__ == "__main__":
    unittest.main()
```

Trace the isolation:

1. The runner builds a test object for `test_add_record`. It calls `setUp`, which creates a new `self.records` list with one item and writes the temporary file.
2. The test appends a second record to its own list. The assertion sees 2 items, so the test passes.
3. The runner calls `tearDown`, which removes the temporary file.
4. The runner builds a new object for `test_start_state`. It calls `setUp` again, so `self.records` is a new list with one item. The assertion sees 1 item, and the test passes.

The order of the two tests does not matter, because each one gets its own list. If `setUp` had created the list once at class level, the append in `test_add_record` would change the list for the other test, and the result would depend on the order.

The second example turns docstring examples into tests with doctest:

```python
def total(prices):
    """Return the sum of a list of prices.

    >>> total([1, 2, 3])
    6
    >>> total([])
    0
    """
    return sum(prices)

if __name__ == "__main__":
    import doctest
    doctest.testmod()
```

Trace the doctest run. `doctest.testmod()` finds the docstring of `total`. It runs `total([1, 2, 3])`, which returns 6, and compares the result with the expected output `6`. It then runs `total([])`, which returns 0, and compares it with `0`. Both examples match, so the run reports no failures. If the function returned 5 for the first call, doctest would print the expected and actual output for that example.

## Comparison: unittest and doctest

| Feature | unittest | doctest |
|---|---|---|
| Where tests live | separate `TestCase` classes | docstrings with `>>>` examples |
| Setup and cleanup | `setUp` and `tearDown` | not built in, use code in the example |
| Assertion styles | `assertEqual`, `assertRaises` and others | compare printed output |
| Best for | many rules, isolated tests | short examples that document behaviour |
| Run from command line | `python -m unittest` | `python -m doctest` or `testmod()` |

## Give each test an empty queue fixture

The [unittest fixture reference](https://docs.python.org/3/library/unittest.html#organizing-test-code) shows setup before each test method and teardown afterward. The [doctest example](https://docs.python.org/3/library/doctest.html#simple-usage-checking-examples-in-docstrings) shows testing an interactive-style example in a docstring. This fixture uses both on a simple queue contract without external resources.

```python
import doctest
import unittest

def is_empty(queue):
    '''
    >>> is_empty([])
    True
    '''
    return len(queue) == 0

class QueueTests(unittest.TestCase):
    def setUp(self):
        self.queue = []

    def test_adding_a_value(self):
        self.queue.append("checked")
        self.assertFalse(is_empty(self.queue))

    def test_initial_state(self):
        self.assertTrue(is_empty(self.queue))

if __name__ == "__main__":
    assert doctest.testmod().failed == 0
    unittest.main()
```

Each test receives its own empty list, so mutation in one test does not change the initial conditions of the other. The doctest verifies the value printed by the documented call. If setup later starts a resource that must be closed, register appropriate cleanup with the test case rather than relying on a global fixture. The unittest documentation describes `addCleanup()` for actions that still run if setup fails after registration. Use independence tests for shared mutable resources and inspect the failing example text separately from the unit test assertion.

## Keep cleanup reliable when a test fails

1. **Creating shared data at class level.** Tests change it, and the next test sees the change. Create the data in `setUp`.
2. **Relying on test order.** Each test must pass when run alone. Check this by running one test by name.
3. **Forgetting cleanup after a failure.** Put temporary-file removal in `tearDown`, because it runs even when the test fails.
4. **Writing long expected output in doctests.** Long output is hard to read and fragile. Use unit tests for those cases.
5. **Assuming doctest runs without a call.** The examples run when `testmod()` or the doctest command runs. Importing the module alone does not run them.

## Trace per-test fixtures, cleanup, and executable examples for the exam

- Explain why a shared list or a global value makes tests depend on their order, and how `setUp` removes the dependency.
- Predict when `setUp` and `tearDown` run for each test method.
- Identify the command that runs a named test module, and the effect of `-v`.
- Trace a doctest example and decide whether it passes, given the expected output.

## Review the per-test fixtures, cleanup, and executable examples contract

- Test isolation means that each test passes on its own and in any order.
- `setUp` prepares fresh data before each test method, and `tearDown` cleans up after each one.
- `python -m unittest` runs test modules, and `-v` gives one line per test.
- doctest runs the `>>>` examples in docstrings and compares the printed output.
- doctest suits short, readable examples, and unit tests suit many rules.
- Never let one test leave state that another test uses.
