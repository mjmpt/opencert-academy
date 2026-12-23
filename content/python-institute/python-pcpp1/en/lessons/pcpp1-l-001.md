---
id: pcpp1-l-001
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.1
lang: en
title: Model independent records with classes and instances
summary: Define a class as a reusable type, then give each instance its own operational state.
origin: ai-draft
sources:
- url: https://docs.python.org/3/tutorial/classes.html
  title: Python Tutorial, Classes
  checked: '2026-12-23'
  expect:
  - Classes provide a means of bundling data and functionality together
  - Each class instance can have attributes attached to it for maintaining its state
- url: https://docs.python.org/3/reference/datamodel.html
  title: Python Data Model, Objects, Values and Types
  checked: '2026-12-23'
  expect:
  - Every object has an identity, a type and a value
  - Objects whose value can change are said to be mutable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A service record needs independent state

A regional support team tracks loaner laptops during a hardware refresh. A shared spreadsheet has duplicated serial numbers and inconsistent status values. The team needs each laptop record to carry its own serial, assigned user, and status while following one common structure. You will model that record and check that updating one device does not silently alter another.

## Class definitions, instances, and field bindings

### A class defines a type

A class is a definition from which Python can create instances. It groups data expectations and related operations under a name. The class itself is an object too, but day-to-day code usually uses it as a callable: `Laptop(...)` creates an instance. An instance is a particular object of that class, with its own identity and current value. Two instances can have the same attribute values and still be distinct objects.

The distinction matters in administration code. A class can describe what a laptop record means. Each instance represents one physical asset. A function can process any instance that follows the expected interface, instead of duplicating logic for every row in an inventory export. The class does not automatically validate every business rule. Your initialization and methods must enforce the rules you require.

### Attributes are names attached to objects

An attribute is a name accessed after a dot, such as `device.serial`. Instance attributes represent state belonging to one record. A common pattern assigns them in `__init__`, which Python invokes when a new instance is constructed. The first parameter conventionally named `self` refers to that new instance. `self` is an ordinary parameter name, although following the convention makes code easier to read.

Assignments such as `self.serial = serial` bind an attribute on that instance. A second construction call receives a different object, so it gets a separate `self`. A method can read or update instance state through `self`. The class supplies the method implementation; the instance supplies the state on which it acts.

Python does not make ordinary attributes private by default. A caller can read or assign `device.status`. A leading underscore communicates that an attribute is intended for internal use, but it does not prevent access. Choose a narrow public interface when validation matters, and explain what callers may change.

### Class attributes and shared objects

A name assigned in the class body is a class attribute. It is useful for data intended to be shared, such as a fixed set of accepted status labels. An instance lookup can find a class attribute when there is no same-named instance attribute. Assigning `device.status = ...` creates or changes an instance attribute and shadows the class value for that instance. It does not update the class attribute.

Mutable class attributes deserve special care. If a class body defines `history = []`, every instance that looks up `history` sees the same list until an instance shadows it. Appending through one instance changes the shared list. That is usually wrong for per-device history. Create a fresh list in `__init__` instead. Immutable shared values, such as a tuple of allowed labels, are less prone to accidental cross-record mutation.

### Identity, type, and value

Python objects have identity, type, and value. Identity answers whether two references point to the same object. `is` compares identity; `==` asks whether values compare equal according to their type's equality behavior. Do not use `is` to compare strings, serial numbers, or ordinary record values. Use equality for that task. `type(obj)` reports the object's type, and `isinstance(obj, Laptop)` checks whether an object belongs to that type or a subclass.

Assignment binds another name to an object. It does not copy the object. Thus `second = first` makes two names refer to one instance. If code changes `second.status`, `first.status` reflects the same change. A new constructor call creates a separate instance. This distinction is essential when a program caches objects, passes them to functions, or builds a list of records.

| Definition | Typical purpose | State behavior |
|---|---|---|
| Class attribute | Shared policy or constant | Found through the class unless shadowed on an instance |
| Instance attribute | One record's current data | Belongs to that particular instance |
| Local variable in a method | Temporary calculation | Exists for that call and is not an attribute unless assigned through `self` |

## Create and update independent records

The inventory team first agrees on which values describe a laptop and which values are temporary. A serial number and status are instance data. The accepted statuses are shared policy. The constructor rejects an empty serial and an unsupported initial status, so bad imports fail where records are created.

```python
class Laptop:
    ALLOWED_STATUSES = ("stock", "assigned", "repair")

    def __init__(self, serial, status="stock"):
        if not serial.strip():
            raise ValueError("serial must not be empty")
        if status not in self.ALLOWED_STATUSES:
            raise ValueError(f"unsupported status: {status}")
        self.serial = serial.strip()
        self.status = status

    def assign(self, username):
        if not username.strip():
            raise ValueError("username must not be empty")
        self.assigned_to = username.strip()
        self.status = "assigned"


west = Laptop("LT-204", "stock")
east = Laptop("LT-205", "repair")
west.assign("mira")
print(west.status, west.assigned_to)
print(east.status)
print(isinstance(west, Laptop))
```

Expected output:

```text
assigned mira
repair
True
```

The call `Laptop("LT-204", "stock")` invokes the class and initializes a new instance. The `assign` call passes `west` as the method's `self`, so the updates affect only that object. `east` remains in repair. The example creates `assigned_to` only when assignment occurs. If downstream code expects that attribute on every device, initialize it to `None` in `__init__` instead. A stable attribute shape makes records easier to inspect and serialize.

Before importing a CSV, test duplicate serial behavior separately. A class instance does not enforce uniqueness across all instances. That is a collection or database responsibility. The class can validate one record's shape; an inventory repository can reject a serial already present. Keeping those responsibilities distinct avoids hidden global state in the model.

## Use shared class metadata with independent record values

The Python [class and instance variables tutorial](https://docs.python.org/3/tutorial/classes.html#class-and-instance-variables) defines a class-wide category and distinct names for two Dog instances. The report fixture applies the same form to inventory items.

```python
class Inventory:
    category = "equipment"

    def __init__(self, number, units):
        self.number = number
        self.units = units

north = Inventory("R14", 4)
south = Inventory("R16", 9)
north.units += 1
assert north.category == south.category == Inventory.category
assert north.units == 5 and south.units == 9
assert "category" not in vars(north)
print(north.units, south.units)
```

The class attribute supplies shared category metadata, while each constructor sets the number and unit count for one record. The assertion on `vars()` shows that the first object obtains category through class lookup rather than an instance field. The unit counts remain independent. A test with one instance would not reveal an accidental shared counter or collection. Add at least one other instance and update the first before verifying which state has changed.

## Verify object ownership before sharing state

- **Putting per-device data in the class body.** Every instance may see the same object. Initialize independent mutable values on `self`.
- **Treating a class as a record instance.** `Laptop.status` may refer to a class attribute, while `west.status` can be a different instance attribute.
- **Assuming the constructor validates all later assignments.** Direct public assignment can bypass checks. Use methods or properties when changes need validation.
- **Using `is` for value comparison.** Use `==` for serials and statuses. Reserve identity checks for singleton-style objects or alias detection.
- **Assuming assignment copies an instance.** Another variable name can point to the same mutable object. Construct or explicitly copy when separate state is required.

## Trace class and instance attributes for the exam

- Distinguish a class definition from an instance created by calling that class.
- Identify which values belong to one instance and which are looked up on the class.
- Trace how `self` lets a method read and update the calling instance.
- Explain why mutable class attributes can cause state to leak between records.
- Select equality or identity checks based on whether the question concerns value or object sameness.

## Check one class against several records

- A class defines a reusable type and its behavior.
- Each constructor call creates an instance with its own identity.
- Instance attributes hold record-specific state; class attributes are shared through lookup.
- A mutable class attribute can expose one shared object to many instances.
- Assignment creates another reference, not a copy.
- `==` compares values, while `is` compares object identity.
