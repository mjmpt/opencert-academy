---
id: pcap-l-4.5.3
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.5.3]
lang: en
title: "Type and identity checks in polymorphic code"
summary: "Choosing between isinstance, issubclass, type() and the is operator, and why subclass-aware checks are usually the right choice in polymorphic code."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions"
    checked: 2026-12-23
    expect: ["Return True if the object argument is an instance of the classinfo argument", "The isinstance() built-in function is recommended for testing the type of an object, because it takes subclasses into account"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "The Python Language Reference: Expressions"
    checked: 2026-12-23
    expect: ["is and is not test for an object", "x is not y yields the inverse truth value"]
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["since float is not a subclass of int", "Use issubclass() to check class inheritance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An exact type test excludes a valid subclass

A warehouse system processes items on a conveyor. Items come from several classes: `Box`, `Pallet` and `LooseItem`, and `Pallet` derives from `Box`. A routing function checks each item before it sends the item to a scale. A developer writes `if type(item) == Box:` to pick the box route. Pallets are boxes in the hierarchy, but they take the wrong route, and the scale receives an item it cannot weigh. A reviewer asks the developer to explain why the check treats a pallet as a different type, and which check should replace it.

This lesson covers the four tools for type and identity checks in Python: `isinstance()`, `issubclass()`, `type()` and the `is` operator. It explains when each one fits polymorphic code, where subclasses must count as matches, and where identity is the right question.

## Identity, equality, and subclass-aware checks

### isinstance()

The `isinstance()` function returns `True` if an object is an instance of a class or of any class in a tuple of classes. The built-in functions reference states that the result is `True` if the object argument is an instance of the classinfo argument, or of one of its subclasses. If the classinfo is a tuple of types, the result is `True` when the object matches any of them.

The reference recommends `isinstance()` for testing the type of an object, because it takes subclasses into account. In polymorphic code, a subclass should usually be accepted, because it provides the same interface. This is the reason the routing function must use `isinstance()`.

### issubclass()

The `issubclass()` function checks a relationship between classes, not objects. The tutorial gives the example that `issubclass(bool, int)` is `True`, because `bool` is a subclass of `int`. It also shows that `issubclass(float, int)` is `False`, because `float` is not a subclass of `int`. Use `issubclass()` when the code has classes in hand, such as during registration or validation of plugin classes.

### type()

The `type()` function with one argument returns the type of an object. The built-in functions reference says it is generally the same object as returned by `object.__class__`. Comparing with `==` or `is` to a class gives an exact match only. It ignores subclasses, so `type(pallet) == Box` is `False` even though a pallet is a box.

Exact type checks have a place. A serialiser that must write only the exact class, not subclasses, may need one. In polymorphic routing code, an exact check usually causes the bug in the scenario.

### The is operator

The `is` operator compares identity. The Language Reference says that `x is y` is true if and only if `x` and `y` are the same object. The `is not` operator yields the inverse. Identity is different from equality. Two lists with the same contents are equal with `==`, but they are separate objects, so `is` returns `False`.

Use `is` for singletons such as `None`, and for checks where the identity of one object matters, such as a sentinel value. Do not use `is` to compare types in polymorphic code. Identity answers only whether two names refer to the same type object, and it cannot tell you that a subclass is acceptable.

## Decide how typed report records are accepted

The next example models the warehouse routing. It uses the three checks in the right places and shows where the exact check fails.

```python
class Box:
    def __init__(self, weight):
        self.weight = weight


class Pallet(Box):
    pass


class LooseItem:
    pass


items = [Box(4), Pallet(40), LooseItem()]

for item in items:
    if isinstance(item, Box):
        print(type(item).__name__, "to scale")
    else:
        print(type(item).__name__, "to manual check")

pallet = Pallet(40)
print(type(pallet) == Box)
print(isinstance(pallet, Box))
print(issubclass(Pallet, Box), issubclass(Box, Pallet))
print(pallet is pallet, pallet == Pallet(40))
```

The output is:

```text
Box to scale
Pallet to scale
LooseItem to manual check
False
True
True False
True False
```

Step by step:

1. `isinstance(item, Box)` is `True` for the box and for the pallet, because the pallet is a subclass of `Box`. Both go to the scale.
2. `LooseItem` is not related to `Box`, so the check is `False`, and the item goes to a manual check.
3. `type(pallet) == Box` is `False`. This is the exact check that caused the bug in the scenario.
4. `isinstance(pallet, Box)` is `True`, which is the correct answer for routing.
5. `issubclass(Pallet, Box)` is `True`, and `issubclass(Box, Pallet)` is `False`. The relationship goes one way.
6. `pallet is pallet` is `True`, because it is the same object. `pallet == Pallet(40)` is `False`, because the default equality for these classes compares identity. Two separate objects are not equal here.

### Comparison table

| Check | Question it answers | Subclasses count as a match | Typical use |
|---|---|---|---|
| `isinstance(obj, cls)` | Is this object of this class or a subclass? | Yes | Polymorphic routing and validation |
| `issubclass(sub, cls)` | Does this class derive from that class? | Yes | Registration and checks on classes |
| `type(obj) == cls` | Is this object exactly of this class? | No | Rare exact-type rules |
| `obj is other` | Are these the same object? | Not applicable | Sentinels, `None`, singleton checks |

### Choosing a check in a polymorphic design

A polymorphic design lets one piece of code work with many classes that share an interface. The check should match the question the code asks. If the question is "can this object do the job?", the right tool is often a method check, not a class check. Duck typing, described in the glossary, uses the object's methods instead of its type. When the question is "is this object one of the allowed families?", the right tool is `isinstance()` with a tuple of classes, which accepts any listed class and their subclasses.

A check that is too narrow causes rejections of valid objects, as the warehouse routing did. A check that is too broad accepts objects that cannot do the job. Reviewers should ask what the check protects. The answer usually points to the right test: a scale needs a weight attribute, a label printer needs a barcode method, and a routing rule needs a family of classes.

Tuples make a family check readable. The call `isinstance(item, (Box, Crate))` returns `True` for either class and for their subclasses. Keep the tuple short and near the code that uses it, so that a new class in the family is added in one place.

## Route a subclass record with the documented type test

The [built-in isinstance reference](https://docs.python.org/3/library/functions.html#isinstance) includes subclasses in a check. The [identity comparison reference](https://docs.python.org/3/reference/expressions.html#is-not) describes when two names refer to the same object. Test both relationships with a report acceptance rule.

```python
class Record:
    pass

class NetworkRecord(Record):
    pass

network = NetworkRecord()
alias = network
other = NetworkRecord()
assert isinstance(network, Record)
assert type(network) is NetworkRecord
assert type(network) is not Record
assert alias is network and other is not network
print(isinstance(network, Record))
```

The report wants every Record instance, including implementations that derive from it. The exact class test can identify the concrete type, and identity compares particular object references. Neither of those interpretations matches the acceptance rule. Two NetworkRecord instances can pass the same type check while remaining distinct objects. The print reports True. If a designer later adds a custom equality method, equal records can still be distinct objects. Include both an alias and a separate instance in tests when deduplication depends on identity.

## Avoid using identity for data comparisons

- **Using `type(x) == Class` in polymorphic code.** This rejects subclasses. Use `isinstance()` when the subclass offers the same interface.
- **Using `is` to compare types.** `type(item) is Box` has the same exact-match limit as `==`. It returns `False` for a pallet, so it does not answer the subclass question that `isinstance()` answers.
- **Using `==` to compare objects of a class with no `__eq__`.** The default equality compares identity, so two separate objects are not equal.
- **Assuming `issubclass` is symmetric.** `issubclass(Pallet, Box)` does not imply `issubclass(Box, Pallet)`.
- **Passing an object to `issubclass()`.** The first argument must be a class. Use `isinstance()` for objects.

## Trace identity, equality, and subclass-aware checks for the exam

- Choose between `isinstance()`, `issubclass()`, `type()` and `is` for a stated purpose.
- Predict the result of `isinstance()` for a subclass instance and for an unrelated class.
- Explain why `type(obj) == Base` fails for a subclass instance.
- Distinguish identity from equality when two separate objects have equal state.

## Review the identity, equality, and subclass-aware checks contract

- `isinstance()` accepts subclasses and is the usual check in polymorphic code.
- `issubclass()` checks class relationships, and its relationship is one-way.
- `type()` returns the exact class, so comparing it with `==` ignores subclasses.
- `is` tests identity, and it is not a substitute for a type check.
- Use `==` for value comparison only when the class defines equality.
