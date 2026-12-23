---
id: pcpp1-l-009
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.5
lang: en
title: Keep record validation independent with static methods
summary: Place reusable record checks on a class when they need no instance or class state.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/functions.html#staticmethod
  title: Built-in Functions, staticmethod (Python documentation)
  checked: '2026-12-23'
  expect:
  - A static method does not receive an implicit first argument
  - A static method can be called either on the class
- url: https://docs.python.org/3/tutorial/classes.html
  title: Classes (Python tutorial)
  checked: '2026-12-23'
  expect:
  - Each class instance can have attributes attached to it for maintaining its state
  - Class instances can also have methods
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A validation rule needs no service instance

A regional utility receives meter readings from several collection systems. A support ticket reports that malformed readings reached the import queue because each caller performed a slightly different check. The Python maintainer wants one visible validation rule beside the reading model, while keeping the rule independent of any particular reading object.

## Static methods and unmapped receiver arguments

### Choose the method from the data it needs

An instance method is appropriate when an operation reads or changes a particular object's attributes. Python passes that instance as the first argument, conventionally named `self`. A class method receives the class object as its first argument, conventionally named `cls`. A static method receives neither automatically. Its declared parameters are only the values supplied by the caller.

The distinction is about the method's inputs, not about how important the operation is. A unit conversion, checksum check, or syntax validator can be a static method when it needs only explicit values. A factory that must construct the calling class is usually a class method. A method that reads an instance's configured meter identifier should remain an instance method because it depends on object state.

The `@staticmethod` decorator makes a function stored in the class behave without instance binding. Calling it through either `Reading.valid_code(...)` or `sample.valid_code(...)` passes the explicit argument unchanged. Calling through an instance does not secretly supply that instance. This lets a class group a rule with the data concept it supports without pretending the rule operates on one record.

### Keep validation pure and explicit

A small validation function is easier to reuse when its inputs and output are visible. A static method can express that relationship while keeping the helper in the class namespace. It can be called from a constructor, an importer, a test, or a command-line process. It should not rely on hidden mutable class state, global configuration, or `self`.

Static methods are not automatically safer or more reusable than module functions. Use one when the rule is meaningfully part of the class's vocabulary. If unrelated modules need the rule and the class does not own the concept, a module-level function may communicate ownership better. The decorator does not enforce purity. The function can still read globals, perform I/O, or mutate passed objects. Those choices remain design decisions.

The class body is a namespace and a place to define attributes and methods. The Python tutorial explains that instances carry their own attributes and methods are defined by their class. A static method is a class attribute with special descriptor behavior that avoids inserting an implicit receiver during access. That distinction explains why a method can be colocated with a class yet have no dependency on its instances.

### Compare the three method forms

| Method form | Implicit first argument | Best fit | Example responsibility |
|---|---|---|---|
| Instance method | Instance, often `self` | Needs one object's state | Format this meter's reading with its unit |
| Class method | Class, often `cls` | Needs class identity or class-level configuration | Build the calling record type from imported fields |
| Static method | None | Uses explicit values only | Check whether a supplied code has valid syntax |

Do not select a static method merely because it lacks `self` today. If the operation is expected to vary by subclass, class-level settings, or construction type, a class method may be the better interface. Conversely, adding `cls` without using the class object creates a misleading dependency. The method signature should describe what the operation truly needs.

## Run the same predicate through class and instance

The importer accepts meter codes in the form `MTR-` followed by six digits. Validation must run before a row is queued. The following program uses a static method for syntax and an instance method for a configured meter's label:

```python
class MeterReading:
    prefix = "MTR-"

    def __init__(self, meter_code: str, value: float) -> None:
        if not self.valid_code(meter_code):
            raise ValueError(f"invalid meter code: {meter_code}")
        self.meter_code = meter_code
        self.value = value

    @staticmethod
    def valid_code(code: str) -> bool:
        return (
            isinstance(code, str)
            and code.startswith("MTR-")
            and len(code) == 10
            and code[4:].isdigit()
        )

    def display_label(self) -> str:
        return f"{self.meter_code}: {self.value:.1f} kWh"


assert MeterReading.valid_code("MTR-004219")
assert not MeterReading.valid_code("MTR-42")
reading = MeterReading("MTR-004219", 18.5)
assert reading.display_label() == "MTR-004219: 18.5 kWh"
```

First, the class-level call checks a candidate string before any object exists. Python does not pass `MeterReading` or a new instance into `valid_code`; the one explicit argument is `code`. Second, construction calls the same rule and raises `ValueError` for invalid input. Third, `display_label` uses `self` because it reads the reading's stored code and value. The design makes the dependency visible in each signature.

For a batch import, call `MeterReading.valid_code(raw_code)` before parsing the numeric value or opening a database transaction. Invalid input can be logged with its source row number and rejected without constructing a partial object. Keep the validator focused on syntax. Range checks such as a permitted operating threshold may depend on utility policy and should use an explicitly supplied policy value or a suitable domain object rather than silently reaching into global settings.

### Make rejection behavior predictable

Decide whether a helper returns a boolean or raises an exception. A predicate such as `valid_code` naturally returns `True` or `False`, so its name reads as a question. A parsing factory may instead raise `ValueError` because it promises a usable result or a clear failure. Avoid mixing both conventions in one method, such as returning `False` for one invalid input and raising for another without a documented reason.

If the input contract is stricter than `str`, keep the explicit type test. Without it, an object that happens to expose a compatible method might be accepted. If duck typing is intentional, remove the test and document the expected protocol. Neither choice is created by `@staticmethod`; the decorator only controls binding.

Tests should cover valid and invalid boundaries: wrong prefix, too few digits, extra suffix, non-string input, and valid leading zeroes. A leading zero is significant in an identifier, so converting the code to an integer would destroy information. Test through the public class API and through construction because both are supported paths. Avoid tests that inspect the decorator object itself when behavior is what matters.

## Keep an unbound limit predicate independent of instances

The [Python staticmethod reference](https://docs.python.org/3/library/functions.html#staticmethod) specifies that a static method receives no implicit first argument and can be accessed through either a class or instance. This fixture uses an explicit input and limit.

```python
class Quota:
    @staticmethod
    def allowed(value, limit):
        return 0 <= value <= limit

assert Quota.allowed(4, 4)
assert not Quota().allowed(5, 4)
assert not Quota.allowed(-1, 4)
print(Quota.allowed(4, 4))
```

The call behaves the same when looked up through an instance, because the descriptor does not insert the instance into the function arguments. The method is associated with quota validation but gets its relevant data from explicit parameters. Test both neighboring values around the upper threshold. If a later rule needs the object's configured limit, choose an instance method or pass the configuration intentionally. What makes the choice visible is whose state the operation needs.

## Do not force a state dependency into a pure check

- **Leaving `self` in the signature.** A static call would then require a spurious first value. Remove the receiver if the method needs no instance.
- **Using `cls` in a static method.** Python will not supply it. Choose `@classmethod` if the method needs the calling class.
- **Reading instance attributes from a static method.** Pass the required value explicitly or make the operation an instance method.
- **Putting unrelated helpers on a class.** Keep a general-purpose function at module scope when the class does not own its meaning.
- **Treating a static method as pure by definition.** Review global access, I/O, and mutation separately; the decorator does not prohibit them.

## Identify static methods from call behavior

- Recognize that a static method has no automatically supplied receiver.
- Select a static method for logic that uses explicit arguments without instance or class state.
- Distinguish a static validator from an instance operation that reads `self`.
- Predict why both class-level and instance-level access can call a static method.

## Check callable inputs and type contracts

- Static methods keep class-related helpers grouped without implicit binding.
- Their parameters contain only values supplied by the caller.
- Instance methods use `self` when they need one object's attributes.
- Class methods use `cls` when behavior depends on the calling class.
- A decorator does not enforce purity, validation policy, or safe input handling.
