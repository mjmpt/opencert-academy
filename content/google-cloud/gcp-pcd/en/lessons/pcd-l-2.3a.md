---
id: pcd-l-2.3a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.3]
lang: en
title: "Write unit tests for cloud application behavior"
summary: "Isolate business logic from Google Cloud clients, then test inputs, outputs, errors, and idempotent behavior with small fixtures."
origin: ai-draft
sources:
  - url: https://cloud.google.com/python/docs/reference
    title: "Google Cloud client library references"
    checked: 2026-12-19
    expect: ["Cloud Client Libraries", "access Google Cloud APIs"]
  - url: https://cloud.google.com/functions/docs/samples/functions-pubsub-unit-test
    title: "Unit test a Pub/Sub function"
    checked: 2026-12-19
    expect: ["unit test a function", "triggered by Pub/Sub"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A claims application has a function that calculates an eligibility decision, reads a customer record, and writes an audit event. A developer changes the threshold logic, but the only test requires a live project and a populated database. The test is slow and sometimes fails because a shared fixture is modified. The team separates business rules from cloud adapters and adds fast unit tests that run on every change.
:::

## What you need to know

### Unit tests isolate behavior from infrastructure

A unit test checks a small piece of code with controlled inputs and expected outputs. For cloud applications, keep domain logic separate from Google Cloud clients where possible. A function that calculates eligibility should receive the needed values and return a result; a separate adapter should read data and write events. This makes the business rule testable without a network or project resource.

Use dependency injection or small interfaces for external clients. The production implementation calls Firestore, Pub/Sub, or Cloud Storage. A test fake can capture the method call and return a known result. The fake should represent only the behavior the unit under test needs. If the test depends on undocumented behavior of the fake, it may pass while production fails.

Test ordinary values, boundaries, and invalid input. If eligibility changes at age 18, include values immediately below, at, and above the threshold. If an event payload must include an ID and timestamp, test missing fields and invalid formats. Use table-driven tests for related cases and synthetic data rather than copying production records.

### Errors and retries need explicit tests

Application code should distinguish permanent failures from transient service failures. A permission error or invalid request is generally not repaired by retrying the same call. A temporary unavailable response may be retryable if the operation is safe to repeat and the service contract supports it. Tests should verify the classification, attempt limit, backoff behavior, and final error returned to the caller.

Idempotency matters when clients retry after timeouts. A request may have committed even if the caller did not receive a response. Use an idempotency key and test that submitting the same operation twice produces one logical result. For event consumers, test duplicate delivery and confirm that processing does not duplicate a charge or audit record.

Avoid tests that merely assert a function did not crash. Check meaningful state and outputs. A test should fail when the wrong resource ID is used, when an event is missing a required field, or when an error is incorrectly treated as success. Keep test names tied to behavior so failures help diagnose the problem.

### Test design supports maintainable changes

Prefer deterministic tests. Avoid relying on wall-clock time, random ordering, real network calls, or unspecified map iteration. Inject a clock or seed randomness where needed. Keep fixtures minimal so a failure points to the relevant condition. A large snapshot can hide which field matters and make harmless output changes difficult to review.

Use mocks sparingly. A mock can verify that the application called a dependency with specific arguments, but over-mocking implementation details makes tests brittle. A fake with a clear contract is often easier to reason about. For API request serialization, a local HTTP test server can verify the actual request path, headers, and body without calling the live Google endpoint.

| Test target | Useful assertion | Avoid |
|---|---|---|
| Business rule | Correct result at boundary values | Requiring a live cloud database |
| Cloud adapter | Correct resource name and request payload | Mocking every internal method call |
| Error handling | Permanent errors fail, transient errors follow policy | Retrying every exception forever |
| Idempotency | Duplicate request creates one logical action | Assuming a timeout means no write occurred |
| Time-dependent logic | Result uses injected clock | Sleeping in a test until time passes |

## How it works in practice

The team defines a pure eligibility function and a service that coordinates database access. The unit test covers the decision boundary and the service test uses a fake repository that records writes. An adapter test uses a local HTTP server or emulator when the client protocol must be checked. Cloud integration tests remain separate and run with a restricted test identity.

```python
def eligible(account_age_days, unpaid_balance):
    return account_age_days >= 30 and unpaid_balance == 0

def test_eligibility_boundary():
    assert eligible(29, 0) is False
    assert eligible(30, 0) is True
    assert eligible(30, 1) is False
```

The team also tests service idempotency. It submits the same request key twice and confirms the repository has one decision record. It tests a permission error and confirms the handler surfaces a failure rather than retrying indefinitely. These tests run without production credentials and use no real customer data.

When a test uses a fake clock, keep the production clock interface small and explicit. This makes expiration and scheduling behavior testable without sleeping or depending on the machine's time zone.

CI installs pinned test dependencies and runs the unit suite for every commit. A separate job runs integration tests against a temporary project or controlled emulator. The pull request records test results and changed behaviors. When production incidents reveal an untested condition, the team adds a failing regression test before changing the implementation.

Test naming should state the behavior and condition, such as `rejects_expired_token` or `deduplicates_repeated_event`. Avoid names such as `test_function_1`, which do not help an engineer locate intent when a build fails. A failed assertion should show expected and actual values without dumping an entire private record. The team can then reproduce the failure locally with the same small fixture and determine whether the code or expectation changed.

### Resolve the competing evidence

A calculation test passes locally, but deployed requests fail when an optional discount field is absent. Serialization changes and an unchecked business assumption are competing explanations. Inspect the function boundary and fixture shape. If the calculation receives a missing field, test the documented default or validation error directly. Do not mock the calculation itself. Keep client construction outside the pure calculation and test the adapter separately. Record the input shape and expected result so a refactor cannot turn malformed requests into silent zero charges.

```oca-lab
{
  "id": "gcp-pcd-unit-test-triage",
  "type": "branch",
  "title": "Triage a missing discount field",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "The invoice function receives a request without discount.",
      "choices": [
        {
          "label": "Test the missing field against the documented default or validation rule, then isolate the pure calculation.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The missing-field rule is established.",
          "explain": "An explicit boundary case catches the business defect without requiring cloud infrastructure."
        },
        {
          "label": "Mock the calculation and assert only that the cloud client was called.",
          "verdict": "avoid",
          "outcome": "A cloud dependency is kept outside the unit boundary.",
          "explain": "The mocked calculation is never exercised, so the important behavior remains untested."
        }
      ]
    },
    "verify": {
      "prompt": "The contract says an omitted discount means zero. What assertion would catch a regression on a subtotal of 120 before tax?",
      "choices": [
        {
          "label": "Assert that both an absent discount and an explicit zero produce 120.",
          "verdict": "best",
          "outcome": "Both representations of the default are exercised.",
          "explain": "A comparison against the expected amount detects a calculation error even if the two cases agree."
        },
        {
          "label": "Check only that both requests return the same value.",
          "verdict": "avoid",
          "outcome": "An identical error can pass both cases.",
          "explain": "Two incorrect totals of zero would also satisfy equality."
        }
      ]
    }
  }
}
```

Keep fixtures small enough that a failure points to one rule. A test name should describe the input condition and expected behavior. When a rule changes, update the contract and its boundary cases together, then run the test without network access.

:::warning Common pitfalls
- **Writing only live integration tests.** Keep business rules in fast unit tests.
- **Testing implementation call counts instead of outcomes.** Assert meaningful behavior and external contract.
- **Ignoring boundary values.** Test just below, at, and above thresholds.
- **Assuming a timeout means the operation did not commit.** Test idempotent retry behavior.
- **Using production data as a fixture.** Create small synthetic cases.
- **Mocking undocumented service behavior.** Use real service tests for behavior that matters to correctness.
:::

:::predict A calculation passes populated requests but fails when an optional field is absent. What should the unit test define?
Test the missing-field input against the business rule, including a default or validation error.
:::

:::exam-lens Exam focus
- Explain why cloud client access should be separated from core application logic.
- Select unit tests for fast, deterministic business behavior checks.
- Test boundaries, invalid inputs, errors, and retries.
- Apply idempotency to operations that may be repeated after timeouts.
- Distinguish unit tests from emulator and cloud integration tests.
:::

## Summary

- Unit tests isolate business logic from infrastructure.
- Small, synthetic fixtures make failures easier to understand.
- Test both successful results and invalid or transient conditions.
- Idempotency protects operations from duplicate requests.
- Keep live service behavior checks in separate integration tests.
