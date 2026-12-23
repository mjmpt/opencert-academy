---
id: pcap-l-4.2.1b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.2.1]
lang: en
title: "Shared mutable class attributes and how to avoid them"
summary: "Why a list or dictionary in the class body is shared by every object, how the bug appears in a review, and how to give each object its own container."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Class and Instance Variables", "class variable shared by all instances"]
  - url: https://docs.python.org/3/reference/datamodel.html
    title: "The Python Language Reference: Data model"
    checked: 2026-12-23
    expect: ["A class has a namespace implemented by a dictionary object", "the attribute search continues in the base classes"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["class variable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two worker logs unexpectedly share rows

A support team builds a ticket tool. Each `Queue` object holds the tickets for one team, such as Billing or Networking. A developer writes a class with an empty list in the class body, and a method that adds a ticket to `self.tickets`. In the first test, the Billing queue gets one ticket and the Networking queue also shows that ticket. The team lead asks for a fix before the release. The bug is not in the method, and it is not in the loop that adds tickets. It is in the place where the list was created.

This lesson covers why a mutable value in the class body is shared, how to recognise the bug in code, and how to give each object its own container.

## Mutable attributes and instance isolation

### Where a class variable lives

Any assignment in the class body creates a class variable. The value is stored in the class namespace. The Language Reference describes a class namespace as a dictionary object, and class attribute references are looked up in that dictionary. Every instance that does not have its own attribute with that name reads the same object.

The glossary defines a class variable as a variable defined in a class and intended to be modified only at class level. The tutorial describes class variables as attributes shared by all instances. Those descriptions are correct for the variable itself. The trap appears when the value is a mutable object, such as a list, a dictionary or a set.

### Rebinding and mutating

Two operations look similar but behave differently.

- **Rebinding** assigns a new object to the name, such as `self.tickets = []`. Through an instance, this creates an instance attribute that hides the class value.
- **Mutating** changes the object that the name already refers to, such as `self.tickets.append(ticket)`. If the name is found on the class, the instance has no attribute of its own, so the change applies to the one shared list.

The bug in the scenario is a mutation of a shared list. Python does not copy the list when an instance reads it.

### Attribute search

When an instance reads `self.tickets`, the lookup checks the instance first and then the class. If the instance has no `tickets` attribute, the class list is returned. The Language Reference describes the next step: if the name is not found in the class namespace, the attribute search continues in the base classes.

So the fix is to create the list on each instance in `__init__`. Once the instance has its own list, the lookup stops at the instance.

### Recognising the pattern in a review

The pattern has a clear signature. A name is assigned in the class body to a list, dictionary or set literal, such as `tickets = []`. A method then calls a mutating operation on `self` followed by that name, such as `self.tickets.append(...)`, `self.tickets.update(...)` or `self.tickets[key] = value`. Each of these operations changes the object that the lookup finds, and the lookup finds the class object whenever the instance has no attribute of that name.

The same signature appears with a nested container. If a class body holds `settings = {"theme": {}}`, then `self.settings["theme"]["color"] = "dark"` changes the inner dictionary that every instance shares. Reviewers should check every level of a nested value, because a copy of the outer object does not copy the inner ones.

Tests catch this bug only when two objects exist at the same time. A single-object test passes, because the shared list looks like a private one. Write one test that creates two objects, changes one, and checks that the other did not change.

### Immutable values are safer

Numbers, strings and tuples cannot be changed in place. A class variable holding an integer can be read by every instance, but an instance cannot change the shared value by adding to it. It can only rebind its own attribute. This is one reason class variables work well for constants and defaults, while mutable containers need care.

## Compare class-level and per-instance buffers

The following example shows the bug, then the fix. Read the output carefully, because the bug changes both queues.

```python
class BuggyQueue:
    tickets = []

    def __init__(self, team):
        self.team = team

    def add(self, ticket):
        self.tickets.append(ticket)


billing = BuggyQueue("Billing")
network = BuggyQueue("Networking")

billing.add("INV-17 refund")

print(network.tickets)
print(billing.tickets is network.tickets)
```

The output is:

```text
['INV-17 refund']
True
```

Step by step:

1. `tickets = []` runs once, when the class is defined. There is exactly one list.
2. `billing` and `network` are created. Neither has a `tickets` attribute of its own.
3. `billing.add(...)` reads `self.tickets`, which finds the class list. `append` changes that list in place.
4. `network.tickets` finds the same list, so the ticket appears in the Networking queue.
5. The identity test returns `True`, which proves that both names refer to one object.

The fixed version creates the list for each object:

```python
class Queue:
    def __init__(self, team):
        self.team = team
        self.tickets = []

    def add(self, ticket):
        self.tickets.append(ticket)


billing = Queue("Billing")
network = Queue("Networking")

billing.add("INV-17 refund")

print(network.tickets)
print(billing.tickets is network.tickets)
```

The output is:

```text
[]
False
```

Now each instance has its own list. The `__init__` method runs for every object, so each one gets a new empty list.

### Comparison table

| Version | Where the list is created | Result for the second queue |
|---|---|---|
| Buggy | Class body, once | Sees the ticket added to the first queue |
| Fixed | `__init__`, once per object | Starts empty |

| Operation | Effect on a class-level list | Effect on an instance attribute |
|---|---|---|
| `self.tickets.append(x)` | Changes the shared list | Changes the list the instance owns |
| `self.tickets = []` | Creates an instance attribute | Replaces the instance attribute |

## Reproduce the shared-list defect with a two-worker test

The [official Dog example](https://docs.python.org/3/tutorial/classes.html#class-and-instance-variables) first puts a tricks list on the class and then fixes it by creating the list in `__init__()`. The course fixture replaces the dogs and tricks with workers and log messages.

```python
class SharedLog:
    entries = []

wrong_a, wrong_b = SharedLog(), SharedLog()
wrong_a.entries.append("start")
assert wrong_b.entries == ["start"]

class WorkerLog:
    def __init__(self):
        self.entries = []

right_a, right_b = WorkerLog(), WorkerLog()
right_a.entries.append("start")
assert right_b.entries == []
assert right_a.entries is not right_b.entries
print(len(right_a.entries), len(right_b.entries))
```

The first append reaches the object held at the class level. Both lookups resolve to that same list, so the other instance also sees the message. The revised constructor creates a separate list per instance. The printed lengths are 1 and 0. An unrelated local assignment such as `wrong_a.entries = []` would create a new instance attribute for one worker and leave the class default shared among the remaining workers. Check two fresh instances before accepting the design.

## Avoid unintentionally sharing mutable state

- **Creating mutable defaults in the class body.** Lists, dictionaries and sets in the class body are shared. Create them in `__init__`.
- **Confusing an instance assignment with a mutation.** `self.tickets = []` in a method is safe. `self.tickets.append(...)` changes whatever list the name finds first.
- **Assuming the bug is in the method.** The method is correct. The shared object was created in the wrong place.
- **Using `is` and `==` interchangeably.** Two empty lists are equal with `==`, but they are separate objects only if they were created separately. Use `is` to test identity.
- **Fixing one attribute and missing another.** Review every mutable class attribute, not only the one that failed the test.

## Trace mutable attributes and instance isolation for the exam

- Identify a mutable class attribute in a code sample and predict which objects see a change.
- Distinguish rebinding an attribute through an instance from mutating the object it refers to.
- Explain why `__init__` is the usual place to create per-object containers.
- Use the identity operator to confirm whether two names refer to the same object.

## Review the mutable attributes and instance isolation contract

- Assignments in the class body create one shared object for the class.
- Mutating a shared list through an instance changes the list for every instance without its own attribute.
- Rebinding through an instance creates an instance attribute that hides the class value.
- Create per-object lists and dictionaries in `__init__`.
- Use the `is` operator to check whether two names refer to the same object.
