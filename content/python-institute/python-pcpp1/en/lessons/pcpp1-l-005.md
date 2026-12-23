---
id: pcpp1-l-005
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.3
lang: en
title: Use inheritance and method resolution for shared behavior
summary: Model shared service behavior with focused base classes, overrides, and cooperative method calls.
origin: ai-draft
sources:
- url: https://docs.python.org/3/tutorial/classes.html
  title: Classes (Python Tutorial)
  checked: '2026-12-23'
  expect:
  - a derived class can override any methods of its base class or classes
  - "method resolution order changes dynamically to support cooperative calls to super()"
- url: https://docs.python.org/3/library/stdtypes.html
  title: Built-in Types (Python Library Reference)
  checked: '2026-12-23'
  expect:
  - "This method sorts the list in place"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Two mixins need to participate in one operation

A regional equipment company has three monitoring agents that report health checks to a central service. Each agent writes a different payload, but all must validate a destination and emit a common audit record. A rushed patch copied the audit code into every class, and one subclass stopped validating the destination. The team needs an inheritance design that preserves shared behavior and makes method lookup predictable.

## Inheritance, overriding, and method resolution

### Inheritance expresses a stable “is a” relationship

A class can derive from one or more base classes. The derived class inherits attributes and methods that it does not replace, and can define its own behavior or override an inherited method. This is useful when several specialized objects are still valid instances of a common abstraction. For example, a `JsonAgent` is an `Agent` if every caller expecting an `Agent` can safely use it.

Inheritance should represent behavior callers can rely on, not merely a convenient place to put code. If two classes share only a helper operation, a module function or a composed helper object may express that relationship more clearly. A base class that accumulates unrelated policy becomes hard to change because every child inherits its assumptions. Keep the parent contract small and test the child classes against it.

### Override and polymorphism

An override provides a subclass implementation under the same method name. A caller can work with the shared base type and still receive the specialized implementation at runtime. That is polymorphism: code invokes an operation through a common interface while the actual object decides which implementation runs.

For instance, an alert dispatcher can call `agent.encode(check)` without branching on every concrete class. One implementation may use JSON while another emits a compact text record. The caller should depend on the method’s documented input and output, not on internal fields of every subclass. If one implementation returns a string while another returns bytes, callers now need type-specific behavior and the common interface is weaker than it appears.

Overrides can also extend behavior. A child method may perform a specialized step and then call `super()` to continue the next implementation in the method resolution order. `super()` does not mean “call my direct parent by name.” It creates a proxy that searches after the current class in the MRO. That distinction matters in multiple inheritance.

### Method resolution order

Python computes an ordered method resolution order for each class. Attribute lookup checks the instance and its class, then the classes in the MRO. `Class.__mro__` exposes the tuple, and `Class.mro()` returns a list. For ordinary single inheritance, the order is usually intuitive: the class, its parent, then the parent’s ancestors. With multiple inheritance, the ordering follows Python’s C3 linearization. This provides a consistent order while respecting base class ordering and local precedence constraints.

Consider a shared `AuditMixin` and an `Agent` base. If `JsonAgent` inherits from both, the actual order is visible rather than something to guess from a diagram. Reversing the base class list can change which method is selected. A method found earlier prevents a later method with the same name from being selected unless the earlier implementation delegates with `super()`.

Cooperative multiple inheritance requires compatible method signatures and each implementation to call `super()` exactly as intended. A mixin that silently ends a chain can prevent later classes from running. A method that sends arguments incompatible with the next implementation can fail at runtime. If the behavior is security-sensitive, such as destination validation or audit logging, test the full concrete class and inspect its MRO rather than testing only each mixin in isolation.

### `super()` and constructors

In a simple hierarchy, `super().__init__(...)` forwards initialization to the next class in the MRO. Pass the arguments required by that next implementation. Do not hard-code a parent class name in a cooperative design, because that can skip or duplicate a class when another base is inserted. For a narrow single-inheritance hierarchy, direct calls can work, but they make later composition of the hierarchy more fragile.

There is no requirement that every class define `__init__`. If a child does not define it, normal lookup finds an inherited initializer. If a child does define it, the parent initializer is not invoked automatically. Omitting the `super()` call can leave a base invariant unset, such as an audit sink or normalized endpoint. Write the invariant down and test it.

## Trace cooperative calls with an actual class order

The monitoring team gives each agent one payload method, while the base class owns endpoint validation and the common report method. The example uses only Python 3 standard language features. The audit method calls an overridable encoder through `self`, so the selected class controls serialization while callers retain one stable operation.

```python
class Agent:
    def __init__(self, endpoint):
        if not endpoint.startswith("https://"):
            raise ValueError("endpoint must use HTTPS")
        self.endpoint = endpoint

    def encode(self, check):
        raise NotImplementedError("subclasses provide an encoding")

    def report(self, check):
        payload = self.encode(check)
        return {"destination": self.endpoint, "payload": payload}


class JsonAgent(Agent):
    def encode(self, check):
        import json
        return json.dumps(check, sort_keys=True)


agent = JsonAgent("https://monitor.example.invalid/ingest")
print(agent.report({"host": "edge-7", "healthy": True}))
```

When `JsonAgent` is created, it inherits `Agent.__init__` and `Agent.report`. During `report`, `self.encode` resolves to `JsonAgent.encode`, because that method appears earlier in the lookup order than the inherited base implementation. The base method therefore has a reusable workflow and a specialization point. The `NotImplementedError` is a guard if someone instantiates `Agent` directly and calls `encode`; a production design might instead mark the base as abstract.

For two independent mixins, use cooperative calls and inspect the resulting order:

```python
class TimestampMixin:
    def describe(self):
        return "timestamp " + super().describe()


class AuditMixin:
    def describe(self):
        return "audit " + super().describe()


class Agent:
    def describe(self):
        return "agent"


class ManagedAgent(TimestampMixin, AuditMixin, Agent):
    pass

print(ManagedAgent.__mro__)
print(ManagedAgent().describe())
```

The MRO is `ManagedAgent`, `TimestampMixin`, `AuditMixin`, `Agent`, then `object`. Each mixin calls the next implementation, so the final result is `timestamp audit agent`. If `AuditMixin.describe` omitted `super()`, the chain would stop there and `Agent.describe` would not execute. If `Agent` were placed before the mixins, its method would be found first and the mixins would never contribute. The class body makes the intended order visible, and the MRO confirms the interpreter’s computed order.

A safe change process starts by identifying the common contract. The team states that every agent must provide `encode(check)` and that all reports include a validated HTTPS destination. It then verifies that each subclass fulfills those points, runs unit tests for invalid destinations and payload output, and checks the MRO after any base-list change. This catches accidental lookup changes before deployment.

## Comparison

| Design choice | Useful when | Main risk to review |
|---|---|---|
| Single inheritance | One clear parent abstraction supplies stable behavior | Parent changes can affect every child |
| Multiple inheritance with mixins | Small independent behaviors cooperate through the MRO | Base ordering and incomplete `super()` chains alter behavior |
| Composition | A class uses a helper service without being a kind of that service | Caller must delegate explicitly to the contained object |
| Type checks and branches | Behavior truly depends on an external type boundary | New subclasses require edits to every branch |

## Reproduce the cooperative method search order

The [Python inheritance tutorial](https://docs.python.org/3/tutorial/classes.html#multiple-inheritance) introduces multiple inheritance and dynamic method lookup. The [super reference](https://docs.python.org/3/library/functions.html#super) explains delegation along the method resolution order. The fixture assembles two contributions into one report.

```python
class Core:
    def stages(self):
        return ["store"]

class Check(Core):
    def stages(self):
        return ["check"] + super().stages()

class Label(Core):
    def stages(self):
        return ["label"] + super().stages()

class Pipeline(Check, Label):
    pass

assert Pipeline.__mro__ == (Pipeline, Check, Label, Core, object)
assert Pipeline().stages() == ["check", "label", "store"]
print(Pipeline().stages())
```

The Check implementation delegates to Label because Label follows Check in this instance's MRO. Core is the common ancestor and contributes once. A direct call to Core from Check would skip the sibling at this call site. Verify both the actual class order and the full returned sequence before accepting a new base class.

```oca-walkthrough
{
  "id": "pcpp1-l-005-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Trace cooperative dispatch through one shared ancestor",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Start at Check"
    },
    {
      "id": "phase1",
      "label": "Delegate beyond Check"
    },
    {
      "id": "phase2",
      "label": "Reach the common ancestor once"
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
      "label": "Start at Check",
      "note": "Pipeline inherits the first stages implementation from Check.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Delegate beyond Check",
      "note": "The MRO places Label after Check, so its implementation contributes next.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Reach the common ancestor once",
      "note": "Label delegates to Core and the accumulated sequence reaches the caller.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Keep cooperative signatures compatible

- **Assuming the child initializer runs the parent initializer.** It does not. Call `super().__init__` when inherited invariants must be established.
- **Treating `super()` as a direct-parent call.** It follows the MRO. Inspect `__mro__` when multiple bases are involved.
- **Changing base order casually.** Earlier classes win ordinary attribute lookup. Review the computed order and test behavior after a reorder.
- **Adding inheritance only to reuse a small function.** Prefer a helper or composition when the child is not substitutable for the proposed parent.
- **Writing a mixin that stops the chain.** Cooperative methods should call `super()` and use signatures compatible with the next class.
- **Testing only the base class.** Exercise concrete subclasses because runtime dispatch selects their overrides.

## Predict the next method for the exam

- Distinguish inheritance from composition by asking whether the specialized object can honor the base class contract.
- Predict which override runs by following the class MRO from left to right.
- Explain why `super()` cooperates with multiple inheritance rather than naming a fixed parent.
- Identify the missing parent initialization when a child defines its own `__init__`.
- Trace polymorphic calls made through a base-class reference.

## Inspect the class MRO before explaining a call

- Inheritance is appropriate when a child can honor the parent’s behavior contract.
- An override lets a common caller reach specialized behavior through dynamic dispatch.
- Python exposes its lookup order as `__mro__` and `mro()`.
- `super()` continues lookup after the current class in that order.
- Cooperative mixins need compatible methods that continue the chain.
- A child initializer must explicitly arrange required base initialization.
