---
id: pcap-l-4.5.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.5.1]
lang: en
title: "Building class hierarchies with single inheritance"
summary: "Deriving a class from one base class, inheriting attributes and methods, overriding them, and calling the base version with super()."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Derived classes may override methods of their base classes", "Inheritance", "class inheritance mechanism allows multiple base classes"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions"
    checked: 2026-12-23
    expect: ["Return a proxy object that delegates method calls to a parent or sibling class of type", "With one argument, return the type of an object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A subclass adds output to an inherited report

A fleet company manages vehicles. The first version has one `Vehicle` class with a plate number and a `describe()` method that reports the number of wheels. The company now adds motorbikes. Motorbikes need the same plate handling, but they have two wheels and an extra note in the description. A developer copies the whole class, renames it, and edits the copy. Six months later, a fix to plate formatting reaches the cars but not the motorbikes.

A single-inheritance hierarchy solves this. The motorbike class derives from the vehicle class, reuses the plate handling, and changes only what differs. This lesson covers how that hierarchy is written, what the derived class inherits, how overriding works, and how the base version of a method is called.

## Single inheritance, overriding, and super

### Deriving a class

A derived class names its base class in parentheses in the class statement. The tutorial describes this as a derived class that inherits the attributes and methods of its base class. In `class Motorbike(Vehicle):`, the class `Motorbike` is the derived class and `Vehicle` is the base class. Single inheritance means that the derived class has exactly one base class.

The tutorial lists the standard OOP features that Python provides, including a class inheritance mechanism. Single inheritance is the simplest use of that mechanism, and it is the form most often seen in exam code.

### What is inherited

The derived class receives every attribute and method of the base class that it does not define itself. This includes `__init__` when the derived class does not write its own constructor. The search for an attribute checks the derived class first. If the name is not found there, the search continues in the base class. The Language Reference describes this rule for class namespaces: when the attribute name is not found, the attribute search continues in the base classes.

Class attributes follow the same path. A derived class can set its own value for a class variable, such as `wheels = 2`, and that value hides the base value for instances of the derived class.

### Overriding a method

A derived class can override a method by defining a method with the same name. The tutorial says that derived classes may override methods of their base classes. Calls on a derived object use the derived version. Calls on a base object still use the base version.

The tutorial also notes that all methods in Python are effectively virtual. The choice of method depends on the actual class of the object at run time, not on the variable's declared type, because Python has no declared types for variables.

### Calling the base version with super()

Overriding often needs the original behaviour plus a small change. The `super()` function returns a proxy object that delegates method calls to a parent or sibling class of the type. The built-in functions reference notes that the search starts from the class right after the given type in the method resolution order. In single inheritance, the search simply moves to the one base class.

The common form inside a method is `super().method_name(...)`. Calling it with no arguments uses the current class and the current instance, which is the usual case.

### Checking the hierarchy

The `isinstance()` function returns `True` for an object of the derived class and for an object of any base class. A motorbike is a vehicle, so `isinstance(motorbike, Vehicle)` is `True`. The reverse is not true. A plain vehicle is not a motorbike.

## Trace an override before and after the base method

The next example builds the fleet hierarchy. The base class provides the plate and the default description. The derived class changes the wheel count and extends the description through `super()`.

```python
class Vehicle:
    wheels = 4

    def __init__(self, plate):
        self.plate = plate

    def describe(self):
        return f"{self.plate} with {self.wheels} wheels"


class Motorbike(Vehicle):
    wheels = 2

    def describe(self):
        base = super().describe()
        return base + " (motorbike)"


car = Vehicle("AB-100")
bike = Motorbike("MC-7")

print(car.describe())
print(bike.describe())
print(isinstance(bike, Vehicle))
print(Motorbike.__bases__[0].__name__)
```

The output is:

```text
AB-100 with 4 wheels
MC-7 with 2 wheels (motorbike)
True
Vehicle
```

Step by step:

1. `Vehicle` defines the plate, the wheel count and the description method.
2. `Motorbike(Vehicle)` does not define `__init__`, so `Motorbike("MC-7")` uses the inherited constructor and sets `plate`.
3. The class attribute `wheels = 2` in `Motorbike` hides the base value of 4 for motorbike objects.
4. `bike.describe()` runs the derived method. It calls `super().describe()`, which runs the base method with the same instance.
5. The base method reads `self.wheels`. The instance is a motorbike, so the value is 2, not 4.
6. The derived method adds the suffix, and the final text is returned.
7. `isinstance(bike, Vehicle)` returns `True`, because a motorbike is a vehicle in the hierarchy.

### Comparison table

| Feature | Base class `Vehicle` | Derived class `Motorbike` |
|---|---|---|
| `__init__` | Defined | Inherited, not written |
| `wheels` | 4 | 2, hides the base value |
| `describe()` | Defined | Overrides it and calls the base version |
| `isinstance(obj, Vehicle)` | True for vehicles | True for motorbikes |

| Operation | Result |
|---|---|
| Call `describe()` on a plain vehicle | Base version runs |
| Call `describe()` on a motorbike | Derived version runs, which calls the base version |
| Call `describe()` through `super()` in `Motorbike` | Base version runs with the motorbike instance |

## Extend a base method without duplicating its result

The [Python inheritance tutorial](https://docs.python.org/3/tutorial/classes.html#inheritance) illustrates overriding base methods. The [super reference](https://docs.python.org/3/library/functions.html#super) explains delegation along the method resolution order. Apply both rules to a report that adds a check after the baseline summary.

```python
class Report:
    def steps(self):
        return ["collect"]

class VerifiedReport(Report):
    def steps(self):
        return super().steps() + ["verify"]

base = Report()
derived = VerifiedReport()
assert derived.steps() == ["collect", "verify"]
assert base.steps() == ["collect"]
print(derived.steps())
```

Looking up the method on the derived instance first reaches its override. The zero-argument `super()` call delegates to the next implementation in the search order. In this single-inheritance example that implementation belongs to Report. The result retains the baseline step and adds a verification step. A test of only `isinstance(derived, Report)` would pass even if the override accidentally dropped baseline collection. Compare both exact lists and the order, rather than only testing that the word verify appears.

## Check what the override still guarantees

- **Copying the class instead of deriving from it.** A copy drifts from the original, as the fleet company found. Derive the new class and change only the differences.
- **Forgetting `super()` when the base logic must still run.** An override that does not call the base method drops the shared rule for that subclass.
- **Expecting the base version to see the subclass's attribute.** The base method reads `self.wheels`, and the subclass value wins for motorbikes. This is correct and often intended.
- **Calling the base method through the class without an instance.** `Vehicle.describe()` fails with a `TypeError`, because no instance is passed.
- **Reversing the `isinstance` test.** A base object is not an instance of a derived class. Check the more specific class first when the code branches on the type.

## Trace single inheritance, overriding, and super for the exam

- Identify the base class and the derived class in a class statement, and explain what the derived class inherits.
- Predict which version of an overridden method runs for a given object.
- Predict the output of a method that calls `super()` and reads a class attribute.
- Use `isinstance()` correctly for a single-inheritance hierarchy.

## Review the single inheritance, overriding, and super contract

- A derived class names one base class and inherits its attributes and methods.
- A derived class can override a method, and the object's actual class decides which version runs.
- `super()` calls the base version of a method with the same instance.
- Class attributes in the derived class hide the base values for its instances.
- `isinstance()` is true for the derived class and for every base class.
