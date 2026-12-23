---
id: pcap-l-4.4.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.4.2]
lang: en
title: "Class metadata and inheritance information"
summary: "Reading __name__, __bases__, __mro__ and __subclasses__ from a class, and using __init_subclass__ to record subclasses when they are defined."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["The tuple of classes that are considered when looking for base classes", "Whenever a class inherits from another class", "Each class keeps a list of weak references to its immediate subclasses"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions"
    checked: 2026-12-23
    expect: ["A class is considered a subclass of itself", "With one argument, return the type of an object"]
  - url: https://docs.python.org/3/howto/mro.html
    title: "The Python 2.3 Method Resolution Order"
    checked: 2026-12-23
    expect: ["The Python 2.3 Method Resolution Order", "diamond"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A class name alone leaves its inheritance unclear

A plugin framework loads modules that define exporter classes. The framework must show a list of available exporters in the admin page, with each exporter's name and what it inherits from. It must also refuse any class that does not derive from the base `Exporter`. A developer writes a debug page, and it prints only the class names. A reviewer asks for the base classes, the lookup order, and a list of subclasses that is updated automatically when a plugin is loaded.

Class objects carry this information as attributes and through a hook that runs when a subclass is created. This lesson shows which attributes exist, what each one contains, and how `__init_subclass__` records new subclasses.

## Class identity, immediate bases, and the MRO

### Names of a class

Every class has a name, a qualified name and a module. The Language Reference documents `type.__name__` as the class's name. `type.__qualname__` is the class's qualified name, and `type.__module__` is the name of the module in which the class was defined. For a top-level class, the name and the qualified name are the same. For a class defined inside another class, the qualified name includes the outer name.

### Base classes

The `__bases__` attribute is a tuple containing the class's bases. The reference gives an example: for a class defined as `class X(A, B, C)`, the attribute `X.__bases__` is exactly equal to `(A, B, C)` in most cases. The order of the tuple is the order written in the class statement.

The `__base__` attribute is different. It names the single base class that is responsible for the memory layout of instances. The reference notes that this is a CPython implementation detail, so exam answers should not rely on it for ordinary inheritance questions.

### The method resolution order

The `__mro__` attribute is the tuple of classes that are considered when looking for base classes during method resolution. Python searches the classes in that order when it looks for an attribute. The HOWTO page "The Python 2.3 Method Resolution Order" explains that the order uses the C3 algorithm. The reference also says that the attribute search uses the C3 method resolution order, which behaves correctly with diamond inheritance structures.

For a simple class, the MRO is the class, then its bases in order, then `object`. Multiple inheritance and the diamond case are covered in lesson pcap-l-4.5.2.

### Subclass checks

The `issubclass()` function checks whether one class derives from another. The built-in functions reference says that a class is considered a subclass of itself. It also says that the check includes direct, indirect and virtual subclasses. This is the class-level counterpart of `isinstance()`, which checks instances.

### Finding subclasses

The `__subclasses__()` method returns a list of the immediate subclasses that are still alive. The reference says that each class keeps a list of weak references to its subclasses, and that the list is in definition order. Because the references are weak, a subclass that has been deleted is not returned.

### Hooking subclass creation

The `__init_subclass__()` method is called on the parent class whenever a class inherits from it. It lets a base class react to each new subclass without a metaclass. The method receives the new subclass as its first argument, so the base class can record it, validate it or set an attribute on it.

## Print the inheritance evidence needed by a reviewer

The following example builds a small exporter framework. Each exporter registers itself when its class is defined. The class metadata then reports the inheritance information.

```python
class Exporter:
    registry = []

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)
        Exporter.registry.append(cls.__name__)


class Base:
    pass


class CsvExporter(Exporter):
    pass


class JsonExporter(Exporter, Base):
    pass


print(Exporter.registry)
print(JsonExporter.__name__)
print([c.__name__ for c in JsonExporter.__bases__])
print([c.__name__ for c in JsonExporter.__mro__])
print(issubclass(JsonExporter, Base))
print(issubclass(Base, Base))
print([c.__name__ for c in Exporter.__subclasses__()])
```

The output is:

```text
['CsvExporter', 'JsonExporter']
JsonExporter
['Exporter', 'Base']
['JsonExporter', 'Exporter', 'Base', 'object']
True
True
['CsvExporter', 'JsonExporter']
```

Step by step:

1. Defining `CsvExporter` calls `Exporter.__init_subclass__` with `cls` set to `CsvExporter`. The name is added to the registry.
2. Defining `JsonExporter` runs the same hook. Its name is added after `CsvExporter`.
3. `JsonExporter.__name__` returns the class name as a string.
4. `__bases__` lists the direct bases in the order written, here `Exporter` and then `Base`.
5. `__mro__` adds `object` at the end. The order shows that `JsonExporter` is searched first, then `Exporter`, then `Base`.
6. `issubclass(Base, Base)` returns `True`, because a class is a subclass of itself.
7. `Exporter.__subclasses__()` returns the two direct subclasses in definition order.

### Comparison table

| Attribute or method | Returns | Example result for `JsonExporter` |
|---|---|---|
| `__name__` | Class name | `'JsonExporter'` |
| `__qualname__` | Qualified name | `'JsonExporter'` at top level |
| `__bases__` | Direct bases in order | `(Exporter, Base)` |
| `__mro__` | Lookup order, ending in `object` | `JsonExporter, Exporter, Base, object` |
| `__subclasses__()` | Live direct subclasses of the class | Subclasses of `Exporter` include it |

### Reading the metadata in a review

A reviewer often needs three answers about a class. Which classes does it declare as bases? In which order will Python search for a method? Which classes derive from it? The attributes above answer each question directly. `__bases__` answers the first, `__mro__` answers the second, and `__subclasses__()` answers the third.

The order matters most when two bases define the same method. The MRO decides which definition runs, and the reader must check it in `__mro__` rather than guess from the class statement. A class that declares `class Child(Base, Mixin)` searches `Base` before `Mixin` for a shared name, because the MRO lists them in that order. Changing the order in the class statement changes the search, so a reordering can change the behaviour of a method without any change to the method bodies.

Subclass lists are a snapshot of the live classes. If a class is deleted and no other object refers to it, its weak reference disappears from `__subclasses__()`. A test that counts subclasses should create them at the start of the test and not rely on the order of garbage collection.

## Compare direct bases with the complete resolution order

The [Python data model](https://docs.python.org/3/reference/datamodel.html#custom-classes) exposes an immediate base tuple through `__bases__` and the search order through `__mro__`. The [Python MRO HOWTO](https://docs.python.org/3/howto/mro.html) shows how the linearization includes ancestors. Adapt the metadata checks to a chain of report types.

```python
class FileReport:
    pass

class NightlyReport(FileReport):
    pass

class ArchiveReport(NightlyReport):
    pass

assert ArchiveReport.__bases__ == (NightlyReport,)
assert ArchiveReport.__mro__ == (ArchiveReport, NightlyReport, FileReport, object)
assert ArchiveReport.mro() == list(ArchiveReport.__mro__)
print([cls.__name__ for cls in ArchiveReport.__mro__])
```

The direct base tuple shows only the class named in the definition. The MRO includes the class itself, its inherited ancestors, and object. The method `mro()` returns a list in the same order here, while the attribute is a tuple. The account role or name supplied by someone in a ticket is not a class identity check. Inspect the actual class object and its order to explain inherited behavior. For classes used from several modules, include `__module__` in the report when two classes may use the same short name.

## Use the MRO when explaining inherited behavior

- **Confusing `__bases__` with `__mro__`.** `__bases__` lists only the direct bases. `__mro__` shows the full search order, including indirect bases.
- **Reading `__base__` as the complete base list.** `__base__` names the layout-defining base, a CPython detail. Use `__bases__` for the declared bases.
- **Using `__subclasses__()` for every descendant.** It returns only immediate subclasses. Deeper subclasses appear when you call the method on each direct subclass.
- **Forgetting `super().__init_subclass__()`.** A hook that skips the call can break other classes in the hierarchy that depend on it.
- **Expecting `type(obj)` to show inheritance.** `type(obj)` returns the exact class. Use `issubclass()` or `isinstance()` for inheritance checks.

## Trace class identity, immediate bases, and the mro for the exam

- Read `__name__`, `__bases__` and `__mro__` for a class and predict the result.
- Explain why `__mro__` ends with `object` for ordinary classes.
- Predict whether `issubclass()` returns `True` for a class and itself, or for an indirect subclass.
- Explain the purpose of `__init_subclass__` and when it runs.

## Review the class identity, immediate bases, and the mro contract

- `__name__` and `__qualname__` identify a class, and `__module__` names where it was defined.
- `__bases__` lists direct bases in declaration order.
- `__mro__` gives the full lookup order, ending with `object`.
- `__subclasses__()` returns live direct subclasses in definition order.
- `__init_subclass__` runs when a subclass is created and can record it.
