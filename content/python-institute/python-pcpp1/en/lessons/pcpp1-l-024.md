---
id: pcpp1-l-024
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.12
lang: en
title: Metaclasses and controlled class creation
summary: Follow Python's class creation sequence and use a metaclass to enforce a narrow registration rule without
  confusing class hooks with instance behavior.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/datamodel.html
  title: Python data model, metaclasses and class creation
  checked: '2026-12-23'
  expect:
  - The class creation process can be customized
  - the appropriate metaclass is determined
  - the class namespace is prepared
- url: https://docs.python.org/3/reference/compound_stmts.html#class-definitions
  title: Python class definitions
  checked: '2026-12-23'
  expect:
  - The order in which attributes are defined in the class body is preserved
  - Class creation can be customized heavily using metaclasses
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A team needs to observe how a class is constructed

A managed service provider has a plugin package with one class per supported report format. The loader needs each plugin class to declare a stable format key and wants to reject duplicate keys when the class is defined. The team is considering a metaclass and must understand when it runs, what it receives, and when a simpler class hook would be enough.

## Class namespaces, metaclasses, and the type hook

### The class statement constructs an object

A class statement does more than store a block of text. Python resolves base classes, selects a metaclass, prepares a namespace, executes the class body in that namespace, and asks the selected metaclass to create the class object. Decorators are then applied to the resulting object. A class name is bound to the final result.

For a standard class, `type` is the metaclass. A `class Report:` statement is therefore related to a call that creates a class using its name, bases, and namespace. This explains why the `type` built-in has both an inspection form and a three-argument creation form. The namespace is populated before class construction finishes, so a metaclass can inspect declarations before the class becomes available under its final name.

The sequence matters when diagnosing behavior. A method body does not run merely because its class is created. The class body does run as part of the definition, and the metaclass participates in producing the class object. Later, calling the class typically creates an instance through the class's instance-construction methods. These are separate events with separate purposes.

### A metaclass can validate a declaration

A custom metaclass commonly subclasses `type`. Its `__new__` method can inspect the class name, bases, and namespace, enforce a class-level rule, and delegate construction to `type.__new__`. Its `__init__` method can perform additional work after class construction. If overriding these methods, preserve the normal construction path unless the design deliberately needs different behavior.

For a plugin registry, the metaclass can ensure that each concrete subclass defines a non-empty `format_key`, then store the class in a registry. The base class itself may be exempt because it describes the shared interface rather than a usable plugin. Keep the validation narrow. A metaclass that silently rewrites many attributes makes class behavior difficult to follow and can surprise maintainers.

```python
class PluginMeta(type):
    registry = {}

    def __new__(mcls, name, bases, namespace):
        cls = super().__new__(mcls, name, bases, namespace)
        if name != "PluginBase":
            key = namespace.get("format_key")
            if not isinstance(key, str) or not key:
                raise TypeError("plugin requires a format_key")
            if key in mcls.registry:
                raise TypeError("duplicate plugin format_key")
            mcls.registry[key] = cls
        return cls

class PluginBase(metaclass=PluginMeta):
    format_key = None

class CsvPlugin(PluginBase):
    format_key = "csv"
```

This example checks the subclass namespace directly. If it instead read `getattr(cls, "format_key")`, a subclass that omitted the key could inherit `None` from the base. That may be acceptable for some rules, but it does not prove that the subclass made an explicit declaration. Select the lookup deliberately.

### Namespace preparation and class hooks

Metaclasses can provide `__prepare__` to customize the mapping used while the class body executes. The default class namespace preserves definition order in modern Python. A specialized mapping can collect declarations or enforce constraints while names are assigned, though most application code does not need this additional machinery.

When a metaclass ultimately calls `type.__new__`, Python also supports descriptor `__set_name__` calls and the base class's `__init_subclass__` hook during class construction. `__init_subclass__` is often the smaller tool for registering or validating subclasses when a separate metaclass is not otherwise needed. A class decorator can adjust or wrap one completed class. A factory function can build classes from runtime values. Choose the narrowest mechanism that provides the required timing.

| Mechanism | Runs when | Useful for | Scope |
|---|---|---|---|
| Metaclass | A class object is constructed | Rules shared across a family of class definitions | All classes selecting or inheriting it |
| `__init_subclass__` | A subclass is created | Base-class registration and validation | Subclasses of that base |
| Class decorator | After class construction | Wrapping or adjusting one class | Decorated class only |
| Factory with `type()` | Runtime code requests a class | Data-driven class construction | Returned class object |

### Metaclass selection and compatibility

If a class has multiple bases with different metaclasses, Python must select a metaclass compatible with the metaclasses of all bases. If no candidate meets that requirement, class creation fails with `TypeError`. This is one reason metaclasses can complicate integration between libraries. A class hierarchy may work with each parent separately but fail when combined.

Do not assume `type` means every class uses exactly the built-in metaclass. A custom metaclass is still commonly derived from `type`, and its instances are class objects. The metaclass is visible through `type(MyClass)` or `MyClass.__class__`. This inspection is useful when investigating a framework, but application code should avoid branching on metaclass identity unless that is an explicit contract.

## Inspect a metadata change during class construction

The operations team can test registration in a small standalone module before loading plugins in production. First import the base class. Then import plugin modules so Python executes their class definitions. Successful definitions register themselves. A duplicate key or missing declaration raises during import, making the error visible before the service accepts jobs.

```python
class JsonPlugin(PluginBase):
    format_key = "json"

print(PluginMeta.registry["json"] is JsonPlugin)  # True
print(type(JsonPlugin) is PluginMeta)              # True
```

The registry stores classes, not plugin instances. When a job arrives, the service can retrieve the class and instantiate it if the plugin supports ordinary construction. If plugins need configuration, pass it through an explicit initializer or factory. Avoid constructing an instance during class creation unless the lifecycle requires a singleton and its resource ownership is clear.

Testing should cover the base exemption, a valid child, a missing key, and a duplicate key. Since class definitions happen when the test module executes, define invalid test classes inside functions with `pytest.raises` or an equivalent assertion context. That keeps the expected exception local and makes the test readable. Also test what the registry contains after each successful definition. A failed class should not leave a partial registry entry.

In production, import policy is part of the trust boundary. A metaclass validates declarations, but it does not make an untrusted Python module safe to import. Importing executable code can run arbitrary statements in the module and class body. Load plugins only from controlled packages, verify their deployment provenance, and keep operational permissions limited. The metaclass solves a structural consistency problem, not code sandboxing.

## Record the attributes visible when the class is constructed

The [Python data model on creating the class object](https://docs.python.org/3/reference/datamodel.html#creating-the-class-object) documents the call to the selected metaclass with name, bases, and namespace. This local metaclass observes the application field during standard class creation.

```python
events = []

class Inspect(type):
    def __new__(meta, name, bases, namespace):
        events.append((name, "category" in namespace))
        return super().__new__(meta, name, bases, namespace)

class Report(metaclass=Inspect):
    category = "audit"

record = Report()
assert events == [("Report", True)]
assert type(record) is Report
assert type(Report) is Inspect
print(events)
```

The event occurs while creating Report after its class body has supplied the category entry. Constructing a Report instance later does not repeat the metaclass's class-creation hook. Compare the instance's type with the class object's type to identify which layer is being described. Test with an empty event list before defining the fixture so a previous class declaration cannot create misleading evidence.

```oca-walkthrough
{
  "id": "pcpp1-l-024-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Observe class creation and then instance creation",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Collect the class namespace"
    },
    {
      "id": "phase1",
      "label": "Call the selected metaclass"
    },
    {
      "id": "phase2",
      "label": "Construct an instance later"
    }
  ],
  "edges": [
    {
      "from": "phase0",
      "to": "phase1",
      "label": "next"
    },
    {
      "from": "phase1",
      "to": "phase2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Collect the class namespace",
      "note": "Executing the Report body supplies category in the namespace.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Call the selected metaclass",
      "note": "Inspect observes the name and namespace and delegates creation to type.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Construct an instance later",
      "note": "The instance has type Report, while the class object has type Inspect.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Keep metaclass behavior local and measurable

- **Expecting instance methods to run during class construction.** The class body and metaclass operations occur earlier; instance behavior normally waits until an instance is used.
- **Registering the abstract base as a concrete plugin.** Define and test an explicit exemption or other clear marker.
- **Checking inherited values when explicit declaration is required.** Inspect the provided namespace for a direct declaration.
- **Forgetting metaclass conflicts with multiple inheritance.** Check compatibility when combining framework bases.
- **Treating a metaclass as a security sandbox.** It validates class structure, not the safety of imported Python code.

## Trace type and metaclass identity for the exam

- Describe the major stages of class creation and the default role of `type`.
- Explain what information a metaclass receives when creating a class.
- Compare metaclasses with `__init_subclass__`, decorators, and dynamic class factories.
- Recognize that incompatible metaclasses can prevent multiple-inheritance class creation.

## Verify class creation separately from instance creation

- A class statement executes a body in a namespace and uses a metaclass to create a class object.
- `type` is the default metaclass, while custom metaclasses specialize class construction.
- A metaclass can inspect direct declarations before making a class available.
- `__init_subclass__` or a decorator may provide a narrower alternative.
- Metaclass validation does not make imported code safe.
