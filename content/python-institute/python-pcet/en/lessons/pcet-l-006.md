---
id: pcet-l-006
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.2
lang: en
title: Choosing the right testing level
summary: Separate unit, integration, system, and acceptance testing by scope, dependencies, and decision owner.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test suite is a collection of test cases
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - To perform regression testing
  - This won’t display anything unless an example fails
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
A regional clinic replaces a small appointment reminder service written in Python. The developer has tested the function that formats a reminder, but the service also reads appointments from a database, sends messages through an external provider, and must meet a clinic workflow agreed with reception staff. The release coordinator needs to know which checks belong at each testing level and why a passing function test alone cannot authorize rollout.
:::

## What you need to know

### Unit level

Unit testing checks a small, isolated part of a program, such as a function or method. A unit test gives fast feedback about a narrow rule and helps pinpoint the source of a failure. The unit might be a single function or a small cohesive component, depending on the design. Isolation matters: if a test depends on a live database or messaging provider, a failure may come from that dependency rather than the unit’s own logic.

A Python `unittest.TestCase` represents a test case and provides assertion methods. Test methods conventionally start with `test`. A fixture can prepare and clean up resources. At this level, use ordinary in-memory values or controlled substitutes where appropriate. A unit test for formatting can verify the exact string for a date and patient name without opening a network connection.

### Integration level

Integration testing checks interactions between components, services, or systems. It can reveal mismatched assumptions at boundaries, such as a database returning a timezone-aware timestamp when the application expects a naive value. An integration test should exercise the actual interface between the selected parts. The scope may include two modules, a service with its database, or an application and an external system, depending on the objective.

Integration checks are usually slower and require more setup than isolated unit tests. Their environment and dependencies must be known. A test that claims to check a database integration should not silently substitute an in-memory object that behaves differently. Conversely, testing an external provider may be costly or unsafe, so a documented sandbox or test endpoint can be suitable where its behavior is understood.

### System and acceptance levels

System testing evaluates the integrated system as a whole against its specified requirements. It can cover complete workflows, configuration, interfaces, error handling, and operational behavior in a representative environment. A system test for reminders might begin with an eligible appointment and confirm that the service creates the correct outgoing message and records a delivery attempt.

Acceptance testing evaluates whether the system meets user, business, or contractual needs and is suitable for the intended use. The clinic's reception staff or authorized representative can validate whether timing, message wording, and exception handling fit the agreed workflow. Acceptance criteria should be defined before the test. A technical system test can pass while a business stakeholder rejects unclear wording or an unsuitable workflow.

The names are useful, but teams can draw boundaries differently. The reliable way to classify a test is to state its target, scope, dependencies, and acceptance authority. “Integration test” should mean more than “a test that happens to call two functions.” The test record should make its boundary explicit.

### Relating levels to test evidence

The levels complement one another. Unit tests catch local logic errors. Integration tests check important connections. System tests exercise end-to-end behavior in a controlled environment. Acceptance tests let intended users decide whether the product meets agreed needs. None replaces the others because each observes a different boundary or decision.

Test documentation helps the next person understand what was checked. Record the test objective, preconditions, data, steps or automation entry point, expected result, actual result, environment, and status. For automated tests, the code and runner output can provide much of this evidence. Python's `unittest` supports suites that aggregate test cases and runners that orchestrate execution and report outcomes. `doctest` is useful when examples in documentation should remain executable, but a passing documentation example does not validate the full service workflow.

A regression test repeats a check after a change to identify an unintended effect. Regression testing can occur at any level. A unit regression test may be quick and precise; an end-to-end regression test may offer broad evidence but take more time and have more failure points. Select a balanced set according to the consequence of failure and the cost of running and maintaining each test.

## How it works in practice

The clinic team first writes a small formatting unit and checks it without external dependencies. Then it tests the database mapping and message adapter at their boundaries. Finally, it runs a workflow in a representative environment and asks reception staff to evaluate the result against the approved criteria.

```python
import unittest
from datetime import date


def reminder_text(patient_name, appointment_day):
    return f"Hello {patient_name}, your appointment is on {appointment_day:%Y-%m-%d}."


class ReminderTextTests(unittest.TestCase):
    def test_formats_date_and_name(self):
        actual = reminder_text("Ari", date(2026, 12, 20))
        self.assertEqual(actual, "Hello Ari, your appointment is on 2026-12-20.")


if __name__ == "__main__":
    unittest.main()
```

This unit check targets one function and has no database, clock, or network dependency. It is intentionally narrow. It does not show that the database query selects the correct appointment, that a provider accepts the payload, or that staff approve the wording. Those are different claims and require different evidence.

At the integration boundary, the team can run the adapter against a disposable test database and a local fake message endpoint that implements the documented interface. The setup should include representative timezone data and the same schema version expected in deployment. The test should assert both the payload sent and the status recorded. If the external provider has a safe sandbox, a separate integration run can verify provider-specific behavior. Credentials and real patient details must not be copied into source control or test logs.

A system test starts the configured service with the test database and exercises a complete reminder workflow. It checks eligibility, message generation, delivery attempt recording, and a failure path such as a provider timeout. Acceptance testing then asks authorized reception staff to evaluate the workflow using synthetic patient data and pre-agreed criteria. The acceptance decision belongs to the designated business representative, not to a developer simply because automated tests passed.

| Level | Primary scope | Typical clinic example | Main question answered |
|---|---|---|---|
| Unit | One function or component | Format one appointment reminder | Does this local rule behave as expected? |
| Integration | Connected components or systems | Map a database row into a provider payload | Do these parts exchange the right data? |
| System | Integrated application | Process an eligible appointment end to end | Does the configured system meet its requirements? |
| Acceptance | User or business need | Reception staff review timing and wording | Is the result suitable for the agreed workflow? |

When a check fails, classify the evidence before assigning ownership. A unit failure usually points to local logic or an incorrect expectation. An integration failure may expose a contract mismatch. A system failure could involve configuration or multiple components. An acceptance concern may indicate that the requirement itself is incomplete or that the delivered workflow does not satisfy it. These are tendencies, not rigid rules; investigate the actual evidence.

### Worked diagnostic: the failing boundary sits between the query and adapter

The reminder-formatting unit test passes for the expected appointment date, but a controlled integration run sends the booking-creation date to a local fake message endpoint. The formatter's output is correct when given the right date, and the fake endpoint receives exactly the payload the adapter built. This evidence points to the mapping between the database row and the adapter input, not to the formatting unit itself. Inspect the selected column and timezone conversion at that boundary, then add an integration assertion using distinct creation and appointment dates. A system test can later verify eligibility, message attempt recording, and configuration together. Reception acceptance still answers whether the wording and timing suit the clinic workflow. Classify by the exercised boundary, not by the test file name.

:::predict The formatting unit passes, but an integration run sends `created_at` to a local fake message endpoint instead of the required `appointment_at`. Where should the defect be investigated, and what should the integration check assert?
Inspect the database-to-adapter mapping and any date conversion at that boundary. Use different creation and appointment dates, then assert that the outgoing payload contains the appointment date and that the fake endpoint records the expected request. A unit formatting pass does not establish correct integration mapping.
:::

:::warning Common pitfalls
- **Calling a test an integration test because it imports two modules.** Identify the real boundary being exercised and whether external behavior is involved.
- **Treating a unit test as proof of the complete workflow.** Add checks for dependencies and end-to-end behavior where risk warrants them.
- **Using production data in acceptance checks.** Prepare synthetic data that covers realistic cases without exposing personal information.
- **Asking users to accept undefined criteria.** Agree the workflow and expected outcomes before running acceptance testing.
- **Making every test end to end.** Broad tests are slower and can fail for several reasons; retain focused checks for faster diagnosis.
:::

:::exam-lens Exam focus
- Classify a check by the scope and boundary it exercises.
- Explain what unit and integration tests can reveal about a Python application.
- Distinguish testing the integrated system from user acceptance of business needs.
- Recognize that regression testing can be performed at several levels.
- Match test evidence and decision ownership to the stated purpose.
:::

## Summary

- Testing levels describe scope and boundary, from a small unit through user acceptance.
- Unit tests isolate local logic; integration tests examine interactions.
- System tests evaluate the configured application as a whole against requirements.
- Acceptance tests determine whether authorized users or stakeholders accept intended use.
- A test record should state its scope, data, environment, expected result, and outcome.
