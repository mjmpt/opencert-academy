---
id: jsa-l-1.4
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.4]
lang: en
title: "Factory functions and constructor functions"
summary: "Create objects with factory functions and constructor functions, set prototype methods, and return or ignore instances correctly."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/new
    title: "new operator (MDN)"
    checked: 2026-12-09
    expect: ["new operator"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/assign
    title: "Object.assign() (MDN)"
    checked: 2026-12-09
    expect: ["Object.assign", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A checkout module needs many discount objects with the same behaviour but different rates. A factory function returns a fresh literal each call and works for the first release. A refactor introduces a constructor function so methods can be shared, and instances created without new now pollute the global object in sloppy code. One constructor also returns an explicit override object, which replaces the prepared instance. The ticket asks for both creation patterns, the role of new, and the conditions under which returned objects take over.
:::

## What you need to know

### Core ideas


**Factory functions**: A factory is an ordinary function that builds and returns a new object, usually from parameters captured per instance. Each call creates fresh closures and fresh method objects, which keeps instances independent at the cost of duplicated function values. Factories need no special keyword and compose naturally with literals and helper functions. Use a factory when per instance captured state is the point.

**Constructor functions**: A constructor function is a function designed to be invoked with new, assigning fields to this and usually relying on a shared prototype for methods. The new operator creates the instance, binds this to it, runs the body, and returns it unless the body returns an object. Capitalization is convention only, while the invocation form carries the real meaning. Describe constructors by the new invocation, not by capitalization.

**The new operator steps**: With new, the engine creates a fresh object linked to the constructor prototype, binds this to that object, executes the body, and returns the object when no object result is supplied. A primitive return value is ignored and the prepared instance is returned instead. An explicit object return replaces the instance entirely, which is a deliberate override pattern. List the new steps and name the object return override.

### How the pieces fit together


**Prototype shared methods**: Assigning methods to Constructor.prototype shares one function value across all instances, saving memory compared with per instance factory methods. Instance lookup finds those methods through the prototype chain, yet each instance can still shadow them with own properties. Shared methods that depend on this therefore operate on whichever instance receives the call. Put shared behaviour on the prototype and per instance data on the instance.

**Calling a constructor plainly**: Calling a constructor as an ordinary function sets this differently: the global object in sloppy mode, or undefined in strict mode where field assignment throws. Modules and classes enforce stricter behaviour, and classes reject plain calls entirely. The safe creation habit is to reserve constructors for new invocation exclusively. Treat plain constructor calls as a bug pattern, not an alternative creation form.

**Constructor return override**: Returning an object from a constructor body overrides the automatically prepared instance, while returning a primitive has no effect. Returning a function also overrides, because functions are objects for this rule. Override returns are useful for singleton style factories but surprise readers who expect a prepared instance always. Check for explicit object returns before predicting an instance shape.

| Pattern | Created with | Methods location | Needs new |
|---|---|---|---|
| factory function | return literal | per instance closures | no |
| constructor function | new invocation | often on prototype | yes |
| class (later lesson) | new invocation | on prototype | yes |

### Checking your understanding

Compare memory and independence tradeoffs by creating two discounts through each pattern and then replacing one instance method with a custom function. The factory products each own their method property, so replacing one leaves the other untouched. The constructor products share the prototype method, yet assigning an own method to one instance shadows the prototype entry for that instance only. Performing both replacements and printing results makes shadowing versus ownership tangible. A second variation adds an explicit object return inside the constructor and observes that new yields that returned object instead of the prepared instance, which cements the override rule that scenario questions love to test with singleton style code.



## How it works in practice

The factory builds a literal with its own method, while the constructor relies on a prototype method, and the comparison at the end shows that the two method values differ.

```js
function makeDiscount(rate) {
  return { rate, apply(price) { return price-price*this.rate; } };
}
function Discount(rate) { this.rate = rate; }
Discount.prototype.apply = function(price) { return price-price*this.rate; };
const a = makeDiscount(0.1);
const b = new Discount(0.2);
console.log(a.apply(100), b.apply(100), a.apply === b.apply);
```

Both creation patterns produce a working apply method, returning 90 from the factory product and 80 from the constructor product at a price of 100. The method values are not identical, because the factory creates a new function object per call while the constructor path shares one prototype function. Calling Discount without new would assign rate to the wrong receiver, which the prototype pattern does not prevent by itself. Exam questions use that contrast to test whether shared behaviour belongs on the prototype, whether new is present, and whether an explicit return overrides the prepared instance. Naming those three checks resolves most creation pattern scenarios.


### Worked diagnostic: an explicit object return replaces the new instance

A discount constructor assigns a rate to this, but a new instance has no rate property. The body also returns an object literal. Under new, the engine prepares an instance linked to the constructor prototype, runs the body, and returns the explicit object because it is an object. The prepared instance is discarded from the caller’s result. If the constructor instead returns a primitive or nothing, new returns the prepared instance.

The synthetic trace compares a factory, a normal constructor with a shared prototype method, and a constructor with an explicit object return. The factory and prototype constructor both calculate discounts, but their method identity differs: factory calls create per-instance methods while the constructor instances share one prototype function. The override object has kind and no rate, demonstrating why the explicit return rule matters. Constructor capitalization is only a convention; new is the invocation that establishes the instance receiver.

For the checkout module, decide whether each call needs a fresh object with captured state or instances with shared methods. If a constructor pattern is used, place per-instance data on this, shared behavior on the prototype, and invoke it with new. Use a factory when returning a deliberately assembled literal is clearer. Add a test for any object return override because it changes the visible instance shape; do not rely on a plain constructor call, which behaves differently in strict and sloppy code.

A constructor can also return a function because functions are objects for the override rule. That result is rarely a clear instance API, so inspect return paths when the observed value lacks fields assigned to this. Prefer an ordinary factory for unusual return shapes and keep constructor functions centered on initializing their prepared instance.

```js
function makeDiscount(rate) {
  return { rate, apply(price) { return price * (1-this.rate); } };
}
function Discount(rate) { this.rate = rate; }
Discount.prototype.apply = function(price) { return price * (1-this.rate); };
function OverrideDiscount(rate) { this.rate = rate; return { kind: "override" }; }
const factory = makeDiscount(0.1);
const instance = new Discount(0.2);
const replacement = new OverrideDiscount(0.3);
console.log(factory.apply(100), instance.apply(100), factory.apply === instance.apply);
console.log(replacement.kind, replacement.rate);
```

```text
90 80 false
override undefined
```

:::predict Evidence: new Discount(0.3) returns an object with kind, but rate is undefined although the body assigned this.rate. Why?
The constructor explicitly returned an object, which replaces the instance prepared by new. Remove the unintended object return or use a factory when that replacement is deliberate.
:::

```oca-lab
{
  "id": "jsa-l-1.4-constructor-return",
  "type": "branch",
  "title": "Diagnose an unexpected constructor result",
  "prompt": "Use the returned object shape and method behavior to choose a creation pattern.",
  "start": "return",
  "nodes": {
    "return": {
      "prompt": "new OverrideDiscount(0.3) has kind but no rate, although the body assigned this.rate. What explains the observed object?",
      "choices": [
        {
          "label": "The explicit object returned by the constructor replaced the instance created by new.",
          "verdict": "best",
          "outcome": "The returned object shape matches the trace.",
          "explain": "An object return overrides the prepared instance; a primitive return would be ignored.",
          "next": "pattern"
        },
        {
          "label": "Capitalization of OverrideDiscount prevented new from assigning fields.",
          "verdict": "avoid",
          "outcome": "Capitalization is convention and does not implement constructor semantics.",
          "explain": "The invocation form and explicit return rule determine the result."
        },
        {
          "label": "Prototype methods are copied into own properties and erase rate.",
          "verdict": "avoid",
          "outcome": "Prototype lookup does not remove an assigned own field.",
          "explain": "Inspect the constructor body for an explicit returned object."
        }
      ]
    },
    "pattern": {
      "prompt": "The component needs many discounts with per-instance rates and shared behavior. Which design fits?",
      "choices": [
        {
          "label": "Put the mutable rate on the shared prototype so every instance uses one value.",
          "verdict": "avoid",
          "outcome": "Instances would share state that should vary by discount.",
          "explain": "Keep per-instance data on each object."
        },
        {
          "label": "Use new Discount(rate) with rate on each instance and apply on the prototype, then test two rates.",
          "verdict": "best",
          "outcome": "The objects hold independent rates and share one method function.",
          "explain": "Check both calculations and confirm the prototype method identity is shared."
        },
        {
          "label": "Call the constructor as a plain function and rely on capitalization to set this.",
          "verdict": "avoid",
          "outcome": "A plain call does not receive the instance created by new.",
          "explain": "Use the intended invocation form or use a factory function."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling a constructor without new.** Field assignments land on the global object in sloppy mode or throw in strict mode.
- **Returning an object from a constructor unintentionally.** The returned object replaces the prepared instance, so expected fields can vanish.
- **Putting per instance state on the prototype.** Shared mutable prototype data leaks changes across every instance.
- **Assuming factory and constructor methods are identical values.** Factories duplicate function objects, while prototype methods are shared.
- **Trusting capitalization to enforce a constructor call.** Only the invocation form and class rules provide real protection.
:::

:::exam-lens Exam focus
- Distinguish factory returns from constructor instance creation and where methods live in each pattern.
- Trace the steps of the new operator, including primitive and object return rules.
- Predict the result of calling a constructor function as a plain function.
- Explain how own properties shadow prototype methods on individual instances.
:::

## Summary

- **Factory functions**: Use a factory when per instance captured state is the point.
- **Constructor functions**: Describe constructors by the new invocation, not by capitalization.
- **The new operator steps**: List the new steps and name the object return override.
- **Prototype shared methods**: Put shared behaviour on the prototype and per instance data on the instance.
- **Calling a constructor plainly**: Treat plain constructor calls as a bug pattern, not an alternative creation form.
- **Constructor return override**: Check for explicit object returns before predicting an instance shape.
