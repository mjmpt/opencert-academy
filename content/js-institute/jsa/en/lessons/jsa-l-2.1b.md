---
id: jsa-l-2.1b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-2.1]
lang: en
title: "Class accessors, statics, and private surface design"
summary: "Add accessor pairs and static members to classes, choose what belongs on instances versus the class, and place shared helpers correctly."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/static
    title: "Static methods and fields (MDN)"
    checked: 2026-12-09
    expect: ["static"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
    title: "Classes (MDN)"
    checked: 2026-12-09
    expect: ["class", "constructor"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Public_class_fields
    title: "Public class fields (MDN)"
    checked: 2026-12-09
    expect: ["class fields"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A money type needs a formatted display property that always reflects its amount and currency, plus a factory helper that creates a zero value without repeating constructor arguments everywhere. The first draft puts the helper as an instance method, forcing callers to create a dummy instance. A second draft defines a getter with the same name as a data field, creating a conflict. The ticket requires accessors for computed views, statics for class level helpers, and a decision rule for instance versus class ownership.

## What you need to know

### Core ideas


**Class accessors**: Getter and setter pairs declared in a class body become accessor properties on the prototype, so instances share the accessor functions. A getter computes from instance fields on each read, keeping derived views current. Accessor names must not collide with data field names on the same instance surface, or the data field will shadow the prototype accessor. Keep accessor names distinct from backing data field names.

**Statics on the class**: Static methods and fields belong to the class constructor function itself rather than to instances. A static factory such as Money.zero() can therefore be called without an instance. Inside a static method, this refers to the class when called as Class.method(), which supports polymorphic factory patterns in subclasses. Place helpers that need no instance state in statics.

**Private fields**: Private fields declared with a hash prefix are installed per instance and are accessible only inside the class body. Access from outside throws, and access through a receiver that lacks the private slot also throws. Private state suits invariants that accessors must guard. Use hash private fields for state that outside code must not touch directly.

### How the pieces fit together


**Instance versus class ownership**: A useful ownership test asks whether the value describes one object or the whole type. Per object amounts belong on instances, while shared counters, factories, and constants belong as statics. Misplacing a member forces dummy instances or leaks per object state onto the shared class. Ask whether the member describes one instance or every instance.

**Static inheritance**: Subclasses inherit static members through the class prototype chain, so a subclass can call inherited static helpers. The this value inside an inherited static called on the subclass is the subclass, which enables factories to create subclass instances. Static placement therefore interacts with inheritance design rather than sitting apart from it. Remember that statics are inherited through the subclass chain.

**Accessor backing fields**: A common pattern stores data in a differently named field and exposes it through a validated getter and setter pair. The setter can reject invalid writes before assignment, protecting invariants. Naming separation between storage and surface is what makes the pattern work without recursion traps. Store in a private or separate field and expose a guarded accessor surface.

| Member kind | Accessed through | this inside | Use for |
|---|---|---|---|
| instance method | instance | instance receiver | per object behaviour |
| accessor | instance property | instance receiver | computed or guarded views |
| static method | class name | class receiver | factories and shared helpers |
| private field | inside class only | owning instance | encapsulated state |

### Checking your understanding

Classify a longer member list before writing any code: a formatted amount, a currency code stored per instance, a conversion counter shared by all instances, a factory with default arguments, and a validated amount setter. For each item, state the owner, the access path, and the receiver the implementation will see. Formatted amount is an instance accessor, currency is instance data, the counter is a static field, the factory is static, and the setter is an instance accessor guarding private storage. Writing that classification table first prevents the common draft errors of dummy instance factories and accessor names colliding with data fields. The same table is a strong exam technique when options mix static and instance placement.

Test from the caller perspective rather than from the definition perspective. A function may look correct where it is declared yet fail when a caller extracts it, passes it as a callback, or invokes it with a different receiver. Run the same code through a second call path whenever a lesson involves context, inheritance, or asynchronous completion, because those topics are defined by how invocation happens rather than by how text is written.

## How it works in practice

The display getter computes from private cents, and the static zero factory creates an instance without callers repeating the constructor argument.

```js
class Money {
  #cents = 0;
  constructor(cents) { this.#cents = cents; }
  get display() { return "$" + (this.#cents/100).toFixed(2); }
  static zero() { return new Money(0); }
}
const price = new Money(1250);
console.log(price.display, Money.zero().display);
```

Reading price.display invokes the prototype getter with price as receiver, returning $12.50 from the private cents value. Money.zero() runs as a static with the class as receiver and returns a fresh instance whose display is $0.00. No instance is needed for the factory call, and no outside code can assign #cents directly because the private slot is class scoped. Exam questions place members in these four homes and ask which access path works, which receiver a member sees, and which name collisions shadow accessors. Sorting each member by ownership first makes those questions mechanical.

## Common pitfalls

- **Calling a static helper through an instance.** Statics live on the class, so instance access does not find them as own helpers.
- **Naming a data field with the accessor name.** The own data property shadows the prototype accessor and breaks computed reads.
- **Expecting private fields to be ordinary properties.** Hash fields are not enumerable keys and reject outside access.
- **Putting per instance state in statics.** Every instance would share and overwrite the same slot.
- **Creating dummy instances for class level helpers.** Statics exist precisely to avoid that pattern.

## Exam focus

- Choose a static member when a helper needs no instance and must be called on the class.
- Predict collisions between data fields and prototype accessors of the same name.
- State the receiver inside static methods and instance accessors.
- Explain what hash private fields prevent compared with ordinary properties.

## Summary

- **Class accessors**: Keep accessor names distinct from backing data field names.
- **Statics on the class**: Place helpers that need no instance state in statics.
- **Private fields**: Use hash private fields for state that outside code must not touch directly.
- **Instance versus class ownership**: Ask whether the member describes one instance or every instance.
- **Static inheritance**: Remember that statics are inherited through the subclass chain.
- **Accessor backing fields**: Store in a private or separate field and expose a guarded accessor surface.
