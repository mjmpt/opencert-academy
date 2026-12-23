---
id: pcpp1-l-003
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.2
lang: en
title: Make domain objects behave like Python values
summary: Implement comparison, conversion, and readable representations with consistent special methods.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/datamodel.html#object.__lt__
  title: 'Python Data Model: Special Method Names'
  checked: '2026-12-23'
  expect:
  - "rich comparison"
  - Called by str(object)
- url: https://pythoninstitute.org/pcpp1-32-101-exam-syllabus
  title: PCPP1-32-101 Exam Syllabus
  checked: '2026-12-23'
  expect:
  - Perform Python core syntax operations
  - comparison
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A quantity object needs value-style comparison

A laboratory tracks calibrated pressure gauges in a Python inventory service. Operators sort a report by calibration date, compare a gauge with an expected reading, and print a concise ticket summary. The existing class stores the right values, but comparisons fall back to identity and output contains an unhelpful object address. The team needs operators and built-ins to express the domain rules without adding special-case helper calls throughout the application.

## Special methods and unsupported operand types

### Syntax operations are protocols

Python syntax such as `a == b`, `abs(x)`, `int(x)`, `str(x)`, and `x < y` is implemented through a type's data model. A class opts into behavior by defining the relevant special method, conventionally named with double underscores at both ends. These methods are often called special methods. The syllabus also calls them magic methods. They are ordinary methods in the class definition, but the interpreter gives particular names a protocol meaning.

The method should represent a stable semantic rule for the object. If a pressure reading is an immutable value, equality can compare its normalized numeric value and unit. If a gauge is an entity with a unique serial number, equality may instead compare that identity. Choose one rule and document it. Mixing value equality with identity-based hashing can break dictionaries and sets, so equality design affects more than one operator.

### Comparison methods

Rich comparison methods include `__lt__` for `<`, `__le__` for `<=`, `__eq__` for `==`, `__ne__` for `!=`, `__gt__` for `>`, and `__ge__` for `>=`. Python does not require the results to be Boolean, although application code should normally return `True` or `False`. Comparisons may be chained, and sorting relies on a coherent ordering relation. Implement only comparisons that have a meaningful definition.

An operation with an unsupported operand type should not claim a result. Returning the singleton `NotImplemented` lets Python consider the other operand's reflected comparison or use its fallback. It is not the same as raising `NotImplementedError`, and it should not be tested as a truth value. For equality, the default behavior is identity-oriented. A custom `__eq__` should make the intended value comparison explicit.

When a class defines equality but leaves hashing untouched, Python generally makes its instances unhashable. That safeguard avoids using equal objects as distinct dictionary keys under an inconsistent hash contract. If objects are immutable and equality is based on immutable fields, a compatible hash may be provided. Do not define a hash derived from mutable fields, because changing the hash after insertion can make an object effectively unreachable in a set or dictionary.

### Numeric and conversion methods

Unary numeric behavior includes `__abs__`, `__neg__`, `__pos__`, and `__invert__`. Binary operations such as `+` use methods such as `__add__`; reflected methods such as `__radd__` may be considered when the left operand cannot handle the right operand. The method should preserve domain meaning. Adding two measurements can be valid if units match, while adding a measurement to a text label is not.

`__int__` supports `int(value)`, while `__float__` supports `float(value)`. These conversions should return the requested built-in type and should not silently discard information unless the conversion contract makes that loss clear. `__index__` has a narrower role: it represents a lossless integer value used by operations such as slicing and `hex()`. A rounded measurement is not a suitable index. Use `__index__` only where the domain value truly behaves as an integer.

Unsupported arithmetic should return `NotImplemented`, which gives Python a chance to invoke the other operand's implementation. Avoid returning an arbitrary sentinel or raising an exception for every unfamiliar type. Conversely, do raise a clear exception for invalid data of an otherwise supported type, such as a measurement with an incompatible unit if the API defines that as a caller error.

### Text and diagnostic representations

`__str__` defines the readable form used by `str()` and `print()`. `__repr__` is aimed at developers and should be unambiguous and useful in logs or an interactive session. A concise ticket line might include serial number and current reading. A representation should avoid exposing secrets or credentials; logs often have a wider audience and longer retention than the immediate user interface.

Formatting is a separate protocol. `__format__` can define the behavior of `format(value, spec)` and formatted string expressions. A class should not invent format codes casually. If no custom formatting is needed, the default formatting behavior is often enough. Keep representation methods fast and side-effect free because logging, debugging, and error handling may call them when the system is already under pressure.

| Method | Syntax or built-in | Practical contract |
|---|---|---|
| `__eq__` | `left == right` | Compare the fields that define value equality |
| `__lt__` | `left < right`, sorting | Define a consistent ordering where one exists |
| `__abs__` | `abs(value)` | Return the non-negative magnitude |
| `__int__` | `int(value)` | Return an integer conversion with clear precision semantics |
| `__index__` | slicing, `hex(value)` | Return a lossless integer representation |
| `__str__` | `str(value)`, `print(value)` | Return readable text, not a debugging dump |

## Compare objects through Python syntax

The inventory stores a pressure reading in kilopascals as a decimal-like integer count of tenths. The example uses integers so that the comparison and absolute value rules are exact. A production system that accepts fractional input could use `decimal.Decimal` and should define rounding at its input boundary.

```python
class Pressure:
    def __init__(self, tenths_kpa):
        if not isinstance(tenths_kpa, int):
            raise TypeError("tenths_kpa must be an int")
        self.tenths_kpa = tenths_kpa

    def __eq__(self, other):
        if not isinstance(other, Pressure):
            return NotImplemented
        return self.tenths_kpa == other.tenths_kpa

    def __lt__(self, other):
        if not isinstance(other, Pressure):
            return NotImplemented
        return self.tenths_kpa < other.tenths_kpa

    def __abs__(self):
        return Pressure(abs(self.tenths_kpa))

    def __int__(self):
        return self.tenths_kpa // 10

    def __str__(self):
        whole, fraction = divmod(abs(self.tenths_kpa), 10)
        sign = "-" if self.tenths_kpa < 0 else ""
        return f"{sign}{whole}.{fraction} kPa"

    def __repr__(self):
        return f"Pressure({self.tenths_kpa})"

readings = [Pressure(1023), Pressure(998), Pressure(1010)]
print(sorted(readings))
print(abs(Pressure(-1023)))
print(int(Pressure(1023)))
print(Pressure(1023) == Pressure(1023))
print(Pressure(1023) == 1023)
```

The first call sorts by the stored tenths value because `sorted()` needs ordering comparisons. The comparison method returns `NotImplemented` for an integer, so the class does not pretend that the integer uses the same unit representation. Python then follows its comparison fallback, and the final equality expression evaluates false. The reading prints as `102.3 kPa`; `int()` deliberately truncates toward zero to whole kilopascals through integer division. That conversion is lossy, so code that needs exact reporting should use the original reading or a decimal representation.

Before deploying this class, consider whether an invalid type should compare false or raise at a higher-level API boundary. `NotImplemented` is the protocol signal for an operation the type does not implement, not a general validation response. Also consider defining `__le__`, `__gt__`, and `__ge__` if callers need all comparisons. Do not assume that writing `__lt__` automatically creates every other ordering operator. Tests should include negative values, equal values, unsupported types, and the string shown in audit records.

### Choosing a domain contract

The example treats each `Pressure` instance as an immutable value for the moment, but its attribute remains assignable. A stronger implementation can use a frozen dataclass or a read-only property. If a mutable instance participates in equality, avoid using it as a hash key. If the inventory instead needs a gauge entity, compare serial numbers and expose the pressure separately. This distinction prevents a recalibrated gauge from appearing to become a different entity merely because its measurement changed.

Keep operator overloads unsurprising. A reader encountering `abs(reading)` should expect magnitude. A reader encountering `reading + offset` should know whether the offset shares the same unit and scale. If an operation is not natural, a named method such as `convert_to()` may be clearer than syntax overload. Special methods make a class integrate with Python; they do not excuse an ambiguous model.

## Establish a quantity comparison that rejects unrelated types

The [Python data model's rich comparison methods](https://docs.python.org/3/reference/datamodel.html#object.__lt__) specify special method dispatch and the use of `NotImplemented` for unsupported operands. The example uses two quantity objects with equal counts but distinct identities.

```python
class Quantity:
    def __init__(self, units):
        self.units = units

    def __eq__(self, other):
        if not isinstance(other, Quantity):
            return NotImplemented
        return self.units == other.units

first = Quantity(5)
second = Quantity(5)
assert first == second and first is not second
assert Quantity.__eq__(first, 5) is NotImplemented
assert first != 5
assert Quantity.__hash__ is None
print(first == second)
```

Returning the singleton lets Python apply the rest of the comparison protocol. The equality operator itself produces false for the integer fixture. The explicit method call exposes the protocol result before fallback. Because the class defines equality and no hash, Python marks its instances unhashable. That fits this fixture's mutable quantity field. If the record becomes a hash key, define a stable equality and hash contract together and test distinct equal instances.

## Keep equality and hashing contracts aligned

- **Returning `False` for every unfamiliar operand.** Return `NotImplemented` when the type does not implement that operand pairing, so Python can try the other side.
- **Defining equality without considering hashing.** Immutable value objects need a compatible hash if they are intended as mapping keys; mutable values should generally remain unhashable.
- **Assuming one comparison method supplies all ordering.** Implement the operations the public contract promises, or use a documented helper such as `functools.total_ordering` when appropriate.
- **Making `int()` silently round.** State whether conversion truncates, rounds, or is forbidden when precision would be lost.
- **Putting operational secrets in `__repr__`.** Diagnostic output can enter tickets and logs, so include only fields safe for that audience.

## Trace operator dispatch for the exam

- Match comparison operators with their special method names and operand roles.
- Distinguish `__int__` from the lossless integer protocol provided by `__index__`.
- Explain how `NotImplemented` allows reflected or fallback behavior.
- Identify the distinct user-facing and diagnostic purposes of `__str__` and `__repr__`.
- Evaluate whether the chosen equality rule is consistent with object mutability and hashing.

## Check unrelated types and equal-looking values

- Special methods connect Python syntax and built-ins to class-defined behavior.
- Rich comparisons should implement a coherent domain rule and handle unsupported operands deliberately.
- Numeric conversion methods need explicit precision semantics.
- `NotImplemented` is a protocol result that enables Python's dispatch behavior.
- Readable output and developer representations serve different audiences.
- Equality, mutability, and hashing must be designed together.
