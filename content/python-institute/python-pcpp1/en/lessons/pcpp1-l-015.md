---
id: pcpp1-l-015
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.8
lang: en
title: Extending list safely for validated work queues
summary: Subclass list when callers need list behavior plus a carefully maintained invariant.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/collections.html
  title: Container datatypes
  checked: '2026-12-23'
  expect:
  - Class that simulates a list
  - list subclass
- url: https://docs.python.org/3/reference/datamodel.html
  title: Data model
  checked: '2026-12-23'
  expect:
  - special method names
  - mutable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A work queue requires validation at mutation boundaries

A regional support team stores pending ticket numbers in a list shared by a small Python tool. An audit finds that imported values sometimes contain duplicates or nonpositive numbers. The team wants existing code to keep using familiar list operations while new inserts enforce the ticket-number rule.

## List subclass hooks and validation coverage

### A subclass retains the parent interface

Class inheritance lets a new class reuse and specialize behavior from a parent class. When a class inherits from `list`, its instances are also list instances, and they support inherited operations such as indexing, iteration, sorting, and slicing. That compatibility can help when an established function expects a list. It also means the subclass inherits a broad mutable interface, not just the one method you planned to override.

The `collections` module includes `UserList`, described as a wrapper around dictionary objects for easier dict subclassing, and `UserList` for lists. It is an alternative when you need a list-like interface but want to control operations through an owned data attribute. Directly extending `list` is appropriate when native list identity and behavior are useful and you can account for its mutation paths. Choose based on the interface contract, not on a claim that one method is universally safer.

### Define the invariant before overriding methods

An invariant is a condition that must remain true after every supported operation. For this queue, each value must be a positive integer and appear only once. The phrase “supported operation” matters. Overriding `append` alone does not ensure uniqueness if callers can also use `extend`, `insert`, slice assignment, `+=`, or a constructor with invalid initial data. Methods that modify a list are separate entry points.

Decide whether duplicates should be rejected or ignored. Rejection makes an invalid caller visible. Ignoring duplicates can be convenient for idempotent imports, but it changes the expected behavior of list methods. This lesson rejects invalid values and duplicates for the explicit operations it implements, and documents that callers should use those methods rather than inherited mutation routes. A production library may prefer composition or `UserList` to make the controlled interface clearer.

### Initialization and method resolution

The parent initializer accepts an iterable and populates the underlying list. A subclass can validate the incoming iterable first and then call `super().__init__` with the validated values. `super()` follows the method resolution order, which matters in multiple inheritance. For a simple single-parent subclass, it lets the child invoke the next implementation without hard-coding the parent class name.

Validation should not leave a partially modified collection. Build and validate a temporary list before mutating the parent. For operations that add several values, validate the entire incoming sequence and check conflicts before calling the parent operation. This provides a clear all-or-nothing boundary for the validation errors shown here.

### Built-in methods are not automatically invariant-aware

Python special methods and ordinary methods provide protocol behavior, but inheriting them does not adapt them to a child class's business rules. `list.__setitem__` remains available for index and slice assignment unless deliberately replaced. A subclass can override methods, but it must understand aliases and mutation paths that change the object. If a data structure has many mutations, an internal list with a narrow public API is often easier to audit.

## Test validated append and constructor inputs

The support tool accepts ticket numbers from a CSV import and later appends an individual ticket. The implementation validates initial values, `append`, and `extend`. It deliberately does not pretend that all inherited mutators are guarded. In a larger codebase, the class could instead use `collections.UserList` or composition and expose only approved operations.

```python
class TicketQueue(list):
    @staticmethod
    def _checked(values):
        result = list(values)
        if any(type(value) is not int or value <= 0 for value in result):
            raise ValueError("ticket numbers must be positive integers")
        if len(set(result)) != len(result):
            raise ValueError("ticket numbers must be unique")
        return result

    def __init__(self, values=()):
        super().__init__(self._checked(values))

    def append(self, value):
        self._checked([value])
        if value in self:
            raise ValueError("ticket number already queued")
        super().append(value)

    def extend(self, values):
        additions = self._checked(values)
        if set(self).intersection(additions):
            raise ValueError("ticket number already queued")
        super().extend(additions)

queue = TicketQueue([4102, 4103])
queue.append(4104)
queue.extend([4105, 4106])
print(queue)
```

The helper materializes its input once. This supports generators without consuming them twice and ensures the whole batch is checked before it is added. `type(value) is int` deliberately excludes `bool`, which is a subclass of `int` in Python. If the application should accept booleans or integer subclasses, define that policy explicitly and use a different check.

Run the snippet with Python 3. It prints `[4102, 4103, 4104, 4105, 4106]`. An attempt to append `0` raises `ValueError` before the list changes. An `extend([4107, 4104])` also raises before adding either value, because the batch conflicts with the existing queue. The list parent method is called only after these checks pass.

| Design | Strength | Operational cost |
|---|---|---|
| Subclass `list` | Native list compatibility and familiar operations | Must audit inherited mutation paths |
| `collections.UserList` | List-like wrapper suited to customization | Callers should rely on its interface, not assume exact built-in identity |
| Composition with a private list | Narrowest control over allowed operations | Requires implementing the operations callers need |

The example's guarantee has a boundary: inherited `insert`, item assignment, slice assignment, `remove`, `pop`, and in-place addition have not been customized. A caller could violate the invariant through those routes. The class is useful for showing a targeted extension, but it is not safe to treat as a fully invariant-preserving container until all public mutation routes are covered or hidden by a narrower abstraction.

## Verify validated append and name its coverage explicitly

The [Python built-in list reference](https://docs.python.org/3/library/stdtypes.html#mutable-sequence-types) lists multiple mutation methods. The [collections UserList reference](https://docs.python.org/3/library/collections.html#collections.UserList) describes a wrapper designed to make subclassing easier. The adapted direct subclass below demonstrates one supported mutation path and uses fixed trusted constructor values.

```python
class WorkQueue(list):
    def append(self, ticket):
        if not isinstance(ticket, str) or not ticket.startswith("R"):
            raise ValueError("ticket label required")
        super().append(ticket)

queue = WorkQueue(["R01"])
queue.append("R14")
try:
    queue.append("invalid")
except ValueError:
    assert queue == ["R01", "R14"]
else:
    raise AssertionError("invalid ticket accepted")
print(queue)
```

The checked append fails before changing the list. That does not establish that other paths are checked. The base list offers initialization, extension, insertion, indexed writes, slice writes, and in-place addition. Decide what your public surface should support before claiming every mutation preserves validation. In this example the initial values are owned by the fixture and the test checks append, not arbitrary mutable sequence operations. A separate wrapper with a narrow public interface can make a production guarantee easier to test.

## Audit inherited mutators before promising an invariant

- **Overriding only `append`.** `extend` and assignment can also add values. Enumerate mutation paths or use a controlled wrapper.
- **Calling the parent before validation.** A later error can leave changed state. Validate the complete batch first.
- **Reimplementing parent behavior unnecessarily.** Call `super()` after checks so the built-in operation handles normal storage.
- **Assuming `isinstance(queue, list)` proves the invariant.** It only identifies the inheritance relationship, not how each mutation was used.
- **Accepting `bool` accidentally.** `True` passes an `isinstance(True, int)` check. Make the accepted type policy explicit.

## Trace list subtype behavior for the exam

- Identify inherited operations available to a subclass of a built-in type.
- Explain why overriding one mutator does not change all inherited mutators.
- Use `super()` to delegate to the next implementation in the method resolution order.
- Compare direct built-in subclassing with `UserList` when customization needs are broad.

## Check the value after rejecting an append

- A `list` subclass reuses list behavior and keeps list identity.
- Invariants must account for every operation that can mutate the object.
- Validate a full batch before delegating to the parent method.
- `collections.UserList` or composition can make a controlled interface easier to maintain.
- Test the supported operations and state the boundaries of the guarantee.
