---
id: pcet-l-010
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.6
lang: en
title: Isolate code with deliberate test doubles
summary: Choose stubs, mocks, and fakes to control dependencies while preserving meaningful behavior.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.mock.html
  title: unittest.mock, mock object library (Python)
  checked: '2026-12-13'
  expect:
  - replace parts of your system under test with mock objects
  - make assertions about how they have been used
  - The patch() decorator / context manager makes it easy to mock classes
- url: https://docs.python.org/3/library/unittest.mock-examples.html
  title: unittest.mock, getting started (Python)
  checked: '2026-12-13'
  expect:
  - assert_called_once_with()
  - side_effect can also be set to a function or an iterable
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
A small clinic has a reminder service that formats an appointment message and sends it through an external messaging gateway. The gateway is rate-limited and sends real messages, so developers cannot safely call it during every unit test. The team needs deterministic checks of formatting, recipient selection, and retry behavior without hiding bugs in the reminder code.
:::

## What you need to know

### A test double replaces a dependency for a purpose

A test double stands in for a collaborator used by the code under test. The word covers several patterns. A stub supplies predetermined responses. A mock records interactions so a test can verify that an expected call occurred. A fake has a working but simplified implementation, such as an in-memory repository. A spy wraps or observes a real collaborator while recording selected calls. Teams sometimes use these labels loosely, so focus on what the replacement does and what the test claims.

Use a double when a dependency is slow, costly, nondeterministic, unavailable, or capable of an unwanted side effect. A gateway double can return a known accepted response. A fake appointment store can hold a few synthetic records. Doubles should make the boundary explicit. They should not reproduce the entire external service, and they cannot establish that the real gateway or database behaves exactly as expected. Keep separate integration checks for those contracts where practical.

### Stubs and mocks answer different questions

A stub answers “what does the code do when its dependency returns this value?” For a reminder formatter, a stub clock can supply a fixed time so that date text is stable. A mock answers “did the code interact with this dependency in the required way?” For delivery, a mock can show that the service was called once with the approved recipient and message. Overusing interaction assertions couples tests to implementation details. Prefer asserting externally meaningful effects, such as one notification to the chosen contact, rather than every internal helper call.

A fake can be more readable than a complex mock when several operations are needed. An in-memory repository might implement `get` and `save` using a dictionary. It should preserve the behavior that matters to the unit under test, such as returning no record for an unknown identifier. A simplistic fake that always returns a record can produce false confidence. The team should name what the fake does not model, especially transaction, concurrency, and persistence behavior.

### Python mock tools and patch location

The standard library's `unittest.mock` provides `Mock`, `MagicMock`, and `patch`. A mock records calls and lets a test configure return values or side effects. `assert_called_once_with` checks both that one call occurred and that its arguments matched. `side_effect` can raise an exception, compute a value, or provide a sequence of values. This makes it useful for controlled failure paths, such as a transient first gateway error followed by success.

`patch` temporarily replaces an attribute during a test and restores it when the scope ends. Patch the name where the production module looks it up. If `reminders.py` imported `send_message` directly, patching the original library's function may not replace the already imported name. Patching the wrong namespace leaves the real operation active. Prefer dependency injection when the design already accepts a sender object, because it makes the boundary visible and avoids global replacement.

Mocks can be permissive. Accessing an unknown attribute may create another mock, allowing a misspelled method to pass unnoticed. Use `spec` or `autospec` when appropriate to constrain the replacement to a real object's interface and call signature. This catches some incorrect test usage, but it does not prove that the external service's semantics were modeled correctly.

### Comparison table

| Double | Behavior | Strong fit | Main risk |
|---|---|---|---|
| Stub | Returns a configured answer | Control time or a lookup result | Does not verify use by itself |
| Mock | Records calls and supports assertions | Check a required boundary interaction | Tests can become coupled to implementation |
| Fake | Implements a simplified working model | Exercise several repository operations | Simplified rules can differ from production |
| Real dependency | Uses the actual service or adapter | Contract and integration evidence | Slow, costly, unsafe, or nondeterministic |

## How it works in practice

A reminder service can receive its sender as a dependency. The test substitutes a mock with the same callable interface and checks the public behavior:

```python
import unittest
from unittest.mock import Mock


def send_reminder(sender, address, appointment):
    message = f"Your visit is at {appointment}."
    return sender(address, message)


class TestReminder(unittest.TestCase):
    def test_sends_formatted_message_to_selected_contact(self):
        sender = Mock(return_value="queued")

        result = send_reminder(sender, "patient@example.test", "10:30")

        self.assertEqual(result, "queued")
        sender.assert_called_once_with(
            "patient@example.test", "Your visit is at 10:30."
        )
```

This test verifies the reminder's output and the boundary interaction. It does not claim the gateway accepted a message, because the gateway is replaced. A separate integration test can use a controlled test endpoint and synthetic recipient. Keep that test isolated from routine unit checks so a real notification cannot accidentally reach a patient.

For retry logic, use `side_effect` to describe a limited sequence of outcomes. One call can raise a temporary exception and the next can return a queued result. Then assert the retry limit and final behavior. Also test a permanent error separately, so a bug does not create an unbounded retry loop. The mock's sequence is a test arrangement, not proof that the gateway uses those exact exception types; confirm those types from the gateway's official contract before relying on them.

When patching an imported function, a context manager scopes the replacement:

```python
# reminders.py imports: from gateway import send_message
from unittest.mock import patch
import reminders

with patch("reminders.send_message", autospec=True) as send:
    send.return_value = "queued"
    result = reminders.deliver("patient@example.test", "10:30")
    send.assert_called_once()
```

The target string names the symbol used inside `reminders`. The context manager restores it even if an assertion fails. In maintainable suites, put this arrangement inside a test method and assert the resulting value and relevant arguments. Do not patch a broad module or class when a narrow boundary is enough.

Choose the smallest double that gives the test control and evidence. If only a time value matters, a simple injected fixed value may be clearer than a mock. If multiple repository calls matter, a fake may express the workflow better. If call count and arguments are the behavior under test, a mock is suitable. Keep at least one test at the integration boundary to detect assumptions that unit doubles cannot reveal.

:::predict The clinic unit test reports one call to `sender`, but the test patched `gateway.send_message` while `reminders.py` imported the function directly. The real gateway log has a delivery. What evidence shows the test boundary failed?

**Answer:** The production lookup name was not replaced. Patch `reminders.send_message` or inject the sender, then confirm the test double receives the call and the controlled test creates no real delivery.
:::

```oca-lab
{
  "id": "pcet-l-010-clinic-double-boundary",
  "type": "branch",
  "title": "Choose a safe clinic reminder test boundary",
  "prompt": "Use the case evidence to select a check that proves the required behavior without contacting a patient.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A reminder unit test checks the formatted text. A gateway mock records one call, but the test patched the original gateway module and the clinic log shows one real delivery. What should the team do first?",
      "choices": [
        {
          "label": "Run the same unit test with a real patient address to confirm the log.",
          "verdict": "avoid",
          "outcome": "The test creates another external side effect and risks exposing patient information.",
          "explain": "Use a synthetic recipient and keep unit checks away from the real gateway."
        },
        {
          "label": "Patch `reminders.send_message`, the lookup used by the module, and assert the synthetic recipient and text.",
          "verdict": "best",
          "outcome": "The unit test now observes the intended boundary without a real message.",
          "explain": "The imported name is resolved in `reminders`, so replace that name or inject the sender.",
          "next": "second"
        },
        {
          "label": "Remove the call assertion and keep only the formatter result.",
          "verdict": "avoid",
          "outcome": "The formatting check remains useful, but it no longer checks delivery selection.",
          "explain": "Keep an assertion for the externally meaningful boundary interaction."
        }
      ]
    },
    "second": {
      "prompt": "The patched test now records one call to the synthetic address. Which additional evidence should the release record request?",
      "choices": [
        {
          "label": "A larger mock assertion for every internal helper call.",
          "verdict": "avoid",
          "outcome": "More internal call detail couples the test to implementation and still says nothing about the gateway contract.",
          "explain": "Assert meaningful effects and reserve actual boundary behavior for integration evidence."
        },
        {
          "label": "A screenshot of the real clinic delivery log.",
          "verdict": "avoid",
          "outcome": "The evidence includes a real patient-facing side effect and does not make the test safe or repeatable.",
          "explain": "Use the approved controlled endpoint and synthetic recipient."
        },
        {
          "label": "A controlled integration check against the gateway test endpoint, with synthetic data and the documented response contract.",
          "verdict": "best",
          "outcome": "The adapter contract is checked separately while routine unit tests remain isolated.",
          "explain": "A mock cannot establish how the actual adapter handles the controlled endpoint response."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Mocking every collaborator.** Keep useful local logic real and replace only costly or risky boundaries.
- **Patching the definition instead of lookup site.** Patch the name referenced by the module under test.
- **Asserting implementation choreography.** Check meaningful boundary effects rather than every internal call.
- **Using permissive mocks for rich interfaces.** Add a spec or autospec to catch misspelled members and invalid signatures.
- **Treating a fake as production evidence.** Test important integration contracts against a controlled real boundary.
:::

:::exam-lens Exam focus
- Distinguish stubs, mocks, fakes, and real dependencies by their purpose.
- Select a double to control nondeterminism, cost, or side effects.
- Explain return values, call assertions, side effects, and scoped patching in `unittest.mock`.
- Recognize that isolated unit tests do not replace integration evidence.
:::

## Summary

- A test double replaces a collaborator to control a test boundary.
- Stubs provide answers, mocks record interactions, and fakes implement simplified behavior.
- Python `Mock` and `patch` support controlled calls and scoped replacement.
- Patch the symbol where the code under test looks it up.
- Keep integration checks because doubles cannot validate the real dependency.
