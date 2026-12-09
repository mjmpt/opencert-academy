---
id: jsa-l-1.4b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.4]
lang: en
title: "Object.create and prototype chains"
summary: "Create objects with chosen prototypes through Object.create, read through the prototype chain, and shadow inherited values safely."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/create
    title: "Object.create() (MDN)"
    checked: 2026-12-09
    expect: ["Object.create"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
    title: "Object.prototype (MDN)"
    checked: 2026-12-09
    expect: ["prototype"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/keys
    title: "Object.keys() (MDN)"
    checked: 2026-12-09
    expect: ["Object.keys", "own enumerable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A theme system defines one base settings object and many derived objects that inherit defaults while overriding a few fields. Assigning the base object directly creates an alias, so edits leak everywhere. Object.create is proposed to link each derived object to the base without copying, and the team must predict which values a read returns after an override, which keys enumeration reports, and what happens when the base object is null. The ticket asks for a prototype based creation example with explicit shadowing rules.

## What you need to know

### Core ideas


**Object.create basics**: Object.create(proto) creates a new empty object whose internal prototype is the supplied object. The new object starts with no own properties unless a second descriptors argument adds them. Linking rather than copying is the defining behaviour, so later changes to prototype values remain visible through the chain. Describe create as linking a fresh object to a chosen prototype.

**Prototype chain lookup**: Property reads walk from the object to its prototype and upward until a value is found or the chain ends at null. Writes normally create or update own properties on the receiver rather than modifying the prototype, unless a setter on the chain intervenes. This read through and write local asymmetry explains shadowing behaviour. State that reads search upward while writes usually stay local.

**Shadowing inherited values**: Assigning a property on a derived object creates an own property that shadows any inherited value of the same name. Later reads then return the own value while the prototype value remains unchanged for other derived objects. Deleting the own property reveals the inherited value again, which proves that shadowing layers rather than replaces. Use assignment to shadow and delete to reveal inherited values again.

### How the pieces fit together


**Null prototype objects**: Object.create(null) produces an object with no prototype, so no inherited names such as toString are reachable. Such objects suit pure dictionaries where every visible property was supplied explicitly. They also lack convenience methods, so any needed behaviour must be provided as own properties. Use a null prototype for clean data dictionaries without inherited names.

**Enumeration with prototypes**: Object.keys reports own enumerable keys only, so inherited defaults linked through a prototype do not appear in key lists. A for in loop without a guard does enumerate inherited enumerable names, which can surprise reports. Choosing the enumeration tool therefore decides whether defaults are listed. Separate own listing from inherited visibility when reporting.

**Changing a prototype link**: Object.setPrototypeOf can change an object prototype after creation, while create fixes the link at creation time for the new object. Built in methods usually read the current chain, so a relinked object behaves according to its new ancestors. Creation time linking is clearer for new objects in teaching examples. Prefer create at birth over later relinking for clarity.

| Operation | Own object | Prototype object |
|---|---|---|
| read missing own key | returns inherited value | unchanged |
| assign same key | creates own shadow | unchanged |
| delete own key | inherited value visible again | unchanged |
| Object.keys | own keys only | not listed |

### Checking your understanding

Draw the chain as linked boxes before running any prototype example, placing the derived object on the left and its prototype on the right with an arrow between them. Mark own properties inside each box and inherited properties only in the box that owns them. Then simulate each operation on the drawing: a read searches left to right, an assignment writes into the leftmost box, and a delete erases from the leftmost box only. This drawing method prevents the common error of believing a write updated the prototype. Repeating the exercise with Object.create(null) shows a single box with no arrow onward, which explains missing inherited names in one picture.

Prefer reading values through the same operations the exam will use: property access, iteration, explicit method calls on instances, and console output of typeof or Object.keys results. When a result surprises you, narrow the snippet until only one mechanism remains, such as prototype lookup, coercion, or receiver binding. Small experiments with one moving part settle these questions faster than rereading a definition.

## How it works in practice

The derived object inherits theme, shadows font, lists only its own key, reveals the inherited font after deletion, and a null prototype dictionary has no inherited toString.

```js
const base = { theme: "dark", font: 14 };
const derived = Object.create(base);
derived.font = 16;
console.log(derived.theme, derived.font, base.font);
console.log(Object.keys(derived));
delete derived.font;
console.log(derived.font);
const dict = Object.create(null);
dict.ready = true;
console.log("toString" in dict, dict.ready);
```

The first read pair returns dark through inheritance and 16 from the own shadow, while base.font stays 14 because the write stayed local. Object.keys lists only font, proving that inherited theme is reachable without being owned or enumerated. Deleting the own font removes the shadow, so the next read returns the inherited 14 again. The null prototype dictionary reports false for toString membership, confirming that an empty chain ends lookup immediately. Exam questions assemble exactly these observations: create links, assignment shadows locally, deletion reveals, and enumeration reports own keys only. Tracing that sequence answers most prototype scenarios without memorisation.

## Common pitfalls

- **Aliasing a base object instead of creating a derived one.** Assignment shares one object, while create links a new object to the base.
- **Believing writes update the prototype.** Ordinary assignment creates an own shadow and leaves prototype values intact.
- **Expecting Object.keys to list inherited defaults.** Enumeration tools report own keys, so defaults stay hidden from key lists.
- **Deleting a shadow and expecting absence.** The inherited value becomes visible again after the own property is removed.
- **Assuming every object has toString available.** Null prototype objects have no inherited names at all.

## Exam focus

- Predict reads through Object.create links before and after shadowing assignments.
- State what Object.keys reports for a derived object with inherited properties.
- Explain the effect of deleting an own shadow property on later reads.
- Describe a null prototype object and which inherited names disappear.

## Summary

- **Object.create basics**: Describe create as linking a fresh object to a chosen prototype.
- **Prototype chain lookup**: State that reads search upward while writes usually stay local.
- **Shadowing inherited values**: Use assignment to shadow and delete to reveal inherited values again.
- **Null prototype objects**: Use a null prototype for clean data dictionaries without inherited names.
- **Enumeration with prototypes**: Separate own listing from inherited visibility when reporting.
- **Changing a prototype link**: Prefer create at birth over later relinking for clarity.
