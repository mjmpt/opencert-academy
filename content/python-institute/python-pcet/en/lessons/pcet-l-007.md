---
id: pcet-l-007
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.3
lang: en
title: Shape a Python test suite with the Test Pyramid
summary: Balance focused unit checks, integration checks, and user-facing tests to find defects quickly without
  making feedback slow or brittle.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test suite is a collection of test cases
- url: https://docs.python.org/3/library/unittest.mock.html
  title: unittest.mock, mock object library
  checked: '2026-12-13'
  expect:
  - replace parts of your system under test with mock objects
  - assert_called_once_with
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
A small payroll provider has a Python service that calculates weekly overtime and exports approved hours to an accounting API. After a change, the build pipeline takes 24 minutes, while a defect in the exported total reached a pilot customer. The engineering lead asks for a test plan that catches calculation mistakes quickly and still checks that the accounting handoff works.
:::

## What you need to know

### The pyramid is a planning model

The Test Pyramid is a way to reason about the mix of tests, not a feature built into Python. Its base contains many narrow checks of small units. The middle contains fewer checks across collaborating components. The top contains a small number of tests through a complete user or external system path. The exact shape varies by product. The useful principle is to keep the fast, precise feedback plentiful and reserve slower, more failure-prone checks for questions that need broader integration.

A unit test gives a function or class controlled inputs and checks an observable result. A test of `weekly_pay` can verify overtime arithmetic without a database or network. A component or integration test checks that two or more real components cooperate, such as a repository reading a temporary database and returning a payroll record. An end-to-end test exercises a deployed or near-production path through the interface a user or external system uses. These labels describe scope. A test is not a unit test merely because it uses `unittest`, and a test is not end-to-end merely because its name contains “integration.”

### Why a balanced mix helps

Narrow tests tend to localize failures. If one input-output rule fails, the changed function is a likely place to investigate. They also run without provisioning external services, so they can be run after each small edit. Their limitation is isolation: a passing calculation test says nothing about whether JSON serialization or authentication at the API boundary is correct.

Integration checks cover contracts between real pieces. They can reveal mismatched field names, transaction behavior, database constraints, and encoding issues. They need more setup and can fail because a dependency is unavailable. Keep their fixture controlled and their scope explicit. A temporary database or a local test server can be suitable if the test owns its lifecycle and cleans up reliably.

End-to-end checks validate a high-value path from the perspective of a user or dependent system. They can catch wiring, deployment configuration, and navigation problems that isolated tests cannot see. They are usually slower and their failures may have several possible causes. A small number of representative paths is easier to maintain than a large collection of nearly identical browser flows.

### Choosing boundaries and doubles

A test double replaces a dependency so a test can focus on the behavior under examination. Python's `unittest.mock` provides `Mock` and `patch`. Use a double when a real dependency would be expensive, unpredictable, or unsafe in a narrow test. For payroll, the unit test can replace the accounting client and assert that the exporter called it with the approved invoice. A separate integration test should use a controlled real HTTP server or contract fixture to verify request encoding and response handling.

Do not mock the function that the test is supposed to verify. If the test replaces the payroll calculation with a mock, it only checks the mock setup. Excessive mocks can reproduce the implementation's assumptions rather than test the system's behavior. A useful test boundary keeps the central code real and substitutes only the dependency whose behavior is outside the question being answered.

The pyramid also informs defect placement. If a business rule can be checked cheaply at the function boundary, add a focused test there. If a defect arises only because two components disagree about a field, cover that contract at their integration boundary. If the failure depends on the full sign-in and export path, add a carefully chosen end-to-end case. Fixing every failure only with a top-level test leaves feedback slow and diagnosis broad.

## How it works in practice

Start by writing down the payroll risks and assigning each one to the narrowest meaningful layer. The overtime rule belongs in a unit test. The database-to-export mapping belongs in an integration test. The full approval-to-export path belongs in one end-to-end check. This makes coverage intentional instead of measuring success by the total number of tests.

```python
from unittest import TestCase
from unittest.mock import Mock


def weekly_pay(hours: float, rate: float) -> float:
    regular = min(hours, 40)
    overtime = max(hours - 40, 0)
    return regular * rate + overtime * rate * 1.5


def export_invoice(client, invoice: dict) -> None:
    client.post_invoice(invoice)


class TestPayrollUnit(TestCase):
    def test_overtime_uses_one_and_a_half_rate(self):
        self.assertEqual(weekly_pay(44, 20), 920)

    def test_export_passes_approved_invoice_to_client(self):
        client = Mock()
        invoice = {"employee": "E-17", "total": 920}
        export_invoice(client, invoice)
        client.post_invoice.assert_called_once_with(invoice)
```

The first test exercises the arithmetic directly. It does not involve payroll storage, approvals, or an external provider. The second keeps the exporter real but substitutes its client, allowing the test to check the interaction without sending a network request. In a real module, import the production functions and use `patch` at the location where the code looks up the client. Avoid a test that simply asserts a mock returned a value that the test itself configured.

Next add an integration check using the production serializer and a controlled receiver. The test should submit a representative invoice and inspect the received body, status handling, and error mapping. Keep credentials and production endpoints out of this test. Then retain one end-to-end scenario that creates an approved payroll run and confirms the export result visible to an operator. Use synthetic employee data. The end-to-end test should not duplicate every arithmetic boundary already covered below it.

A practical feedback loop runs narrow tests locally and on each change, then runs the service integration group in the continuous integration environment. The full workflow can add a small end-to-end group after the components are available. If the entire suite takes 24 minutes, measure the layers separately. A slow test in the base may be doing external work that belongs in a higher layer. Move that work only after preserving an appropriate contract check.

### Compare test layers

| Layer | Typical scope | Main strength | Main cost or limitation |
|---|---|---|---|
| Unit | One function or class | Fast, specific feedback | Does not prove component wiring |
| Integration | Several real components | Finds boundary and contract defects | Needs controlled dependencies |
| End-to-end | A complete user or system path | Checks delivered behavior | Slow setup and broader diagnosis |

### Review results by question

When a test fails, ask what contract it was meant to check. A unit failure in the overtime rule points to arithmetic or its expected rule. An integration failure might indicate a schema change between the database and exporter. An end-to-end failure could arise from authentication, approval state, deployment configuration, or the external handoff. Test names should state the behavior, and fixtures should make relevant inputs visible. This evidence helps the next on-call engineer act without reading every test helper first.

### Worked diagnostic: a mocked export leaves the real contract untested

The payroll unit suite verifies `weekly_pay(44, 20) == 920` and confirms that `export_invoice` calls a mock client once with the approved invoice. These checks provide fast evidence for the arithmetic and the caller's interaction with its substitute. They do not prove that the production serializer emits the field names or body expected by the accounting API. Add a controlled integration test with a local receiver that inspects the request body and returns a documented response. Keep one representative end-to-end path for approval through export, because that path also exercises configuration and workflow wiring. The pyramid is a planning model: place each risk at the narrowest boundary that can observe it, then keep broader checks few and representative.

:::predict The unit test confirms pay of 920 for 44 hours at rate 20, and a mock confirms one exporter call with an invoice. What important claim is still untested before relying on the accounting handoff?
The real serialization and API contract remain unverified. Use a controlled integration receiver to inspect the encoded request fields and response handling, then retain a representative end-to-end approval-to-export check for wiring. The unit and mock checks do not prove either real boundary.
:::

```oca-lab
{
  "id": "pcet-l-007-select-test-pyramid-boundary",
  "type": "branch",
  "title": "Select the next test at the useful boundary",
  "prompt": "Use the evidence already gathered and target the remaining contract.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A unit test confirms `weekly_pay(44, 20) == 920`. Another test uses a mock and confirms `export_invoice` calls `post_invoice` once. The release still lacks evidence that the serialized body matches the accounting API. What is the next useful check?",
      "choices": [
        {
          "label": "Add a controlled integration check with a local receiver that inspects the request body and response handling.",
          "verdict": "best",
          "outcome": "The real serializer and client behavior are exercised without calling the production service.",
          "explain": "A mock verifies an interaction with the substitute, not the API contract.",
          "next": "second"
        },
        {
          "label": "Repeat the same unit arithmetic test with another identical input.",
          "verdict": "avoid",
          "outcome": "This adds little evidence about the untested serialization and external contract.",
          "explain": "Select the boundary that contains the remaining uncertainty."
        },
        {
          "label": "Replace the payroll calculation with a mock and call that an end-to-end test.",
          "verdict": "avoid",
          "outcome": "The central behavior is removed, and the test does not traverse the user workflow.",
          "explain": "Classify a test by the real components and boundaries it exercises."
        }
      ]
    },
    "second": {
      "prompt": "The local receiver confirms the expected JSON fields and response mapping. The business needs confidence in approval-to-export wiring. Which check complements the focused tests?",
      "choices": [
        {
          "label": "Add one representative end-to-end scenario using synthetic employee data and approved workflow criteria.",
          "verdict": "best",
          "outcome": "The full path checks workflow and configuration that unit and integration boundaries do not cover.",
          "explain": "Keep the broad check representative because it is slower and harder to diagnose."
        },
        {
          "label": "Move every arithmetic boundary case into browser end-to-end tests.",
          "verdict": "avoid",
          "outcome": "Duplicated broad tests slow feedback and make local calculation defects harder to isolate.",
          "explain": "Keep detailed arithmetic at the unit boundary."
        },
        {
          "label": "Use production employee records so the path appears realistic.",
          "verdict": "avoid",
          "outcome": "Real personal data is unnecessary for this acceptance of test behavior and increases exposure.",
          "explain": "Use synthetic records that cover the required workflow."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting every check at the top.** A large end-to-end suite is slow and failures can have many causes. Cover simple rules at the unit boundary.
- **Treating a mock assertion as proof of integration.** A mock confirms how code used the mock. Keep a separate check with the real contract boundary.
- **Using the framework name to classify scope.** `unittest` can run unit or integration tests. Describe the components actually exercised.
- **Testing implementation details without a behavior reason.** Assertions on private call order break during harmless refactoring. Check stable outputs or external contracts.
- **Duplicating the same cases across all layers.** Test each risk deeply at its narrowest layer, then keep broader checks representative.
- **Making fixtures share mutable state.** Shared state can make order affect results. Give tests isolated setup and cleanup.
:::

:::exam-lens Exam focus
- Select a narrow unit check for a deterministic function rule.
- Choose an integration test when correctness depends on a boundary between real components.
- Reserve end-to-end tests for representative user or external-system paths.
- Explain what a test double isolates and what its result cannot establish.
- Relate test scope to feedback speed, fault localization, and maintenance cost.
:::

## Summary

- The Test Pyramid guides test strategy; it is not a Python command or framework setting.
- Unit tests are narrow and fast, integration tests exercise real boundaries, and end-to-end tests check complete paths.
- `unittest.mock` can isolate a dependency while leaving the behavior under test real.
- A passing mock-based test does not prove that the real integration contract works.
- Place each risk at the narrowest layer that can meaningfully observe it.
