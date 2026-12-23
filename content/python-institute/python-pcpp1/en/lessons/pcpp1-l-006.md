---
id: pcpp1-l-006
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.3
lang: en
title: Choose composition or inheritance for service behavior
summary: Separate object ownership from subtype relationships and use polymorphism at a clear boundary.
origin: ai-draft
sources:
- url: https://docs.python.org/3/tutorial/classes.html
  title: Classes (Python Tutorial)
  checked: '2026-12-23'
  expect:
  - classes provide a means of bundling data and functionality together
  - a derived class can override any methods of its base class or classes
- url: https://docs.python.org/3/reference/datamodel.html
  title: Data Model (Python Language Reference)
  checked: '2026-12-23'
  expect:
  - Every object has an identity, a type and a value
  - Objects are never explicitly destroyed
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A reporting service needs a replaceable formatter

A city transit operations team is consolidating Python services that send status events to different destinations. The old design subclasses a database client, an HTTP client, and a file writer to get their methods, even though each service only needs to use one of them. A library update changed a client method signature and broke an unrelated reporting class. The team must decide where inheritance expresses a genuine subtype and where a contained collaborator is safer.

## Composition, inheritance, and polymorphic interfaces

### Ownership is different from “is a”

Composition means one object stores a reference to another object and delegates work to it. A `StatusService` may contain a `Sender` because it uses that sender to deliver an event. It is not itself an HTTP connection or a database cursor. This distinction keeps the service’s public interface focused on its own job and reduces accidental exposure of methods belonging to the collaborator.

A composed object can hold any object that satisfies the expected operations. The owner can receive the collaborator in its constructor, create a default, or select one through a factory. Constructor injection makes the dependency visible and allows a test double to replace a network sender. It also lets an operator switch implementations without changing the owner’s inheritance tree.

Inheritance describes a type relationship. A subclass is expected to behave where its base class is accepted. If code expects an `EventSender` with a `send(event)` contract, both an `HttpSender` and a `FileSender` can implement that contract. They need not derive from each other. A shared abstract base class or a documented protocol can describe the interface; Python’s dynamic dispatch calls the actual method on the object passed in.

### Polymorphism at a boundary

Polymorphism does not require the caller to know the concrete class. The caller invokes an operation that each implementation provides. This is most useful at a boundary that naturally has alternatives, such as a transport, storage adapter, or notification channel. It is less useful when the caller must inspect many internal attributes or branch on concrete class names. Those checks often indicate that the interface is incomplete or that the alternatives have different responsibilities.

Python does not enforce ordinary method signatures at runtime just because two classes use the same method name. A caller can pass a collaborator that lacks `send`, and the error appears when the service calls it. Validate configuration early where practical, and test that each implementation accepts the same inputs and returns compatible results. Type hints and static checking can communicate intent, but they do not replace runtime validation for untrusted plugin or configuration boundaries.

### Lifecycle and failure ownership

Composition makes ownership decisions explicit. Decide whether the containing service creates and closes a resource, borrows a resource managed elsewhere, or accepts a lightweight stateless helper. A database connection or open file needs lifecycle management; a pure formatter usually does not. Do not rely on an object disappearing to release an external resource. Use documented close methods or context management where appropriate, and identify which layer is responsible for cleanup.

The owner should also decide how collaborator failures are handled. A transport may raise a timeout, while a formatter may raise a value error. Catch an exception only where the service can add context, retry safely, translate the failure, or choose another action. Broadly swallowing every collaborator error can convert a failed delivery into a false success. Keep exceptions visible to the caller when that caller owns the recovery decision.

### When inheritance remains useful

Inheritance remains a sound choice for a stable family of interchangeable objects with shared implementation or invariants. A specialized event type can inherit from a base event if callers that accept any base event can process the specialized one safely. A subclass can override a formatting method and retain common validation. Multiple inheritance can combine independent mixin behavior, but it introduces method resolution ordering and cooperative `super()` requirements. Use it when that order is intentional and tested.

If subclasses need to disable base behavior, override methods with incompatible meanings, or carry many special-case flags, the base contract may be wrong. Prefer smaller collaborators or separate implementations behind one interface. Replacing inheritance with composition is not an automatic rule. The right choice depends on substitutability, shared invariants, lifecycle, and how likely each part is to vary independently.

## Swap a delegate without changing service state

The transit service receives a sender and delegates event delivery. Both implementations expose `send`, but the service does not inherit from either one. A production system would add timeout policy, structured logging, and retry rules based on the idempotency guarantees of its destination. This small example isolates the object relationship and remains executable on Python 3.

```python
class HttpSender:
    def send(self, event):
        return f"HTTP accepted {event['id']}"


class FileSender:
    def send(self, event):
        return f"file queued {event['id']}"


class StatusService:
    def __init__(self, sender):
        self.sender = sender

    def publish(self, event):
        if "id" not in event or "state" not in event:
            raise ValueError("event needs id and state")
        return self.sender.send(event)


service = StatusService(HttpSender())
print(service.publish({"id": "bus-42", "state": "delayed"}))
```

The `StatusService` owns event validation and delegates transport. To use a file destination, supply `FileSender()` without changing `StatusService`. In a test, a recording sender can capture events without making a network request. This reduces coupling: the service depends on a small operation rather than every behavior of an HTTP library.

Now compare a true subtype. The following hierarchy shares a stable event identity and allows one representation method to vary:

```python
class Event:
    def __init__(self, event_id):
        self.event_id = event_id

    def label(self):
        return f"event:{self.event_id}"


class DelayEvent(Event):
    def __init__(self, event_id, minutes):
        super().__init__(event_id)
        self.minutes = minutes

    def label(self):
        return f"delay:{self.event_id}:{self.minutes}m"


def display(event):
    return event.label()

print(display(DelayEvent("bus-42", 12)))
```

`DelayEvent` is an `Event` and preserves the identifier initialized by the base. The caller uses the base behavior without needing a class check. Its override changes representation while keeping the method’s purpose and return type. If the subclass instead changed `label()` to send a network request or return a dictionary, it would violate the narrow expectation created by `Event` and surprise callers.

For an operations change, document the collaborator contract in one place: method name, accepted event fields, return meaning, and exception behavior. Test each sender against the same examples. Test service validation separately from transport delivery. When switching implementation, review who closes the resource, which credentials it uses, and whether retries could duplicate an event. These checks are operational consequences of the object relationship, not details solved by the word “composition.”

## Comparison

| Question | Composition is a strong fit | Inheritance is a strong fit |
|---|---|---|
| Relationship | Owner uses a helper or resource | Child is a substitutable kind of parent |
| Change boundary | Collaborator can vary independently | Shared contract and invariants change together |
| Public methods | Owner exposes only its own operations | Child inherits appropriate parent operations |
| Resource lifecycle | Owner can explicitly manage a contained resource | Parent lifecycle is part of every child’s contract |
| Testing | Inject a fake collaborator | Exercise each subtype through base expectations |

## Inject a formatter and exercise it through one caller

The [Python classes tutorial's discussion of inheritance](https://docs.python.org/3/tutorial/classes.html#inheritance) describes shared methods through a class relationship. Its [names and objects discussion](https://docs.python.org/3/tutorial/classes.html#a-word-about-names-and-objects) explains references to shared objects. The fixture gives a service a formatter object instead of inheriting from its implementation.

```python
class Report:
    def __init__(self, formatter):
        self.formatter = formatter

    def line(self, record):
        return self.formatter.render(record)

class Text:
    def render(self, record):
        return f"record {record}"

class Ticket:
    def render(self, record):
        return f"ticket {record}"

report = Report(Text())
assert report.line("R14") == "record R14"
report.formatter = Ticket()
assert report.line("R14") == "ticket R14"
print(report.line("R14"))
```

Both delegates implement the one method the caller needs. Neither needs to inherit from Report. Changing the collaborator keeps the service object and its interface intact. A contract test should also check behavior with invalid input if the caller relies on a consistent exception or sentinel across delegates.

## Keep behavioral compatibility visible to callers

- **Subclassing a library client only to reuse its methods.** Store the client and call the small operations the service needs.
- **Assuming matching method names guarantee compatibility.** Confirm inputs, return values, and failure behavior for every implementation.
- **Leaking collaborator methods through the owner.** Delegate selected operations instead of forwarding an entire client interface without need.
- **Ignoring resource cleanup.** Assign close responsibility and use the resource’s documented lifecycle API.
- **Catching every collaborator exception.** Handle failures only where the service can make a meaningful recovery decision.
- **Rejecting all inheritance.** Use it when a child preserves the base contract and shares stable behavior or invariants.

## Compare delegation and subtype relationships for the exam

- Classify a relationship as subtype inheritance or object composition from the caller’s expectations.
- Trace runtime method dispatch when different implementations share a method contract.
- Explain how constructor injection permits alternate implementations and focused tests.
- Identify lifecycle and error-handling decisions created by a contained collaborator.
- Recognize a subclass that violates substitutability by changing the meaning of an inherited operation.

## Test interchangeable behavior at one call site

- Composition models a “uses” relationship by storing and delegating to another object.
- Inheritance models a subtype relationship and carries a behavioral contract.
- Polymorphic callers use a stable operation while concrete implementations vary.
- Explicit collaborators make dependencies, tests, and lifecycle responsibilities visible.
- Choose inheritance when shared behavior and substitutability are real, not only convenient.
