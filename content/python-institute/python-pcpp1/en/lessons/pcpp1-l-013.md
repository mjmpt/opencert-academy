---
id: pcpp1-l-013
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.7
lang: en
title: Validate object state with properties
summary: Use a property to preserve a public attribute interface while validating and normalizing stored values.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/functions.html#property
  title: Built-in functions, property (Python documentation)
  checked: '2026-12-23'
  expect:
  - Return a property attribute
  - c.x = value will invoke the setter
- url: https://docs.python.org/3/howto/descriptor.html
  title: Descriptor guide (Python documentation)
  checked: '2026-12-23'
  expect:
  - Managed attributes
  - The descriptor’s __get__() and __set__() methods
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A public quantity must retain its allowed range

A laboratory operations team imports instrument records from several systems. One importer writes a sample interval as a string, while a monitoring process expects a positive integer. The team needs existing callers to keep using `sensor.interval`, but every assignment must pass the same validation rule.

## Property reads, writes, and deletions

### A property is a managed attribute

A Python property lets attribute access call methods. A caller reads `sensor.interval` as though it were a regular field, while the class can run validation or compute a value behind that interface. This is useful when a plain attribute becomes too permissive after software has begun relying on it. Replacing every caller with `get_interval()` and `set_interval()` can be disruptive. A property lets the implementation add rules while preserving the dotted attribute syntax.

The built-in `property` accepts getter, setter, deleter, and documentation arguments. In decorator form, `@property` marks the getter. A method named with the public attribute is decorated with `@interval.setter` to define assignment behavior. A deleter can be supplied with `@interval.deleter`. Omitting setter behavior makes a property read-only through its normal interface. The property's methods are descriptors stored on the class, so Python's attribute lookup invokes them for instances.

### Separate the public name from stored state

A property implementation needs somewhere to hold the underlying value. A common pattern uses a leading underscore, such as `_interval`, for that storage. The getter returns `_interval`; it must not return `self.interval`, because that would call the getter again recursively. The setter writes `_interval`, not `self.interval`, because assigning the public name would call the setter again. This distinction is the most common source of property recursion bugs.

An underscore is a convention, not an access-control barrier. Other code can still inspect or change `_interval`. The public property gives ordinary callers a validated path, but it does not make an object tamper-proof. If state is loaded from untrusted sources or strict invariants matter across serialization boundaries, validate those paths too.

Validation should define the accepted type and range explicitly. In Python, `bool` is a subclass of `int`, so `isinstance(True, int)` is true. If a positive integer is required and booleans are not meaningful, reject booleans separately. Decide whether to coerce values or reject them. Converting the string `"5"` to integer five may help a text importer, but silent conversion can hide a caller defect. Keep normalization policy consistent and documented.

### Property methods and lifecycle

The getter may return a transformed or derived value. For example, a property could convert a stored number of seconds to a duration object. If a property calculates a result from other fields, it may not need a backing field. The setter is appropriate when assignment must enforce an invariant or update a normalized representation. The deleter runs only when a caller uses `del object.attribute`; define it only if deletion has a clear meaning. Deleting a required sample interval may leave the instance invalid, so a deliberate read-only design can be safer.

Property behavior is usually instance-specific because the method receives the instance as `self`. A class attribute can still be inspected through the class, but the result is the property object itself rather than a value computed for an instance. Code that introspects metadata should account for that distinction. Prefer a property for a stable, lightweight attribute interface, not for hidden network calls or expensive queries. Attribute syntax can make unexpected work difficult for callers to see.

### Compatibility and invariants

When changing a public field into a property, preserve the observable behavior that callers depend on: accepted values, returned type, exception expectations, and initialization order. The constructor should assign through the public name if constructor values need the exact same validation as later updates. Initializing only `_interval` bypasses the setter and can produce inconsistent state. If subclasses override a property, document the invariant expected of the override and test it through the public interface.

Properties are a language feature, not a complete data-validation framework. They do not automatically validate nested mutable state. If `sensor.thresholds` returns a list, a caller can mutate that list without assigning a new value to the property. Consider returning an immutable view, copying values, or using a dedicated collection abstraction when nested mutation affects correctness. Choose the simplest mechanism that enforces the actual invariant.

### Comparison

| Design | Assignment validation | Caller syntax | Good fit |
|---|---|---|---|
| Plain public attribute | None by default | `sensor.interval = 5` | Unconstrained state |
| Getter and setter methods | Explicit inside methods | `sensor.set_interval(5)` | Operations that should be visible as actions |
| Property with backing field | Centralized on assignment | `sensor.interval = 5` | Stable attribute interface with an invariant |
| Read-only computed property | No public assignment | `sensor.interval` | Value derived from other state |

## Route assignment through a validating setter

The instrument importer passes strings from a CSV file, so the team chooses an explicit conversion at its boundary. The object itself accepts integers only, rejects booleans, and requires a positive interval. This keeps the model's invariant clear and prevents unrelated callers from relying on accidental coercion.

```python
class Sensor:
    def __init__(self, name: str, interval: int) -> None:
        self.name = name
        self.interval = interval

    @property
    def interval(self) -> int:
        return self._interval

    @interval.setter
    def interval(self, value: int) -> None:
        if isinstance(value, bool) or not isinstance(value, int):
            raise TypeError("interval must be an integer")
        if value <= 0:
            raise ValueError("interval must be positive")
        self._interval = value

sensor = Sensor("spectrometer-4", 15)
sensor.interval = 30
print(sensor.interval)
```

The constructor's `self.interval = interval` uses the same setter as a later update. A value of `True` raises `TypeError` even though booleans behave as integers in some numeric operations. Zero and negative integers raise `ValueError`, distinguishing an invalid value from an invalid type. The CSV adapter can parse a string before constructing the object and handle conversion errors at the import boundary.

Before deploying this change, the team searches call sites for assignments, deletion, and assumptions about the stored type. It adds tests for a valid update, a string, a boolean, zero, and a negative value. It also checks that the constructor follows the same contract. These tests target the public attribute, not `_interval`, because callers should depend on the supported interface.

A property can also expose a calculated attribute without storing a duplicate value. For example, a device class may store `interval_seconds` and provide `interval_minutes` as a read-only property. Avoid storing both forms unless there is a specific reason. Two writable representations can drift apart after one changes. If a calculated property is costly, name it as a method or cache it with a clearly defined invalidation rule so the cost is visible.

When a property setter must update multiple fields, determine what should happen if validation or a later update fails. Validate all inputs before changing state. Then make assignments in an order that leaves a coherent object. If updates require external actions or rollback, a method can be clearer than property assignment. A property should behave like setting an attribute, not disguise a transaction with surprising side effects.

## Reject a property write before it changes the previous value

The [Python property reference](https://docs.python.org/3/library/functions.html#property) demonstrates separate getter, setter, and deleter functions through decorators. The course adaptation validates a retry limit and defines reset-on-delete semantics.

```python
class RetryPolicy:
    def __init__(self):
        self._limit = 3

    @property
    def limit(self):
        return self._limit

    @limit.setter
    def limit(self, value):
        if not 1 <= value <= 8:
            raise ValueError("limit outside range")
        self._limit = value

    @limit.deleter
    def limit(self):
        self._limit = 3

policy = RetryPolicy()
policy.limit = 8
try:
    policy.limit = 9
except ValueError:
    assert policy.limit == 8
else:
    raise AssertionError("invalid limit accepted")
del policy.limit
assert policy.limit == 3
print(policy.limit)
```

The setter validates before writing to the backing attribute so failure preserves eight. The deleter deliberately resets the stored value in this interface. A different API could remove the backing attribute instead. Review the documented deletion behavior and test it separately from validation.

## Keep rejected writes from changing state

- **Returning the public property from its getter.** Return the backing field, or the getter calls itself repeatedly.
- **Assigning the public property from its setter.** Store in a different attribute to avoid recursive setter calls.
- **Accepting booleans as integer values unintentionally.** Check for `bool` before accepting `int` when the domain excludes true and false.
- **Bypassing validation in `__init__`.** Assign through the property if initial values must follow the same rule.
- **Using a property for hidden expensive work.** Keep attribute reads predictable, or use a method that signals an operation.

## Trace property descriptor operations for the exam

- Identify how `property` connects getter, setter, and optional deleter behavior to attribute syntax.
- Trace the public property name separately from the backing attribute to spot recursion.
- Choose validation that handles both type and value constraints.
- Explain why a property setter can preserve an existing caller interface while adding an invariant.

## Check successful and failed mutations

- A property manages attribute reads and writes through methods.
- A backing field stores the value without recursively calling the public property.
- Constructor assignments can use the setter to enforce the same invariant as later updates.
- An underscore signals an implementation convention, not enforced privacy.
- Use properties for predictable attribute behavior and methods for visible operations.
