---
id: pcap-l-2.1.4
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-2.1.4]
lang: en
title: "Raising and propagating exceptions"
summary: "Raising an exception with raise, re-raising the current exception with a bare raise, chaining a new error to its cause with from, and following an exception up the call stack."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/simple_stmts.html#the-raise-statement
    title: "The raise statement (Python Language Reference)"
    checked: 2026-12-23
    expect: ["raise"]
  - url: https://docs.python.org/3/tutorial/errors.html#raising-exceptions
    title: "Raising Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Raising Exceptions"]
  - url: https://docs.python.org/3/library/exceptions.html
    title: "Built-in Exceptions (Python Library Reference)"
    checked: 2026-12-23
    expect: ["BaseException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An invalid file row loses its context

A payment service reads amounts from a CSV file. A helper function converts each text value to an integer. When a value is invalid, the helper raises a `ValueError` that says nothing about which file or which row it came from. The caller then logs only "invalid literal for int()", and the on-call engineer cannot find the bad row. The change request asks for two things: the error must name the bad value in plain words, and the original error must still be visible in the traceback, so no information is lost. The developer must choose between raising a new exception, re-raising the old one and chaining the two. This lesson explains the three forms of the `raise` statement and how an exception travels up the call stack.

## Raise, re-raise, and chain errors

### The raise statement

The `raise` statement creates and throws an exception. It takes one expression, which must be an exception instance or an exception class. When you give a class, Python creates an instance by calling the class with no arguments, unless you pass arguments in a call such as `ValueError("bad amount")`.

```text
raise ValueError("amount must be a whole number")
raise ValueError
```

Both forms raise a `ValueError`. The first gives a message, and the second has no message. Raising stops the current block at once. The next handler, or the default handler that prints a traceback, takes over.

### The bare raise

A `raise` statement with no expression re-raises the exception that is currently being handled. It is used inside an except clause to log or clean up, and then pass the same error on. The original object, its message and its traceback are unchanged.

A bare `raise` outside an except clause has no exception to re-raise. Python then raises a `RuntimeError`, so the form is valid only inside a handler.

### Chaining with from

When an exception is raised inside an except clause, Python records the handled exception as the new exception's `__context__`. The traceback then shows both errors, with the message "During handling of the above exception, another exception occurred".

The explicit form `raise NewError(...) from original` sets the `__cause__` attribute instead. The traceback then reads "The above exception was the direct cause of the following exception". Use `from` when the new error explains the failure in your own words and the original error is the reason for it. It is the clearest way to keep the root cause visible.

The `from` clause can also be `from None`. That form hides the earlier exception from the traceback, and it should be used only when the earlier error is noise.

### Propagation through the call stack

An exception that is not handled in a function leaves that function. It then appears at the call site in the calling function, as if the call itself raised it. This continues up the call stack until an except clause handles it, or until no caller remains and the program stops with a traceback. Each function on the way out runs its own finally clauses, if any.

The rule has a useful consequence. A helper function does not need to handle every error. It can let the error propagate to a caller that knows what to do. The helper should raise or re-raise the error only when it adds meaning.

### Comparison of the raise forms

| Form | New object | Original kept | Typical use |
|---|---|---|---|
| `raise ValueError("...")` | yes | no link | a new error with no earlier cause |
| `raise` (bare) | no | yes, same object | log, then pass the same error on |
| `raise NewError("...") from err` | yes | yes, as `__cause__` | a clearer error that explains the first one |
| `raise NewError("...") from None` | yes | hidden | the first error adds only noise |

## Trace exceptions from a parsing helper to the caller

The payment helper raises a new error and chains the original one. The new message names the bad value.

```python
# parse_amount.py
def parse_amount(text):
    try:
        return int(text)
    except ValueError as err:
        raise ValueError(f"amount must be a whole number, got {text!r}") from err

def load(rows):
    total = 0
    for row in rows:
        total += parse_amount(row)
    return total

print(load(["3", "4"]))           # 7

try:
    load(["3", "x"])
except ValueError as err:
    print(err)                    # amount must be a whole number, got 'x'
    print(type(err.__cause__).__name__)   # ValueError
```

Trace the second call:

1. `load` calls `parse_amount("3")`, which returns 3, and then `parse_amount("x")`.
2. `int("x")` raises `ValueError`. The except clause in `parse_amount` catches it.
3. The clause raises a new `ValueError` with a message that names `'x'`. It uses `from err`, so the original error becomes the `__cause__`.
4. The exception leaves `parse_amount`, then `load`, and reaches the caller's `try` block.
5. The caller prints the new message, and then the name of the cause, which is `ValueError`.

The `!r` in the f-string shows the value in quotes, which makes an empty string or a space visible in the log.

The next example uses the bare form. A logging helper records the failure and lets the error continue.

```python
# audit_row.py
def audit(text):
    try:
        return int(text)
    except ValueError:
        print("logging failure for", repr(text))
        raise

try:
    audit("x")
except ValueError as err:
    print("caller got:", err)     # caller got: invalid literal for int() with base 10: 'x'
```

The output shows the log line from the helper, and then the same original message in the caller. The bare `raise` did not change the object.

Finally, consider propagation through two functions that do not handle the error. The `finally` clause in the inner function still runs, and the caller handles the error.

```python
# propagate.py
def inner():
    try:
        return 10 / 0
    finally:
        print("inner cleanup")

def outer():
    return inner()

try:
    outer()
except ZeroDivisionError as err:
    print("handled in the caller:", err)
```

The output is `inner cleanup`, followed by `handled in the caller: division by zero`. The error passed through `inner` and `outer` without being handled, and the caller decided what to do.

## Keep the lower-level conversion failure as the cause

The [Python tutorial's exception chaining example](https://docs.python.org/3/tutorial/errors.html#exception-chaining) deliberately raises a higher-level exception with `from exc` after a lower-level operation fails. Adapt that pattern to a private fixture that reports the failed row. The ticket labels below are course data.

```python
def parse_rows(raw, number):
    try:
        return int(raw)
    except ValueError as exc:
        raise ValueError(f"invalid amount in row {number}") from exc

try:
    parse_rows("bad", 7)
except ValueError as outer:
    assert str(outer) == "invalid amount in row 7"
    assert isinstance(outer.__cause__, ValueError)
    assert outer.__cause__ is not outer
    print(str(outer))
```

The application message identifies the row. The cause preserves the conversion exception separately. Although both instances have the same class in this simple exercise, they are distinct objects and carry different context. A test of only the outer message would continue to pass if a developer removed the explicit cause. The separate assertion catches that regression. To see the chained traceback, let the final exception escape in a scratch run. Compare it with a bare re-raise, which would propagate the original instance and retain its original message.

## Preserve context when changing the reported error

- **Using a bare `raise` outside an except clause.** There is no current exception, so Python raises `RuntimeError`.
- **Hiding the cause.** Raising a new error without `from` loses the explicit link. Use `from err` when you wrap an error.
- **Using `from None` by default.** It removes the original traceback, which is usually the information the on-call engineer needs.
- **Handling an error only to re-raise it with less information.** A helper that catches and raises the same type without adding text makes the traceback longer and no clearer.
- **Raising a class that does not derive from `BaseException`.** Python rejects it with `TypeError`. Raise exception classes, such as `ValueError` or your own subclass of `Exception`.

## Identify the raised exception and its cause

- Predict the exception type and message produced by a `raise` statement, including a raise of a class without arguments.
- Explain what a bare `raise` re-raises, and why it fails outside an except clause.
- Choose between a plain raise, a raise from a cause and a raise from None for a given scenario.
- Trace an exception up the call stack and identify which function handles it.
- Recognize that finally clauses run on the way up the stack.

## Check what reaches the top-level handler

- `raise` creates and throws an exception. A class is instantiated automatically.
- A bare `raise` inside an except clause re-raises the exception being handled.
- `raise NewError from original` sets `__cause__` and keeps the root cause visible.
- An unhandled exception moves up the call stack to the first matching except clause.
- Each function on the way up runs its finally clauses before the error continues.
