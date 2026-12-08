---
id: pcap-l-4.5.2
exam: pcap
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCAP-31-03; retirement date of 31-03 to confirm)"
objective_ids: [pcap-4.5.2]
lang: en
title: "Multiple inheritance and the diamond-shaped hierarchy"
summary: "Deriving from several base classes, the depth-first left-to-right search, the C3 method resolution order, and how the MRO resolves a diamond."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-08
    expect: ["Multiple Inheritance", "depth-first, left-to-right", "Python supports a form of multiple inheritance as well"]
  - url: https://docs.python.org/3/howto/mro.html
    title: "The Python 2.3 Method Resolution Order"
    checked: 2026-12-08
    expect: ["The Python 2.3 Method Resolution Order", "diamond"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-08
    expect: ["uses the C3 method resolution order", "The tuple of classes that are considered when looking for base classes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A notification service sends messages by email and by SMS. A developer creates a `Logger` class for audit records and an `EmailSender` class and an `SmsSender` class. The team now wants one class, `AlertSender`, that sends an alert and also writes an audit record. The developer writes `class AlertSender(EmailSender, Logger)`. A test fails because the audit method is found in an unexpected base class, and the developer cannot say which `log()` method runs first.

Multiple inheritance can combine behaviour from several classes, but the search order must be understood before the code is trusted. This lesson covers the order Python uses, the diamond case where two paths lead back to one shared base class, and how to read the result in `__mro__`.

## What you need to know

### Declaring several bases

A class can name more than one base class in its class statement. The tutorial shows the form `class DerivedClassName(Base1, Base2, Base3):`. The order of the names in the parentheses matters. It sets the order in which Python searches the bases.

The tutorial says that Python supports a form of multiple inheritance. It also notes that, in the simplest cases, the search for an attribute can be thought of as depth-first and left-to-right, without searching the same class twice when the hierarchy overlaps. The first base is therefore searched before the second, and each base is searched in turn through its own bases.

### The simple search and its limits

The simple rule is useful for an introduction. If an attribute is not found in the derived class, Python searches `Base1`, then the bases of `Base1`, then `Base2`, and so on. The tutorial adds that the real rule is slightly more complex. The complete rule is the C3 linearization described in the Python 2.3 Method Resolution Order HOWTO.

The reason for the extra complexity is the diamond. Two paths in the hierarchy can lead back to the same base class. A simple depth-first search might visit that base class too early, and a method from a more specific class could be hidden. C3 avoids this by building one order that keeps each class before its bases, and keeps the order of the bases in the class statement.

### The method resolution order

The `__mro__` attribute holds the tuple of classes that are considered when looking for base classes during method resolution. The Language Reference states that the attribute search in base classes uses the C3 method resolution order. This behaviour is correct even in the presence of diamond inheritance, where there are multiple paths leading back to a common ancestor.

The HOWTO defines the C3 order with a merge. The linearization of a class is the class itself, followed by the merge of the linearizations of its bases and of the list of the bases. The merge takes the first head that does not appear in the tail of any other list. If no head is allowed, the hierarchy cannot be linearized.

### The diamond

The classic diamond has a top class `A`, two middle classes `B` and `C` that each derive from `A`, and a bottom class `D` that derives from both `B` and `C`. Each middle class can override a method from `A`. C3 places `D`, then `B`, then `C`, then `A`, so that `B` is searched before `C`, and `A` comes after both. The method from `B` wins, and `A` is reached last.

## How it works in practice

The following example builds the diamond. Each class returns its own name from `hello()`, so the output shows which method runs.

```python
class A:
    def hello(self):
        return "A"


class B(A):
    def hello(self):
        return "B"


class C(A):
    def hello(self):
        return "C"


class D(B, C):
    pass


d = D()
print(d.hello())
print([k.__name__ for k in D.__mro__])
```

The output is:

```text
B
['D', 'B', 'C', 'A', 'object']
```

Step by step, the MRO of `D` is built with C3:

1. The linearization of `B` is `B, A, object`, and that of `C` is `C, A, object`.
2. The list of bases for `D` is `B, C`.
3. Start with `D`. The next candidate is the head of the first list, `B`. `B` does not appear in the tail of any other list, so `B` is taken.
4. The next head of the first list is `A`, but `A` appears in the tail of `C, A, object`. `A` is rejected. The head of the next list, `C`, is allowed, so `C` is taken.
5. Now `A` is allowed, and then `object`.
6. The final order is `D, B, C, A, object`, which matches `D.__mro__`.
7. `d.hello()` searches this order, finds `hello` in `B` first, and returns `"B"`.

### Comparison table

| Question | Simple depth-first search | C3 MRO |
|---|---|---|
| Order for `D(B, C)` | `D, B, A, object, C` | `D, B, C, A, object` |
| Where the shared base appears | Early, after the first branch | Last, after both branches |
| Which `hello()` runs for `D` | `B` in both orders | `B` |

The table shows why the diamond needs C3. The simple search would place `A` before `C`, so an `A` method could hide a `C` method. C3 keeps `A` after both middle classes.

## Common pitfalls

- **Reading the class statement as the search order.** The order is the MRO, which may differ from the simple left-to-right reading. Check `__mro__` when the result matters.
- **Assuming the first base always wins.** The first base wins only when it is first in the MRO. In a diamond, a shared base can move later.
- **Forgetting that `super()` follows the MRO.** Inside `B`, `super().hello()` calls the next class after `B` in the MRO of the actual object, which is `C` for `D`, not `A`.
- **Writing a class that has no consistent order.** Some sets of bases cannot be linearized. Lesson pcap-l-4.5.2b shows an example and the error.
- **Confusing the bases with the MRO.** `__bases__` lists only the direct bases. `__mro__` lists the complete order.

## Exam focus

- Predict which method runs for an object of a class with several bases, using `__mro__`.
- Explain why a diamond needs the C3 order rather than a simple depth-first search.
- Read the order of the bases in a class statement and state how it affects the search.
- Predict the effect of `super()` in a middle class of a diamond.

## Summary

- A class can name several base classes, and the order in the statement matters.
- The simple rule is a depth-first, left-to-right search that visits each class once.
- The real order is the C3 method resolution order, shown in `__mro__`.
- In a diamond, C3 places the shared base class after both branches.
- Check `__mro__` before relying on which method runs.
