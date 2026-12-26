---
id: jsa-l-1.3b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.3]
lang: en
title: "Accessors, property descriptors, and mutability control"
summary: "Define getters and setters, inspect descriptors, and control writability, enumerability, and configurability with defineProperty, freeze, and seal."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/defineProperty
    title: "Object.defineProperty() (MDN)"
    checked: 2026-12-09
    expect: ["Object.defineProperty"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/getOwnPropertyDescriptor
    title: "Object.getOwnPropertyDescriptor() (MDN)"
    checked: 2026-12-09
    expect: ["Object.getOwnPropertyDescriptor"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/freeze
    title: "Object.freeze() (MDN)"
    checked: 2026-12-09
    expect: ["Object.freeze", "frozen"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A product object must expose a computed full price that always reflects the current base price and tax rate. A plain stored property goes stale after either input changes. The team also needs a code field that can be read but not overwritten, and a settings object that must reject new fields while still allowing edits to existing ones. The ticket requires accessors for computed reads, descriptors for attribute control, and a clear choice among freeze, seal, and targeted property definitions.
:::

## What you need to know

### Core ideas


**Getters and setters**: An accessor property defines get and set functions instead of a stored value, so reads compute a result and writes run custom logic. A getter for a computed price can therefore stay current whenever its inputs change, and a setter can validate or normalize incoming values before storing them elsewhere. Accessors are defined per property, not per object, which keeps control granular. Use accessors when a read must compute or a write must validate.

**Data descriptors**: A data descriptor describes a stored value together with writable, enumerable, and configurable attributes. Object.defineProperty uses such a descriptor to control whether assignment is allowed, whether enumeration includes the property, and whether the property may be redefined or deleted. Defaults under defineProperty differ from literal defaults, so attributes should be stated explicitly. State writable, enumerable, and configurable explicitly in descriptors.

**Accessor descriptors**: An accessor descriptor holds get and set functions plus enumerable and configurable attributes, with no writable flag and no stored value. Mixing data and accessor attributes in one definition is an error, which makes the descriptor kind a deliberate choice. Reading the descriptor back with getOwnPropertyDescriptor shows which kind a property uses. Separate data descriptors from accessor descriptors when defining properties.

### How the pieces fit together


**Freeze, seal, and preventExtensions**: Object.freeze prevents adding, removing, and changing properties and also makes existing properties non configurable, while Object.seal allows changes to existing writable properties but prevents addition and removal. Object.preventExtensions only blocks additions and leaves other attributes alone. All three are shallow, so nested objects remain mutable unless handled separately. Choose freeze for no changes, seal for edits without additions, and preventExtensions for additions only.

**Computed read consistency**: A getter that derives a value from current fields guarantees consistency because every read recomputes from live inputs. The cost is repeated computation on each access, which matters for expensive derivations. Caching inside a setter or a backing field is an optimization to add only after correctness is established. Prefer a getter for correctness, then optimize only with measured need.

**Descriptor inspection**: Object.getOwnPropertyDescriptor returns the attribute record for one own property, exposing value or accessor functions plus the three attribute flags. Inspection turns mutability questions into readable facts instead of trial assignments in sloppy mode. In strict mode a forbidden write throws, so descriptors also predict failure behaviour. Inspect descriptors before predicting whether a write or delete will succeed.

| Control | Add property | Change value | Remove property |
|---|---|---|---|
| ordinary literal | allowed | allowed | allowed |
| freeze | blocked | blocked | blocked |
| seal | blocked | allowed if writable | blocked |
| preventExtensions | blocked | allowed if writable | allowed if configurable |

### Checking your understanding

A productive drill is to define the same computed total three ways: as a stored property synced by hand, as a getter, and as a getter with enumerable set to false. Change the base price after each definition and record what a read returns and what enumeration prints. The stored version goes stale, the enumerable getter stays current and visible, and the non enumerable getter stays current but hides from reports. That trio separates value freshness from visibility, two concerns that are easy to merge accidentally. A second drill applies freeze and seal to a settings object and then attempts each operation type, recording which attempts throw in strict mode and which silently fail in sloppy mode.



## How it works in practice

A getter computes the total from live fields, a data property is made non writable, and the descriptor inspection prints the stored writable flag.

```js
const item = { base: 80, rate: 0.1 };
Object.defineProperty(item, "total", {
  get() { return this.base + this.base*this.rate; },
  enumerable: true,
  configurable: true
});
item.base = 100;
console.log(item.total);
const locked = {};
Object.defineProperty(locked, "code", { value: "X1", writable: false });
console.log(Object.getOwnPropertyDescriptor(locked, "code").writable);
```

Changing base from 80 to 100 changes the next total read to 110 without any manual synchronization, because the getter recomputes from current fields on every access. The code property is defined with writable false, and the descriptor readback confirms that flag, so later assignment in strict mode would throw rather than silently succeed. Enumerable true on the accessor keeps total visible to enumeration tools, which is a separate decision from configurability. Exam questions combine these facts by asking whether a computed property updates, whether enumeration includes it, and whether a write is permitted, and each answer comes from a different descriptor attribute.


### Worked diagnostic: a displayed total must not go stale

A product’s base price changes from 80 to 100, but the stored total remains 88. The tax rate is still 0.1. The total was calculated once and stored, so later updates to its inputs did not recompute the derived value. A getter can calculate from current fields on each read. Separately, a descriptor inspection shows writable: false for code, which means assignment is not permitted; whether a failed write throws depends on strict mode.

The example reports 110 after the base update and then reads the descriptor flag instead of relying on a silent assignment failure. The getter is enumerable and configurable because those attributes were stated explicitly. A data descriptor and an accessor descriptor are different forms: the data property has a value and writable flag, while the getter has get and no writable flag. Mixing those forms in one defineProperty call is an error.

When settings must reject additions but permit edits to existing values, Object.seal fits that requirement; Object.freeze also prevents value changes, and Object.preventExtensions only blocks additions. All three are shallow, so a nested object may still mutate unless it is separately protected. In the product service, test base and rate changes, inspect descriptors, and try the allowed and forbidden operations in a controlled strict-mode case. Choose the smallest mutability control that enforces the contract.

For fields that must never change after construction, a non-writable descriptor can express the rule, but it does not validate how the initial value was obtained. Validate first, then define the property with the intended attributes. For computed values, keep the getter focused and predictable; a getter that performs external work can make an ordinary read unexpectedly expensive or stateful.

```js
const item = { base: 80, rate: 0.1 };
Object.defineProperty(item, "total", {
  get() { return this.base + this.base * this.rate; },
  enumerable: true,
  configurable: true
});
item.base = 100;
const locked = {};
Object.defineProperty(locked, "code", { value: "X1", writable: false });
console.log(item.total);
console.log(Object.getOwnPropertyDescriptor(locked, "code").writable);
```

```text
110
false
```

The descriptor inspection should be part of the support record when an assignment fails unexpectedly. Record whether the property is an own data property or accessor, along with writable, enumerable, and configurable values. Avoid testing a production object by attempting a forbidden change, because strict and non-strict callers can report different symptoms. Reproduce the descriptor in a small local case, then apply the appropriate mutability control to the actual object design.

:::predict Evidence: after base changes from 80 to 100, the stored total remains 88 and the rate is 0.1. What should the read use?
Use a getter that computes from the current base and rate, which returns 110. Inspect descriptor attributes separately to determine whether writes or enumeration are allowed.
:::

:::warning Common pitfalls
- **Storing derived values without a sync mechanism.** Stored totals go stale when inputs change, while getters recompute on read.
- **Omitting descriptor attributes under defineProperty.** Defaults become false, which can hide a property or lock it unexpectedly.
- **Mixing data and accessor descriptor fields.** A descriptor must be one kind or the other, and mixing flags raises a TypeError.
- **Expecting freeze to protect nested objects.** Freeze is shallow, so nested objects remain editable unless frozen themselves.
- **Confusing seal with freeze.** Seal still permits value changes on writable properties, while freeze permits none.
:::

:::exam-lens Exam focus
- Predict a getter result after the underlying fields change.
- Read a descriptor and state writable, enumerable, and configurable outcome for later operations.
- Choose freeze, seal, or preventExtensions from the operations a scenario must still allow.
- Explain why defineProperty attribute defaults must be stated explicitly.
:::

## Summary

- **Getters and setters**: Use accessors when a read must compute or a write must validate.
- **Data descriptors**: State writable, enumerable, and configurable explicitly in descriptors.
- **Accessor descriptors**: Separate data descriptors from accessor descriptors when defining properties.
- **Freeze, seal, and preventExtensions**: Choose freeze for no changes, seal for edits without additions, and preventExtensions for additions only.
- **Computed read consistency**: Prefer a getter for correctness, then optimize only with measured need.
- **Descriptor inspection**: Inspect descriptors before predicting whether a write or delete will succeed.
