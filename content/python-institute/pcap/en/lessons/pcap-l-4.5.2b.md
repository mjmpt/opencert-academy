---
id: pcap-l-4.5.2b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.5.2]
lang: en
title: "When the method resolution order cannot be built"
summary: "How the C3 merge works step by step, why some sets of base classes have no consistent order, and what Python reports when that happens."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/howto/mro.html
    title: "The Python 2.3 Method Resolution Order"
    checked: 2026-12-23
    expect: ["Consider the hierarchy", "MRO conflict among bases Y, X", "The C3 Method Resolution Order"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["uses the C3 method resolution order", "behaves correctly even in the presence of"]
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["In some cases multiple inheritance is not allowed", "The Python 2.3 Method Resolution Order"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two base classes require incompatible lookup orders

A reporting team builds a document model with several mixin classes. One mixin adds PDF export, another adds CSV export, and a third holds shared formatting rules. A developer writes a class that inherits from two mixins, and the import fails with a `TypeError` about the method resolution order. The developer tries the bases in a different order, and the error moves to a different class. The team lead asks for a clear explanation before the release. The lead wants to know what the error means, and how to tell in advance whether a set of bases is valid.

The answer comes from the C3 merge. This lesson walks through the merge on a conflict example, shows where the process fails, and explains how to check a hierarchy before running the code.

## Conflicting MRO constraints

### What the MRO has to satisfy

The Python 2.3 Method Resolution Order HOWTO defines the goal of the linearization. A class's order must keep each class before its own bases. It must also keep the order of the bases as written in the class statement. C3 tries to satisfy both rules at once. When both rules cannot be met, no order exists.

The tutorial says that in some cases multiple inheritance is not allowed, and it points to the details in its multiple inheritance section. The HOWTO shows the case in which the requested order cannot be produced. Python checks for this when the class statement runs, so the error appears at definition time, not when a method is called.

### The merge

The HOWTO uses a notation for lists. The head of a list is its first element, and the tail is the rest. The linearization of a class `C` with bases `B1` through `BN` is `C` followed by the merge of the linearizations of the bases and the list of the bases themselves.

The merge works as follows. Look at the head of the first list. If that class does not appear in the tail of any other list, take it, remove it from every list where it is the head, and repeat. If the head does appear in some tail, try the head of the next list. If no head can be taken, the merge fails, and the class cannot be created.

### A conflict in the HOWTO

The HOWTO gives a hierarchy that cannot be linearized. It defines `X` and `Y` with `object` as their base, then `A(X, Y)` and `B(Y, X)`. It then explains that a new class `C` derived from `A` and `B` is not possible, because `X` precedes `Y` in `A`, but `Y` precedes `X` in `B`. The method resolution order would be ambiguous. The HOWTO says that Python 2.3 raises an exception in this situation, with the message "TypeError: MRO conflict among bases Y, X". It adds that Python 2.2 did not raise an exception, and chose an ad hoc ordering instead.

The lesson is that the conflict is in the relative order of two shared bases, not in the methods. The bodies of the methods can be correct, and the class still cannot be created.

## Isolate a class-creation ordering failure

The next example reproduces the conflict. Read the class definitions first, then the merge, then the error.

```python
class X:
    pass


class Y:
    pass


class A(X, Y):
    pass


class B(Y, X):
    pass


print([k.__name__ for k in A.__mro__])
print([k.__name__ for k in B.__mro__])

class C(A, B):
    pass
```

The first two prints succeed:

```text
['A', 'X', 'Y', 'object']
['B', 'Y', 'X', 'object']
```

The class statement for `C` raises a `TypeError`, because the merge fails.

The merge for `C` uses three lists: the linearization of `A`, the linearization of `B`, and the list of bases `[A, B]`.

1. The lists are `[A, X, Y, object]`, `[B, Y, X, object]` and `[A, B]`.
2. The head `A` is not in any tail, so `A` is taken. The lists become `[X, Y, object]`, `[B, Y, X, object]` and `[B]`.
3. The head `X` is in the tail `[Y, X, object]` of the second list, so `X` is rejected. The head `B` of the second list is not in any tail, so `B` is taken. The lists become `[X, Y, object]`, `[Y, X, object]` and an empty list.
4. The head `X` is still in the tail `[Y, X, object]`. The head `Y` of the second list is in the tail `[Y, object]` of the first list. Neither head can be taken.
5. The merge fails, and Python reports a `TypeError` for the class statement.

### Checking a hierarchy in advance

A developer can check a candidate hierarchy without writing the full class. The safest method is to write the classes in a small test file and run the import. The error then names the bases that conflict, and the developer can change the base list or the class that orders the bases differently. Check each class's `__mro__` after the change.

### Comparison table

| Situation | Merge result | Outcome |
|---|---|---|
| Bases agree on the order of shared bases | Each head can be taken | Class is created |
| Two branches order a shared pair differently | No head can be taken | `TypeError` at class creation |
| Every branch orders the shared bases the same way | Each head can be taken | Class is created |

## Catch an inconsistent class definition in isolation

The [Python MRO HOWTO](https://docs.python.org/3/howto/mro.html#bad-method-resolution-orders) discusses incompatible method orders across parent classes. Adapt those conflicting orders to a report model, then keep the error inside the scratch test.

```python
class Read:
    pass

class Write:
    pass

class ReadFirst(Read, Write):
    pass

class WriteFirst(Write, Read):
    pass

assert ReadFirst.__mro__.index(Read) < ReadFirst.__mro__.index(Write)
assert WriteFirst.__mro__.index(Write) < WriteFirst.__mro__.index(Read)
try:
    class Combined(ReadFirst, WriteFirst):
        pass
except TypeError:
    print("cannot combine")
else:
    raise AssertionError("expected an inconsistent MRO")
```

Each parent class is valid by itself. Combining them would need to keep Read ahead of Write and Write ahead of Read simultaneously. Python reports a TypeError when building the Combined class, before any instance or method call. Trace both parent orders before changing the combined base tuple. Reversing the two parents in Combined fails because it does not resolve the incompatible inherited constraints. Test that the corrected design preserves required method order rather than simply replacing the exception with a different behavior.

## Inspect both parent orders before changing bases

- **Treating the error as a method problem.** The conflict is about the order of the classes, so changing method bodies does not help.
- **Expecting the error at call time.** The error appears when the class statement runs, which is earlier.
- **Trying random base orders.** Reordering the bases may move the conflict elsewhere. Work through the merge to find the cause.
- **Copying the message text as an exam fact.** The HOWTO quotes a message for its example. Exam answers should describe the cause, not a particular wording.
- **Forgetting the `object` class at the end.** Every linearization ends with `object` for ordinary classes, so it does not create a conflict by itself.

## Trace conflicting mro constraints for the exam

- Explain the two rules that the C3 order must satisfy.
- Carry out the merge for a small hierarchy and decide whether a head can be taken.
- Predict whether a class statement succeeds or raises an error, from the order of its bases.
- Explain why a bad MRO is reported when the class is defined.

## Review the conflicting mro constraints contract

- The MRO keeps each class before its bases and keeps the order of the bases.
- The merge takes the first head that is not in the tail of another list.
- A pair of shared bases in opposite order in two branches can make the merge impossible.
- Python raises a `TypeError` in the class statement when no consistent order exists.
- Check the order with a small test file and inspect `__mro__` after a change.
