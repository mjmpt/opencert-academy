---
id: pcap-l-4.2.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-4.2.1]
lang: en
title: "Class variables and instance variables"
summary: "How class attributes and instance attributes are created, read and changed, and why assigning through an instance creates a new attribute."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "The Python Tutorial: Classes"
    checked: 2026-12-23
    expect: ["Class and Instance Variables", "Generally speaking, instance variables are for data unique to each instance", "class variable shared by all instances"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["class variable", "intended to be modified only at class level"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A change to the default region affects existing objects

A game studio tracks players in a Python program. Each `Player` object has a name and a score. A junior developer adds a `max_level` value to the class so that all players share the same limit. Later, the balance team wants one player to have a higher limit for a test event. The developer sets `player.max_level = 10` on one object, and the other players keep the old value. A reviewer asks why one assignment changed only one player, while changing the class value changed everyone.

The answer depends on the difference between class variables and instance variables. This lesson explains that difference, how Python looks up each name, and the mistakes that follow from it.

## Class defaults and per-instance overrides

### Class variables

A class variable is an attribute assigned in the class body, outside any method. The Python glossary defines it as "a variable defined in a class and intended to be modified only at class level". The tutorial describes the same idea: class variables are for attributes and methods shared by all instances of the class.

```python
class Player:
    max_level = 5
```

Every instance can read `max_level`, and they all see the same value. The value lives in the class namespace, not in each object.

### Instance variables

An instance variable is an attribute that belongs to one object. The usual place to create one is `__init__`, where the object sets `self.name` and `self.score`. The tutorial states that instance variables are for data unique to each instance.

```python
class Player:
    max_level = 5

    def __init__(self, name):
        self.name = name
        self.score = 0
```

Each object gets its own `name` and `score` attributes. Changing one object does not change the others.

### How Python looks up a name

When you read `player.max_level`, Python first checks the attributes stored on the instance. If the name is not there, it checks the class. If the class does not have it, the search continues in the base classes. The Language Reference describes this rule: when the attribute name is not found in the class namespace, the attribute search continues in the base classes.

This lookup explains the scenario. If an instance does not have its own `max_level`, it reads the class value. If the instance has its own `max_level` attribute, that value wins for that object.

### Assignment always creates an instance attribute

Assigning to an attribute through an instance creates or changes an attribute on that instance. It does not change the class variable.

```python
player.max_level = 10
```

After this line, `player` has its own `max_level` with the value 10. The class still holds 5, and other players still read 5. Assigning through the class name, as in `Player.max_level = 8`, changes the shared value for every object that does not have its own attribute.

### Choosing where an attribute belongs

Use an instance variable for data that differs between objects, such as a name or a score. Use a class variable for a constant or a default that should be shared, such as a limit or a tax rate. Keep the rule simple, and document it in the class, so that readers can tell whether a change affects one object or all of them.

### Reading an attribute during a code review

A reviewer can answer most questions about an attribute by asking three things. Where is the name assigned? Is the assignment in the class body, or through `self` in a method? Does any instance assign the same name later? If the first answer is the class body and no instance assigns the name, every object shares the value. If an instance assigns it, that object has its own copy from then on.

The same questions help when a test fails only for some objects. A test that passes for the first player and fails for the second often means one of them received an instance attribute earlier in the program. Printing `vars(player)` or `player.__dict__` shows which names each object owns, and that output is usually enough to find the cause.

Two rules keep the review short. Give every attribute that is read through `self` a clear home in `__init__`, so that each object's state is visible in one place. Keep class variables for values that really are the same for every object.

## Trace a region change through two workers

The next example follows the studio case step by step. It shows both kinds of variable and the effect of each assignment.

```python
class Player:
    max_level = 5

    def __init__(self, name):
        self.name = name
        self.score = 0


ana = Player("Ana")
ben = Player("Ben")

print(ana.max_level, ben.max_level)

ana.max_level = 10
print(ana.max_level, ben.max_level)
print(Player.max_level)

Player.max_level = 8
print(ana.max_level, ben.max_level)

print(ana.__dict__)
print(ben.__dict__)
```

The output is:

```text
5 5
10 5
5
10 8
{'name': 'Ana', 'score': 0, 'max_level': 10}
{'name': 'Ben', 'score': 0}
```

Step by step:

1. Both players read `max_level` from the class, so both print `5`.
2. `ana.max_level = 10` creates an attribute on `ana`. Only Ana now prints `10`.
3. `Player.max_level` still holds `5`, because the assignment went to the instance.
4. `Player.max_level = 8` changes the class value. Ana still prints `10` because her own attribute wins. Ben has no attribute of his own, so he prints `8`.
5. The `__dict__` attribute shows the instance attributes. Ana's dictionary has `max_level`, and Ben's does not.

### Comparison table

| Question | Class variable | Instance variable |
|---|---|---|
| Where it is assigned | In the class body | In `__init__` or a method through `self` |
| Shared by | All instances that do not override it | Only one object |
| Read by an instance | Yes, when no instance attribute exists | Yes, always |
| Typical use | Defaults, limits, constants | Name, score, state of one object |
| Effect of `obj.attr = value` | Creates an instance attribute | Changes that object |

## Distinguish shared defaults from shadowing an attribute

The [class and instance variables example](https://docs.python.org/3/tutorial/classes.html#class-and-instance-variables) defines a class-level value shared by all dog instances and a different name on each individual instance. Adapt it to a fleet report where the worker's region defaults to the class value.

```python
class Worker:
    region = "north"

    def __init__(self, name):
        self.name = name

batch = Worker("batch")
report = Worker("report")
batch.region = "south"
Worker.region = "west"
assert batch.region == "south"
assert report.region == "west"
del batch.region
assert batch.region == "west"
print(batch.region, report.region)
```

The assignment on the first instance creates its override. The class assignment changes the default observed by the second instance. Deleting the first instance's ordinary override exposes the new class value. The final output is `west west`. Inspect the state immediately after changing the default and after removing the override. Checking only the final line would miss a bug in the assignment sequence. These are ordinary data attributes. Properties and other descriptors can change lookup behavior, so trace the declared definitions before applying this simple case to unrelated classes.

```oca-walkthrough
{
  "id": "pcap-l-4-2-1-flow",
  "platform": "Python object model",
  "mode": "flow",
  "title": "Follow a class default and one instance override",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Initialize workers"
    },
    {
      "id": "step1",
      "label": "Shadow the default"
    },
    {
      "id": "step2",
      "label": "Change the class value"
    },
    {
      "id": "step3",
      "label": "Remove the override"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    },
    {
      "from": "step2",
      "to": "step3",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Initialize workers",
      "note": "Both instances initially resolve region through the Worker class.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Shadow the default",
      "note": "batch.region now exists on the batch instance and reads south.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Change the class value",
      "note": "report has no override, so it reads west from the class.",
      "activeNodes": [
        "step2"
      ]
    },
    {
      "label": "Remove the override",
      "note": "Deleting the ordinary instance attribute exposes the class value west.",
      "activeNodes": [
        "step3"
      ]
    }
  ]
}
```

## Separate shared default values from local overrides

- **Expecting an instance assignment to change every object.** `ana.max_level = 10` changes only Ana. Assign on the class to change the shared value.
- **Believing that a class variable can be read but never shadowed.** An instance attribute with the same name hides the class value for that object.
- **Using a class variable for per-object state.** A score stored on the class would be shared by all players. Put per-object data in `__init__`.
- **Forgetting that a class variable can be mutable.** A list in the class body is shared by all objects. The pitfall is covered in lesson pcap-l-4.2.1b.
- **Reading `__dict__` as the whole story.** `__dict__` shows only instance attributes. Class attributes live in the class namespace and are not listed there.

## Trace class defaults and per-instance overrides for the exam

- Identify whether an attribute is a class variable or an instance variable from where it is assigned.
- Predict the result of reading an attribute on an instance after the class value changes.
- Predict the effect of assigning an attribute through an instance compared with assigning it through the class.
- Explain why an instance attribute can hide a class attribute with the same name.

## Review the class defaults and per-instance overrides contract

- A class variable is assigned in the class body and shared by instances that do not override it.
- An instance variable is assigned through `self` and belongs to one object.
- Attribute reads check the instance first, then the class, then the base classes.
- Assigning through an instance creates or changes an attribute on that instance only.
- Assigning through the class changes the shared value for objects without their own attribute.
