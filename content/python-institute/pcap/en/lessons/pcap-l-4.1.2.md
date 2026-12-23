---
id: pcap-l-4.1.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.1.2]
lang: en
title: "Class components and object relationships"
summary: "Class definitions, class objects, instance objects, attributes and methods, and how objects refer to other objects."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Class Definition Syntax", "Class objects support two kinds of operations", "The only operations understood by instance objects are attribute references"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["A class has a namespace implemented by a dictionary object", "Every object has an identity, a type and a value"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A class review confuses references with copies

A hospital scheduling system stores patients, appointments and rooms. The first version keeps each appointment as a dictionary with copies of the patient name and phone number. When a patient changes phone number, the front desk updates the patient record, but old appointments still show the old number. A nurse calls the wrong person before a procedure.

The fix is a model where an appointment refers to one patient object, instead of holding a copy of that patient's data. To review the fix, the developer must know which parts of a class are definitions, which parts belong to the class itself, and which parts belong to each object. This lesson covers those parts and the relationships between objects.

## Attributes, methods, and object relationships

### The class definition

A class definition uses the `class` keyword, a name, and an indented block. The Python tutorial shows the simplest form as `class ClassName:` followed by statements. Like a function definition, a class definition is executed before it has any effect. When Python runs the `class` statement, it creates a class object and binds it to the name in the header.

The body of a class usually contains three kinds of statements:

- Assignments, which create class attributes shared by all instances.
- `def` statements, which create methods.
- Other statements, which run once when the class is defined.

The `__init__` method is special. Python calls it after an object has been created, so it is the usual place to set the starting state of each instance.

### Class objects and instance objects

The tutorial describes two kinds of objects. A class object supports two operations: attribute references, and instantiation. Instantiation means calling the class to create a new object, as in `Customer("Ada")`.

An instance object understands attribute references. Data attributes hold values for one object, such as `self.name`. Methods are functions that belong to the class and receive the object as their first argument. The tutorial states that "the only operations understood by instance objects are attribute references", which is why every behaviour of an object is reached through a name.

The Language Reference adds that a class has a namespace implemented by a dictionary object. Attribute references on a class are translated into lookups in that dictionary. Every object, including classes and instances, has an identity, a type and a value.

### Attributes and methods

An attribute is any name reached with the dot syntax, such as `order.total` or `order.add_item`. The name can refer to data or to a method. A method is a function stored in the class namespace. When you write `order.add_item(...)`, Python finds the function in the class and passes `order` as the first argument.

Attributes created in `__init__` belong to one object. Attributes assigned directly in the class body belong to the class and are shared. Lesson pcap-l-4.2.1 covers this difference in detail.

### Object relationships

Objects relate to each other in two main ways.

- **Is-a (inheritance).** A `CreditNote` is an `Invoice`. The subclass gets the base class behaviour and can override it.
- **Has-a (reference).** An `Appointment` has a `Patient`. The appointment stores a reference to the patient object in an attribute.

Python does not enforce ownership between objects. An object can hold a reference to another object that some other part of the program created. Nothing in the language stops two objects from sharing one referenced object, which is why the design of the relationship matters. A code reviewer should ask which object is responsible for changing the shared data, and whether the other objects only read it.

A reference does not copy the referenced object. Two appointments that refer to the same patient object see the same phone number. Changing the patient once updates every appointment, which solves the nurse's problem.

## Follow a record through its owning object

The following example models the appointment system. The appointment refers to a patient object, so the phone number is stored once.

```python
class Patient:
    def __init__(self, name, phone):
        self.name = name
        self.phone = phone


class Appointment:
    def __init__(self, room, patient):
        self.room = room
        self.patient = patient

    def contact_line(self):
        return f"{self.patient.name}: {self.patient.phone}"


ada = Patient("Ada Lovelace", "555-0100")
first = Appointment("Room 3", ada)
second = Appointment("Room 5", ada)

ada.phone = "555-0199"

print(first.contact_line())
print(second.contact_line())
print(first.patient is second.patient)
print(type(first).__name__)
```

The output is:

```text
Ada Lovelace: 555-0199
Ada Lovelace: 555-0199
True
Appointment
```

Step by step:

1. `class Patient:` and `class Appointment:` create two class objects. Neither runs its methods yet.
2. `Patient("Ada Lovelace", "555-0100")` creates an instance. Its `name` and `phone` attributes belong to that one object.
3. `Appointment` stores the patient object in `self.patient`. The attribute holds a reference, not a copy.
4. Both appointments refer to the same `ada` object. The `is` test on their `patient` attributes returns `True`.
5. Changing `ada.phone` once changes the output for both appointments.
6. `type(first).__name__` returns the name of the class that created the object.

### Comparison table

| Question | Class object | Instance object |
|---|---|---|
| Created by | The `class` statement | Calling the class |
| Holds | Shared attributes and methods | Data for one object |
| Example | `Patient.__name__` | `ada.phone` |
| Relationship it models | Type of the data | One record of that type |

| Relationship | How it is written | What changes when one object changes |
|---|---|---|
| Is-a | `class CreditNote(Invoice):` | Shared base code changes for every subclass object |
| Has-a | `self.patient = patient` | Every object that refers to it sees the change |

## Inspect a ticket that owns a mutable event list

The [Python class tutorial](https://docs.python.org/3/tutorial/classes.html#class-and-instance-variables) distinguishes class attributes from data initialized on individual instances. Its [objects discussion](https://docs.python.org/3/tutorial/classes.html#a-word-about-names-and-objects) explains that aliases to mutable objects observe the same changes. Use those rules to trace the record below.

```python
class Ticket:
    def __init__(self, number, events):
        self.number = number
        self.events = list(events)

    def label(self):
        return f"T{self.number}:{len(self.events)}"

events = ["open"]
first = Ticket(12, events)
alias = first
second = Ticket(13, events)
first.events.append("review")
assert alias.label() == "T12:2"
assert second.label() == "T13:1"
assert events == ["open"]
print(first.label(), second.label())
```

This design copies the incoming list onto each ticket, which separates the top-level lists. Assigning `alias = first` still binds another name to the same ticket. The output is `T12:2 T13:1`. Copying the list would not copy mutable member objects nested inside it. If events become dictionaries, test what happens when the contents of one event are edited. The ownership contract should state whether ticket events share nested objects or need their own independent data. The class defines the public method once, while each ticket receives a different initialized state.

## Keep ownership and aliasing visible

- **Copying data instead of referencing it.** Storing `self.phone = patient.phone` in the appointment creates a copy that does not update. Store the object when the data must stay current.
- **Confusing the class with an instance.** `Patient` is the class object. `ada` is an instance. Calling a method on the class without passing an instance raises an error.
- **Forgetting the `self` parameter in a method.** Each method receives the instance as its first argument. Omitting it breaks the call.
- **Mixing up `is` and `==`.** `first.patient is second.patient` checks that both refer to the same object. Two different patients with equal field values are still different objects.
- **Assuming a class body runs when an object is created.** The class body runs once, when the class is defined. Code that belongs to each object goes in `__init__`.

## Trace attributes, methods, and object relationships for the exam

- Identify class definitions, class attributes, instance attributes and methods in a short code sample.
- Tell apart a class object from an instance object, and say which one an expression refers to.
- Decide whether a relationship is inheritance (is-a) or reference (has-a), and explain the effect of each.
- Predict what changes when a shared object is updated through one reference.

## Review the attributes, methods, and object relationships contract

- A class statement creates a class object once, when the definition runs.
- Instances hold their own data, and methods are reached through the instance.
- Objects can refer to other objects, which avoids copies of the same data.
- Inheritance describes an is-a relationship. A reference describes a has-a relationship.
- The `is` operator checks object identity, not equal values.
