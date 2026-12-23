---
id: pcap-l-4.6.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.6.1]
lang: en
title: "Constructing and initializing class instances"
summary: "The order of __new__ and __init__ during object creation, how arguments reach the constructor, and what happens when __new__ does not return an instance of the class."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["The arguments are those passed to the class constructor expression", "before it is returned to the caller", "Typical implementations create a new instance of the class"]
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Class objects support two kinds of operations", "instantiation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Inspection runs before an object has its initialized fields

A medical device company stores readings in objects. A developer writes a `Reading` class whose constructor takes a sensor id and a value. The data arrives from a file, and some rows have no value. The developer calls `Reading("S-12")` and gets a `TypeError` that the constructor needs two arguments. The developer then adds a default, but a reviewer notes that the object is created before the check runs, and asks where exactly the object comes into existence and who sets its starting state.

Creating an instance is a two-step process in Python, and knowing both steps helps explain errors like this one. This lesson covers how the class call creates the object, how arguments reach the constructor, and how `__new__` and `__init__` fit together.

## Object creation and initialization

### Instantiation

The tutorial states that class objects support two kinds of operations: attribute references and instantiation. Instantiation is the act of calling the class, as in `Reading("S-12")`. The call creates a new instance of the class and then sets up its initial state.

The tutorial's example is simple. Calling a class returns a new object of that class. The object is ready for attribute references and method calls once the class call returns.

### The two steps: __new__ and __init__

The Language Reference describes the process in order. When a class is called, Python first runs the class's `__new__` method. This method is responsible for creating the new object. The reference says that typical implementations create a new instance of the class by calling the superclass's `__new__` method, usually as `super().__new__(cls)`, and then modify the new instance as needed before returning it.

If `__new__` returns an instance of the class, Python then calls `__init__` on that instance. The reference says that the arguments passed to the class constructor expression are the arguments given to `__init__`. The `__init__` method usually sets the attributes that describe the object's starting state. It returns `None`. Its job is initialization, not creation.

### Why the object exists before __init__ runs

The reference notes that `__init__` is called after the instance has been created and before it is returned to the caller. This explains the scenario. The object exists by the time `__init__` checks its arguments. A failed check in `__init__` raises an exception, and the caller does not receive the object. A default value that prevents the error must be written in the parameter list or in the body of `__init__`.

### What happens when __new__ returns something else

The reference states the rule for the case where `__new__` returns an object that is not an instance of the class. In that case, the `__init__` method of the new object is not called by the class call. This is an advanced case. For most code, `__new__` is not overridden, and the usual path is that `__new__` returns a new instance and `__init__` runs.

## Trace an instance from construction to initialization

The following example follows the medical device case. It shows the default value that fixes the call, then prints the order in which the two methods run.

```python
class Reading:
    def __new__(cls, *args, **kwargs):
        print("creating object")
        return super().__new__(cls)

    def __init__(self, sensor_id, value=None):
        print("initializing object")
        self.sensor_id = sensor_id
        self.value = value


r = Reading("S-12")
print(r.sensor_id, r.value)

s = Reading("S-13", 4.2)
print(s.sensor_id, s.value)
print(type(s).__name__)
```

The output is:

```text
creating object
initializing object
S-12 None
creating object
initializing object
S-13 4.2
Reading
```

Step by step:

1. `Reading("S-12")` calls the class. Python runs `__new__` first, which prints `creating object` and creates the new object.
2. Python then calls `__init__` with the same arguments, `"S-12"`. The parameter `value` uses its default, `None`, so `__init__` prints `initializing object` and sets both attributes.
3. The object is returned, and `r.value` is `None`. The default prevents the `TypeError` from the scenario.
4. `Reading("S-13", 4.2)` follows the same two steps, and `value` receives `4.2`.
5. `type(s).__name__` returns `Reading`, which is the class that created the object.

Most classes do not override `__new__`. The example does so only to show the order of the calls. In everyday code, define `__init__` and leave `__new__` to Python.

### Comparison table

| Method | Who calls it | Creates or initializes | Returns |
|---|---|---|---|
| `__new__(cls, ...)` | Python, first, during the class call | Creates the new object | The new instance |
| `__init__(self, ...)` | Python, second, if `__new__` returned an instance | Sets the starting state | `None` |

| Call | Arguments that reach `__init__` | Result |
|---|---|---|
| `Reading("S-12")` | `sensor_id="S-12"`, `value` uses default | Object with `value` set to `None` |
| `Reading("S-13", 4.2)` | `sensor_id="S-13"`, `value=4.2` | Object with `value` set to `4.2` |

### Keyword arguments in the class call

The class call accepts keyword arguments just as a function call does. `Reading(sensor_id="S-13", value=4.2)` and `Reading("S-13", 4.2)` pass the same values to `__init__`, as long as the names match the parameter names. Keyword arguments help readers when a constructor has several optional values, because the call states which value is which.

The same arguments are passed to `__new__` and to `__init__`. A custom `__new__` must therefore accept every argument that the constructor call supplies, or it fails before `__init__` runs. The `*args` and `**kwargs` form in the example accepts anything and passes only the class to `object.__new__`, which is the common pattern when `__new__` needs no arguments of its own.

### Where a constructor error appears

An error raised in `__init__` appears at the line of the class call, with the traceback pointing into the constructor. The caller never receives the object, so no variable holds a half-built instance. A reviewer should look for the check in `__init__` first, and then for the caller that passes the bad value. Adding a default is one fix. Validating the value and raising a clear error is another, and the two can be combined.

## Separate allocation from initialized state

The [Python data model's creation reference](https://docs.python.org/3/reference/datamodel.html#object.__new__) explains that returning an instance of the class allows initialization to proceed. It also distinguishes the no-value return requirement of `__init__()`. The trace uses a sample work record with one attribute.

```python
events = []

class Work:
    def __new__(cls, label):
        events.append("allocate")
        return super().__new__(cls)

    def __init__(self, label):
        events.append("initialize")
        self.label = label

work = Work("inspect")
assert work.label == "inspect"
assert events == ["allocate", "initialize"]
print(events)
```

The call passes the same constructor argument to both relevant methods under normal construction. The allocation method returns the instance. Initialization writes the attribute on it and returns implicitly. An initializer that returned an object or integer would raise TypeError because the initializer must return None. Most ordinary classes in this lesson can use the inherited allocator. Explicitly overriding it here is only for the trace. Verify both the resulting state and the order of the events to distinguish successful creation from successful initialization.

## Identify which method creates and which configures

- **Expecting `__init__` to create the object.** `__new__` creates it, and `__init__` initializes it. Both run during the class call.
- **Returning a value from `__init__` to pass results back.** The class call returns the object, not the value from `__init__`. Store results as attributes instead.
- **Forgetting that the arguments reach both methods.** Overriding `__new__` requires accepting the same arguments as `__init__`, or using `*args` and `**kwargs`.
- **Expecting a default to be missing when the class is called without it.** A default in the parameter list is used whenever the caller omits the argument.
- **Confusing the class call with an attribute read.** `Reading` creates a new object. `r.value` reads an attribute of an existing object.

## Trace object creation and initialization for the exam

- Describe the order in which `__new__` and `__init__` run during a class call.
- Predict which arguments reach `__init__` for a given call, including defaults.
- Explain why an error in `__init__` happens after the object exists but before the caller receives it.
- Explain what `__new__` must return for `__init__` to run.

## Review the object creation and initialization contract

- Calling a class is instantiation: Python creates an object and then initializes it.
- `__new__` runs first and creates the instance.
- `__init__` runs second, receives the same arguments, and sets the starting state.
- A default parameter in `__init__` lets callers omit an argument.
- `__init__` returns `None`, and an error in it prevents the caller from receiving the object.
