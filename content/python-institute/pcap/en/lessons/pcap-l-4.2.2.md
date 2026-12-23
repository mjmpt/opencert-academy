---
id: pcap-l-4.2.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.2.2]
lang: en
title: "Namespaces and private name mangling"
summary: "Where names live in a class, how instance and class namespaces differ, and how a double-underscore name is rewritten to avoid clashes with subclasses."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Python Scopes and Namespaces", "is textually replaced with", "Name mangling is helpful for letting subclasses override methods without breaking intraclass method calls"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "The Python Language Reference: Expressions"
    checked: 2026-12-23
    expect: ["Private name mangling", "private names are transformed to a longer form"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["namespace", "Namespaces are implemented as dictionaries"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A subclass uses the same internal label

A payments team has an `Account` class with a balance. A developer adds a `Savings` subclass for interest accounts. The subclass also needs an internal field named `balance` for a monthly snapshot. The developer writes `self.balance = ...` in the subclass constructor, and the base class deposit method starts to report wrong totals. Both classes write to the same attribute, and nobody meant for that to happen.

A code reviewer suggests a double-underscore name for the internal value. The reviewer also asks the developer to explain which namespace each name lives in. This lesson covers both questions: how Python organises names, and what name mangling does to double-underscore names inside a class.

## Class namespaces and name mangling

### Namespaces

A namespace is the place where a name is stored. The glossary says that namespaces are implemented as dictionaries, and that there are local, global and built-in namespaces, as well as nested namespaces in objects. Each object that has attributes keeps them in a namespace. A class has its own namespace for class variables and methods. An instance has a namespace for its own attributes.

The tutorial explains that class definitions play tricks with namespaces. A name assigned in the class body goes into the class namespace. A name assigned through `self` in a method goes into the instance namespace. When you read an attribute, Python searches the instance namespace first, then the class namespace, then the base classes.

### The class body

Class definitions, like function definitions, must be executed before they have any effect. The class body therefore runs once, when the class is defined. Names assigned in the body become part of the class namespace. The tutorial notes that class definitions play some neat tricks with namespaces, and that you need to know how scopes and namespaces work to use them fully. Read each name in a method with its namespace in mind: `self.name` reaches the instance, and `ClassName.name` reaches the class.

### Private name mangling

The Language Reference describes private name mangling. When an identifier that appears inside a class definition begins with two or more underscores and does not end with two or more underscores, Python treats it as a private name of that class. Before the code runs, the name is transformed into a longer form.

The tutorial gives the rule in simpler words. An identifier of the form `__spam`, with at least two leading underscores and at most one trailing underscore, is textually replaced with `_classname__spam`. The class name has its leading underscores removed. The replacement happens whatever the syntactic position of the identifier, as long as it occurs inside the class definition.

The tutorial also explains the purpose. Name mangling helps subclasses override methods without breaking calls inside the base class. A subclass that uses the same double-underscore name stores its value under its own class name, so the two values do not collide.

### What mangling does not do

Mangling is not access control. The mangled name is stored as a normal attribute, so anyone who knows the transformed name can still read it. The tutorial also states that private instance variables that cannot be accessed from outside an object do not exist in Python. A double underscore only changes the name that is stored.

## Inspect the class-prefixed fields of a derived object

The example below follows the payments case. The base class and the subclass each use a double-underscore name, and each name is stored under its own class.

```python
class Account:
    def __init__(self, owner, balance):
        self.owner = owner
        self.__balance = balance

    def deposit(self, amount):
        self.__balance += amount

    def balance(self):
        return self.__balance


class Savings(Account):
    def __init__(self, owner, balance, rate):
        super().__init__(owner, balance)
        self.__rate = rate

    def interest(self):
        return self.__rate * self.balance()


acc = Savings("Ana", 100, 0.5)
acc.deposit(50)

print(acc.balance())
print(acc.interest())
print(acc._Account__balance)
print(hasattr(acc, "__balance"))
print("_Savings__rate" in vars(acc))
```

The output is:

```text
150
75.0
150
False
True
```

Step by step:

1. Inside `Account`, `self.__balance` is stored as `_Account__balance`. Inside `Savings`, `self.__rate` is stored as `_Savings__rate`.
2. `Savings.__init__` calls the base constructor with `super().__init__`, so the balance is stored under the `Account` name.
3. `deposit` changes `_Account__balance` to 150.
4. `interest` reads `self.__rate`, which is mangled to `_Savings__rate` inside the `Savings` class body. It multiplies by the balance returned by `balance()`.
5. `acc._Account__balance` prints 150, which shows the mangled name.
6. The string `"__balance"` is not mangled, because mangling applies to identifiers in the source code. `hasattr` returns `False`.
7. `vars(acc)` lists the instance namespace, and the key `_Savings__rate` is present.

### Comparison table

| Name written in code | Written inside `Account` | Stored name | Read from outside |
|---|---|---|---|
| `__balance` | Yes | `_Account__balance` | Not with `acc.__balance` |
| `_balance` | Yes | `_balance` | Yes, by convention only |
| `balance` | Yes | `balance` | Yes |
| `__balance` written in `Savings` | Yes (in `Savings`) | `_Savings__balance` | Separate attribute |

### Building the mangled name by hand

To build a mangled name, take the class name, remove its leading underscores, add one underscore in front, then add the original identifier. The identifier keeps its leading double underscore only in the source code, not in the stored name. Applying the rule to the example gives `_Account__balance` for the base class and `_Savings__rate` for the subclass.

The rule has three conditions. The identifier must begin with at least two underscores. It must not end with two or more underscores. It must appear inside a class definition. A name that breaks any condition is stored as written. For example, `__init__` ends with two underscores, so it is not mangled. A name such as `__` alone, with no following characters, is also left unchanged. Check the three conditions in order when a review question asks what name is stored.

A common exam trap uses a class whose name starts with underscores. The tutorial says the class name has its leading underscores stripped. So a class named `__Ledger` produces names such as `_Ledger__total`, not `___Ledger__total`.

## Keep similarly named fields distinct through inheritance

The [private variables tutorial](https://docs.python.org/3/tutorial/classes.html#private-variables) shows a double-leading-underscore name that is rewritten with the containing class's name to prevent accidental clashes in subclasses. Test that rule with internally stored labels in a checkout report.

```python
class BaseRecord:
    def __init__(self):
        self.__label = "base"

    def base_label(self):
        return self.__label

class CheckedRecord(BaseRecord):
    def __init__(self):
        super().__init__()
        self.__label = "checked"

    def checked_label(self):
        return self.__label

record = CheckedRecord()
assert record.base_label() == "base"
assert record.checked_label() == "checked"
assert "_BaseRecord__label" in vars(record)
assert "_CheckedRecord__label" in vars(record)
print(record.base_label(), record.checked_label())
```

The constructor stores two attributes on one object. Both start as `__label` in the respective class bodies, but their rewritten keys differ. The two public methods return their respective labels. Direct access to the rewritten keys is possible. The rewrite protects against accidental name collisions, so a client should use a public method to get the intended value. Test both views of the subclass instance, because a test of the subclass label alone could miss a collision with inherited behavior.

## Use public access methods to verify internal state

- **Treating mangling as security.** The stored name is still visible through `vars(obj)` and through the mangled name. Use mangling to avoid clashes, not to protect data.
- **Expecting `obj.__name` to work from outside.** Outside the class, the name is not mangled, so `acc.__balance` raises an `AttributeError`. Use the mangled name only when you must, such as in tests.
- **Confusing `__name` with `__name__`.** A name that ends in two underscores is not mangled. Special names such as `__init__` are left alone.
- **Reusing a plain name in a subclass.** A subclass that writes `self.balance` replaces the base method if the names match. Double underscores avoid that collision.
- **Forgetting the class name in the mangled form.** When a class name has leading underscores, Python strips them before adding the prefix. Check the exact form before you write code that reads it.

## Trace class namespaces and name mangling for the exam

- Identify where a name is stored, in the class namespace or the instance namespace, from the code.
- Convert a double-underscore name to its mangled form for a given class.
- Predict whether a double-underscore attribute can be read from outside the class.
- Explain that name mangling prevents accidental name clashes, not deliberate access.

## Review the class namespaces and name mangling contract

- Names live in namespaces, and most namespaces are dictionaries.
- Class attributes live in the class namespace, and instance attributes live in each object.
- Two leading underscores inside a class body cause name mangling to `_classname__name`.
- Mangling prevents name clashes between a base class and a subclass.
- Mangling does not hide data, and a mangled name can still be read.
