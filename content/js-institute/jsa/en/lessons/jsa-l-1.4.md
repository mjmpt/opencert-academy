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

## Scenario

A checkout module needs many discount objects with the same behaviour but different rates. A factory function returns a fresh literal each call and works for the first release. A refactor introduces a constructor function so methods can be shared, and instances created without new now pollute the global object in sloppy code. One constructor also returns an explicit override object, which replaces the prepared instance. The ticket asks for both creation patterns, the role of new, and the conditions under which returned objects take over.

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

Keep a short lab notebook habit for this course: record the snippet, the predicted value, the actual value, and one sentence naming the rule that explains any mismatch. That habit converts surprise output into a named rule, which is exactly the skill scenario questions measure. Revisit mismatches the next day with a fresh snippet built from the rule alone, so the rule is recalled rather than merely recognized on the page.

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

## Common pitfalls

- **Calling a constructor without new.** Field assignments land on the global object in sloppy mode or throw in strict mode.
- **Returning an object from a constructor unintentionally.** The returned object replaces the prepared instance, so expected fields can vanish.
- **Putting per instance state on the prototype.** Shared mutable prototype data leaks changes across every instance.
- **Assuming factory and constructor methods are identical values.** Factories duplicate function objects, while prototype methods are shared.
- **Trusting capitalization to enforce a constructor call.** Only the invocation form and class rules provide real protection.

## Exam focus

- Distinguish factory returns from constructor instance creation and where methods live in each pattern.
- Trace the steps of the new operator, including primitive and object return rules.
- Predict the result of calling a constructor function as a plain function.
- Explain how own properties shadow prototype methods on individual instances.

## Summary

- **Factory functions**: Use a factory when per instance captured state is the point.
- **Constructor functions**: Describe constructors by the new invocation, not by capitalization.
- **The new operator steps**: List the new steps and name the object return override.
- **Prototype shared methods**: Put shared behaviour on the prototype and per instance data on the instance.
- **Calling a constructor plainly**: Treat plain constructor calls as a bug pattern, not an alternative creation form.
- **Constructor return override**: Check for explicit object returns before predicting an instance shape.
