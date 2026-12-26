---
id: pcet-l-017
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.1
lang: en
title: Debugging a Python program with pdb
summary: Trace a reproducible failure through breakpoints, stack frames, and local values with Python pdb.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/pdb.html
  title: pdb, The Python Debugger (Python documentation)
  checked: '2026-12-13'
  expect:
  - interactive source code debugger
  - inspection of stack frames
- url: https://docs.python.org/3/library/traceback.html
  title: traceback, Print or retrieve a stack traceback (Python documentation)
  checked: '2026-12-13'
  expect:
  - extract, format and print stack traces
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
A small logistics company deploys a Python service that calculates the dispatch date for each delivery. A customer reports that a shipment scheduled just before midnight appears one day late in the morning dashboard. The test data passes in isolation, so the support engineer needs to reproduce the input, locate the first incorrect value, and preserve a safe diagnostic record without changing production data.
:::

## What you need to know

### Debugging starts with an observable failure

A debugger helps you inspect program execution while it runs. It can stop at a chosen line, examine local variables, follow calls, and let you advance through statements. Python's standard `pdb` module provides this interactive source debugger. Debugging is an investigation method, not proof that the fix is correct. After identifying a cause, add or update an automated test that reproduces the reported behavior.

Begin with evidence. Record the input, expected result, actual result, program version, and relevant environment settings. Reduce the case while preserving the failure. If the report depends on a time zone, boundary timestamp, or particular record, preserve that condition in a sanitized fixture. Avoid copying customer secrets into a local shell history or a shared ticket. A smaller reproducible case makes the value trace easier to understand.

### Trace the value through frames

A stack frame represents a point in a function call. Its local names show the current function's inputs and intermediate values. The call stack explains how execution reached that point. A traceback from an exception provides a static record of the call path and failing line. `pdb` adds interactive inspection at a selected point or after an unhandled exception.

Use a breakpoint near the boundary where expected and actual behavior diverge. Step through a small number of statements, inspect values before and after transformations, and compare them with the data contract. The `next` command advances without entering a called function. `step` enters it. `where` displays the stack, while `up` and `down` move between frames. `p expression` evaluates an expression in the selected frame. These commands answer focused questions; repeatedly stepping through unrelated code adds noise.

A debugger can execute expressions in the live frame. That is useful for inspection, but commands may call functions or mutate objects. Treat the process as active application code. Use a disposable local environment and read-only copies of production records. Do not attach casually to a live service or evaluate an expression that writes to a database, sends a message, or triggers an external request.

### Breakpoints and launch modes

For a temporary local stop, insert `breakpoint()` at the suspected line, or run the script under the debugger with `python -m pdb path/to/script.py`. A breakpoint in source is easy to understand, but it should not be committed accidentally. The module command avoids a source edit and starts the program under debugger control. The `pdb` module also supports `pdb.pm()` after an exception in an interactive session, which can inspect the last traceback.

A breakpoint can be conditional when a loop processes many records. For example, stop only when the delivery identifier matches the sanitized case. Prefer a condition that does not alter state. If execution stops too often, disable or clear the breakpoint after gathering the needed evidence. Keep diagnostic steps reproducible in the incident record: command, fixture identifier, breakpoint location, values observed, and code revision.

### Choose the right diagnostic tool

A traceback is often enough when an exception already identifies the failure. Logging is better for behavior that occurs in a service where an interactive prompt is unavailable. A unit test is better for repeatable verification. A debugger is most useful when you need to inspect a sequence of values that a log does not currently record. Tools complement each other: logs reveal when and where, a minimal test preserves the case, and the debugger exposes the hidden state transition.

| Method | Best use | Limitation |
| --- | --- | --- |
| Traceback | Locate an exception and its call path | Shows captured context only |
| Structured log | Observe deployed behavior over time | Requires useful fields to have been logged |
| `pdb` | Inspect live local execution and frames | Interactive and potentially state-changing |
| Regression test | Recheck the fix on every run | Must represent the failure conditions accurately |

## How it works in practice

The support engineer reproduces the failure with a sanitized timestamp and starts the service function under `pdb`. This small example makes the boundary condition visible. It uses standard-library code and can be run with Python 3.

```python
from datetime import datetime, timedelta, timezone


def dispatch_day(created_at, cutoff_hour=23):
    local_time = created_at.astimezone(timezone.utc)
    if local_time.hour >= cutoff_hour:
        return (local_time + timedelta(days=1)).date()
    return local_time.date()


sample = datetime(2026, 12, 12, 23, 40, tzinfo=timezone.utc)
breakpoint()
print(dispatch_day(sample))
```

Run the file with `python -m pdb dispatch.py`. At the prompt, use `where` to confirm the current frame, then `p sample` to inspect the timestamp. Use `step` to enter `dispatch_day`, inspect `created_at` and `local_time`, and use `next` to evaluate the condition. The comparison reveals whether the cutoff rule or the date increment produces the unexpected day. The example is intentionally simple. A real service must also define its business time zone and how daylight-saving transitions are handled. Do not infer those requirements from a UTC-only test.

A useful investigation records the first incorrect value rather than only the final dashboard string. If `local_time` is already wrong, inspect parsing and timezone conversion. If it is correct but the returned date is wrong, inspect the cutoff policy. If the function returns the expected date but the page differs, follow the value into serialization or display formatting. This divides the path into testable boundaries and prevents a speculative patch in the wrong layer.

After locating a defect, remove the temporary breakpoint and write a regression test with the sanitized input and the agreed business expectation. Run that test, then the relevant suite. A debugger observation is not a permanent guard. If the report cannot be reproduced locally, capture additional safe context through approved logging and reproduce against a representative fixture rather than attaching a prompt to production.

### Worked diagnostic: the first wrong value appears before the final date

A dispatch report shows the wrong delivery day for a sanitized timestamp close to the 23:00 UTC cutoff. The function converts `created_at` to UTC, compares its hour, and may add one day. Inspect the input first, then step through `local_time`, the cutoff condition, and the returned date. If the timestamp already contains an unexpected offset, investigate parsing or source data. If `local_time` is correct but the condition takes the wrong branch, compare the code with the dispatch policy. If the function returns the expected date but the report differs, follow the value into serialization or display. Record the first point where actual state diverges from expectation. That gives the next regression test a precise input and contract instead of a speculative patch.

:::predict A sanitized timestamp is `2026-12-12 23:40 UTC`, and the dispatch rule advances dates at or after 23:00 UTC. The dashboard shows December 12. What values should be inspected first in the debugger?
Inspect the parsed `created_at`, the UTC-converted `local_time`, the comparison against cutoff hour 23, and the returned date. With the stated rule, the expected date is December 13. If the function returns that date, trace serialization or display next rather than changing the cutoff calculation.
:::

:::warning Common pitfalls
- **Stepping without a question.** State which value or branch you are checking before using `step` or `next`.
- **Reading only the last traceback line.** Inspect the surrounding call path to find where invalid data first entered the computation.
- **Treating a debugger as read-only.** Expressions can call mutating functions, so use a disposable process and sanitized data.
- **Leaving `breakpoint()` in a deployed path.** Search the change before review and remove temporary stops.
- **Assuming the local environment matches production.** Record Python version, time zone, configuration, and revision, then reproduce relevant settings safely.
- **Closing the incident without a regression test.** Encode the discovered boundary case so a later edit cannot silently restore the defect.
:::

:::exam-lens Exam focus
- Select `pdb` when interactive line-level inspection is needed.
- Use stack frames and local values to trace a failure through calls.
- Distinguish stepping into a function from advancing over it.
- Use a traceback for recorded exception context and a test for repeatable verification.
:::

## Summary

- A debugger inspects a running program at selected execution points.
- `pdb` can set breakpoints, step through source, inspect frames, and evaluate expressions.
- Start with a minimal, sanitized reproduction and a specific diagnostic question.
- Debugger commands can affect the process, so avoid casual production attachment.
- Convert the diagnosis into a regression test and remove temporary breakpoints.
