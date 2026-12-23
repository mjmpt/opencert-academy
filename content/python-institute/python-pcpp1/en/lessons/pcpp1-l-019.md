---
id: pcpp1-l-019
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.10
lang: en
title: Identity, equality, and safe object comparisons
summary: Distinguish shared references from equal values when reviewing Python state and cache behavior.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/datamodel.html#objects-values-and-types
  title: Objects, values and types (Python)
  checked: '2026-12-23'
  expect:
  - Every object has an identity, a type and a value
  - The is operator compares the identity of two objects
- url: https://docs.python.org/3/library/copy.html
  title: copy module (Python)
  checked: '2026-12-23'
  expect:
  - Assignment statements in Python do not copy objects
  - A shallow copy constructs a new compound object
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A cache treats equal records as if they were identical objects

A monitoring vendor runs a Python 3 service that stores parsed alert records in a cache. A new deduplication check uses `is` to decide whether two records represent the same alert. The check works in a small test but misses equivalent records created by separate JSON responses. The on-call engineer needs to distinguish object identity from value equality and choose a stable comparison for the alert key.

## Identity, equality, and mutable object comparisons

### Identity, type, and value

Every Python object has an identity, a type, and a value. Identity is the object's persistent identity during its lifetime. Type determines which operations it supports. Value is the represented data. Two variables can refer to one object, or they can refer to separate objects whose values compare equal. These are different relationships and code should test the relationship it actually needs.

Assignment binds a name to an object. It does not duplicate that object. If a parsed mapping is assigned to two names, both names refer to the same mapping. A mutation through either name is visible through the other. The `is` operator asks whether two references identify the same object. The `==` operator asks whether the objects compare equal according to their type's equality behavior. For dictionaries, equality compares key and value contents, not object identity.

`id(obj)` returns an integer representing identity. Treat it as a diagnostic, not as a persistent identifier or business key. In CPython it is currently a memory address, but that is explicitly an implementation detail. Objects may cease to exist, and an implementation may reuse an identity value later. For application comparisons, use `is` for singleton identity checks such as `value is None`, and use `==` for values.

### Mutability and surprising identity

Lists and dictionaries are mutable. A change to a shared mutable object can affect every name that refers to it. Integers and strings are immutable, so an operation that appears to change a value actually produces or binds a value without mutating the old object. Python implementations may reuse immutable objects with equal values. Therefore, do not infer equality or inequality from whether two small integers or strings happen to be identical.

A container's mutability does not make all objects reachable from it mutable, and an immutable container can still refer to mutable children. A tuple that contains a list cannot replace its own list reference, but the list itself can still change. Think about the identity and mutability of each level in a structure, rather than labeling the whole structure simply mutable or immutable.

### Choosing a comparison

Use identity when the program intentionally uses one particular object as a sentinel or token. `None` is the common case. Use value equality for records, identifiers, configuration values, and data returned by parsers. If a domain object has custom equality, read or define that contract carefully. Equality can mean selected fields match, and it may not imply that every field is identical.

Do not use `is` with a literal to test a value. For example, `status is 'ready'` relies on object identity and can behave differently depending on how objects were created and on the Python implementation. The reliable value comparison is `status == 'ready'`. Conversely, `value == None` invokes equality behavior that can be customized. `value is None` directly expresses the sentinel test.

### Copying as a separate question

A comparison does not create a copy. If the service needs an independent working record, decide explicitly whether to copy and at what depth. A shallow copy separates the outer container but keeps references to its children. A deep copy recursively copies contained objects where supported. Neither operation automatically defines what an alert record means or which fields make alerts equivalent.

## Compare equal values originating from different objects

The engineer reproduces the issue with two independently parsed dictionaries. The dictionaries have the same content but distinct identities. Equality is appropriate for a simple value comparison; production deduplication should use a stable, explicit key so unrelated metadata does not accidentally change the result.

```python
import json

first = json.loads('{"site": "west", "code": 503}')
second = json.loads('{"site": "west", "code": 503}')

print(first == second)  # True: mapping values compare equal
print(first is second)  # False: separate objects

alias = first
print(alias is first)  # True: assignment made another binding
alias["acknowledged"] = True
print(first["acknowledged"])  # True: both names reach the same mapping
```

A production deduplication key can state the domain rule directly. The following example considers a site and code sufficient for this service's alert identity. That is a local design decision, not a universal definition of equality.

```python
def alert_key(record):
    return record["site"], record["code"]

seen = set()
for record in (first, second):
    key = alert_key(record)
    if key in seen:
        print("duplicate", key)
    else:
        seen.add(key)
```

The explicit tuple key makes the comparison readable and hashable because it contains strings and an integer. It also avoids depending on dictionary identity. Validate or normalize incoming fields before using them as keys if the upstream format permits inconsistent casing, missing values, or alternate numeric representations. A key is only useful when its field selection matches the business definition and is applied consistently.

The engineer adds narrow tests for both relationships. Tests should construct fresh mutable objects so they do not depend on interpreter caching or test order.

```python
def test_equal_records_are_not_required_to_be_identical():
    a = {"site": "west", "code": 503}
    b = {"site": "west", "code": 503}
    assert a == b
    assert a is not b


def test_aliases_share_mutations():
    a = {"labels": []}
    b = a
    b["labels"].append("urgent")
    assert a["labels"] == ["urgent"]
```

For debugging, print a meaningful key and a small set of values. Logging `id()` can help demonstrate aliasing during a local investigation, but it does not help operators correlate records across process restarts. Never persist it as a record ID or expose it as a stable external reference. A business identifier should come from the source system or from a deliberate key-generation strategy.

## Comparison table

| Question | Appropriate test | Typical use | What it does not establish |
|---|---|---|---|
| Are these references to the same object? | `a is b` | Sentinel or alias check | That two separate records have equal data |
| Do these objects compare equal? | `a == b` | Value-based record comparison | That they are the same mutable object |
| Do these records represent one alert? | Explicit domain key | Deduplication | Identity of the Python containers |
| What identity does this object have now? | `id(a)` for diagnostics | Local debugging | A durable or portable identifier |

## Detect a sentinel without confusing it with equal data

The [Python comparison reference](https://docs.python.org/3/reference/expressions.html#is-not) defines identity using object identity rather than value equality. The fixture uses a unique object to represent missing data and two equal lists to distinguish that protocol from a data comparison.

```python
missing = object()
first = ["R14"]
second = ["R14"]
alias = first
settings = {"tickets": first}

assert first == second and first is not second
assert alias is first
assert settings.get("absent", missing) is missing
assert settings.get("tickets", missing) is first
print(first == second, alias is first)
```

The sentinel is a unique object whose identity distinguishes absence from any stored value. Two lists with equal elements can remain independently mutable. An alias preserves identity even when the object changes. Test with a present value such as an empty list if emptiness also carries policy meaning, since substituting a truth test would merge absence with valid empty data.

## Select identity only for sentinel or ownership questions

- **Using `is` for strings or numbers.** Compare values with `==`; implementation reuse of immutable objects is not an application contract.
- **Assuming assignment creates a backup.** It creates another binding. Use an intentional copy or serialization boundary when an independent snapshot is required.
- **Using dictionary equality as the whole deduplication policy.** Extra metadata can make equal alerts compare unequal. Define the fields that express domain identity.
- **Treating `id()` as a record key.** Its value is meaningful only for an object's lifetime and is not portable across runs.
- **Testing only one object reference.** Include separate-but-equal objects and aliases in tests to expose both cases.

## Read identity and equality results for the exam

- Explain the difference between object identity and value equality.
- Choose `is` for `None` checks and `==` for ordinary value comparisons.
- Recognize that assignment creates a binding rather than a copy.
- Avoid relying on identity behavior of immutable literals.

## Test aliases and separately constructed values

- An object has identity, type, and value; these describe different properties.
- `is` checks identity while `==` checks type-defined equality.
- Assignment adds a reference and does not duplicate a mutable object.
- Use explicit domain keys when application behavior requires record deduplication.
- `id()` is a debugging aid, not a durable identifier.
