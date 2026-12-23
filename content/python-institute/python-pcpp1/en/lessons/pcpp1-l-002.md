---
id: pcpp1-l-002
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.1
lang: en
title: Use methods to define an object's operations
summary: Connect method calls, the instance parameter, and attribute lookup when modeling service records.
origin: ai-draft
sources:
- url: https://docs.python.org/3/tutorial/classes.html
  title: Python Tutorial, Classes
  checked: '2026-12-23'
  expect:
  - Each class instance can have attributes attached to it for maintaining its state
  - the method function is declared with an explicit first argument representing the object
- url: https://docs.python.org/3/reference/datamodel.html
  title: Python Data Model, Objects, Values and Types
  checked: '2026-12-23'
  expect:
  - Every object has an identity, a type and a value
  - An object’s type determines the operations that the object supports
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A queue operation needs a consistent receiver

A facilities team has a small Python tool that records maintenance tickets for access-control panels. The first version stores dictionaries and has separate functions for changing status, assigning a technician, and formatting a ticket. Call sites sometimes pass the wrong dictionary shape. The team wants a `Ticket` class whose methods make the supported operations clear and keep each ticket's fields together.

## Methods, functions, and bound receivers

### Methods are functions defined in a class

A function defined in a class body is commonly used as an instance method. Its first parameter receives the instance when called through that instance. The conventional name is `self`. When code evaluates `ticket.close()`, Python supplies `ticket` as the first argument. The parentheses still contain only arguments supplied by the caller, such as a close note.

This binding explains why method definitions include `self` while method calls usually do not. Calling `Ticket.close(ticket, note)` is another way to pass the instance explicitly, though normal code uses `ticket.close(note)`. Omitting `self` from the definition leads to an argument mismatch when the function is called as a bound method.

Methods keep behavior near the data it acts on. A `close` method can validate a transition and update the ticket's status. A `summary` method can present fields consistently. The class does not require every method to mutate state. Some methods calculate or return information without changing the instance.

### Construction and initialization

The class call creates an instance and invokes its initialization method, conventionally `__init__`. This method assigns initial attributes and can check inputs. It is not the operation that allocates the instance, and it should not return a replacement object. If a constructor needs to reject invalid data, raising a clear exception prevents creation from completing normally.

Prefer initializing the attributes that consumers are expected to read. If every ticket may later be closed, setting `closed_by` to `None` in the constructor makes the field predictable. A local name such as `note` inside `close` is temporary. `self.note` persists as an attribute after the method returns. That difference is about where the name is bound, not about the spelling of the variable.

### Attribute lookup and method calls

Python resolves `ticket.status` as an attribute lookup on the object. Methods are found through the class when they are not stored directly on the instance. Accessing a function through an instance creates a bound method that remembers which instance to pass. This is why the same method definition can operate on many separate tickets.

An instance can shadow a class attribute with an attribute of the same name. Avoid assigning over method names such as `close`, since then `ticket.close()` may try to call a non-callable value. Naming fields and operations distinctly makes debugging easier. For example, `closed_at` is a field and `close()` is an operation.

### Object references and state changes

When a caller passes `ticket` to another function, the function receives a reference to the same object. If it invokes a mutating method, the caller sees the changed state. A method should make that mutation intentional and observable. If two variables refer to the same instance, both names see the new status. A separate constructor call is needed for an independent ticket.

`type(ticket)` can help inspect the concrete class during debugging. `isinstance(ticket, Ticket)` is usually more appropriate when code should also accept subclasses. Neither check validates the content of every attribute. Type membership and valid business state are separate questions.

| Call form | Instance supplied? | Typical use |
|---|---:|---|
| `ticket.close("tested")` | Yes, automatically | Normal call on a known ticket |
| `Ticket.close(ticket, "tested")` | Yes, explicitly | Demonstration of method binding, rarely needed in application code |
| `close(ticket, "tested")` | Only if a separate function exists | Standalone function, not an instance method lookup |

## Call operations through an object or class

The facilities tool needs to ensure only open tickets are closed and to retain the technician's note. It can initialize all public fields, then provide a method for the state transition. A second method returns a display string but does not mutate the record.

```python
class Ticket:
    def __init__(self, number, panel, status="open"):
        if not number.strip() or not panel.strip():
            raise ValueError("ticket number and panel are required")
        if status not in ("open", "closed"):
            raise ValueError("status must be open or closed")
        self.number = number.strip()
        self.panel = panel.strip()
        self.status = status
        self.closed_by = None
        self.close_note = None

    def close(self, technician, note):
        if self.status != "open":
            raise ValueError("only an open ticket can be closed")
        if not technician.strip() or not note.strip():
            raise ValueError("technician and note are required")
        self.closed_by = technician.strip()
        self.close_note = note.strip()
        self.status = "closed"

    def summary(self):
        return f"{self.number}: {self.panel} ({self.status})"


ticket = Ticket("FAC-81", "north entry")
ticket.close("Inez", "reader test passed")
print(ticket.summary())
print(ticket.closed_by)
```

Expected output:

```text
FAC-81: north entry (closed)
Inez
```

In `ticket.close(...)`, Python binds the instance to `self`. The method then validates the requested transition before changing fields. `summary` reads the same instance, builds a string, and returns it. Because the method does not assign to an attribute, calling it leaves ticket state unchanged.

For a maintenance import job, the caller can catch `ValueError` around construction or closing and log the rejected record. Do not catch every exception and continue silently. A malformed status is actionable data quality information. Include a ticket identifier in the surrounding log context so an operator can find the source row. The class gives the caller a consistent failure signal, while the import process decides whether to quarantine a row or stop a batch.

The class is not a database transaction. If a process updates a database and then fails while updating the object, the two states can disagree. In that case, place persistence and model changes behind a carefully defined operation or reload after failure. The objective here is to understand classes, instances, attributes, and methods. Durable storage and multi-user concurrency require additional design.

## Observe the receiver stored on a bound method

The [Python methods tutorial](https://docs.python.org/3/tutorial/classes.html#method-objects) explains why calling an instance method is equivalent to passing that instance explicitly to the function on its class. The [data model](https://docs.python.org/3/reference/datamodel.html#instance-methods) makes the bound receiver available through the method object's attributes.

```python
class WorkQueue:
    def __init__(self, name):
        self.name = name

    def label(self, status):
        return f"{self.name}:{status}"

first = WorkQueue("intake")
second = WorkQueue("audit")
operation = first.label
assert operation.__self__ is first
assert operation.__func__ is WorkQueue.label
assert operation("open") == WorkQueue.label(first, "open")
assert operation("open") != second.label("open")
print(operation("open"))
```

The stored operation continues to use the first receiver after a different queue is created. Calling through the class requires supplying the receiver explicitly. This matters when registering a callback that must remain attached to one object. Verify both arguments and receiver identity when the same method can operate on several similar instances. The expected output is `intake:open`.

## Check receiver and argument binding independently

- **Forgetting the instance parameter.** Instance methods conventionally take `self` first, even though callers omit it in a bound call.
- **Writing a temporary local instead of object state.** `status = "closed"` does not update the ticket; assign `self.status`.
- **Expecting a read-only method to change state.** A method that only returns a formatted value should not be mistaken for a state transition.
- **Reusing one object where two records are required.** Two names can alias one ticket. Construct a distinct instance for independent state.
- **Shadowing a method with an attribute.** Avoid storing data under the same name as a callable operation.
- **Treating class membership as input validation.** A `Ticket` instance can still contain invalid state if callers mutate public fields directly.

## Recognize a bound method for the exam

- Trace the implicit instance argument in a bound method call.
- Distinguish `self.attribute` updates from local variable assignments.
- Recognize initialization as the place to establish predictable instance state.
- Determine whether a method returns information, changes the instance, or does both.
- Separate object type checks from validation of attribute values and business rules.

## Verify an operation on the intended instance

- An instance method receives the calling instance as its first argument.
- `self` is a convention that refers to that specific object.
- `__init__` initializes the newly created instance and may reject invalid inputs.
- Attributes assigned through `self` persist as object state.
- A bound method can be called on many instances while operating on each one's state.
- Passing an object passes a reference, so mutations remain visible to other aliases.
