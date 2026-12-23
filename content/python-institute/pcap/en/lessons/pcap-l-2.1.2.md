---
id: pcap-l-2.1.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-2.1.2]
lang: en
title: "Controlling exception-handling flow with else and finally"
summary: "Using the else clause for code that runs only when no exception occurred, and the finally clause for cleanup that runs in every case, including return."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["else clause"]
  - url: https://docs.python.org/3/reference/compound_stmts.html#the-try-statement
    title: "The try statement (Python Language Reference)"
    checked: 2026-12-23
    expect: ["finally"]
  - url: https://docs.python.org/3/tutorial/errors.html#defining-clean-up-actions
    title: "Defining Clean-up Actions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["finally clause"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A failed configuration read leaves a lock behind

A deployment script reads a configuration file, applies its settings, and then releases a lock file so the next run can start. In the last incident, the config file was missing, the script raised an error, and the lock file stayed behind. Every later run then refused to start, and the on-call engineer had to delete the lock by hand. The fix must make two things true. The code that uses the file must run only when the read succeeded. The lock release must run whether the read succeeded or failed. The `else` and `finally` clauses of the `try` statement are built for exactly these two needs.

## The four suites of a try statement

### The full shape of a try statement

A `try` statement can have four parts, and each part has a different job:

- The **try block** holds the code that may raise an exception.
- The **except clauses** handle named exception types. They run only when an exception is raised in the try block.
- The **else clause** runs only when the try block finishes without raising an exception. It is optional and must come after all the except clauses.
- The **finally clause** always runs when control leaves the statement. It is optional, and it must come last.

The try block must have at least one except or finally clause. A try block with an else clause also needs an except clause.

### The else clause

The `else` clause holds code that depends on success but should not be inside the try block. The reason is precise. Code in the try block that is not expected to fail can still raise an exception that the except clauses catch by accident. Moving the success-only code into `else` keeps the protected region small.

An exception raised inside the `else` clause is not caught by the except clauses of the same statement. It propagates outward, as if no handler existed for that statement.

### The finally clause

The `finally` clause runs in every case:

- when the try block completes normally,
- when an except clause handles the exception,
- when an exception is not handled and is about to propagate,
- when the try block executes a `return`, `break` or `continue` statement.

Because it runs before control leaves the statement, it is the place for cleanup. Closing a file, releasing a lock or restoring a setting belongs there. If the `finally` clause raises an exception or executes a `return`, that new outcome replaces the earlier one.

### The order of execution

The order is fixed. The try block runs first. If it raises, the matching except clause runs. If it completes normally by reaching the end of the suite, the else clause runs. The finally clause runs last, in both cases. A `return` in the try block skips the else suite and still runs the finally clause. The finally clause runs, and then the function returns the value that the try block produced.

### Comparison of the four outcomes

| Situation | try block | except | else | finally |
|---|---|---|---|---|
| Success | runs to the end | not run | runs | runs |
| Handled exception | stops at the error | runs | not run | runs |
| Unhandled exception | stops at the error | not run | not run | runs, then the error propagates |
| `return` inside try | stops at `return` | not run | not run | runs, then the function returns |

## Release the test lock after each outcome

The deployment script opens a configuration file. It uses `else` for the reading work and `finally` for the lock release. The lock is represented by a flag, so the example runs without touching the disk.

```python
# deploy_config.py
def apply_config(path, lock):
    lock["held"] = True
    try:
        f = open(path, encoding="utf-8")
    except FileNotFoundError:
        print("config missing:", path)
        return False
    else:
        with f:
            text = f.read()
        print("applied", len(text), "characters")
        return True
    finally:
        lock["held"] = False
        print("lock released:", lock["held"] is False)

state = {"held": False}
print(apply_config("/no/such/file.cfg", state))
print("held after run:", state["held"])
```

Trace this run, where the file does not exist:

1. The lock is set to `True`.
2. `open` raises `FileNotFoundError`, and the except clause prints `config missing: /no/such/file.cfg` and returns `False`.
3. The else clause does not run.
4. The finally clause runs before the function returns. It sets the lock to `False` and prints `lock released: True`.
5. The caller prints `False`, then `held after run: False`.

The output is:

```text
config missing: /no/such/file.cfg
lock released: True
False
held after run: False
```

Now look at the success path. Give the function a file that exists, and the flow changes. The except clause does not run, the else clause reads the file, and the finally clause still releases the lock. The `with` block inside `else` closes the file, so the script does not need a second cleanup step.

The next example shows that finally runs even when the try block returns a value.

```python
# finally_with_return.py
def demo():
    try:
        return "from try"
    finally:
        print("finally runs before the return completes")

print(demo())
```

The output is the message from the finally clause, followed by `from try`. The value is decided in the try block, but the cleanup runs first.

## Verify cleanup when a successful read is followed by a failed apply

The [Python tutorial's try example with an else clause](https://docs.python.org/3/tutorial/errors.html#handling-exceptions) puts work that depends on a successful file open in the else suite. The [try statement reference](https://docs.python.org/3/reference/compound_stmts.html#the-try-statement) gives the finally rules. The example uses a list as a trace so a test can verify the order without acquiring a real lock.

```python
events = []
try:
    try:
        settings = "invalid"
        events.append("read")
    except OSError:
        events.append("read failed")
    else:
        events.append("apply")
        if settings == "invalid":
            raise ValueError("unusable setting")
    finally:
        events.append("release")
except ValueError:
    events.append("report apply error")

assert events == ["read", "apply", "release", "report apply error"]
print(events)
```

The first trace entry records a successful read. The else suite begins applying the settings and throws a new exception. The inner read handler only handles exceptions from its try suite, so it cannot convert the apply failure into a read failure. The finally suite runs before the matching outer handler reports the exception. If the request loses its configuration read first, a controlled fixture can instead raise `OSError` in the try suite and expect no apply event.

Cleanup can itself fail. In that case the caller still needs to know that the update did not succeed. Keep the cleanup action small and observable, and test the order of its effects before building an integration that owns a real lock. A context manager is often the appropriate API when the resource already provides one, as described in the same tutorial's cleanup examples.

## Separate error handling from cleanup

- **Putting the success code inside the try block.** An unexpected exception from that code can be caught by an except clause meant for the read. Move the success code into `else`.
- **Expecting else to run after a handled error.** The else clause runs only when no exception was raised in the try block.
- **Expecting an except clause to catch errors in else.** An exception raised in `else` propagates past the statement.
- **Relying on finally to handle a return value.** The finally clause runs, but a `return` in finally replaces the value from the try block. Avoid that pattern.
- **Writing cleanup code that can itself fail.** If the cleanup in finally raises, that error replaces the original error. Guard the cleanup, as the example does with `with`.

```oca-walkthrough
{
  "id": "pcap-l-2-1-2-flow",
  "mode": "flow",
  "platform": "Python language and tools",
  "title": "Trace cleanup after a failed apply",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "event0",
      "label": "Read succeeds"
    },
    {
      "id": "event1",
      "label": "Apply fails"
    },
    {
      "id": "event2",
      "label": "Finally releases"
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
      "label": "Read succeeds",
      "note": "The read records its success and enters the else suite.",
      "activeNodes": [
        "event0"
      ]
    },
    {
      "label": "Apply fails",
      "note": "The else suite raises a ValueError that the local read handler does not catch.",
      "activeNodes": [
        "event1"
      ]
    },
    {
      "label": "Finally releases",
      "note": "Cleanup records the release before the outer handler receives the application failure.",
      "activeNodes": [
        "event2"
      ]
    }
  ]
}
```

## Trace clause order for the exam

- Trace the order of execution for a try statement with except, else and finally clauses.
- Predict the output when the try block succeeds, when it fails and is handled, and when it fails and is not handled.
- Decide whether a given statement belongs in try, else or finally.
- Explain why finally runs before a return value reaches the caller.
- Recognize that an exception in an else clause is not caught by the same statement's except clauses.

## Check cleanup before accepting the fix

- The else clause runs only when the try block raised no exception, and it is the place for success-only code.
- The finally clause runs in every case, including a return from the try block.
- An exception raised in else is not handled by the same statement's except clauses.
- The order is try, then except or else, then finally.
- Use finally for cleanup, and keep the cleanup code simple so that it cannot fail.
