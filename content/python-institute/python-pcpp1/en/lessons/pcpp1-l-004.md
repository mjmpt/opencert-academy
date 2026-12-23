---
id: pcpp1-l-004
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.2
lang: en
title: Expose controlled access through container and attribute protocols
summary: Implement subscription and dynamic attribute lookup without hiding errors or weakening validation.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/datamodel.html#object.__getitem__
  title: 'Python Data Model: Special Method Names'
  checked: '2026-12-23'
  expect:
  - Called to implement subscription
  - inappropriate type
- url: https://docs.python.org/3/reference/datamodel.html#object.__getattr__
  title: 'Python Data Model: Customizing Attribute Access'
  checked: '2026-12-23'
  expect:
  - Called when the default attribute access fails
- url: https://pythoninstitute.org/pcpp1-32-101-exam-syllabus
  title: PCPP1-32-101 Exam Syllabus
  checked: '2026-12-23'
  expect:
  - attribute access
  - container access
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A data model needs indexed records and optional metadata

A regional operations group receives device readings from several sites. The ingestion service keeps an ordered sequence of records and a separate mapping of readings by device name. A downstream analyst wants familiar subscription syntax, while a support tool needs a computed attribute for the latest reading. The existing wrapper returns `None` for every missing item, making a bad device name look like a valid empty result. The team needs a predictable interface that preserves Python’s normal error signals.

## Item protocols and attribute fallback behavior

### Subscription is a protocol with a contract

The expression `container[key]` invokes `__getitem__(key)` on the container instance. A sequence usually accepts integer indexes and slices. A mapping accepts keys from its domain. The special method must distinguish these cases according to the abstraction being implemented, rather than accepting arbitrary values and hoping internal storage handles them.

For an invalid key type, raise `TypeError`. For a valid key type with no corresponding value, raise an appropriate lookup exception. Sequences conventionally use `IndexError` when an index is outside the available range; mappings use `KeyError` when a key is absent. Those exceptions are not cosmetic. Iteration over the older sequence protocol uses an `IndexError` to detect the end, and application callers often rely on `KeyError` to identify a missing mapping entry.

A slice such as `records[1:4]` is passed to `__getitem__` as a `slice` object. The `start`, `stop`, and `step` fields may be `None`. A sequence implementation should either support slices with the expected meaning or reject them clearly. If a custom object offers both integer and string indexing, document which key types it accepts and avoid silent coercion such as turning `1.7` into index `1`.

The companion methods `__setitem__` and `__delitem__` correspond to assignment and deletion syntax. Define them only when mutation or deletion is part of the public interface. If the object is read-only, exposing a partial write protocol can mislead callers. `__contains__` can define `in`; without it, Python tries iteration and then the older indexed sequence protocol. A mapping's membership rule normally checks keys, not values.

### Attribute lookup and fallback

Normal attribute lookup first follows Python's standard lookup rules. `__getattr__(self, name)` is a fallback called only when ordinary lookup does not find the requested attribute. This makes it suitable for computed aliases or lazy access to a well-defined set of optional fields. It is not called for every access. `__getattribute__`, by contrast, intercepts every instance attribute access and is easy to implement incorrectly because its implementation must avoid recursively requesting attributes through itself.

A dynamic lookup method should raise `AttributeError` for names it does not support. Many Python tools use that exception to detect missing attributes, including `hasattr()` and interactive inspection. Returning `None` for every unknown name makes `hasattr()` report a false positive and conceals spelling mistakes. A fallback should also avoid mapping arbitrary attribute names directly to untrusted input or unrestricted environment variables.

For one-off computed values, a `property` is often simpler than `__getattr__`. Use a property when the name is part of the documented class interface and its value is derived from existing state. Use `__getattr__` when a controlled family of names is resolved dynamically, for example a proxy that exposes a fixed set of remote fields. Dynamic access can make IDE completion, static analysis, and code review harder, so keep its namespace narrow.

### Choosing the right protocol

| Need | Suitable protocol | Error or behavior to preserve |
|---|---|---|
| Ordered position lookup | `__getitem__` with integer or slice | `IndexError` for an invalid position |
| Name-based lookup | `__getitem__` with validated keys | `KeyError` when a valid key is absent |
| Read-only derived named value | `@property` | `AttributeError` for unknown attributes remains normal |
| Dynamic optional field family | `__getattr__` | Raise `AttributeError` for unsupported names |
| Membership check | `__contains__` or iteration | Define whether membership checks keys or values |

## Trace a successful lookup and a missing field

A support dashboard needs a small read-only view over records. The sequence accepts positions and slices. A separate readings view uses string keys. The dynamic device object exposes only `latest` and `count`, while retaining ordinary attributes such as `name`.

```python
class RecordSequence:
    def __init__(self, records):
        self._records = tuple(records)

    def __getitem__(self, key):
        if isinstance(key, slice):
            return self._records[key]
        if not isinstance(key, int):
            raise TypeError("record indexes must be integers or slices")
        return self._records[key]

    def __len__(self):
        return len(self._records)


class ReadingMap:
    def __init__(self, readings):
        self._readings = dict(readings)

    def __getitem__(self, key):
        if not isinstance(key, str):
            raise TypeError("device keys must be strings")
        return self._readings[key]

    def __contains__(self, key):
        return key in self._readings


class DeviceView:
    def __init__(self, name, readings):
        self.name = name
        self._readings = tuple(readings)

    @property
    def latest(self):
        if not self._readings:
            raise LookupError("device has no readings")
        return self._readings[-1]

    def __getattr__(self, name):
        if name == "count":
            return len(self._readings)
        raise AttributeError(f"{type(self).__name__!s} has no attribute {name!r}")

rows = RecordSequence(["west-1", "west-2", "west-3"])
print(rows[1], rows[1:])

values = ReadingMap({"west-1": 18.4})
print("west-1" in values, values["west-1"])

view = DeviceView("west-1", [18.1, 18.4])
print(view.latest, view.count)
```

The sequence stores an immutable tuple, so callers cannot bypass its intended read-only behavior by changing the original list. Python performs bounds checking for integer tuple indexes, which naturally raises `IndexError`. Slicing returns a tuple slice and keeps the same ordered type. If the interface instead promised a custom sequence result, the implementation would need to construct that result explicitly.

The map validates that keys are strings before delegating lookup to its internal dictionary. A missing string key naturally raises `KeyError`, preserving the difference between an unsupported key type and a valid but absent device identifier. Its `in` operation checks dictionary keys. It does not confuse a stored reading value with a known device.

`DeviceView.latest` is a named property because it is a stable documented part of the interface. Empty input raises `LookupError`, which indicates that the operation cannot provide a reading. The dynamic `count` attribute is computed for demonstration, but a regular property would be preferable if it were the only dynamic field in a production class. The fallback explicitly raises `AttributeError` for every other missing name, so `hasattr(view, "unknown")` returns false rather than silently succeeding.

### Verify edge cases before rollout

Exercise valid positions, negative indexes, slices with omitted bounds, empty collections, absent names, and wrong key types. Decide whether negative sequence indexes should follow tuple behavior or be rejected by the product contract. A wrapper that promises sequence semantics should usually preserve established Python conventions. Check that callers observe the intended exception class. Catch exceptions only at the layer that can decide what recovery means; broadly converting all lookup failures to `None` destroys useful distinctions.

Dynamic access deserves tests for ordinary fields too. Confirm that `view.name` continues to use normal lookup and that `view.count` does not collide with a real class attribute. If the class later adds a method named `count`, normal lookup will find the method before `__getattr__` runs. That can change the meaning of the dynamic field. For a growing interface, an explicit mapping such as `view.fields["count"]` may be clearer and safer than attributes.

Avoid implementing `__getattribute__` merely to make a computed property. If interception is required for a proxy, delegate to `object.__getattribute__(self, name)` for ordinary local fields and add a narrow fallback. Otherwise, recursive access such as `self._data` inside `__getattribute__` can invoke itself repeatedly. This is a more advanced hook with a larger correctness cost than `__getattr__`.

## Return an attribute fallback only for its documented name

The [Python data model on attribute access](https://docs.python.org/3/reference/datamodel.html#object.__getattr__) defines the fallback after ordinary lookup fails. Its [container protocol](https://docs.python.org/3/reference/datamodel.html#object.__getitem__) documents indexed access. The adapted object uses separate paths for these two operations.

```python
class QueueReport:
    def __init__(self):
        self.rows = ("R14", "R16")

    def __getitem__(self, index):
        return self.rows[index]

    def __getattr__(self, name):
        if name == "pending":
            return len(self.rows)
        raise AttributeError(name)

report = QueueReport()
assert report[1] == "R16"
assert report.pending == 2
assert not hasattr(report, "pendng")
print(report.pending)
```

A direct row lookup uses the tuple through the item protocol. The already-present rows attribute never falls back to the hook. Pending is absent from ordinary lookup so the hook computes it. A misspelled field raises `AttributeError`, which lets `hasattr()` report false rather than treating the misspelling as real data.

```oca-walkthrough
{
  "id": "pcpp1-l-004-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Trace lookup for present, calculated, and unknown fields",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Read a stored attribute"
    },
    {
      "id": "phase1",
      "label": "Compute the virtual count"
    },
    {
      "id": "phase2",
      "label": "Report an unknown attribute"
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
      "label": "Read a stored attribute",
      "note": "Ordinary lookup finds rows and returns it without running the hook.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Compute the virtual count",
      "note": "The missing pending attribute reaches __getattr__, which returns the count.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Report an unknown attribute",
      "note": "An unsupported name raises AttributeError so introspection does not report it present.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Raise the exception expected by the protocol

- **Returning `None` for absent entries.** Preserve `KeyError`, `IndexError`, or `AttributeError` so callers can distinguish missing data from a real null value.
- **Treating a sequence and mapping as identical.** Validate accepted key types and use the exception that matches the container contract.
- **Forgetting slices.** A sequence subscription may receive a `slice` object, not just an integer.
- **Defining `__contains__` against values in a mapping.** Mapping membership is expected to test keys unless the interface explicitly says otherwise.
- **Using `__getattribute__` for a simple derived field.** Prefer a property, and reserve interception for carefully tested proxy behavior.
- **Allowing open-ended dynamic names.** Restrict the fallback namespace and raise `AttributeError` for everything else.

## Distinguish indexing from attribute access for the exam

- Identify the method invoked by subscription and the type of object passed for a slice.
- Select `TypeError`, `IndexError`, and `KeyError` based on whether the type or value is invalid.
- Distinguish normal attribute lookup, the `__getattr__` fallback, and `__getattribute__` interception.
- Explain how `in` uses `__contains__`, iteration, or the sequence protocol.
- Choose a property for a stable computed attribute and a narrow fallback for dynamic names.

## Verify every supported lookup path

- `__getitem__` gives meaning to subscription and can receive keys, integer indexes, or slices.
- Containers should preserve meaningful Python exceptions for invalid types and missing values.
- `__contains__` can specialize membership, with mappings normally checking keys.
- `__getattr__` runs only after normal instance lookup fails and should raise `AttributeError` when unsupported.
- Properties make stable computed attributes explicit; unrestricted dynamic access obscures interfaces.
- Keep special-method protocols narrow, documented, and covered at their edge cases.
