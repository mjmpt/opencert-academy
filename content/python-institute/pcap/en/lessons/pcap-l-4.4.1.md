---
id: pcap-l-4.4.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.4.1]
lang: en
title: "Inspecting objects and classes with introspection"
summary: "Using dir, vars, getattr, hasattr and isinstance to examine an object at run time, and what each built-in returns."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions"
    checked: 2026-12-23
    expect: ["Without arguments, return the list of names in the current local scope", "If the named attribute does not exist, default is returned if provided", "Return the __dict__ attribute for a module, class, instance"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["The tuple of classes that are considered when looking for base classes", "Every object has an identity, a type and a value"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A support report must inspect a plugin object's interface

A support engineer receives a crash report from a plugin system. The plugin loader gets an object from a third-party module, and the code calls `obj.export()`. For some plugins, the call fails with `AttributeError`. The engineer must find out, at run time, which attributes each object has and what type it is, without reading the source of every plugin.

Python provides built-in functions that examine an object while the program runs. This is called introspection. This lesson covers the common built-ins from the objective, what each one returns, and how to use them to answer the engineer's questions.

## Introspection tools and safe attribute checks

### Introspection in general

Introspection means asking an object about itself while the program runs. Python objects carry a type, and the built-in functions expose the names stored on them. The Language Reference states that every object has an identity, a type and a value. The type determines which attributes and methods are available, so the first question is often about the type.

Introspection does not change the object. The functions in this lesson only read information. They are useful in debugging, in tests and in code that must handle objects it did not create.

### dir()

The `dir()` function returns a list of valid attributes for an object. The Python built-in functions reference describes it this way: without arguments, it returns the list of names in the current local scope. With an argument, it attempts to return a list of valid attributes for that object. The list includes attributes from the class and its base classes, so it shows methods as well as data.

### vars() and __dict__

The `vars()` function returns the `__dict__` attribute of an object. The built-in functions reference says that `vars()` returns the `__dict__` attribute for a module, class, instance, or any other object with a `__dict__` attribute. For an instance, the dictionary lists only the attributes set on that instance, not the class attributes or methods.

The difference matters. `dir()` shows everything reachable through the object. `vars()` shows the instance's own attributes. A method appears in `dir()` but not in `vars()` for an instance.

### getattr() and hasattr()

The `getattr()` function reads an attribute by name. The name must be a string, which lets code work with names that are computed at run time. If the named attribute does not exist, the default value is returned when one is supplied. Without a default, `AttributeError` is raised.

The `hasattr()` function returns whether a name exists on the object. The built-in functions reference describes its behaviour as calling `getattr()` and seeing whether it raises an `AttributeError`. A name that exists but raises that error inside a property can therefore give a misleading answer.

### isinstance() and type()

The `isinstance()` function checks the type of an object and also accepts subclasses. The `type()` function returns the type of an object. The built-in functions reference recommends `isinstance()` for testing the type, because it takes subclasses into account.

## List available names and retrieve a particular value

The following example reproduces the support engineer's question. It inspects a plugin object before the call that failed.

```python
class CsvPlugin:
    format_name = "csv"

    def __init__(self, path):
        self.path = path
        self.rows = 0

    def export(self):
        return f"exported {self.rows} rows from {self.path}"


plugin = CsvPlugin("report.csv")

print(isinstance(plugin, CsvPlugin))
print(hasattr(plugin, "export"))
print(hasattr(plugin, "import_data"))
print(getattr(plugin, "import_data", "not supported"))
print(vars(plugin))
print("format_name" in dir(plugin))
print(getattr(plugin, "path"))
```

The output is:

```text
True
True
False
not supported
{'path': 'report.csv', 'rows': 0}
True
report.csv
```

Step by step:

1. `isinstance(plugin, CsvPlugin)` returns `True`, because the object was created from that class.
2. `hasattr(plugin, "export")` returns `True`, because `export` is a method found through the class.
3. `hasattr(plugin, "import_data")` returns `False`, so the loader must not call that method.
4. `getattr` with a default returns the string `"not supported"` instead of raising an error.
5. `vars(plugin)` lists only the instance attributes, `path` and `rows`. The class attribute `format_name` and the method `export` are not in the output.
6. `dir(plugin)` includes `format_name`, because it reads the class as well.
7. `getattr(plugin, "path")` reads the attribute using a string, which is the same as `plugin.path`.

### Comparison table

| Built-in | Returns | Looks at the class | Raises an error if missing |
|---|---|---|---|
| `dir(obj)` | List of names | Yes | No |
| `vars(obj)` | The instance `__dict__` | No | Raises `TypeError` if the object has no `__dict__` |
| `getattr(obj, name)` | The attribute value | Yes | Yes, unless a default is given |
| `hasattr(obj, name)` | `True` or `False` | Yes | No |
| `isinstance(obj, cls)` | `True` or `False` | Yes (type check) | No |

### A short lookup procedure for reviews

When a reviewer needs to know why an attribute is missing, the built-ins answer the question in a fixed order. First, use `hasattr()` to test whether the name exists at all. If it returns `False`, use `dir()` to see the names that do exist, and check for a spelling difference or a name set only in some code paths. If the name exists, use `vars()` to see whether it belongs to the instance or comes from the class. Use `isinstance()` last, to confirm that the object is the type the code expects.

The procedure avoids guessing. A plugin that stores its export method under a different name, or that never runs the constructor, shows up at the first step. A plugin that is the wrong type fails at the last step, even when it has the right method name. Each built-in answers one question, and the combined answer is usually clear within a few lines of output.

Introspection can also explain surprising results. If `getattr(obj, "path")` returns a value that is not in `vars(obj)`, the value comes from the class or from a base class. The `dir()` list confirms that the name is reachable through the object.

## Inspect optional metadata before invoking any method

The [built-in getattr reference](https://docs.python.org/3/library/functions.html#getattr) describes a default when an attribute does not exist. The [callable reference](https://docs.python.org/3/library/functions.html#callable) distinguishes from merely having a name. The adaptation probes two in-memory report objects rather than a deployed plugin.

```python
class Report:
    label = "nightly"

    def publish(self):
        return "queued"

r = Report()
assert "publish" in dir(r)
assert "label" not in vars(r)
assert getattr(r, "label", None) == "nightly"
assert getattr(r, "state", "unknown") == "unknown"
assert callable(getattr(r, "publish", None))
assert not callable(getattr(r, "label", None))
print(getattr(r, "state", "unknown"))
```

The class label can be found through the instance even though `vars(r)` shows only its instance dictionary. A callable attribute can still reject the caller's arguments, so the callable check is an initial capability check rather than a verification of the full interface. Inspect the class contract before invoking it. In more complex objects, looking up an attribute can execute a property or customized lookup code. Use these examples for ordinary attributes and avoid treating introspection as side-effect-free on every object.

## Distinguish attribute existence, value, and callability

- **Using `vars()` to find methods.** Methods live on the class, so they do not appear in `vars(instance)`. Use `dir()` for the full list.
- **Passing a non-string to `getattr()`.** The name must be a string. `getattr(obj, obj.path)` is a mistake unless the value is a string name.
- **Trusting `hasattr()` as a type check.** `hasattr` tests a name, not the class. Use `isinstance()` when the type matters.
- **Using `type(obj) == cls` for a type check.** This ignores subclasses. `isinstance()` returns `True` for subclass instances as well.
- **Expecting introspection to change the object.** These built-ins only read. Assignment through `setattr()` is a separate operation.

## Trace introspection tools and safe attribute checks for the exam

- Choose the built-in that answers a question about names, values, instance attributes or types.
- Predict the output of `dir()`, `vars()`, `getattr()` and `hasattr()` for a short class.
- Explain why a method appears in `dir()` but not in `vars()` of an instance.
- Use `getattr()` with a default to avoid an `AttributeError`.

## Review the introspection tools and safe attribute checks contract

- Introspection reads information about objects while the program runs.
- `dir()` lists the names reachable through an object, including class attributes and methods.
- `vars()` returns the instance dictionary, which holds only the instance attributes.
- `getattr()` and `hasattr()` work with names given as strings.
- `isinstance()` is the recommended type check because it accepts subclasses.
