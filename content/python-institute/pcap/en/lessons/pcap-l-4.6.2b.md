---
id: pcap-l-4.6.2b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.6.2]
lang: en
title: "Data classes, default factories and post-init checks"
summary: "Using the dataclasses decorator to generate initialization, default_factory for mutable fields, __post_init__ for checks, and frozen instances for read-only data."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/dataclasses.html
    title: "dataclasses: Data Classes"
    checked: 2026-12-23
    expect: ["This function is a decorator that is used to add generated special methods to classes", "When defined on the class, it will be called by the generated", "defined with frozen=True", "Default factory functions"]
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "The Python Tutorial: More Control Flow Tools"
    checked: 2026-12-23
    expect: ["The default value is evaluated only once", "Keyword-Only Arguments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Data-class records need independent defaults

A logistics team writes many small classes that only hold data: a shipment, a route stop and a customs item. Each class needs a constructor, a readable text form and equality by value. The developer writes all of this by hand for each class, and the copies disagree. One class forgets to compare a field, and two shipments with the same content are treated as different. A second class uses a list default and has the shared-list bug from the earlier example. The team lead asks for a standard way to write data classes that avoids these mistakes.

The `dataclasses` module generates the initialization and the comparison methods from field declarations. It also offers `default_factory` for mutable defaults, `__post_init__` for checks after initialization, and frozen instances for values that must not change. This lesson covers those features.

## Data-class generation, factories, and post-init checks

### The dataclass decorator

The `dataclasses` module provides a decorator. The documentation describes it as a decorator that is used to add generated special methods to classes. The decorator examines the class to find fields. A field is defined as a class variable with a type annotation. The generated methods include `__init__`, `__repr__` and comparison methods, depending on the options.

A plain declaration such as `name: str` and `qty: int = 1` becomes a constructor that accepts `name` and `qty`, with `qty` defaulting to `1`. The generated `__init__` assigns each field to the instance. The developer writes only the field list.

### Defaults and default factories

A field's default works like a default argument, and it has the same sharing risk. The dataclass documentation explains that Python stores default member variable values in class attributes. For a list default, every instance would share one list. The documentation's example shows the problem. The decorator raises a ValueError when it detects an unhashable default parameter, and it treats an unhashable value as mutable. This check is partial, but it catches common cases such as a list default.

The solution is `field(default_factory=...)`. The factory is a callable, such as `list`, that Python calls once for each new object. Each instance then gets its own list. The documentation has a section named Default factory functions for this purpose.

### The post-init hook

The generated `__init__` assigns the fields and then calls `__post_init__`, if the class defines it. The documentation states that when `__post_init__` is defined on the class, it is called by the generated `__init__`. This is the place to check values that depend on more than one field, such as a start date that must be before an end date.

### Frozen instances

A dataclass declared with `frozen=True` prevents changes to its fields after creation. The documentation says that calling `__setattr__` or `__delattr__` on such an instance raises an exception. When a dataclass has both `eq=True` and `frozen=True`, the decorator generates a `__hash__` method. Such instances can be used in sets and as dictionary keys, which suits route stops and codes.

### Keyword-only fields

The `kw_only` option, and the bare `*` marker in a function header, make parameters keyword-only. The tutorial describes the same idea for ordinary functions. Keyword-only fields make a long constructor easier to read at the call site.

## Run generated initialization and custom validation

The next example rebuilds the logistics classes with a dataclass. It uses a default factory for the list of scans, a post-init check for the dates, and a frozen class for the stop.

```python
from dataclasses import dataclass, field


@dataclass(frozen=True)
class Stop:
    code: str
    city: str


@dataclass
class Shipment:
    tracking: str
    weight: float
    scans: list = field(default_factory=list)
    start_day: int = 1
    end_day: int = 1

    def __post_init__(self):
        if self.end_day < self.start_day:
            raise ValueError("end_day must not be before start_day")


a = Shipment("TRK-1", 2.5)
b = Shipment("TRK-2", 1.0)
a.scans.append(Stop("DEP", "Leeds"))

print(a.scans)
print(b.scans)
print(Stop("DEP", "Leeds") == Stop("DEP", "Leeds"))

try:
    Shipment("TRK-3", 3.0, start_day=5, end_day=2)
except ValueError as error:
    print("rejected:", error)

stop = Stop("HUB", "York")
try:
    stop.city = "Hull"
except Exception as error:
    print(type(error).__name__)
```

The output is:

```text
[Stop(code='DEP', city='Leeds')]
[]
True
rejected: end_day must not be before start_day
FrozenInstanceError
```

Step by step:

1. `Stop` is frozen, so its fields cannot change after the object is created.
2. `Shipment.scans` uses `field(default_factory=list)`. Python calls `list()` for each new shipment, so `a.scans` and `b.scans` are separate lists.
3. Appending a stop to `a.scans` does not change `b.scans`, which is still empty.
4. The generated comparison compares the fields, so two `Stop` objects with the same values are equal.
5. The constructor call with `end_day=2` and `start_day=5` runs the generated `__init__`, which calls `__post_init__`. The check raises `ValueError`, and the message is printed.
6. Assigning to `stop.city` raises `FrozenInstanceError`. The class name of the exception is printed. This exception is a subclass of `AttributeError`, as the module documentation describes.

### Comparison table

| Feature | Plain class | Dataclass |
|---|---|---|
| Constructor | Written by hand | Generated from fields |
| Mutable default | Shared if written in the header | `field(default_factory=list)` gives one per object |
| Check after assignment | Written in `__init__` | Written in `__post_init__` |
| Read-only instance | Possible with extra code | `frozen=True` |

### When a plain class is the better choice

A dataclass is a good fit when the class mainly holds values and the comparison by value is the main behaviour. A plain class is the better fit when the object has behaviour that changes its state over time, such as a queue that adds and removes items, or a connection that opens and closes. The decorator generates methods from the fields, so a class that needs custom logic in every method gains little from it.

The two designs can be combined. A dataclass can hold the data, and a separate class can hold the rules that act on it. This keeps the generated methods simple and keeps the behaviour in one readable place. In a review, ask whether the generated `__init__` and `__eq__` match the intended meaning of the class. If they do not, a plain class with explicit methods is clearer.

The checks in `__post_init__` should stay small. They protect the object's invariants, such as an end date that is not before a start date. Long business rules belong in a function or a service, where they can be tested without creating every object.

## Verify separate default lists and post-init validation

The [dataclasses reference](https://docs.python.org/3/library/dataclasses.html#default-factory-functions) demonstrates `field(default_factory=list)` for a new list per instance. The same reference describes [post-init processing](https://docs.python.org/3/library/dataclasses.html#post-init-processing). The adaptation uses a sample work-order record.

```python
from dataclasses import dataclass, field

@dataclass
class WorkOrder:
    number: int
    notes: list[str] = field(default_factory=list)

    def __post_init__(self):
        if self.number < 1:
            raise ValueError("positive number required")

first = WorkOrder(1)
second = WorkOrder(2)
first.notes.append("checked")
assert second.notes == []
try:
    WorkOrder(0)
except ValueError:
    print(first.notes, second.notes)
else:
    raise AssertionError("invalid number was accepted")
```

The generated initializer invokes the factory when no notes value is supplied. Each instance therefore receives its own empty list. The generated initializer calls `__post_init__()` after it assigns the fields, so the validation can read `number`. The annotations describe intended types, but this code has not added explicit runtime checks for every possible input type. For example, a string passed for number would fail in the comparison itself. Test the validation boundary you promise to callers, along with two independent defaults. If the class supplies its own initializer, verify whether it also invokes the post-init method because a generated call is no longer available.

```oca-walkthrough
{
  "id": "pcap-l-4-6-2b-flow",
  "platform": "Python object model",
  "mode": "flow",
  "title": "Follow generated data-class initialization",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Run the field factory"
    },
    {
      "id": "step1",
      "label": "Assign the record fields"
    },
    {
      "id": "step2",
      "label": "Call post-init validation"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Run the field factory",
      "note": "An omitted notes argument invokes list to create a fresh object.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Assign the record fields",
      "note": "The generated initializer stores the supplied number and notes list.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Call post-init validation",
      "note": "Post-init accepts positive numbers and raises for zero in this fixture.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Test mutable defaults and invalid constructor values

- **Writing a list default without `default_factory`.** The dataclass rejects a mutable default such as `scans: list = []` with an error. Use `field(default_factory=list)`.
- **Putting a check in `__init__` of a dataclass.** The generated `__init__` replaces it. Use `__post_init__` for checks that run after the fields are set.
- **Expecting a frozen instance to allow assignment in `__post_init__`.** A frozen instance cannot change its fields after creation, so set derived values with care.
- **Forgetting that the decorator adds methods.** Do not write a `__eq__` or `__repr__` by hand unless the generated version is not suitable.
- **Assuming a frozen class is always unhashable.** With `eq=True` and `frozen=True`, the decorator generates a hash. Setting `eq=False` leaves `__hash__` alone, so the result depends on the options chosen.

## Trace data-class generation, factories, and post-init checks for the exam

- Predict the constructor signature that a dataclass generates from its fields and defaults.
- Explain why a mutable default needs `default_factory` in a dataclass.
- Identify the purpose of `__post_init__` and when it runs.
- Predict the result of assigning to a field of a frozen dataclass.

## Review the data-class generation, factories, and post-init checks contract

- The dataclass decorator generates the constructor and comparison methods from annotated fields.
- `field(default_factory=...)` gives each object its own mutable default.
- `__post_init__` runs after the generated `__init__` assigns the fields.
- `frozen=True` prevents changes to fields after creation.
- Use dataclasses for data-only classes, and plain classes when behaviour is the main purpose.
