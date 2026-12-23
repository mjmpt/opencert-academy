---
id: pcpp1-l-023
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.12
lang: en
title: Class objects, type(), and inspected metadata
summary: Distinguish a class from its instances, use type() for inspection and dynamic class creation, and read
  class metadata safely.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/datamodel.html
  title: Python data model, metaclasses and class creation
  checked: '2026-12-23'
  expect:
  - By default, classes are constructed using type()
  - The class body is executed in a new namespace
- url: https://docs.python.org/3/library/functions.html#type
  title: Python built-in function type
  checked: '2026-12-23'
  expect:
  - "With one argument, return the type of an object"
  - This is essentially a dynamic form of the class statement
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## An inspection report confuses instance and class metadata

A regional software team maintains a Python service that loads validated job definitions from a controlled configuration file. A deployment review found that the loader treats a class and an instance as interchangeable, so inherited defaults are sometimes reported as locally declared fields. You need to inspect class objects accurately and explain when a class can be constructed dynamically.

## The type function, class objects, and namespaces

### Classes are objects too

An instance is created from a class, and the class itself is an object. In Python, the built-in metaclass `type` is the default constructor for ordinary classes. That gives two useful levels of inspection: `type(worker)` asks what class an instance belongs to, while `type(Worker)` asks what kind of object the class is. For an ordinary class, the latter is `type`.

The relationship is visible in a short Python 3 session:

```python
class Worker:
    region = "west"

worker = Worker()
print(type(worker) is Worker)  # True
print(type(Worker) is type)    # True
print(isinstance(worker, Worker))  # True
```

`isinstance` is usually a better question when checking a value against an expected class or its subclasses. Exact comparison with `type(value) is Worker` excludes subclasses. Use exact type checks only when the distinction is part of the design, such as a serializer with deliberately narrow accepted types.

### The three-argument form of type

The one-argument form returns an object's type. The three-argument form creates a class object. It accepts a class name, a tuple of base classes, and a mapping of class attributes. This is a dynamic counterpart to a `class` statement. It is useful when a system assembles a small class from trusted metadata at runtime, but it does not make arbitrary configuration safe.

```python
def make_record(name, fields):
    namespace = {field: None for field in fields}
    namespace["source"] = "validated-job-catalog"
    return type(name, (), namespace)

JobRecord = make_record("JobRecord", ("owner", "queue"))
job = JobRecord()
job.owner = "platform"
print(JobRecord.__name__)  # JobRecord
print(job.owner)           # platform
```

The empty bases tuple means no explicit base was supplied. Python supplies `object` as the ultimate base. If the class should inherit behavior, pass its base class in the tuple. The namespace provides class attributes, not per-instance initialization. A generated class with class attribute `owner = None` allows an instance assignment to shadow it, but a mutable class attribute would be shared by instances. For normal application models, an explicit class statement or factory function is often clearer and easier to type-check.

### Metadata and attribute lookup

`__name__` identifies the class by its short name. `__qualname__` records a qualified name that can show lexical nesting. `__module__` records the module name associated with the class. These attributes describe the class object. They do not prove that the class came from a trusted source, and values can be changed in many ordinary cases.

The class's `__dict__` exposes its namespace through a read-only mapping proxy. It shows names defined directly on that class, including methods and class attributes. Attribute lookup can also find a name on a base class, so `hasattr(Subclass, "setting")` does not prove that `setting` appears in `Subclass.__dict__`. Use `Subclass.__dict__.get("setting")` when the question is specifically about local declaration. Use ordinary attribute lookup when inherited behavior should count.

Instances have their own attribute lookup rules. A typical instance stores assigned attributes in its own dictionary, but classes using `__slots__` can change this. A class attribute can provide a default that instances read until an instance attribute shadows it. Inspection code should therefore distinguish the class namespace, inherited attributes, and per-instance data instead of treating them as one flat record.

### When metaclasses enter the picture

A metaclass controls class creation. For a standard class, `type` fills that role. A custom metaclass is itself generally defined as a subclass of `type`, then selected with `metaclass=...` in a class header. Python uses it while constructing the class object. A metaclass can validate declared fields, register subclasses, or adjust class metadata at creation time.

Metaclasses affect all classes that use them and can interact with inheritance. They are a broad mechanism, so use simpler tools such as decorators, `__init_subclass__`, or a factory when those meet the requirement. A metaclass is not the same as a base class: the base supplies inherited behavior to instances, while the metaclass supplies behavior involved in creating and managing the class object.

### Comparison

| Need | Appropriate inspection or construction | What it tells you |
|---|---|---|
| Find an instance's class | `type(value)` | The direct runtime class |
| Accept subclasses too | `isinstance(value, Base)` | Whether the value belongs to the class hierarchy |
| Read a direct class declaration | `Class.__dict__.get(name)` | The local class namespace only |
| Include inherited attributes | `getattr(Class, name, default)` | Normal class attribute lookup |
| Build a class from trusted runtime data | `type(name, bases, namespace)` | A new class object |

## Match an object's type to the class definition

The service team receives a list of permitted field names from a reviewed schema. It builds a class, then records metadata for diagnostics. Keep the data source constrained and reject invalid identifiers before class creation. This example demonstrates the runtime API, not a recommendation to turn untrusted text into executable behavior.

```python
import keyword

def build_job_class(name, fields):
    if not name.isidentifier() or keyword.iskeyword(name):
        raise ValueError("invalid class name")
    if any(not field.isidentifier() or keyword.iskeyword(field)
           for field in fields):
        raise ValueError("invalid field name")
    namespace = {field: None for field in fields}
    namespace["schema_version"] = 1
    return type(name, (), namespace)

Job = build_job_class("Job", ["owner", "queue"])
record = Job()
record.owner = "platform"

print(Job.__name__)                      # Job
print(Job.__module__)                    # __main__ when run as a script
print(list(Job.__dict__.keys()))         # includes owner, queue, schema_version
print("owner" in Job.__dict__)           # True
print("__init__" in Job.__dict__)        # False
```

The class inherits its default constructor and other behavior from `object`, so names such as `__init__` may resolve through the base rather than appear in the generated class's own mapping. The listing may include implementation metadata in addition to the declared fields. Production code should not rely on a particular complete key list. Test the specific property the application needs.

To report whether an attribute was declared locally or inherited, inspect the class dictionary and then use normal lookup for the effective value:

```python
class BaseJob:
    priority = "normal"

class NightJob(BaseJob):
    queue = "overnight"

print("priority" in NightJob.__dict__)  # False
print(NightJob.priority)                 # normal
print("queue" in NightJob.__dict__)     # True
```

That distinction fixes the deployment report. The schema audit can list direct declarations, while runtime behavior still resolves inherited defaults. If the audit instead used only `hasattr`, it would label inherited values as fields written in the child class. If it only read `__dict__`, it would miss behavior available through the base class.

## Compare a class namespace with an instance namespace

The [Python class tutorial](https://docs.python.org/3/tutorial/classes.html#class-objects) describes class objects and their attributes. The [type reference](https://docs.python.org/3/library/functions.html#type) gives the one-argument form used for inspection.

```python
class Base:
    version = 1

class Record(Base):
    def __init__(self, name):
        self.name = name

record = Record("R14")
record_type = type(record)
assert record_type is Record
assert Record.__bases__ == (Base,)
assert "version" not in Record.__dict__
assert record.version == 1
assert vars(record) == {"name": "R14"}
print(record_type.__name__)
```

The named class supplies the instance's type. Its own namespace lacks version, which ordinary attribute lookup finds on the base class. The instance dictionary contains name separately. A type audit that lists only the concrete class dictionary will omit inherited members. Use the actual MRO to explain availability rather than equating a missing own entry with an attribute lookup failure.

## Confirm immediate bases separately from inherited members

- **Confusing `type(Class)` with the class's instances.** The default result for an ordinary class is `type`; check instances separately.
- **Using `type(value) is Base` when subclasses are accepted.** Prefer `isinstance` for hierarchy-aware checks.
- **Assuming the class dictionary contains inherited names.** It contains the class's own namespace; use normal lookup for inherited values.
- **Assuming dynamic creation initializes instance fields.** The third argument supplies class namespace entries. Define or inherit an initializer for per-instance setup.
- **Treating metadata as provenance.** Names and module fields are descriptive values, not a security boundary or proof of origin.

## Read type and class attributes for the exam

- Explain why classes are objects and why ordinary classes are instances of `type`.
- Identify the three inputs to the dynamic form of `type()`.
- Distinguish a direct namespace entry from an inherited attribute.
- Choose `isinstance` when subclass instances should be accepted.

## Verify the class object before drawing membership conclusions

- The one-argument form of `type()` inspects an object's class.
- Its three-argument form creates a class from a name, bases, and namespace.
- A class's `__dict__` reveals its direct namespace through a read-only mapping proxy.
- Normal lookup includes inherited attributes, which local namespace inspection does not.
- Metadata helps diagnostics but does not establish trust.
