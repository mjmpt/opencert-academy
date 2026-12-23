---
id: pcpp1-l-030
exam: python-pcpp1
objective_ids:
- python-pcpp1-2.3
lang: en
title: Pair type hints with clear API documentation
summary: Use annotations to communicate expected types and docstrings to explain meaning, while relying on validation
  for runtime guarantees.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/typing.html
  title: typing, Support for type hints
  checked: '2026-12-23'
  expect:
  - The Python runtime does not enforce function and variable type annotations
  - The typing module provides a vocabulary of more advanced type hints
- url: https://peps.python.org/pep-0484/
  title: PEP 484 Type Hints
  checked: '2026-12-23'
  expect:
  - no type checking happens at runtime
  - static type analysis
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
---

## A type annotation leaves a public behavior unspecified

A municipal water lab maintains a Python service that reads daily sample summaries and publishes an alert when a measured value crosses a configured limit. A new developer sees `float` and `dict` annotations and assumes the service will reject a string or missing key automatically. The maintainer needs the interface to communicate expected shapes, explain what a value means, and keep actual validation in the execution path.

## Type hints and API contract documentation

### Annotations communicate expectations

Function annotations attach metadata to parameters and return values. In a signature, `reading: float` indicates an expected argument type, and `-> bool` indicates the expected return type. Variable annotations can document data structures at assignment points. These hints help readers, IDEs, and static type checkers understand how values flow through a program.

Python does not automatically enforce these annotations when a function is called. A function annotated to accept `float` can still receive a string at runtime unless the function or another mechanism checks it. Annotations can be read by tools and frameworks, but their existence alone does not coerce data, reject invalid values, or guarantee a return value. Treat them as part of the API description and static analysis workflow, not as a substitute for input checks.

PEP 484 established a common vocabulary for type hints and static analysis. It did not make Python statically typed or make annotations mandatory. A project can choose a checker and configure how much of its code it analyzes. A check is useful only when the code is included in that workflow and the team responds to findings. Even well-annotated code still needs runtime validation at boundaries such as CSV files, JSON payloads, database rows, and user input.

### Type shape and domain meaning

A type hint describes a broad shape. `dict[str, float]` communicates string keys and numeric values to a checker, but it does not say that the key `"chlorine_mg_l"` is required or that its numeric value is measured in milligrams per liter. A docstring can explain those domain meanings and the acceptable range. Runtime logic must check the actual key and range before the value drives an alert.

Use collection and union forms that match the actual contract. `list[float]` says callers provide a list of floats. `Sequence[float]` can express that the function only needs an ordered read-only view and does not require mutation. `str | None` indicates a value may be absent, though code still needs to branch before using it as a string. `Any` suppresses useful checking and should be limited to places where the shape is genuinely unknown or bridged gradually.

Type aliases can reduce repetition when a domain shape is meaningful. A name such as `SampleRecord` can make a signature easier to read, but the alias does not validate incoming data. A `TypedDict` can describe required and optional keys for static analysis, yet the runtime dictionary still needs checks when it comes from an untrusted source. Keep a type model as precise as it helps callers, without suggesting stronger guarantees than the code provides.

### Documentation and hints answer different questions

Annotations answer “what kind of value is expected?” Docstrings answer “what does that value mean in this operation, what happens, and under what conditions?” For example, `threshold: float` does not identify a unit, an inclusive comparison rule, or whether a missing measurement suppresses an alert. Put those details in prose and implementation.

A useful docstring should complement rather than duplicate the signature. It may explain that a timestamp must be timezone-aware, that a list is not modified, or that a function returns `None` when a measurement is unavailable. If exceptions are part of the caller contract, document them. If a value has a security or operational boundary, validate it and explain the behavior on failure. Do not assume that a type checker executes code or checks every external payload.

### Version and runtime considerations

Python's annotation syntax has evolved. Built-in generic forms such as `list[str]` are available in modern Python versions, while projects supporting older versions may need compatible syntax and imports. Select forms based on the interpreter versions the project actually supports. If forward references or runtime evaluation of annotations matter, verify behavior for that Python version and avoid assuming that every annotation is a concrete class object.

A normal type checker reads source annotations without calling application functions. Runtime frameworks may inspect annotations for separate purposes, but that behavior comes from the framework. For a defensive API, parse untrusted values explicitly, reject malformed input with a clear error, and keep the annotations aligned with the validated result. A mismatch between annotation, implementation, and documentation creates three conflicting contracts.

## Compare a type hint with the verified boundary

The lab's alert function accepts a measurement and threshold in milligrams per liter. An absent measurement means the sample was not reported. The function should treat absence as no alert and compare reported values using an inclusive limit. Because values arrive from decoded JSON, the boundary parser checks shape and numeric content before calling the business function.

```python
from collections.abc import Mapping


def requires_alert(measured_mg_l: float | None, limit_mg_l: float) -> bool:
    """Return whether a reported measurement meets or exceeds the limit.

    Both values are milligrams per liter. A missing measurement returns False.
    This function assumes its caller has validated external input.
    """
    if measured_mg_l is None:
        return False
    return measured_mg_l >= limit_mg_l


def parse_measurement(payload: Mapping[str, object]) -> float | None:
    """Read and validate the optional chlorine_mg_l field."""
    raw = payload.get("chlorine_mg_l")
    if raw is None:
        return None
    if isinstance(raw, bool) or not isinstance(raw, (int, float)):
        raise ValueError("chlorine_mg_l must be numeric")
    return float(raw)
```

The function signatures expose the broad types. The docstring supplies units and comparison semantics. The parser performs the check because JSON values are external data. Excluding `bool` is deliberate in this example because `bool` is a subclass of `int` in Python; otherwise `True` could pass a naïve numeric check and become `1.0`. The type hints do not perform this check.

A simple caller can then keep the boundary and business rule separate:

```python
payload: Mapping[str, object] = {"chlorine_mg_l": 0.8}
measurement = parse_measurement(payload)
if requires_alert(measurement, limit_mg_l=0.8):
    print("Review this sample")
```

Run static analysis in the project's chosen checker as part of review. Also test boundary cases: a missing field, a valid integer or float, a boolean, a string, and a value equal to the threshold. A passing static check cannot replace those runtime tests because the checker reasons about declared types, while incoming JSON can contain arbitrary values.

| Contract element | Best place to express it | What it does not do |
|---|---|---|
| Expected parameter and return shapes | Annotations | Enforce values at runtime |
| Units and domain meaning | Docstring and meaningful names | Convert or validate a value |
| External payload shape | Runtime parser and tests | Guarantee future callers comply |
| Cross-function consistency | Static type checker | Prove business rules are correct |

## Verify a runtime bound beyond the annotated type

[PEP 484](https://peps.python.org/pep-0484/) introduces type hints for static analysis without making them runtime enforcement. The [typing library documentation](https://docs.python.org/3/library/typing.html#typing.get_type_hints) describes resolved type annotations. The example adds an explicit application constraint to a typed count.

```python
from typing import get_type_hints

def reserve(count: int, maximum: int) -> int:
    '''Return the requested count when it fits the published limit.'''
    if not 0 <= count <= maximum:
        raise ValueError("outside capacity")
    return count

assert get_type_hints(reserve)["return"] is int
assert reserve(4, 4) == 4
try:
    reserve(5, 4)
except ValueError:
    print("outside capacity")
else:
    raise AssertionError("range must be enforced")
```

Both sample counts satisfy the integer annotation. Only one satisfies the application's range policy, which must be enforced in code. The returned type and the exception contract answer different questions for callers. Static type analysis alone cannot establish that the business limit was implemented.

## Document runtime checks independently of annotations

- **Assuming annotations reject bad callers.** Add runtime checks at file, network, and user-input boundaries.
- **Using a broad `dict` hint for a structured record without explanation.** Model important keys and document their units or meanings.
- **Describing only the type while omitting its contract.** Explain ranges, units, optional behavior, and side effects where callers need them.
- **Adding `Any` to silence every finding.** Preserve useful checking by narrowing unknown values after validation.
- **Trusting a clean checker run without boundary tests.** Exercise malformed and missing input because static analysis does not execute those cases.

## Interpret hints and docstrings for the exam

- Read parameter and return annotations as expected types, not runtime guards.
- Choose a type shape that reflects whether callers may pass mutable or read-only collections.
- Distinguish static analysis from explicit runtime validation.
- Use docstrings for units, domain meaning, effects, and behavior not conveyed by a type.
- Notice that an annotation and a docstring must agree with the function's actual behavior.

## Check annotation intent and actual behavior

- Type hints provide a shared description for developers and static analysis tools.
- Python does not automatically enforce ordinary function annotations at runtime.
- A type shape rarely captures domain details such as units, ranges, or key requirements.
- Docstrings explain those semantics, while code validates untrusted values.
- Keep annotations, prose, tests, and implementation aligned as one API contract.
