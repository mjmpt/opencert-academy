---
id: pcpp1-l-014
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.7
lang: en
title: Use descriptors for reusable attribute control
summary: Implement descriptor methods when several model classes need consistent managed attribute behavior.
origin: ai-draft
sources:
- url: https://docs.python.org/3/howto/descriptor.html
  title: Descriptor guide (Python documentation)
  checked: '2026-12-23'
  expect:
  - Descriptor protocol
  - __get__()
  - __set__()
- url: https://docs.python.org/3/tutorial/classes.html
  title: Classes (Python tutorial)
  checked: '2026-12-23'
  expect:
  - Attributes may be read-only or writable
  - writable attributes may also be deleted
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Two fields need the same validation without shared value state

A regional health equipment company has several configuration classes that store service endpoints and retry limits. Different teams implemented validation independently, and one model accepts an empty endpoint while another rejects it. A maintainer wants one reusable attribute rule that works for multiple fields and reports which field failed.

## Descriptors, per-instance storage, and set_name

### The descriptor protocol

A descriptor is an object that customizes attribute access. A descriptor class defines one or more methods such as `__get__`, `__set__`, or `__delete__`. An instance of that descriptor is placed on another class as a class attribute. When code accesses the managed name on an instance, Python invokes the descriptor behavior. This lets a descriptor centralize validation or storage policy for fields used across different model classes.

The descriptor's `__get__(self, instance, owner)` receives the descriptor instance as `self`, the object whose attribute is being read as `instance`, and the owning class as `owner`. When the managed attribute is accessed through an instance, `instance` is that object. Access through the class passes `None` for the instance in the usual protocol. A getter should handle that case deliberately, often by returning the descriptor itself for class-level inspection.

A descriptor with `__set__` controls assignment. It can validate and then store data on the managed instance. A descriptor with `__delete__` can define deletion behavior. If a method is omitted, that operation does not gain descriptor behavior from the descriptor. A descriptor that defines `__set__` is a data descriptor. Data descriptors take precedence over an instance dictionary entry with the same name during normal attribute access. This is why a managed public name can continue to route through the descriptor even if code has put a same-named entry in the instance dictionary.

### Give each descriptor its own storage name

Reusable validation must know which public field it manages. Python calls `__set_name__(owner, name)` during class creation for descriptor attributes defined in that class body. The descriptor can retain the public field name and derive a separate storage key, such as `_endpoint`. This avoids hardcoding one private key into a descriptor shared by multiple fields.

If the same descriptor object is assigned under multiple names or attached to a class after its creation, the automatic callback may not provide the intended behavior for every use. The safe design is one descriptor instance per declared field. If attaching descriptors dynamically, the code that performs the attachment must explicitly establish the name metadata or avoid a name-dependent descriptor.

The descriptor can store values in the managed instance's dictionary using `getattr` and `setattr`, or it can maintain a mapping keyed by instance. Instance dictionary storage is straightforward for ordinary Python objects. Objects with `__slots__` may not have a general dictionary, so a descriptor that assumes `instance.__dict__` must account for that. A mapping keyed by instances raises additional identity, lifetime, and weak-reference concerns. Pick a storage method that matches the host classes rather than assuming all objects have the same layout.

### Descriptor versus property

A property is itself a descriptor. It is often the clearest option when one class has a small number of attributes with distinct rules. A custom descriptor becomes useful when the same behavior is reused across many fields or classes, such as normalizing service URLs or limiting integer retry counts. Reuse should reduce duplicated logic without obscuring where values are stored.

Descriptors are part of Python's normal attribute lookup machinery, so debugging may require following calls that are not visible at the assignment site. Keep descriptor behavior narrow. Validation, normalization, or controlled storage is easier to reason about than a descriptor that performs network access or changes unrelated object state. Document any exception types and storage assumptions as part of the class interface.

| Approach | Reuse | Field-specific metadata | Typical use |
|---|---|---|---|
| Property methods | Usually local to one class | Written in each property | One or a few special attributes |
| Shared validator function | High for validation logic | Passed as normal arguments | Repeated checks with explicit call sites |
| Descriptor object | Reusable through class attributes | Captured by `__set_name__` | Repeated managed fields with attribute syntax |

## Observe reads through the instance and class

The configuration team requires non-empty endpoint strings. A descriptor stores each value using a distinct backing name derived from the declared field. Its getter also supports class-level inspection, and its setter rejects values before modifying the instance.

```python
class NonEmptyText:
    def __set_name__(self, owner: type, name: str) -> None:
        self.public_name = name
        self.storage_name = f"_{name}"

    def __get__(self, instance: object, owner: type | None = None):
        if instance is None:
            return self
        return getattr(instance, self.storage_name)

    def __set__(self, instance: object, value: str) -> None:
        if not isinstance(value, str):
            raise TypeError(f"{self.public_name} must be text")
        if not value.strip():
            raise ValueError(f"{self.public_name} cannot be empty")
        setattr(instance, self.storage_name, value.strip())

class AgentConfig:
    endpoint = NonEmptyText()
    region = NonEmptyText()

    def __init__(self, endpoint: str, region: str) -> None:
        self.endpoint = endpoint
        self.region = region

config = AgentConfig(" https://api.example.invalid ", " west ")
print(config.endpoint, config.region)
```

On Python 3, class creation calls `__set_name__` for `endpoint` and `region`, giving each descriptor separate storage names. The constructor writes through each public name. The descriptor strips surrounding whitespace only after confirming the value is a string with non-whitespace content. Reading the attributes returns the normalized strings. A failed assignment raises before the stored value changes.

In production code, add return annotations consistent with the accepted value types and tests that instantiate two independent objects. A shared descriptor instance should not keep the latest value in `self.value`, because that would make separate configuration objects overwrite one another. Per-object storage belongs on each managed instance or in a carefully designed external mapping. Test invalid assignments and confirm that a prior valid value remains intact after rejection.

A descriptor can implement deletion if the data model has a meaningful deletion policy. For a required endpoint, deletion should usually be rejected. One design defines `__delete__` and raises `AttributeError` with a clear message. Another can allow deletion and make later reads report an unset value. The choice affects the object's invariant, so specify what happens after `del config.endpoint` and test it. Do not define a deleter merely to mirror a property example.

Keep the descriptor focused on the field contract. It should not decide whether a host is reachable or whether credentials are authorized. Those checks involve external conditions and can change after validation. The caller that performs a connection can handle availability and authentication failures. A value descriptor should establish local properties of the assigned value, such as type, normalized form, and allowed range.

## Apply one reusable validator to different attributes

The [Python Descriptor HOWTO](https://docs.python.org/3/howto/descriptor.html#customized-names) shows using `__set_name__()` to learn the managed attribute name. Its validator examples store each instance's value separately. The adapted descriptor accepts nonnegative training counts.

```python
class Nonnegative:
    def __set_name__(self, owner, name):
        self.backing = "_" + name

    def __get__(self, instance, owner=None):
        if instance is None:
            return self
        try:
            return instance.__dict__[self.backing]
        except KeyError:
            raise AttributeError(self.backing) from None

    def __set__(self, instance, value):
        if value < 0:
            raise ValueError("negative count")
        instance.__dict__[self.backing] = value

class Counts:
    planned = Nonnegative()
    observed = Nonnegative()

first, second = Counts(), Counts()
first.planned, first.observed, second.planned = 4, 2, 8
assert first.planned == 4 and first.observed == 2 and second.planned == 8
assert isinstance(Counts.planned, Nonnegative)
assert not hasattr(second, "observed")
print(first.observed)
```

The descriptor keeps metadata about its backing attribute, and the instance dictionary holds the actual counts. Two instances do not share those stored values. Reading the attribute on the class returns the descriptor itself for inspection. Separate descriptor instances on planned and observed receive distinct names.

```oca-walkthrough
{
  "id": "pcpp1-l-014-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Follow a reusable descriptor across instance accesses",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Bind the field name"
    },
    {
      "id": "phase1",
      "label": "Validate and store the value"
    },
    {
      "id": "phase2",
      "label": "Read instance or class metadata"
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
      "label": "Bind the field name",
      "note": "Class creation calls __set_name__ with the managed attribute name.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Validate and store the value",
      "note": "The descriptor puts data in the owning instance's dictionary.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Read instance or class metadata",
      "note": "An object read returns its stored value. A class read returns the descriptor.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Verify storage names and descriptor precedence

- **Keeping managed values on the descriptor object.** Descriptor instances are shared by all instances of the owner class. Store per-object values separately.
- **Assuming the managed instance is always present.** Class-level access normally passes `None`; handle it before reading instance storage.
- **Hardcoding a backing name.** Use `__set_name__` when a reusable descriptor needs field-specific storage.
- **Reusing one name-sensitive descriptor instance for several fields.** Each field should have its own descriptor metadata.
- **Assuming every host has `__dict__`.** Account for classes using `__slots__` or use another explicit storage strategy.

## Trace descriptor calls for the exam

- Recognize `__get__`, `__set__`, and `__delete__` as descriptor hooks for attribute behavior.
- Trace the roles of the descriptor, managed instance, and owner class in `__get__`.
- Explain how `__set_name__` helps a descriptor manage distinct fields.
- Select a property for local behavior and a descriptor when the same attribute policy is reused.

## Confirm validation and state isolation

- A descriptor customizes attribute access when its instance is stored on a class.
- `__get__`, `__set__`, and `__delete__` define read, assignment, and deletion behavior.
- `__set_name__` provides the declared field name during class creation.
- Descriptor instances are shared, so managed values must be stored per object.
- A property is a practical descriptor choice for class-specific attribute behavior.
