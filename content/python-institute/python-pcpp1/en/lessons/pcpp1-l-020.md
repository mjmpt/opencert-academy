---
id: pcpp1-l-020
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.10
lang: en
title: Shallow and deep copies of nested state
summary: Select an appropriate copy depth for nested mutable configuration and understand what remains shared.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/copy.html
  title: copy module (Python)
  checked: '2026-12-23'
  expect:
  - A shallow copy constructs a new compound object
  - A deep copy constructs a new compound object and then, recursively, inserts copies
  - keeping a memo dictionary of objects already copied
- url: https://docs.python.org/3/reference/datamodel.html#objects-values-and-types
  title: Objects, values and types (Python)
  checked: '2026-12-23'
  expect:
  - Objects are never explicitly destroyed
  - Some objects contain references to other objects
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## An edited preview mutates its original nested records

A regional operations team maintains a Python 3 service that loads alert-routing rules into a nested dictionary. Before each maintenance window, the service creates a candidate configuration and lets an operator edit one destination list. A shallow copy prevents top-level replacements from changing the live dictionary, but edits to the nested list still leak into production state. The team must choose a copy strategy and understand its limits before adding rollback behavior.

## Shallow and deep copy relationships

### The object graph

A nested container is a graph of references. A dictionary may refer to a list, which refers to strings or other containers. A variable names one node in that graph. Assignment creates another reference to that same node. A copy creates some new nodes, but the depth determines which references remain shared.

A shallow copy creates a new outer compound object and inserts references to the original's immediate contents. For a dictionary, the result is a different dictionary, but its values still point at the same nested lists, dictionaries, or custom objects. Replacing a top-level value in the copy will not replace the original dictionary's value. Mutating a shared child will be visible through both paths.

A deep copy recursively copies contained objects when possible. This usually gives the caller an independent nested structure for mutable components. It may also copy more than desired, including objects intended to be shared. Some object types such as files, sockets, frames, and windows are not copied as ordinary independent resources. Do not treat deep copy as a universal way to clone a running system or a resource handle.

### Cycles and shared references

An object graph can contain cycles. A list can contain itself, or two objects can refer to each other. Naive recursive copying would loop forever. `copy.deepcopy()` tracks objects it has already copied in a memo dictionary during the copy pass. This also preserves repeated-reference relationships inside the copied graph: if two fields pointed at one child, the copied fields can point at one copied child rather than two unrelated copies.

The memo is an implementation mechanism for the operation. Custom `__deepcopy__` methods receive it and should pass it to recursive `deepcopy()` calls for components they copy. Code should treat the memo as opaque. Hand-building it or keeping it as application state couples code to copy internals.

### Choosing a boundary

Start with the intended independence boundary. If the operation only adds or removes a top-level key, a shallow copy may be enough. If it edits nested mutable values, a deep copy or a purpose-built copy routine may be appropriate. If the structure contains a database connection, open file, lock, socket, or shared cache, copying the entire graph is usually the wrong design. Explicitly decide which values should stay shared and which should be independently editable.

For configuration, a purpose-built clone can be easier to audit than copying an arbitrary object graph. It can copy the specific lists and dictionaries the operator edits and intentionally retain immutable values. Another option is to use immutable data structures or construct a fresh candidate from validated source data. The correct approach depends on the ownership model and the size and shape of the data.

Copying is not the same as a transaction or rollback. A deep copy of in-memory state does not undo external network calls, database writes, or file changes. Treat the candidate as a staging object, validate it, and apply it through a separate controlled operation. If applying changes can partially fail, record progress and use compensating actions or a transactional storage layer where available.

## Compare outer copies with shared or independent nested lists

First, the operator reproduces the shallow-copy leak. The code creates a new dictionary, but the `targets` list remains shared. Appending a maintenance destination through the candidate changes the live configuration too.

```python
import copy

live = {
    "region": "west",
    "routing": {"targets": ["pager", "email"]},
}
candidate = copy.copy(live)

candidate["region"] = "central"
print(live["region"])  # west, top-level value was replaced only in candidate

candidate["routing"]["targets"].append("maintenance-room")
print(live["routing"]["targets"])
# ['pager', 'email', 'maintenance-room']
```

A deep copy separates the nested dictionary and list for this ordinary data structure. The team validates the candidate before passing it to the routine that applies changes.

```python
candidate = copy.deepcopy(live)
candidate["routing"]["targets"].append("maintenance-room")

assert "maintenance-room" not in live["routing"]["targets"]
assert candidate is not live
assert candidate["routing"] is not live["routing"]
assert candidate["routing"]["targets"] is not live["routing"]["targets"]
```

These identity assertions belong in tests of the copy boundary. They prove that the structures expected to diverge are separate. A test should also check that the original values remain intact. Do not assert that every reachable value is distinct: immutable strings may be shared safely, and deep copy can intentionally preserve some references.

A cyclic structure shows why recursive copying needs bookkeeping. Python handles the cycle without an infinite recursion and produces a copied graph whose self-reference points back to the copied list.

```python
loop = []
loop.append(loop)
cloned = copy.deepcopy(loop)

assert cloned is not loop
assert cloned[0] is cloned
```

For custom classes, default copy behavior may not match the operational ownership rules. A class that wraps a shared service client may need to keep that client shared while copying its mutable request options. A carefully designed `__deepcopy__` can express that policy, but it should be implemented only when the class has a clear copying contract. It receives the memo and should recursively copy selected components through `copy.deepcopy(component, memo)`.

```python
class JobOptions:
    def __init__(self, client, labels):
        self.client = client
        self.labels = labels

    def __deepcopy__(self, memo):
        clone = type(self).__new__(type(self))
        memo[id(self)] = clone
        clone.client = self.client  # intentionally shared service client
        clone.labels = copy.deepcopy(self.labels, memo)
        return clone
```

The example registers the partially created clone before copying nested state. That ordering matters if a copied component can refer back to the object. The client remains shared because the class contract says it represents an external shared capability, not a value to duplicate. In production, document that contract and test both the shared client reference and independent labels. If a team cannot clearly explain why a resource is shared, it should avoid custom copy behavior until ownership is clarified.

## Comparison table

| Operation | Outer container | Nested mutable children | Typical use |
|---|---|---|---|
| Assignment | Same object | Same objects | Add another name for one shared value |
| Shallow copy | New object | Usually shared references | Change top-level mapping independently |
| Deep copy | New object | Recursively copied when supported | Stage nested mutable data independently |
| Purpose-built clone | New by design | Selected children copied or shared | Enforce a documented ownership boundary |

## Verify which nested list is shared after copying

The [Python copy module reference](https://docs.python.org/3/library/copy.html) defines shallow copying as retaining references to original members. Deep copying recursively copies contents when supported. The fixture compares two previews of a list-backed report.

```python
from copy import copy, deepcopy

source = {"labels": ["R14"]}
shallow = copy(source)
deep = deepcopy(source)
shallow["labels"].append("R16")
deep["labels"].append("R18")

assert shallow is not source and shallow["labels"] is source["labels"]
assert source["labels"] == ["R14", "R16"]
assert deep["labels"] == ["R14", "R18"]
print(source["labels"], deep["labels"])
```

The top-level shallow mapping is new, but its list still refers to the source object. The deep copy has a different list and preserves the state at the time of copying. A field that wraps an external resource may require a deliberate custom copy policy. The fixture uses built-in values with documented semantics.

```oca-walkthrough
{
  "id": "pcpp1-l-020-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Compare nested changes after shallow and deep copy",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Copy the outer mapping"
    },
    {
      "id": "phase1",
      "label": "Copy nested contents"
    },
    {
      "id": "phase2",
      "label": "Mutate both previews"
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
      "label": "Copy the outer mapping",
      "note": "The shallow copy creates a distinct mapping with the same nested list.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Copy nested contents",
      "note": "The deep copy creates a different list for this built-in fixture.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Mutate both previews",
      "note": "Appending through the shallow preview changes the source. Editing the deep preview does not.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Choose a copy boundary based on intended mutation

- **Assuming `dict.copy()` isolates nested state.** Inspect every mutable level the caller will edit.
- **Deep-copying external resources blindly.** Files, sockets, and similar handles do not become independent usable resources through generic copying.
- **Expecting a deep copy to reverse side effects.** It only creates an object graph; it does not roll back external operations.
- **Ignoring cycles and repeated references in custom code.** Pass the memo through recursive copy calls and register clones early when needed.
- **Copying data that should remain shared.** Specify ownership before choosing depth, especially for clients, caches, locks, and service handles.

## Trace object identity after copying for the exam

- Describe which references remain shared after a shallow copy.
- Recognize that deep copy recursively copies compound object contents.
- Explain the memo's role in handling recursive and repeated references.
- Select a copy strategy based on which state must remain independent.

## Verify nested state before accepting isolation

- Shallow copy creates a new outer object but commonly shares nested values.
- Deep copy recursively copies supported nested objects and uses a memo.
- Deep copy can copy too much and does not duplicate external resources as independent services.
- Purpose-built cloning can make shared and independent fields explicit.
- A copied candidate is not a transaction and cannot undo external side effects.
