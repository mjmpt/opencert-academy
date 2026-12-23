---
id: pcpp1-l-011
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.6
lang: en
title: Define contracts with abstract base classes
summary: Use ABC and abstractmethod to require plugin classes to implement a small, testable interface.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/abc.html
  title: abc, Abstract Base Classes (Python documentation)
  checked: '2026-12-23'
  expect:
  - A helper class that has ABCMeta as its metaclass
  - A helper class that has ABCMeta as its metaclass
- url: https://peps.python.org/pep-3119/
  title: PEP 3119, Introducing Abstract Base Classes
  checked: '2026-12-23'
  expect:
  - A class containing at least one method declared with this decorator that hasn’t been overridden yet cannot be
    instantiated
  - a minimal set of methods that establish the characteristic behavior of the type
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## An incomplete plugin should fail before deployment

A regional logistics company accepts shipment status from several carrier adapters. One adapter is released without a `fetch_updates` method, so the nightly poller fails after processing earlier carriers. The team needs construction-time checks for required behavior and a shared place for safe, common operations.

## Abstract methods and instantiation rules

### Abstract classes and their purpose

An abstract base class (ABC) defines a contract that ordinary subclasses must complete before they can be instantiated. It can name operations that every concrete implementation must provide, while also containing implemented methods that are common to all implementations. Python provides the `abc` module for this machinery. The convenient `ABC` helper uses `ABCMeta` as its metaclass, so most application code can inherit from `ABC` instead of specifying a metaclass directly.

Mark a required operation with `@abstractmethod`. A class remains abstract while any inherited abstract method remains unimplemented. Calling its constructor then raises `TypeError`. The check occurs when Python creates an instance, not when a module is imported and not when a method is first called. That timing turns an incomplete plugin into an early, localized failure.

An abstract method is not the same as a method that raises `NotImplementedError`. The latter is an ordinary method: Python does not treat the class as abstract because of it. A subclass can be instantiated and fail only when the method is invoked. Use `abstractmethod` when the class should not be constructible until the contract is fulfilled. Use an ordinary method with a meaningful default when subclasses may reasonably inherit that behavior.

### Keep the contract narrow

An ABC is most useful when it describes the behavior that callers depend on, rather than every internal detail of one implementation. The shipment poller needs a carrier identifier and a way to fetch updates. It should not require adapters to expose a database handle or a particular HTTP library. A small contract keeps implementations replaceable and testable.

Abstract methods can include parameters and return annotations. Python does not enforce the annotation at runtime, but it documents the expected shape and helps editors and static type checkers. `abstractmethod` enforces only that a subclass supplies an override with the same attribute name. It does not prove that the override has compatible parameters, returns valid data, or behaves correctly. Validate external data at the boundary and test behavior separately.

An ABC can mix abstract and concrete methods. A concrete method can call an abstract method as one step in a reusable workflow. This is sometimes called a template method pattern. The subclass supplies the variable operation; the parent controls the stable sequence around it. The shared method should not assume undocumented properties of an implementation.

### Abstract properties and class methods

The contract may require a value as well as a callable method. An abstract property can require a subclass to expose a read-only or writable attribute through property behavior. For combined decorators, put `@abstractmethod` closest to the function, then apply `@property`, `@classmethod`, or `@staticmethod` outside it. Python’s `abc` documentation calls this the innermost placement rule. Avoid deprecated special decorators such as `abstractclassmethod`; the standard descriptors now work with `abstractmethod`.

Inheritance combines the abstract requirements of base classes. A subclass can implement one requirement and remain abstract because another is still missing. A concrete override removes that method name from the remaining abstract set. This lets a hierarchy split a larger contract into sensible pieces, but multiple inheritance can make contracts difficult to reason about. Keep inheritance paths small and make required names explicit.

| Design choice | Construction behavior | Appropriate use |
|---|---|---|
| `@abstractmethod` on an ABC | Blocks instances until overridden | Required plugin operation |
| Method raising `NotImplementedError` | Allows instances, fails only when called | Explicit runtime fallback in a concrete API |
| Concrete base implementation | Subclass may inherit it | Stable shared behavior |
| Documentation only | No runtime requirement | Informal convention or intentionally flexible protocol |

## Compare a concrete implementation with an incomplete one

The logistics team can define one adapter contract. The example is runnable with Python 3 and uses only the standard library.

```python
from abc import ABC, abstractmethod
from dataclasses import dataclass


@dataclass(frozen=True)
class Update:
    tracking_id: str
    status: str


class CarrierAdapter(ABC):
    @property
    @abstractmethod
    def carrier_code(self) -> str:
        """Return the stable code configured for this carrier."""

    @abstractmethod
    def fetch_updates(self, since: str) -> list[Update]:
        """Return validated updates newer than the supplied marker."""

    def poll(self, since: str) -> list[Update]:
        """Run common checks around the implementation-specific fetch."""
        if not self.carrier_code:
            raise ValueError("carrier_code must not be empty")
        updates = self.fetch_updates(since)
        if any(not item.tracking_id for item in updates):
            raise ValueError("an update has an empty tracking id")
        return updates


class NorthRouteAdapter(CarrierAdapter):
    @property
    def carrier_code(self) -> str:
        return "NORTH"

    def fetch_updates(self, since: str) -> list[Update]:
        # A real adapter would call the carrier endpoint and parse its response.
        return [Update("TRK-8041", "in_transit")]


adapter = NorthRouteAdapter()
print(adapter.poll("2026-12-12T00:00:00Z"))
```

The parent class imports `ABC` and `abstractmethod`. Inheriting from `ABC` activates abstract-method tracking. The property requires an implementation that is accessed as `adapter.carrier_code`, not as a method call. The `fetch_updates` method has a concrete signature and a type annotation that communicates the expected result. The sample implementation returns a list of the declared data class.

The `poll` implementation is shared. It checks the carrier identifier, calls the required implementation, and rejects one invalid result shape. In a real service, the boundary would also decide how to handle timeouts, authentication failures, duplicate events, and malformed payloads. These are operational decisions, not guarantees supplied by the ABC. A contract prevents a missing method; it cannot make a remote carrier reliable.

To see why abstract enforcement matters, define an incomplete adapter:

```python
class IncompleteAdapter(CarrierAdapter):
    pass


try:
    IncompleteAdapter()
except TypeError as exc:
    print(type(exc).__name__)
```

The constructor raises `TypeError` because both abstract names remain unresolved. It is not necessary to call `poll` to discover the defect. If a subclass implements `fetch_updates` but omits the property, it still cannot be instantiated. Once all required members are supplied, the class becomes concrete.

For deployment, the team can import or load each configured adapter during a validation phase and instantiate it with test configuration. That catches missing methods before a scheduled poll. Keep actual network calls out of constructors. Construction should prepare local state; a separate health check can test credentials and endpoint reachability with explicit timeouts. This makes startup predictable and keeps unit tests independent from carrier availability.

## Instantiate only an implemented abstract contract

The [Python abc reference](https://docs.python.org/3/library/abc.html#abc.abstractmethod) demonstrates that a class with unimplemented abstract methods cannot be instantiated using ABCMeta. The sample applies the contract to a report reader.

```python
from abc import ABC, abstractmethod

class Reader(ABC):
    @abstractmethod
    def read(self):
        pass

class EmptyReader(Reader):
    def read(self):
        return []

assert EmptyReader().read() == []
try:
    Reader()
except TypeError:
    print("abstract")
else:
    raise AssertionError("Reader must remain abstract")
```

The base class declares the operation as abstract and remains uninstantiable. EmptyReader supplies a concrete implementation and returns an empty list. The runtime abstractness rule verifies that a required method is implemented. It does not by itself prove compatible input requirements or a suitable return value. Verify the concrete behavior at the point where a consumer relies on it.

```oca-walkthrough
{
  "id": "pcpp1-l-011-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Verify an abstract declaration and its concrete implementation",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Declare a required operation"
    },
    {
      "id": "phase1",
      "label": "Implement the operation"
    },
    {
      "id": "phase2",
      "label": "Run the client operation"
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
      "label": "Declare a required operation",
      "note": "Reader marks read abstract, so constructing Reader directly is rejected.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Implement the operation",
      "note": "EmptyReader satisfies the abstract-method requirement.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Run the client operation",
      "note": "A native test proves the concrete reader returns the expected list.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Treat runtime behavior as part of the interface

- **Replacing `@abstractmethod` with `raise NotImplementedError`.** Python will still allow construction. Decorate the required method on an ABC.
- **Assuming annotations validate return values.** They do not enforce runtime types. Validate data from the carrier response.
- **Marking every base method abstract.** This forces repetitive overrides. Keep reliable shared behavior concrete.
- **Testing only that an instance can be created.** Construction verifies names, not correct behavior. Add tests for returned data and failure cases.
- **Doing network work during construction.** This makes import-time or startup validation fragile. Separate setup from connectivity checks.

## Predict ABC instantiation for the exam

- Identify `ABC` as a convenient base that enables abstract class behavior through `ABCMeta`.
- Recognize that unresolved abstract methods block instance creation with `TypeError`.
- Distinguish an abstract method from a concrete method that raises `NotImplementedError`.
- Select which operations belong in the required contract and which can have shared implementations.
- Remember that annotations document types but do not validate runtime results.

## Verify both construction and operation

- ABCs define contracts for classes that must not be instantiated while required behavior is missing.
- `@abstractmethod` marks a method or descriptor as an implementation requirement.
- `ABC` provides the usual inheritance-based way to use the ABC machinery.
- Abstract and concrete methods can work together to share a stable workflow.
- Runtime behavior and returned data still need tests and validation.
- Keep adapter constructors local and predictable, and check remote health explicitly.
