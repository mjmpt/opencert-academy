---
id: pcpp1-l-010
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.5
lang: en
title: Build subclass-aware constructors with class methods
summary: Use the received class to create instances that preserve a subclass's type and defaults.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/functions.html#classmethod
  title: Built-in Functions, classmethod (Python documentation)
  checked: '2026-12-23'
  expect:
  - A class method receives the class as an implicit first argument
  - If a class method is called for a derived class, the derived class object is passed
- url: https://docs.python.org/3/tutorial/classes.html
  title: Classes (Python tutorial)
  checked: '2026-12-23'
  expect:
  - derived class can override any methods of its base class or classes
  - Each class instance can have attributes attached to it for maintaining its state
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A named constructor returns the wrong concrete type

A fleet monitoring team stores device configuration as JSON snapshots. Engineers currently call a class-specific parser that returns base `Device` objects, even when the input describes a `Router` or `Sensor`. Subclass-only behavior is then lost, and follow-up checks fail. The maintainer needs a named constructor that uses the class through which it was called.

## Class methods, bound classes, and factories

### The class method receiver

An ordinary instance method receives the instance as its first argument. A class method receives a class object instead. The conventional name is `cls`, just as `self` is the convention for an instance method. Python supplies the receiver when code accesses the method through a class or instance, so callers do not pass it manually.

The important inheritance behavior is that a class method called through a derived class receives that derived class. A factory can therefore call `cls(...)` and construct the selected type. This is different from hard-coding `Device(...)`, which always names the base class even if a subclass invoked the method. It is also different from `@staticmethod`, which supplies no class identity at all.

This makes class methods useful for alternate constructors. A normal `__init__` receives the newly created instance and initializes it from its arguments. A class method can accept a representation such as a mapping, CSV row, or environment string, transform it, and call the class constructor with normalized arguments. The method is an alternate route to a valid object, not a replacement for validation in the class's normal construction path.

### Decide whether the operation needs class identity

Use a class method when behavior needs the calling class: constructing subclasses, consulting a class attribute, or returning a class-specific representation. Use an instance method when it needs one existing object's state. Use a static method when it needs neither and all dependencies are explicit. The class method's `cls` parameter should matter to the logic. If the code never reads it, consider a static method or module function.

A subclass may override class attributes such as a device family name or default protocol. Accessing `cls.family` reads the value through the class that invoked the method. This gives inherited constructors a way to honor subclass configuration without duplicating parsing logic. An override can still alter the constructor signature or invariants, so a reusable factory should keep the expected construction contract clear.

| Form | Receiver provided by Python | Subclass-aware construction | Typical use |
|---|---|---|---|
| Instance method | Existing instance | Not a constructor pattern | Update this device's active state |
| Class method | Calling class | Yes, when it calls `cls(...)` | Parse a snapshot into the calling type |
| Static method | None | No automatic class identity | Validate a supplied serial number |

Python's method resolution and inheritance allow a derived class to override methods. A class method participates in that normal lookup. Calling `SpecialDevice.from_mapping(...)` finds the inherited method unless overridden, and binding supplies `SpecialDevice` as `cls`. The method body can then preserve the derived type. This behavior is useful only when construction through derived types is part of the design. Avoid subclassing solely to make a factory seem more flexible.

### Keep parsing separate from trust decisions

Input parsing should normalize representation and reject malformed fields. It does not establish that the sender is trusted or that the device is authorized. A syntactically valid JSON object can still contain an unapproved address or a stale key. Keep authentication, authorization, and operational policy in the appropriate boundary. A class method is a language feature, not a security control.

For durable data, document required keys and defaults. Missing values should not silently become permissive settings. If a subclass changes required fields, override a named parsing method or a validation hook with clear behavior. Avoid catching every exception and converting it to a generic object, because that hides corrupted records and coding defects. Raise a meaningful exception at the parsing boundary and let the caller report the source record safely.

## Construct an instance through an inherited class method

The team accepts mappings containing a device name and address. The base class and two subclasses share a parser. A class attribute selects the default protocol, and subclass construction retains the derived type:

```python
class Device:
    default_protocol = "https"

    def __init__(self, name: str, address: str, protocol: str) -> None:
        if not name.strip() or not address.strip():
            raise ValueError("name and address are required")
        self.name = name.strip()
        self.address = address.strip()
        self.protocol = protocol

    @classmethod
    def from_mapping(cls, data: dict[str, str]) -> "Device":
        try:
            name = data["name"]
            address = data["address"]
        except KeyError as exc:
            raise ValueError(f"missing device field: {exc.args[0]}") from exc
        protocol = data.get("protocol", cls.default_protocol)
        return cls(name, address, protocol)


class Router(Device):
    default_protocol = "ssh"


class Sensor(Device):
    default_protocol = "mqtt"


router = Router.from_mapping({"name": "edge-7", "address": "10.20.4.7"})
sensor = Sensor.from_mapping({"name": "temp-3", "address": "10.20.4.8"})
assert type(router) is Router and router.protocol == "ssh"
assert type(sensor) is Sensor and sensor.protocol == "mqtt"
```

The call to `Router.from_mapping` binds `cls` to `Router`, and the call through `Sensor` binds it to `Sensor`. The inherited parser uses the right default and calls the right constructor. The method raises a clear `ValueError` for a missing key while retaining the original `KeyError` as its cause. The `raise ... from exc` syntax preserves useful debugging context without exposing an unhelpful traceback as the normal user message.

In production, validate that `data` really has the expected mapping shape before indexing it, especially when it comes from decoded JSON. A type hint documents intent but does not validate at runtime. Validate address syntax with a dedicated explicit helper if the format matters. Keep the factory focused on constructing a domain object; do not make it open sockets or make configuration changes as a side effect. Pure construction is easier to retry and test.

### Verify the factory contract

Test each supported subclass, its class default, an explicit protocol override, whitespace handling, and missing keys. Include a direct `Device.from_mapping` case so the base behavior remains covered. If subclass constructors add required arguments, the common factory shown above may no longer fit. In that case, override the class method or define a stable construction hook, then test the contract for every concrete type.

Do not compare only printed representations. Assert the resulting type and important attributes. A base-instance result can print the same fields as a router while lacking router methods and invariants. Also avoid relying on `isinstance` alone if the exact concrete class is essential to the workflow; in the example, checking `type(router) is Router` explicitly confirms the factory preserved that type.

Class methods can also be called from an instance, but the instance itself is ignored except for its class. Prefer calling a factory through the intended class to communicate that no preexisting object is being modified. When reading unfamiliar code, remember that `cls` is supplied by method binding; it is not an ordinary required caller argument.

## Exercise an alternate constructor through a derived class

The [Python classmethod reference](https://docs.python.org/3/library/functions.html#classmethod) explains that a class method receives the class as its implicit first argument. The fixture uses that binding when normalizing exported data into instances.

```python
class Reading:
    def __init__(self, code):
        self.code = code

    @classmethod
    def parse(cls, raw):
        return cls(raw.strip())

class Reviewed(Reading):
    def label(self):
        return f"reviewed:{self.code}"

sample = Reviewed.parse(" R14 ")
assert type(sample) is Reviewed
assert sample.label() == "reviewed:R14"
assert type(Reading.parse(" R16 ")) is Reading
print(sample.label())
```

The subclass inherits the factory and receives Reviewed as cls. Constructing the object through cls preserves the caller's concrete type. Replacing cls with Reading would still normalize the field but would create the wrong type for the subclass caller. Check both the data value and the available derived behavior when reviewing an inherited constructor.

## Preserve subclass behavior in alternate constructors

- **Hard-coding the base class in a factory.** `Device(...)` discards the subclass requested by the caller. Use `cls(...)` when subclass-preserving construction is intended.
- **Using `@staticmethod` for a subclass-aware factory.** A static method has no automatically supplied class. Use `@classmethod` and accept `cls`.
- **Treating a type hint as runtime validation.** Check untrusted decoded data explicitly before using its fields.
- **Swallowing parsing errors.** Raise a specific failure with useful context so corrupt input does not become a plausible but incomplete object.
- **Ignoring subclass constructor differences.** Keep a common constructor contract or override the factory where the subclass needs different arguments.

## Trace the cls parameter for the exam

- Identify `cls` as the implicit first argument of a class method.
- Explain why an inherited class method receives the derived class when invoked through it.
- Choose a class method for an alternate constructor that should preserve subclass identity.
- Distinguish class-level construction from state changes on an existing instance.

## Verify object value and concrete type

- A class method receives the class object through which it was called.
- `cls(...)` can create the requested subclass from shared parsing logic.
- Class methods are useful for alternate constructors and class-dependent behavior.
- Static methods receive no implicit class or instance argument.
- Validate external data separately from the mechanics of class method binding.
