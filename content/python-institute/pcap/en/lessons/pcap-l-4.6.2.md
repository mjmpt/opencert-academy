---
id: pcap-l-4.6.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.6.2]
lang: en
title: "Flexible and safe initialization patterns"
summary: "Default arguments, keyword and keyword-only parameters, and the safe pattern for mutable defaults in constructors."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "The Python Tutorial: More Control Flow Tools"
    checked: 2026-12-23
    expect: ["The default value is evaluated only once", "This makes a difference when the default is a mutable object such as a list, dictionary, or instances of most classes", "Keyword-Only Arguments"]
  - url: https://docs.python.org/3/library/dataclasses.html
    title: "dataclasses: Data Classes"
    checked: 2026-12-23
    expect: ["Python stores default member variable values in class attributes", "Mutable default values"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two constructor calls accidentally share configuration

A hotel booking system creates `Booking` objects. The constructor accepts a guest name, a room number and an optional list of extra services, such as breakfast or parking. A developer writes `def __init__(self, guest, room, extras=[]):`. In a test, the first booking adds breakfast. The second booking, for a different guest, shows breakfast too, even though nobody asked for it. A reviewer says that the default list is shared by every booking that uses the default.

Python offers several ways to write flexible constructors. Some of them are safe, and one of them causes exactly this bug. This lesson covers default arguments, keyword and keyword-only parameters, and the safe pattern for a default that must be a list or a dictionary.

## Defaults, validation, and flexible signatures

### Default argument values

The tutorial explains that a parameter can have a default value. When the caller omits that argument, the default is used. The default is written in the function header, as in `def f(a, L=[]):`.

The tutorial gives one crucial rule: the default value is evaluated only once. The default is computed when the function is defined, not each time the function is called. This makes a difference when the default is a mutable object, such as a list, a dictionary, or an instance of most classes.

The tutorial's example shows the effect. A function with a default list accumulates values across calls, because every call uses the same list object. The booking bug has exactly this cause.

### The safe pattern: None as a sentinel

The safe way to write a mutable default is to use `None` as the default, then create the mutable object inside the function body. Each call that omits the argument receives a new list. This pattern works for any constructor.

```python
def __init__(self, guest, room, extras=None):
    self.extras = [] if extras is None else list(extras)
```

The check uses `is None`, because an empty list passed by the caller must still be accepted as a value. Copying with `list(extras)` also protects the caller's list from later changes.

### Keyword arguments and keyword-only parameters

Callers can pass arguments by name. The tutorial describes keyword arguments, and it covers special parameters, including positional-only and keyword-only parameters. A parameter after a bare `*` in the header is keyword-only, so the caller must write its name.

Keyword-only parameters make a constructor easier to read. The call `Booking("Ana", 12, extras=["parking"])` shows the purpose of each value. A rule such as `def __init__(self, guest, room, *, extras=None):` also prevents a positional list from being passed by mistake.

### Initialization that checks its input

A flexible constructor should also be safe. Check the values that a caller can get wrong, such as a room number that must be positive. Raise an exception with a clear message instead of storing an invalid value. Combining defaults with checks makes the object valid from the moment it exists.

## Validate constructor arguments before storing state

The next example shows the bug and the fix side by side. The buggy class uses a mutable default. The fixed class uses `None` and a keyword-only parameter.

```python
class BuggyBooking:
    def __init__(self, guest, room, extras=[]):
        self.guest = guest
        self.room = room
        self.extras = extras

    def add(self, service):
        self.extras.append(service)


first = BuggyBooking("Ana", 12)
first.add("breakfast")
second = BuggyBooking("Ben", 14)

print(second.extras)
print(first.extras is second.extras)


class Booking:
    def __init__(self, guest, room, *, extras=None):
        if room <= 0:
            raise ValueError("room must be positive")
        self.guest = guest
        self.room = room
        self.extras = [] if extras is None else list(extras)

    def add(self, service):
        self.extras.append(service)


a = Booking("Ana", 12)
a.add("breakfast")
b = Booking("Ben", 14, extras=["parking"])

print(a.extras)
print(b.extras)
print(a.extras is b.extras)
```

The output is:

```text
['breakfast']
True
['breakfast']
['parking']
False
```

Step by step:

1. `BuggyBooking.__init__` has the default `extras=[]`. Python creates that one list when the function is defined.
2. `first` and `second` both store the same default list in `self.extras`.
3. `first.add("breakfast")` changes that shared list, so `second.extras` also shows `breakfast`.
4. `first.extras is second.extras` returns `True`, which confirms one shared object.
5. In the fixed class, `extras` has the default `None`, and the body creates a new list for each object.
6. The keyword-only marker `*` forces `extras` to be passed by name, as in `extras=["parking"]`.
7. The two objects now have separate lists, and the identity check returns `False`.

### Comparison table

| Pattern | Default object | Shared between calls | Safe for mutable values |
|---|---|---|---|
| `extras=[]` in the header | One list, made at definition | Yes | No |
| `extras=None` then `[]` in the body | A new list per call | No | Yes |
| `*` before `extras` | Keyword-only, no positional use | Depends on default | Improves clarity |

### Choosing between defaults, keyword-only parameters and checks

Each tool answers a different question. A default answers "what if the caller omits this value?". A keyword-only parameter answers "how must the caller name this value?". A check answers "is this value acceptable?". A good constructor uses all three where they fit, and it keeps each one simple.

For example, a room number might have no default, because a booking without a room is invalid. Extras can have a default of `None`, because many bookings have none. The room check belongs in the body, because only the constructor knows the rule. A reviewer can read the header and see which values are required, which are optional and which must be named.

The order of the work in the body also matters. Check the required values first, then build the mutable objects. This way an invalid call does not create half-built state that a later line must clean up.

## Compare an omitted queue with a caller-provided queue

The [default arguments example](https://docs.python.org/3/tutorial/controlflow.html#default-argument-values) uses `None` as a sentinel for a fresh list. Adapt the documented default pattern to an initializer whose callers supply a named size limit and optional initial jobs.

```python
class Queue:
    def __init__(self, *, limit, jobs=None):
        if limit < 1:
            raise ValueError("limit must be positive")
        self.limit = limit
        self.jobs = [] if jobs is None else list(jobs)

one = Queue(limit=4)
empty_seed = []
two = Queue(limit=4, jobs=empty_seed)
one.jobs.append("scan")
two.jobs.append("load")
assert one.jobs == ["scan"]
assert empty_seed == []
assert two.jobs == ["load"]
print(one.jobs, two.jobs)
```

The star makes the options keyword-only, so callers must say which value sets the limit. Saving a fresh top-level list for caller input is an explicit ownership decision. A team that instead intends a shared queue would use a different design and a different test. Here each caller can start with an empty list without accidental cross-instance writes. Exercise an invalid size and confirm that initialization raises before exposing an accepted configuration. Also test a call with a nonempty seed so the copy preserves the starting items.

## Use a fresh collection when no caller list is provided

- **Using a mutable literal as a default.** The default object is shared by every call that omits the argument. Use `None` and create the object in the body.
- **Testing the sentinel with `if not extras`.** An empty list passed by the caller is also falsy, so it would be replaced. Use `is None`.
- **Storing the caller's list directly.** Later changes by the caller then change the object. Copy the list with `list(extras)` when the object must own its data.
- **Assuming keyword-only means optional.** A keyword-only parameter can still be required when it has no default.
- **Forgetting the error check.** A flexible constructor that accepts any value can create invalid objects. Check values early.

## Trace defaults, validation, and flexible signatures for the exam

- Explain why a mutable default is shared across calls, and predict the result of a short sequence of calls.
- Rewrite a constructor with a mutable default using `None` as the sentinel.
- Read a header with `*` and decide which arguments must be passed by name.
- Predict whether two objects share a list after a constructor call.

## Review the defaults, validation, and flexible signatures contract

- A default argument value is evaluated once, when the function is defined.
- A mutable default is shared by every call that uses it.
- Use `None` as the default and create the mutable object in the body.
- Keyword-only parameters, after a bare `*`, make calls clearer and safer.
- Validate arguments in the constructor so that invalid objects are not created.
