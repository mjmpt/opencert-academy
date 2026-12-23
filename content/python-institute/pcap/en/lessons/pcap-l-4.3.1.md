---
id: pcap-l-4.3.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.3.1]
lang: en
title: "Defining and invoking instance methods"
summary: "How an instance method receives self, how a call on an instance is translated, and how bound and unbound calls differ."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Method Objects", "Usually, a method is called right after it is bound", "it is a method object"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["Method Objects", "Typical implementations create a new instance of the class"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An instance method is called without a receiver

A logistics company tracks parcels. The first version of the code has a function called `add_scan(parcel, location)` that appends a scan record to a list. Every caller must pass the parcel object in the right position, and the function has no clear home. A new developer writes `parcel.add_scan("Depot 4")` and gets a `TypeError` that says the function takes two arguments but received one. The developer asks why the parcel object is not passed in automatically.

The answer is that the method is defined in the class, and Python passes the instance as the first argument when the method is called through the instance. This lesson explains how instance methods are defined, called and bound, so that the call in the logistics code works as intended.

## Bound methods and explicit instance arguments

### Defining an instance method

An instance method is a function defined with `def` inside a class body. Its first parameter receives the object the method was called on. By convention this parameter is named `self`, but the name is only a convention. The first parameter is always the instance for an instance method.

```python
class Parcel:
    def __init__(self, code):
        self.code = code
        self.scans = []

    def add_scan(self, location):
        self.scans.append(location)
```

The method reads and changes the state of the object through `self`. The body can call other methods through `self` as well.

### Invoking a method through an instance

When you write `parcel.add_scan("Depot 4")`, Python finds `add_scan` in the class and passes `parcel` as the first argument. The call therefore has one argument in the source code, and two values reach the function. The tutorial explains this as a method object. Usually, a method is called right after it is bound, which means the instance is already attached to the function.

The tutorial gives a short rule. The valid attribute references on an instance include the methods of its class, and a method reference is a method object, not a plain function object. A method object combines the instance and the function. When the method object is called, Python builds the new argument list from the instance and the arguments you passed.

### Bound methods as values

You can read a method without calling it. The result is a bound method object. The instance is stored in that object, so calling it later still passes the right instance.

```python
bound = parcel.add_scan
bound("Hub 2")
```

This is useful when a method is passed to another function, such as a callback. The reference keeps the instance alive while the bound method exists.

### Calling through the class

Calling the method through the class passes the instance explicitly. `Parcel.add_scan(parcel, "Depot 4")` gives the same result as `parcel.add_scan("Depot 4")`. The class-level function is a plain function object, so the instance is not attached. This form is rare in ordinary code, but it explains what Python does behind the scenes.

### Default arguments and return values

An instance method can have default parameters, like any function. A method returns `None` unless it has a `return` statement. Reviewers often look for missing returns, because a method that changes state and returns nothing can still be correct.

## Compare a bound call with the function on the class

The following example follows the logistics case. It shows the instance call, the explicit class call and a bound method.

```python
class Parcel:
    def __init__(self, code):
        self.code = code
        self.scans = []

    def add_scan(self, location, note="scanned"):
        self.scans.append(f"{location}: {note}")
        return len(self.scans)


p = Parcel("PKG-204")
print(p.add_scan("Depot 4"))
print(Parcel.add_scan(p, "Hub 2", "sorted"))

log = p.add_scan
print(log("Van 9"))
print(p.scans)
```

The output is:

```text
1
2
3
['Depot 4: scanned', 'Hub 2: sorted', 'Van 9: scanned']
```

Step by step:

1. `p.add_scan("Depot 4")` passes `p` as `self`, and `note` takes its default value `"scanned"`. The method returns the new count, 1.
2. `Parcel.add_scan(p, "Hub 2", "sorted")` passes `p` explicitly as the first argument. The result is the same kind of call, and the count becomes 2.
3. `log = p.add_scan` reads the method without calling it. The instance `p` is stored in the bound method object.
4. `log("Van 9")` calls the bound method. Python passes `p` automatically, so the count becomes 3.
5. `p.scans` holds all three records, because every call changed the same object.

### Comparison table

| Call form | First argument received by `self` | Typical use |
|---|---|---|
| `p.add_scan("Depot 4")` | `p`, added automatically | Normal method call |
| `Parcel.add_scan(p, "Hub 2")` | `p`, passed explicitly | Shows what Python does behind the scenes |
| `log = p.add_scan` then `log("Van 9")` | `p`, stored in the bound method | Callbacks and stored references |

### Methods that call other methods

A method can call another method on the same object through `self`. The call uses the same rule as any other instance call, so the instance is passed automatically. This is how a method can reuse the logic of a sibling method without copying it.

```python
class Parcel:
    def __init__(self, code):
        self.code = code
        self.scans = []

    def add_scan(self, location):
        self.scans.append(location)
        return self.count()

    def count(self):
        return len(self.scans)
```

Inside `add_scan`, the expression `self.count()` finds `count` through the class and passes the same instance. The tutorial makes a related point about this pattern: a method of a base class that calls another method defined in the same class may end up calling an overriding method in a derived class. This matters for lesson pcap-l-4.5.1, where overriding is covered in detail.

The reviewer should check that the method name is spelled the same way in both places, and that the called method exists on the instance. A typo such as `self.cont()` is not caught until that line runs, so tests should exercise every method that calls another one.

## Inspect receiver binding before invoking a method

The [method objects tutorial](https://docs.python.org/3/tutorial/classes.html#method-objects) explains why calling an instance method as `x.f()` is equivalent to passing the instance to the function on the class. The [data model](https://docs.python.org/3/reference/datamodel.html#instance-methods) describes the bound receiver and underlying function. Apply both references to a status formatter.

```python
class Status:
    def __init__(self, code):
        self.code = code

    def format(self, prefix):
        return f"{prefix}:{self.code}"

status = Status("READY")
method = status.format
assert method.__self__ is status
assert method.__func__ is Status.format
assert method("batch") == Status.format(status, "batch") == "batch:READY"
print(method("batch"))
```

Retrieving `status.format` creates a bound method that remembers the receiver. Calling `method("batch")` passes that receiver automatically and uses the string as the second parameter. Calling the function through the class requires supplying the receiver explicitly. If a team stores a callback, check whether the API expects a bound method of no additional receiver argument or a function that still needs one. Confusing the two forms can produce a missing or unexpected argument error even when the method name exists.

## Check how the instance is supplied

- **Forgetting the first parameter in the definition.** `def add_scan(location):` inside a class lets the instance take the place of `location`, and the call then fails with a `TypeError`.
- **Calling a method on the class without an instance.** `Parcel.add_scan("Depot 4")` fails, because no instance is passed as `self`.
- **Expecting a method to change a variable outside the object.** Assigning `scans = []` inside a method creates a local name. Use `self.scans` to change the state of the object.
- **Forgetting to return a value.** A method that should return a count returns `None` by default. Check the expected result in tests.
- **Assuming that `self` is a keyword.** The name `self` is a convention. Any name works, but every reader expects `self`, so keep it.

## Trace bound methods and explicit instance arguments for the exam

- Identify the first parameter of an instance method and the object it receives.
- Predict the result of an instance call, a class call with an explicit instance, and a bound method call.
- Explain the difference between reading a method and calling it.
- Recognise a missing `self` parameter or a missing instance in a call that will raise an error.

## Review the bound methods and explicit instance arguments contract

- An instance method receives the instance as its first parameter.
- Calling a method through an instance passes the instance automatically.
- Reading a method through an instance returns a bound method object.
- Calling through the class requires an explicit instance argument.
- Methods change object state through `self` and usually use `return` for results.
