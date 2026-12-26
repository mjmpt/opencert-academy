---
id: jsa-l-2.2
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-2.2]
lang: en
title: "Inheritance with extends, super, and derived constructors"
summary: "Extend base classes, initialise derived fields in the correct order with super, and override methods while reusing parent behaviour."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/extends
    title: "extends (MDN)"
    checked: 2026-12-09
    expect: ["extends"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Constructor
    title: "Constructor (MDN)"
    checked: 2026-12-09
    expect: ["constructor"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
    title: "Classes (MDN)"
    checked: 2026-12-09
    expect: ["class", "constructor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A vehicle hierarchy starts with a base class holding a model name and a start method. An electric subclass adds a battery field and overrides start with a quieter message. The first draft sets battery before calling super and throws, because derived this is unavailable until the parent constructor returns. A second draft overrides start without calling the parent version, losing the base preparation step. The ticket requires a derived class that initialises in legal order and composes parent behaviour deliberately.
:::

## What you need to know

### Core ideas


**Extending a class**: The extends clause links a derived class prototype chain to its parent, so instances inherit parent methods and statics. A derived class is still a constructor function under the same new rules. Inheritance extends the lookup chain rather than copying parent members into the subclass body. Describe extends as a prototype chain link between classes.

**super constructor calls**: In a derived constructor, this cannot be used before super() completes, because the parent constructor establishes the instance surface. Calling super(arguments) runs the parent constructor with the new instance context and returns it for derived initialisation. Omitting super in a derived constructor that returns this produces a ReferenceError at construction. Call super before touching this in every derived constructor.

**Field initialisation order**: Derived class fields install after the super call returns, in declaration order, and can overwrite values assigned during parent construction. Base class fields install at the start of base construction. Ordering questions therefore combine parent constructor timing with field declaration position. Trace base fields, parent constructor, super return, then derived fields.

### How the pieces fit together


**Method overriding**: A derived method with the same name as a parent method shadows it for subclass instances through normal lookup. The parent version remains reachable through super.method() inside the derived method. Overriding without a super call is legal when the parent behaviour is intentionally replaced, but preparation steps can be lost silently. Override by name and reuse parent behaviour through super calls.

**super property access**: The super keyword also reaches parent prototype properties and parent accessors from derived methods and accessors. It provides a deliberate path upward in the chain, distinct from this which stays with the actual receiver. That distinction matters when a parent method is borrowed onto multiple receivers in the hierarchy. Use super to reach the parent member while this stays the receiver.

**Construction without explicit constructors**: A derived class without an explicit constructor implicitly calls super with all received arguments. A base class without one performs no assignments. Explicit constructors that never call super in derived classes fail construction, so defaults should be recognised rather than treated as missing code. State default constructor forwarding behaviour for derived classes.

| Phase | Runs | this usable |
|---|---|---|
| base fields | start of base construction | after base surface created |
| parent constructor | during super call | inside parent code |
| derived fields | after super returns | yes |
| derived constructor rest | after super returns | yes |

### Checking your understanding

Write the construction timeline on paper for the vehicle example before running it. Mark base field installation, the parent constructor assignment, the super return, derived field installation, and the remaining derived constructor assignments as five ordered steps. Then change one element at a time, such as removing the battery parameter so the field value survives, and predict the result before rerunning. A second exercise calls super.start() and then replaces the override with a plain return, observing which preparation text disappears. That contrast teaches deliberate composition versus accidental loss. The timeline habit generalises to deeper hierarchies where each level contributes one phase to construction.

## How it works in practice

The derived constructor calls super first, then assigns battery, overriding the field initialiser, and the start override composes the parent result through a super call.

```js
class Vehicle {
  constructor(model) { this.model = model; }
  start() { return this.model + " ready"; }
}
class Electric extends Vehicle {
  battery = 80;
  constructor(model, battery) {
    super(model);
    this.battery = battery;
  }
  start() { return super.start() + " quiet"; }
}
const car = new Electric("Volt", 95);
console.log(car.start(), car.battery);
```

The start call returns Volt ready quiet because the derived method receives the parent string through super.start() and appends its own wording. The battery read returns 95, showing that the constructor assignment after super overwrote the field initialiser value of 80 that ran when super returned. Touching this before super would have thrown, because the derived instance surface is not yet established. Exam questions arrange these events in traps: field before super, override without super reuse, and derived defaults forwarding arguments. Tracing the phase order from the table answers each trap by timing rather than by memorised slogans.

### Worked diagnostic: the base field is missing after a derived construction

A `PriorityTicket` instance displays its priority label, but the inherited ticket identifier is `undefined`. The derived constructor defines `priority` and then assigns a local value without first calling `super(id)`. In a derived class, `this` is unavailable until the base constructor has completed, so the correct trace starts with the required `super(...)` call. Verify that the identifier is passed to the base constructor and that the override calls `super.describe()` only after the parent setup. A matching method name alone does not copy base state. Test an instance of the derived class and a plain base instance to confirm both the inherited setup and the override's added behavior.

:::predict A derived ticket prints `priority: urgent` but its inherited `id` is `undefined`; its constructor never calls `super(id)`. What should be corrected and checked?
Call `super(id)` before using `this` in the derived constructor so the base class initializes its fields. Then verify the inherited identifier and the override's `super.describe()` result on a derived instance, along with ordinary base-instance behavior.
:::

:::warning Common pitfalls
- **Touching this before super in a derived constructor.** The derived instance is in a dead zone until the parent constructor returns.
- **Forgetting super in an explicit derived constructor.** Construction throws unless the constructor returns a valid object alternative.
- **Overriding without considering lost parent steps.** A replacement method silently drops base preparation unless super is called.
- **Assuming derived fields run before parent construction.** Derived fields install after super returns, so parent values can be overwritten.
- **Confusing this with super.** this is the receiver, while super reaches the parent member on that same receiver.
:::

:::exam-lens Exam focus
- Order field initialisation and constructor statements across base and derived classes.
- State why this is unavailable before super in a derived constructor.
- Reuse a parent method through super while overriding it in a subclass.
- Describe default constructor argument forwarding in derived classes.
:::

## Summary

- **Extending a class**: Describe extends as a prototype chain link between classes.
- **super constructor calls**: Call super before touching this in every derived constructor.
- **Field initialisation order**: Trace base fields, parent constructor, super return, then derived fields.
- **Method overriding**: Override by name and reuse parent behaviour through super calls.
- **super property access**: Use super to reach the parent member while this stays the receiver.
- **Construction without explicit constructors**: State default constructor forwarding behaviour for derived classes.
