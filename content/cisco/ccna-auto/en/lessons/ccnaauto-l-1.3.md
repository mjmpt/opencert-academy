---
id: ccnaauto-l-1.3
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.3]
title: "Use test-driven development for automation code"
summary: "A network team is changing a Python function that decides whether a device is ready for maintenance."
scenario: "A network team is changing a Python function that decides whether a device is ready for maintenance. A recent edit treated an unreachable device as ready, so the team wants a repeatable way to expose that failure before deploying the next change."
sources:
  - url: https://blogs.cisco.com/networking/moving-towards-a-culture-of-systemic-software-quality-at-cisco
    title: "Moving Towards a Culture of Systemic Software Quality at Cisco"
    checked: 2026-12-19
    expect: ["write the tests first", "write the code to pass the tests"]
  - url: https://developer.cisco.com/docs/pyats/introduction/
    title: "Introduction to pyATS and Genie"
    checked: 2026-12-19
    expect: ["data-driven and reusable testing", "simple and linear test cases"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A network team is changing a Python function that decides whether a device is ready for maintenance. A recent edit treated an unreachable device as ready, so the team wants a repeatable way to expose that failure before deploying the next change. The team writes down the expected behavior first and checks that the test fails for the current reason.
:::

## What you need to know
### The test leads the implementation
Test-driven development (TDD) is a short development cycle. First, write an automated test for a behavior that is not implemented or is not correct. Run it and confirm that it fails for the intended reason. Then write the smallest change that makes it pass. Finally, improve the design while keeping the tests passing. The familiar shorthand is red, green, refactor: red means the test fails, green means it passes, and refactor means improve the code without changing its external behavior.

The order matters. A test written after implementation can accidentally describe what the code already does. A test written first forces the developer to state the required result independently. This does not prove that the requirement is correct. The team still needs to derive expected behavior from a change request, product documentation, or an approved design. TDD makes the behavior executable and repeatable after that decision has been made.

Tests should describe observable behavior rather than duplicate internal lines of code. For a maintenance-readiness function, useful input cases include a reachable device with no blocking alarm, an unreachable device, a device with a blocking alarm, and a response missing a required field. The expected result should be explicit for each case. If the function must fail closed when data is missing, a test should prove it returns “not ready” rather than silently treating missing data as success.

### Keep test scope clear
A unit test exercises a small piece of code in isolation. It can check parsing, a decision rule, or a function that converts API data into a proposed change. It should run quickly and use controlled inputs. A unit test generally does not prove that a live controller accepts a request or that a device reaches the desired state. Those questions need integration or system tests in a suitable environment.

Tests are also not interchangeable with linting or type checking. A test checks an expected outcome for selected inputs. A linter checks code patterns and style rules. Static analysis can identify some unsafe constructs without running the code. Each catches a different class of defect. A passing test suite does not guarantee that all cases were considered or that a real network behaves like a local test double.

For network automation, separate pure decision logic from side effects where practical. A function that decides whether a device is eligible can accept a data object and return a decision. A separate component can make the API request or send the configuration. This boundary lets a unit test cover decisions without changing a real device. It also makes approval, logging, retries, and rollback behavior easier to inspect.

| Practice | Main question answered | Typical environment |
| --- | --- | --- |
| Unit test | Does this function return the expected value for these inputs? | Local process with controlled fixtures |
| Integration test | Do connected components exchange data as expected? | Test controller, simulator, or isolated lab |
| Acceptance test | Does the completed workflow meet the operator's requirement? | Staging environment with representative workflow |
| Lint or static analysis | Does the code violate a defined rule or contain a detectable unsafe pattern? | Local editor or CI job |

### Make tests useful and maintainable
A good test has a clear setup, one main action, and an assertion about the result. Its name says the condition and expected outcome. For example, `test_unreachable_device_is_not_ready` communicates more than `test_case_4`. Keep test data small enough that a reviewer can see the meaningful fields. If the test needs a large fixture, explain which parts matter or build it with a helper that makes defaults explicit.

Tests should be deterministic. A test that depends on a production API, a current timestamp, or an unseeded random value may pass and fail without a code change. Inject a clock, use a fixed response fixture, or replace a network client with a controlled stub. This does not mean every external component should be mocked. Use a real test environment when the purpose is to verify the integration itself. Keep that test separate from the fast unit suite.

Avoid tests that merely repeat the implementation. If production code and a test both hard-code the same mistaken assumption, the test will preserve the bug. Derive examples from the requirement and include boundary cases. For readiness, consider empty data, an unknown status, a timeout, and a valid ready state. Do not write dozens of near-identical tests when a small table of distinct cases makes the rule clearer.

TDD works best in small increments. A large test that requires several new modules before it can pass can hide the point of each change. Add one behavior, see its failing result, implement it, then refactor. If the test is difficult to write because the code has too many dependencies, that difficulty may reveal a design boundary worth improving.

## How it works in practice
Suppose a function should report a device ready only when the API says it is reachable and has no active maintenance blocker. Start by writing the expected cases. This example uses Python's built-in `unittest` structure and tests only the decision function.

```python
import unittest

def maintenance_ready(device):
    return device["reachable"] and not device["maintenance_blocker"]

class MaintenanceReadyTests(unittest.TestCase):
    def test_unreachable_device_is_not_ready(self):
        device = {"reachable": False, "maintenance_blocker": False}
        self.assertFalse(maintenance_ready(device))

    def test_blocked_device_is_not_ready(self):
        device = {"reachable": True, "maintenance_blocker": True}
        self.assertFalse(maintenance_ready(device))

    def test_reachable_unblocked_device_is_ready(self):
        device = {"reachable": True, "maintenance_blocker": False}
        self.assertTrue(maintenance_ready(device))

if __name__ == "__main__":
    unittest.main()
```

For an actual TDD cycle, first write one test for the unreachable case without the completed function. Run the test and confirm it fails because the function is missing or returns the wrong result. Implement only enough logic to pass. Add the blocked case next. Then add the ready case and refactor names or structure if the tests remain green. Running the tests after each small edit tells the developer which change introduced a regression.

The example assumes both keys exist and hold booleans. A production workflow must establish that contract separately. If API responses can omit either field, add tests for those cases and choose an explicit outcome, such as raising a validation error. Do not let a `KeyError` or truthiness rule accidentally authorize an operational change. Keep API parsing and readiness policy separate so each can be tested for its own rules.

In a network lab, an integration test can send a read-only request to a simulated or dedicated test device and check the response shape. A staging acceptance test can exercise the approved workflow from input validation through change preview and post-change verification. Do not point a test designed to generate a configuration change at production by default. Make target selection explicit and have safeguards reject an unapproved environment.

:::warning Common pitfalls
- Writing the test after the code and calling the sequence TDD. Start with an expectation and observe the failing test before implementing it.
- Treating a passing test as proof that the requirement is sound. Verify expected behavior against the approved request and current documentation.
- Testing only the happy path. Include unreachable, blocked, incomplete, and unknown states when they affect the decision.
- Allowing unit tests to contact production APIs. Use fixed responses for unit scope and a controlled environment for integration scope.
- Mocking every boundary and then assuming the real controller behaves the same way. Retain integration tests for protocol and platform behavior.
- Making a test depend on current time or changing inventory. Inject stable inputs so a failure points to a code or requirement change.
:::

:::exam-lens Exam focus
- Explain the red, green, refactor sequence and why the test is written before the implementation.
- Distinguish unit tests from integration and acceptance tests by the boundary they exercise.
- Identify expected behavior from requirements, then choose inputs that cover normal and failure states.
- Recognize that TDD improves repeatability but does not replace review, documentation checks, or testing in a representative environment.
:::

:::predict In the maintenance readiness test, an unreachable router returns `reachable=false` and `maintenance_window=true`, but the edited function returns `ready=true`; which result should the test require, and what does the failure establish?
Require `ready=false`. The failure establishes that the implementation violates the documented safety condition for an unreachable router. It does not by itself prove the test runner or fixture is wrong, so inspect the assertion and input, then make the smallest correction and rerun the focused test.
:::

```oca-lab
{
  "id": "ccnaauto-1-3-maintenance-readiness-branch",
  "title": "Resolve a maintenance readiness test failure",
  "type": "branch",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "The fixture for router edge-17 records reachable=false and maintenance_window=true. The test expects ready=false, but the function returns true. What is the next useful action?",
      "choices": [
        {"label": "Check the failing assertion and fixture, then reproduce this exact input", "verdict": "best", "outcome": "The mismatch is isolated to the unreachable-device case.", "explain": "The recorded inputs and expected result define a reproducible behavior. Confirming them distinguishes a production logic defect from a malformed test before editing code.", "next": "correct"},
        {"label": "Delete the assertion because the other readiness tests pass", "verdict": "avoid", "outcome": "The safety condition is no longer protected by the suite.", "explain": "Passing tests for reachable devices do not cover the observed edge-17 condition. Removing the assertion hides the regression instead of diagnosing it."}
      ]
    },
    "correct": {
      "prompt": "The fixture and assertion are correct: unreachable devices must never be marked ready. What should the engineer do after reproducing the failure?",
      "choices": [
        {"label": "Change the readiness logic to require reachability, then run focused and related tests", "verdict": "best", "outcome": "The safety rule is implemented and checked against neighboring cases.", "explain": "A narrow correction follows the stated contract. Related tests check that reachable devices with a valid window still behave as intended."},
        {"label": "Change the expected value to true so the current function passes", "verdict": "avoid", "outcome": "The test would encode the unsafe behavior as acceptable.", "explain": "The operational requirement says an unreachable router is not ready. Altering the expected value would contradict the requirement rather than fix the defect."}
      ]
    }
  }
}
```

## Summary
- TDD starts with an automated test for a behavior that needs to change.
- Confirm the test fails for the intended reason, make the smallest implementation change, then refactor with tests passing.
- Keep unit tests focused on isolated logic and use controlled inputs.
- Use integration and acceptance tests for connected components and end-to-end workflows.
- Include failure and boundary cases, especially when automation can affect network devices.
