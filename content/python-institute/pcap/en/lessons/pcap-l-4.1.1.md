---
id: pcap-l-4.1.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.1.1]
lang: en
title: "Principles of object-oriented programming in Python"
summary: "Classes, objects, state, behaviour, inheritance, overriding and the underscore convention for internal data, as Python's own documentation describes them."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["standard features of Object Oriented Programming", "prefixed with an underscore", "minimum of new syntax and semantics", "Objects can contain arbitrary amounts and kinds of data"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["Objects are Python", "Every object has an identity, a type and a value"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["duck-typing", "class variable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A mixed service queue needs one event interface

Priya maintains an internal billing tool. It is a set of loose functions, and every function takes a dictionary with a fixed list of keys. Two months ago a new contract type arrived. A developer copied three functions and changed a few lines. A bug fix made in one copy never reached the others, and a customer received the wrong total for a month.

In the change review, the team asks one question. Can invoices and credit notes be modelled once, so that each type changes only the parts that differ? Object-oriented programming gives one answer. This lesson explains the core ideas that Python uses for that job, and what the PCAP objective expects you to recognise in code.

## Class responsibilities and object interfaces

### Classes and objects

A class is a blueprint for objects. An object is one value made from that blueprint, and it has its own data. Python's tutorial describes its class mechanism as adding classes "with a minimum of new syntax and semantics". Defining a class creates a new type of object. Calling the class creates an instance of that type.

The Python Language Reference puts it at the base level: "Objects are Python's abstraction for data." Every object has an identity, a type and a value. For this objective, the important part is the type. The type decides which methods an object has and how it behaves.

### State and behaviour together

Each object can hold state and behaviour. State is the data stored on the object, called attributes. Behaviour is the set of methods that work on that data. In the billing example, `number` and `net` are state, and `total()` is behaviour. Two invoice objects can hold different numbers and amounts and still share the same code.

Keeping state and behaviour together is the main reason to use a class. When a function needs the same three values every time, those values often belong on an object instead of being passed around by hand.

### What Python's OOP features are

The Python tutorial lists the standard features of object-oriented programming in Python. The class inheritance mechanism allows multiple base classes. A derived class can override any methods of its base class or classes. A method can call the method of a base class with the same name. Objects can contain arbitrary amounts and kinds of data.

For the exam, learn these four ideas as one set:

- **Encapsulation by convention.** Data and methods are grouped in one class. The tutorial says that "private" instance variables that cannot be accessed from outside an object do not exist in Python. Instead, a name prefixed with an underscore signals that the name is for internal use. Python does not enforce this.
- **Inheritance.** A class can be built on a base class and reuse its code and data.
- **Overriding.** A derived class can replace a method from its base class with its own version.
- **Polymorphism through method names.** Code can call `total()` on any object that provides that method, without checking which class the object came from. The glossary describes duck-typing as a style that uses an object's methods or attributes instead of checking its type. Python code often works this way.

### Why a class can be a better design than copied functions

A class gives the billing team one place for the shared rules. A fix in the base class reaches every object that inherits it. A derived class changes only the rule that differs, such as the sign of a credit note. The team stops copying whole functions, and the bug in the copy cannot happen again.

Classes also make the code easier to read in a review. A reviewer can see the state of an object in `__init__` and the allowed actions as methods. This structure matches how the business talks about invoices and credit notes.

### Limits of object-oriented design

Object-oriented programming does not make code correct by itself. A badly designed hierarchy can be harder to change than plain functions. A class with no state and one method is usually just a function in a different form. Python also lets any code read an attribute that starts with an underscore, so the convention depends on the team agreeing to follow it.

## Apply the object model to a dispatch report

The following example keeps the shared tax rule in one base class and changes one method in a derived class.

```python
class Invoice:
    tax_rate = 0.20

    def __init__(self, number, net):
        self.number = number
        self.net = net
        self._note = ""

    def total(self):
        return round(self.net * (1 + Invoice.tax_rate), 2)


class CreditNote(Invoice):
    def total(self):
        return -super().total()


inv = Invoice("INV-1001", 100)
cn = CreditNote("CN-0007", 40)

print(inv.total())
print(cn.total())
print(isinstance(cn, Invoice))
```

The output is:

```text
120.0
-48.0
True
```

Step by step:

1. `class Invoice:` defines the blueprint. `tax_rate` is a class attribute, so every invoice reads the same value.
2. `__init__` runs when an object is created. It stores `number`, `net` and a note on the new object. Each object gets its own copies of these values.
3. `total()` is an instance method. It reads its own `net` and the shared `tax_rate`, then rounds the result to two decimal places.
4. `class CreditNote(Invoice):` inherits from `Invoice`. The derived class overrides `total()` and calls the base version with `super()`. It then changes the sign.
5. `inv.total()` returns `120.0`, and `cn.total()` returns `-48.0`.
6. `isinstance(cn, Invoice)` returns `True`, because a credit note is also an invoice in the class hierarchy.

If the team changes the tax rate in one place, both objects use the new value. If the team changes `inv.net`, only `inv` changes, because `net` is state on that object.

### Comparison table

| Idea | Python form | What it solves in the billing tool |
|---|---|---|
| Blueprint | `class Invoice:` | One definition for all invoices |
| Object state | `self.net` | Each invoice keeps its own amount |
| Shared data | `Invoice.tax_rate` | One tax rule for every object |
| Inheritance | `class CreditNote(Invoice):` | Reuse the common code |
| Overriding | `def total(self):` in the derived class | Change only the rule that differs |
| Internal data by convention | `self._note` | Signals internal use, does not lock the value |

## Compare two message types at the call site

The [class tutorial's inheritance example](https://docs.python.org/3/tutorial/classes.html#inheritance) describes overriding a base method, and its [discussion of names and objects](https://docs.python.org/3/tutorial/classes.html#a-word-about-names-and-objects) explains aliasing. Adapt those principles to two service event types. Labels and message text are course data.

```python
class Event:
    def summary(self):
        return "event"

class Restart(Event):
    def summary(self):
        return "restart"

class Inspection:
    def summary(self):
        return "inspection"

events = [Restart(), Inspection()]
assert [event.summary() for event in events] == ["restart", "inspection"]
assert isinstance(events[0], Event)
assert not isinstance(events[1], Event)
print(", ".join(event.summary() for event in events))
```

The report iterates once per object and calls the same method name. Restart uses an override inherited through its class relationship. Inspection supplies the interface independently. Both calls return reportable text, so the caller can use the interface without checking the concrete class first. The subclass assertion checks the parent relationship separately from the supported operation.

If another event implements `summary()` but prints a message without returning it, the call still exists yet breaks the report's return contract. Exercise each event through the same caller and check the returned text type. An inheritance check can establish a type relationship but does not validate the return semantics of an overridden method.

## Keep one contract across service types

- **Treating the underscore as protection.** `cn._note` still works. Use the underscore to show intent, and keep the important rules in the design, not in the naming.
- **Writing a class that holds nothing.** A class with one method and no state is a function in a different form. Use a class when the state and the behaviour belong together.
- **Forgetting `self`.** An instance method receives the object as its first parameter. If the parameter is missing from the definition, calling the method on an object raises a `TypeError`.
- **Overriding without keeping the base rule.** A derived method that replaces the base method must repeat the base logic or call `super()`. Otherwise the shared rule is lost for that subclass.
- **Assuming a class attribute is per object.** `Invoice.tax_rate` is one value. Assigning `self.tax_rate = 0.25` on one object creates a new attribute for that object only, and the other invoices keep 0.20.

## Trace class responsibilities and object interfaces for the exam

- Name the standard features of object-oriented programming that Python provides: classes, objects with data, inheritance and overriding.
- Decide whether a problem needs a class, based on whether state and behaviour belong together.
- Explain that Python's privacy for attributes is a naming convention, not enforced access control.
- Read a short class hierarchy and say which method runs for a given object.

## Review the class responsibilities and object interfaces contract

- A class is a blueprint, and an object is one instance built from it.
- Objects combine state (attributes) and behaviour (methods).
- Python supports inheritance, overriding and calls to base-class methods.
- A leading underscore is a convention for internal data, not a hard barrier.
- Code that calls a method by name can work with any object that provides it.
