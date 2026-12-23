---
id: pcpp1-l-008
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.4
lang: en
title: Function and class decorators as controlled wrappers
summary: Apply decorators to functions and classes while preserving call behavior, metadata, and testable boundaries.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/compound_stmts.html
  title: Compound statements, decorators (Python documentation)
  checked: '2026-12-23'
  expect:
  - Decorator expressions are evaluated when the function is defined
  - Multiple decorators are applied in nested fashion
- url: https://docs.python.org/3/library/functools.html
  title: functools, higher-order functions (Python documentation)
  checked: '2026-12-23'
  expect:
  - The functools module is for higher-order functions
  - Decorator to wrap a function with a memoizing callable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## An instrumentation wrapper hides a function's metadata

A regional operations group has separate Python jobs that report whether a maintenance task started and finished. Each job needs consistent timing and logging, but the team does not want each author to copy the same clock and audit code. Another requirement is to attach a registration label to a family of task classes without changing how those classes are instantiated.

## Decorator application, forwarding, and wraps

### A decorator transforms a defined object

A decorator is a callable applied to a function or class at definition time. The decorated name is bound to the returned object. A simple decorator accepts a function and returns a replacement function. That wrapper can run code before or after calling the original, alter arguments, or change the result. The contract is important: a transparent wrapper should accept the same calls and return the same result unless the added behavior explicitly says otherwise.

The `@decorator` form is concise syntax for rebinding the function name through the decorator. Decorator expressions run when Python executes the definition. The wrapped function body runs later, when the name is called. With stacked decorators, the one nearest the function is applied first; the outer decorator receives the result of that application. Therefore, order matters when wrappers add authentication, logging, caching, or retries.

A decorator factory takes configuration and returns a decorator. For example, `@retry(attempts=3)` first calls `retry`, which returns a decorator; that decorator receives the function. Separate these stages in your reasoning: configuration time, decoration time, and call time. Side effects at configuration or decoration time happen during module import or class definition, not during each wrapped call.

### Preserve function metadata and call details

A basic wrapper often has `*args` and `**kwargs` so it can forward different signatures. But the wrapper's name and documentation replace those of the original unless the decorator uses `functools.wraps`. `wraps` copies standard metadata and provides a `__wrapped__` link that introspection tools can follow. It does not magically enforce the original signature at runtime. Use type annotations and tests to make the intended contract clear.

Decorators can accidentally change exception behavior, return values, or timing. A logging wrapper should normally use `try` and `finally` if it must record completion even when the wrapped function raises. It should then let the original exception propagate unless the policy explicitly translates it. A wrapper that catches every exception and returns a success-shaped value can hide failures from job schedulers and operators.

### Class decorators

A class decorator receives a class object and returns a class or another replacement object. It can add attributes, register the class, or construct a subclass. The assignment back to the class name is the key idea: after decoration, code using that name sees the returned object. A decorator that simply adds an attribute to the supplied class can be compact, but mutating a class affects every reference to that class object.

A class decorator is different from a metaclass. A decorator runs after the class body has created the class object. A metaclass participates in class creation. For simple registration or metadata, a decorator is usually easier to inspect. Use a metaclass only when class-creation behavior itself must be customized across a hierarchy. If a class decorator returns a proxy or a new subclass, test identity, inheritance, constructor behavior, and introspection because the replacement can change those properties.

### Comparison

| Mechanism | Receives | Typical use | Main review question |
|---|---|---|---|
| Function decorator | Function object | Timing, audit, caching, validation | Does the wrapper preserve calls and exceptions? |
| Decorator factory | Configuration, then function | Parameterized policy such as a label | At which stage do side effects occur? |
| Class decorator | Class object | Registration or class metadata | Does the returned class preserve construction and identity expectations? |
| Metaclass | Class creation inputs | Shared creation rules across a hierarchy | Is creation-time customization necessary? |
| `functools.wraps` | Wrapped function | Preserve function metadata | Are metadata and signature needs both addressed? |

## Trace arguments and metadata through a wrapper

The operations group implements a timing decorator and a task-class registry. The examples below use only the standard library and work on Python 3.

```python
from functools import wraps
from time import perf_counter


def timed(function):
    @wraps(function)
    def wrapper(*args, **kwargs):
        started = perf_counter()
        try:
            return function(*args, **kwargs)
        finally:
            elapsed = perf_counter() - started
            print(f"{function.__name__} took {elapsed:.6f}s")
    return wrapper


@timed
def reconcile(site, *, dry_run=False):
    return f"{site}: {'preview' if dry_run else 'updated'}"


def registered_as(label):
    def decorate(cls):
        cls.task_label = label
        return cls
    return decorate


@registered_as("backup")
class BackupTask:
    def __init__(self, target):
        self.target = target

print(reconcile("west", dry_run=True))
print(BackupTask("vault-a").task_label)
```

The inner wrapper forwards positional and named arguments, so the keyword-only `dry_run` call reaches `reconcile` unchanged. The `finally` suite records elapsed time whether the function returns or raises. Since there is no exception handler, failures continue to the caller. `wraps` preserves attributes such as the original function name and docstring, which helps logs and tools identify the operation.

The class decorator factory receives the label first. Its returned `decorate` function then receives `BackupTask`. It sets an attribute and returns the same class, so normal construction and identity are preserved. In a larger application, registration should check for duplicate labels rather than silently overwrite an earlier class. A dictionary registry can hold the mapping, but it should be owned by a module or registry object with a documented lifecycle.

Consider stacking decorators:

```python
from functools import wraps


def audit(function):
    @wraps(function)
    def wrapper(*args, **kwargs):
        print("audit started")
        return function(*args, **kwargs)
    return wrapper


def timed(function):
    @wraps(function)
    def wrapper(*args, **kwargs):
        print("timing wrapper")
        return function(*args, **kwargs)
    return wrapper


@audit
@timed
def reconcile(site):
    return site

print(reconcile("west"))
```

The intended nesting is `reconcile = audit(timed(reconcile))`. `timed` receives the original function first. `audit` receives the timing wrapper. If audit must include the timing message, this order may be right; if timing should include audit work, reverse the order. Always derive the nesting from the source order instead of guessing.

For production use, replace `print` with the application's logging interface and avoid recording secrets from arguments. A decorator sees every argument passed to the function, which can include tokens or personal data. Logging the function name and duration may be sufficient. If the wrapper changes the signature in a way that callers need to understand, document that effect. Broad wrappers should be small because a defect in a shared decorator can affect many unrelated tasks.

`functools.lru_cache` is another standard decorator example. It stores results by call arguments and is useful when repeated calls are expensive and inputs are hashable. It is not suitable for functions whose result depends on hidden external state, such as a changing inventory database, unless invalidation or a short-lived cache is part of the design. Caching a side-effecting operation can also suppress work that callers expect to happen.

### Verification steps

Test the undecorated behavior and the decorated behavior. Confirm the wrapper forwards keyword-only arguments, returns the same value, and propagates an intentional exception. Check `reconcile.__name__` after decoration. For class registration, instantiate the class and verify its label, base classes, and constructor behavior. If a decorator returns a replacement class, include identity and subclass checks appropriate to the public API.

## Preserve wrapped metadata while recording a call

The [functools wraps example](https://docs.python.org/3/library/functools.html#functools.wraps) uses modular wrapping to keep a function's name and docstring accessible. The adapted wrapper records positional argument counts without changing the report result.

```python
from functools import wraps

calls = []

def traced(function):
    @wraps(function)
    def wrapped(*args, **kwargs):
        calls.append(len(args))
        return function(*args, **kwargs)
    return wrapped

@traced
def label(name, *, prefix):
    '''Format a report label.'''
    return f"{prefix}:{name}"

assert label("east", prefix="rack") == "rack:east"
assert label.__name__ == "label"
assert label.__wrapped__("west", prefix="rack") == "rack:west"
assert calls == [1]
print(calls)
```

The wrapper forwards both kinds of arguments, then returns the function's value. The `__wrapped__` attribute exposes the original callable for introspection and this fixture's controlled test. The second call uses it directly, so only the decorated invocation changes the trace. Verify the return value as well as the wrapper's side effect.

```oca-walkthrough
{
  "id": "pcpp1-l-008-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Trace the decorator and wrapped call",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Decorate the function"
    },
    {
      "id": "phase1",
      "label": "Forward the arguments"
    },
    {
      "id": "phase2",
      "label": "Verify both contracts"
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
      "label": "Decorate the function",
      "note": "The definition applies traced and binds the returned wrapper to label.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Forward the arguments",
      "note": "The wrapper records the call and forwards its positional and keyword arguments.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Verify both contracts",
      "note": "The result stays rack:east and wraps preserves the original callable metadata.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Keep decorator effects separate from the wrapped result

- **Reversing stacked decorator order.** Translate the stack into nested calls and check which wrapper receives which object.
- **Executing work at import time by mistake.** Keep per-call work inside the wrapper, not in the decorator factory or decoration stage.
- **Dropping metadata.** Apply `functools.wraps` to the inner wrapper when it replaces a function.
- **Changing exception behavior unintentionally.** Use `finally` for cleanup or measurement and allow failures to propagate when that is the contract.
- **Logging sensitive arguments.** Record only fields required for operations, and apply the application's data handling policy.
- **Returning a different class without testing it.** Verify construction, inheritance, identity assumptions, and framework discovery.

## Read stacked decorators and returned callables

- Expand decorator syntax into the equivalent rebinding and nested-call sequence.
- Determine when a decorator factory, decorator, and wrapper each execute.
- Explain why `functools.wraps` is used on function wrappers.
- Compare a function decorator with a class decorator and a metaclass.
- Predict how decorator order affects the behavior of stacked wrappers.
- Recognize caching risks when function results depend on changing state or side effects.

## Verify wrapper identity, metadata, and output

- A decorator receives a function or class and returns the object bound to its decorated name.
- Decorator expressions run during definition; the wrapped function body runs when called.
- Stacked decorators nest, so source order determines which wrapper is outermost.
- `functools.wraps` preserves useful function metadata but does not itself enforce the original signature.
- Class decorators can register or annotate classes, while metaclasses customize class creation.
- Review side effects, exceptions, sensitive data, and cached state before applying a decorator broadly.
