---
id: pcet-l-019
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.3
lang: en
title: Trace test behavior with structured logging
summary: Configure loggers and capture useful execution context while keeping test output controlled.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/logging.html
  title: logging, Logging facility for Python
  checked: '2026-12-13'
  expect:
  - flexible event logging system
  - all Python modules can participate in logging
  - The root logger is created with level WARNING
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - Understand and Apply Logging for Debugging and Testing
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
A regional support team has a Python job that retries failed inventory updates. A nightly test reports only that an update failed, so the on-call engineer cannot tell whether the job selected the wrong record, retried too often, or received a timeout. The team needs useful diagnostic events without printing secrets or flooding normal runs.
:::

## What you need to know

### A log record is an event with context

Python's `logging` package lets application modules create records at different severities and send them to configured destinations. A record commonly includes a severity, logger name, message, and time. Extra contextual fields can identify a task or record. This gives an operator a timeline that can be compared with test assertions and external service responses.

Logging and `print()` solve different needs. `print()` writes text immediately to a stream and leaves filtering and routing to the caller. Logging records pass through levels, handlers, and formatters. A handler decides where accepted records go, such as a console or a file. A formatter controls presentation. A filter can further decide which records a handler accepts. Separating these roles allows a test run to show warnings while a diagnostic run captures detailed events.

### Use named loggers and levels deliberately

Create a module logger with `logging.getLogger(__name__)`. Module names form a hierarchy, so an application can configure a parent or the root logger while modules continue to identify their origin. Repeated calls for the same logger name return the same logger object. Avoid creating logger instances directly.

The conventional levels are `DEBUG`, `INFO`, `WARNING`, `ERROR`, and `CRITICAL`, from more detailed to more severe. A logger's threshold filters out records below its effective level. A handler may also have its own threshold, so a record must pass both relevant controls. By default, the root logger starts at `WARNING`; a bare `logger.info()` may therefore be invisible until configuration lowers the threshold.

Choose a level by operational meaning. `DEBUG` is for detail useful during diagnosis. `INFO` records normal milestones. `WARNING` signals an unexpected condition that did not stop the operation. `ERROR` indicates a failed operation. `CRITICAL` represents a severe failure that may require immediate attention. These are conventions, so a team should use them consistently rather than treating them as automatic actions.

### Understand handlers and propagation

Loggers create records; handlers emit them. A logger with no handler of its own can pass records to ancestor loggers when propagation is enabled. This hierarchical behavior is useful for libraries: they can emit records without deciding whether an application writes to a file, console, or service. Applications usually configure logging at the entry point.

Attaching handlers to both a child logger and an ancestor can cause duplicate output because the record is handled at each point in the propagation path. If duplication appears, inspect handler placement and the `propagate` setting before suppressing messages. Setting propagation to false stops a child record from reaching ancestor handlers, which is appropriate only when the child has an intentional separate destination.

### Test observable logging behavior

Tests should assert a meaningful behavior, not every incidental wording choice. Python's `unittest` provides `assertLogs()` to capture records at a chosen logger and minimum level. A test can check that an error is emitted for a rejected update, while the implementation remains free to revise harmless message phrasing. For a test that needs exact text or custom handlers, attach a controlled handler and remove it during cleanup.

Tests must isolate logging configuration. Root logger state is shared within a process, so changing it in one test can affect another test. Prefer a named logger, scoped capture helpers, and cleanup. Avoid changing global configuration at import time. A module should create its logger when imported, while the executable entry point configures destinations and thresholds.

### Keep diagnostic records safe and useful

Include stable identifiers and decision points, such as a request ID, retry number, or outcome. Do not record passwords, access tokens, private keys, or full sensitive payloads. When a value could contain user data, log a limited identifier or a redacted form. A log message should answer what the program was doing and what happened, without repeating a secret.

Do not use logging as a replacement for assertions. An assertion verifies an expected condition and causes a test failure when it is false. A log records an event for later inspection. A test can both assert the returned result and capture a warning when a retry path occurs. This makes the failure deterministic while preserving diagnostic context.

## How it works in practice

The inventory updater receives a client and logs retry decisions. The client can be a small fake in a test, so the test exercises the real decision code without calling a production endpoint.

```python
import logging

logger = logging.getLogger(__name__)

def update_inventory(client, item_id, attempts=2):
    for attempt in range(1, attempts + 1):
        try:
            client.update(item_id)
            logger.info("inventory update completed", extra={"item_id": item_id})
            return True
        except TimeoutError:
            logger.warning(
                "inventory update timed out",
                extra={"item_id": item_id, "attempt": attempt},
            )
    return False
```

This function does not configure global logging. The caller decides where the records go. The `extra` mapping attaches attributes to the record, which a custom formatter can include. A formatter that references custom fields must ensure those fields exist for every record it formats. In a larger application, a filter or adapter can supply consistent context.

The test below checks the failed result and captures the warning. Run it with Python 3 using `python3 -m unittest`.

```python
import logging
import unittest
from updater import update_inventory

class TimeoutClient:
    def update(self, item_id):
        raise TimeoutError("temporary failure")

class UpdateTests(unittest.TestCase):
    def test_timeout_is_reported_for_each_attempt(self):
        with self.assertLogs("updater", level="WARNING") as captured:
            result = update_inventory(TimeoutClient(), "SKU-42", attempts=2)

        self.assertFalse(result)
        self.assertEqual(len(captured.records), 2)
        self.assertEqual(captured.records[0].attempt, 1)
        self.assertEqual(captured.records[1].item_id, "SKU-42")
```

`assertLogs()` captures records at the named logger or its descendants and checks the requested minimum level. The assertions use record attributes for structured context rather than coupling the test to punctuation in the formatted output. The fake always raises, which makes the retry path repeatable. A second test should cover a successful update and confirm that the function returns true.

| Need | Logging choice | Test evidence |
|---|---|---|
| Diagnose a branch locally | `DEBUG` record with decision context | Capture the expected record when the branch is taken |
| Record a normal milestone | `INFO` record | Assert the operation result; capture only if emission matters |
| Report a recoverable timeout | `WARNING` record | Assert retry count and warning context |
| Report a failed operation | `ERROR` record | Assert failure result and relevant diagnostic record |

### Worked diagnostic: two warning records preserve the retry context

An inventory updater times out twice for sanitized item `SKU-42`, then returns `False`. The function logs a warning on each attempt with `item_id` and a one-based `attempt` value. A test using `assertLogs('updater', level='WARNING')` captures two records, confirms both fields are present, and verifies that the final result is false. This checks observable logging behavior without configuring a global handler or printing secret data. If the records are absent, inspect the logger name, threshold, and propagation path. If the attempts are present but the item identifier is missing, inspect the `extra` mapping and formatter assumptions. A useful incident record can state that two retries occurred for the synthetic item without storing credentials or customer details.

:::predict The updater returns `False` after two timeouts for `SKU-42`, but the test captures no records from logger `updater` at WARNING level. What configuration and call evidence should be checked first?
Check that the function emits through the `updater` logger at WARNING level, that the call actually makes two attempts, and that the logger's handler and propagation configuration allow capture. Then verify `item_id` and `attempt` on each record. Do not solve a test-capture issue by logging sensitive payloads.
:::

:::warning Common pitfalls
- Calling `logging.info()` and expecting output under the default root threshold. Configure the application or capture the intended logger and level in the test.
- Adding a handler to every module logger. Use module-level named loggers and central application configuration to avoid duplicated records.
- Testing only the rendered message string. Assert the event level and useful record fields where those are the behavior under test.
- Changing the root logger in test setup without restoring it. Keep capture scoped or register cleanup so other tests remain independent.
- Logging entire request objects to make failures easier to reproduce. Record a safe identifier and redact sensitive fields.
- Treating a warning as proof that the operation failed. Assert the return value or exception separately because logging does not control program flow.
:::

:::exam-lens Exam focus
- Select a severity that matches the operational significance of an event.
- Distinguish logger creation, record handling, formatting, and filtering.
- Explain why records can propagate and why handlers at multiple levels can duplicate output.
- Use a scoped test capture to check that a code path emits a diagnostic event.
- Keep log context useful while excluding credentials and sensitive payloads.
:::

## Summary

- Named loggers identify the module that emitted a record.
- Levels filter events by severity, with the root logger defaulting to `WARNING`.
- Handlers route records and formatters control their presentation.
- Propagation supports centralized configuration but can create duplicate output if handlers are repeated.
- Tests can capture records while separately asserting the program's result.
- Diagnostic context should help an operator while avoiding secrets.
