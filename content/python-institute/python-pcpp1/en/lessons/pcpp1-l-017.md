---
id: pcpp1-l-017
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.9
lang: en
title: Preserve the cause when translating an exception
summary: Distinguish implicit exception context from an explicit cause, and use chaining to keep diagnostic history
  while exposing a useful application error.
origin: ai-draft
sources:
- url: https://docs.python.org/3/tutorial/errors.html
  title: Errors and Exceptions, Python Tutorial
  checked: '2026-12-23'
  expect:
  - The above exception was the direct cause of the following exception
  - During handling of the above exception, another exception occurred
- url: https://docs.python.org/3/library/exceptions.html
  title: Built-in Exceptions, Python Library Reference
  checked: '2026-12-23'
  expect:
  - __cause__
  - __context__
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A caller needs a domain error with its conversion cause intact

A small payroll service imports a daily CSV export from a vendor. A malformed amount raises `ValueError` deep inside parsing, but the support desk needs a stable `ImportRecordError` with the employee record number. The engineer must add that context without erasing the original failure that helps the on-call developer find the bad conversion.

## Explicit causes and exception translation

### An exception is evidence about a failed operation

Python exceptions are objects that describe failures. Their type gives a broad category, such as `ValueError` for a value that cannot be accepted by an operation or `OSError` for an operating-system failure. The exception value can carry details. A traceback records the active call stack at the point where an exception was raised and how it propagated.

A handler can recover, retry, report, or translate an exception. These choices have different meanings. Recover only when the program can restore a valid state or choose a defined fallback. Translate when a lower layer's detail needs an application-level meaning. For example, a parser may expose a conversion error, while the import boundary can identify the record and file involved.

### Implicit context records nested handling

If code raises a new exception while handling another exception, Python automatically associates the earlier exception as the new exception's `__context__`. This happens with an ordinary `raise` in an `except` block. The link allows diagnostics to show both events: the first failure and the later failure raised while dealing with it.

Implicit context is useful when the second problem arose during an attempted response to the first. Suppose a database operation fails and the fallback audit write also fails. The audit failure did not cause the database failure, but knowing both matters. The exception display can show the first event and then the second with wording that indicates the second happened during handling.

### Explicit cause says why translation happened

Use `raise NewError(...) from original_error` when a new exception deliberately translates a caught exception. Python assigns the original to `__cause__`. The displayed chain describes the original exception as the direct cause of the new one. The application exception can be understandable at the boundary, while the source error remains attached for debugging.

This is different from merely raising inside the handler. `raise NewError(...)` preserves implicit context, but it does not state the relationship as explicitly. `raise NewError(...) from None` suppresses display of the prior context. It may make a user-facing message less confusing, but the underlying context remains available on the exception object. Do not suppress diagnostic detail by default in operational logs.

A bare `raise` inside an `except` block re-raises the currently handled exception. It preserves the original exception and traceback rather than creating a new abstraction. Use it when the current layer cannot resolve the failure. Avoid `raise exc` when a bare `raise` expresses the intent, because explicitly raising the caught object can alter traceback presentation by adding the current raise location.

### Choose a boundary that adds useful information

Translate at a boundary that knows something the lower-level function does not. A numeric conversion helper may know only that a string is invalid. The row importer knows the source path and row number. The web handler knows the request identifier and can map a domain exception to an HTTP response. Adding context at the right boundary reduces duplicated messages and keeps low-level helpers reusable.

Do not catch every exception and relabel it as one generic error. That can hide programming defects such as `AttributeError` or `TypeError`. Catch the expected failure types that the boundary can handle, then allow unrelated failures to propagate. When a broad catch is required for a process boundary, log the traceback and preserve the exception chain before returning a safe response.

### The chain is structured, not just text

`__cause__` and `__context__` are attributes on exception instances. Explicit cause takes precedence when Python displays a chain. A new exception can therefore retain a reference to the lower-level exception even though the caller sees a domain-specific type. Exception chaining helps both people and tools, because logs can retain type and message data instead of flattening everything into one string.

Messages should add information rather than repeat the underlying text. `Invalid amount in payroll.csv at row 18` is useful context. Repeating `invalid literal for int()` in a second message adds little. Avoid placing sensitive record values, credentials, or personal data in exception messages. Diagnostics can include a stable identifier while access-controlled data remains in the source record.

## Trace two exception objects in one failure

A payroll import translates numeric parsing failures into a domain exception. The example uses only Python 3 built-ins and can be run as a script.

```python
class ImportRecordError(Exception):
    """An input record could not be imported."""


def parse_amount(text):
    return int(text)


def import_amount(text, row_number):
    try:
        return parse_amount(text)
    except ValueError as exc:
        raise ImportRecordError(
            f"invalid amount at row {row_number}"
        ) from exc


try:
    import_amount("12x", 18)
except ImportRecordError as exc:
    print(type(exc).__name__)
    print(exc)
    print(type(exc.__cause__).__name__)
```

Run the file with `python3 payroll_import.py`. It prints the application-level exception type and row context, then confirms that the direct cause is a `ValueError`. If uncaught, Python prints both tracebacks. The first shows the conversion failure in `parse_amount`; the second shows where `ImportRecordError` was raised. A command-line job can let the exception reach its process boundary, where the normal traceback is captured by the service manager or job runner.

If the importer can safely skip a bad row, it may recover instead of translating. That policy should be explicit and observable. Count skipped records, report their row identifiers, and ensure the final import result distinguishes complete from partial success. Returning a default amount such as zero would silently corrupt payroll data. Chaining is appropriate when the failure should stop the current operation and the higher-level caller needs meaningful context.

## Comparison of exception-handling patterns

| Pattern | Relationship represented | Typical use |
|---|---|---|
| `raise` | Propagates the active exception | Current layer cannot resolve it |
| `raise NewError(...)` in a handler | Keeps implicit context | New failure occurred while handling an earlier one |
| `raise NewError(...) from exc` | Sets the explicit direct cause | Translate a known lower-level failure |
| `raise NewError(...) from None` | Hides prior chain in normal display | Deliberately simplify a user-facing display |

## Assert an explicit cause instead of comparing traceback text

The [Python exception chaining tutorial](https://docs.python.org/3/tutorial/errors.html#exception-chaining) illustrates raising a higher-level exception with `from exc`. The adaptation uses a training record containing a malformed integer.

```python
class RowError(ValueError):
    pass

def parse(number, raw):
    try:
        return int(raw)
    except ValueError as error:
        raise RowError(f"invalid units in row {number}") from error

try:
    parse(14, "bad")
except RowError as problem:
    assert str(problem) == "invalid units in row 14"
    assert type(problem.__cause__) is ValueError
    assert problem.__cause__ is not problem
    print(problem)
else:
    raise AssertionError("invalid data")
```

The caller receives the domain-specific class and a message with the row identifier. The explicit cause preserves the original conversion failure. A test of just the display text could miss a change that drops the explicit cause. Check the structured relation and keep the original message available to a reviewer.

```oca-walkthrough
{
  "id": "pcpp1-l-017-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Translate one failure while retaining its cause",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Observe conversion failure"
    },
    {
      "id": "phase1",
      "label": "Raise the domain error"
    },
    {
      "id": "phase2",
      "label": "Inspect structured cause"
    }
  ],
  "edges": [
    {
      "from": "phase0",
      "to": "phase1",
      "label": "next"
    },
    {
      "from": "phase1",
      "to": "phase2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Observe conversion failure",
      "note": "The converter raises ValueError on the controlled invalid text.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Raise the domain error",
      "note": "The handler adds row context and chains the original error with from.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Inspect structured cause",
      "note": "The caller sees RowError and the explicit cause remains a separate ValueError instance.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Preserve the cause while narrowing catch scope

- **Replacing an error without a cause.** The caller sees the domain message but loses a clear relationship to the conversion failure. Use `from exc` when the new exception translates that failure.
- **Catching too broadly.** A generic `except Exception` can turn a programming bug into an ordinary input error. Catch the expected exception classes at the boundary.
- **Using `from None` to clean every log.** This removes the prior chain from the standard display. Keep the chain for protected operational diagnostics unless there is a specific reason to suppress it.
- **Returning a fake fallback.** A zero amount looks valid and can conceal a corrupt import. Skip only under an explicit business rule and report partial results.
- **Embedding sensitive data in the message.** Exception text often reaches logs. Prefer row identifiers and safe metadata over full records or secrets.

## Recognize chaining attributes for the exam

- Identify the automatic `__context__` relationship when a new error is raised during exception handling.
- Explain how `raise NewError(...) from exc` establishes an explicit cause.
- Choose between propagation, recovery, and translation based on what a layer knows.
- Recognize that `from None` changes normal chain display and should be deliberate.

## Check structured error context as well as messages

- Exception types and values describe failures, while tracebacks show propagation through calls.
- A new exception raised inside a handler receives implicit context.
- `raise ... from exc` marks the original as the direct cause.
- Bare `raise` propagates the active exception without translating it.
- Translate at a boundary that can add useful context, and retain safe diagnostic evidence.
