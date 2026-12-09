---
id: jsa-l-4.1
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.1]
lang: en
title: "Default parameters, rest parameters, and spread calls"
summary: "Set default parameter values, collect trailing arguments with rest, and expand iterables or objects with spread in calls and literals."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Rest_parameters
    title: "Rest parameters (MDN)"
    checked: 2026-12-09
    expect: ["rest parameters"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Spread_syntax
    title: "Spread syntax (MDN)"
    checked: 2026-12-09
    expect: ["spread syntax"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-09
    expect: ["arrow functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A formatting function accepts a prefix, a suffix, and a variable list of values to join. Optional arguments arrive as undefined from some callers, and a first implementation treats missing values as the literal text undefined. A second function must forward its received arguments to a logger that accepts any count. An array of values then needs to become separate call arguments without writing a loop. The ticket asks for defaults, rest collection, and spread expansion with precise argument rules.

## What you need to know

### Core ideas


**Default parameters**: A default parameter value applies when the incoming argument is undefined, including an explicitly passed undefined. Passing null does not trigger the default, so null reaches the body as a real value. Defaults are evaluated at call time in the parameter scope, allowing expressions based on earlier parameters. Trigger defaults on undefined only and evaluate them per call.

**Parameter order and expressions**: Parameters initialise left to right, so a later default can reference an earlier parameter value. A default that references a later parameter throws due to the temporal dead zone for parameters. Function length counts parameters before the first default, which affects reflective code that inspects arity. Order defaults so each refers only to earlier names.

**Rest parameters**: A rest parameter written with three dots collects remaining arguments into a new array owned by the function. It must appear last in the parameter list and captures a variable count in one named array. Rest arrays are real arrays, so map, filter, and reduce work on them directly inside the body. Collect trailing variable arguments into a rest array.

### How the pieces fit together


**Spread in calls**: Spread syntax in a call expands an iterable into separate arguments at that position. Arrays commonly supply argument lists built from data, provided the iterable yields values in the intended order. Spread in calls replaces the older apply pattern for most array driven invocations and respects the callee parameter mapping positionally. Expand iterables into positional call arguments with spread.

**Spread in literals**: Spread in array literals copies elements into a new array, and in object literals copies own enumerable properties into a new object. Neither form recurses into nested values, so copies remain shallow. Later literals properties override earlier spread properties with the same key in object construction. Use literal spread for shallow composition with override order awareness.

**arguments object contrast**: Classic functions expose an arguments object holding every passed value, while rest parameters provide a true array with modern methods. Arrow functions have no arguments binding and must use rest for access. Choosing rest over arguments gives array tools and clearer intent in signatures. Prefer rest arrays over the legacy arguments object.

| Form | Input | Result |
|---|---|---|
| default param | undefined argument | declared default value |
| null argument | null value | null reaches body |
| rest parameter | trailing arguments | new array of the rest |
| spread call | iterable | positional arguments |
| spread literal | array or object | new shallow container |

### Checking your understanding

Build a parameter contract table for one function by calling it with no arguments, with explicit undefined, with null, with extra trailing values, and with spread from an array. Record the parameter values inside the body for each call. The table separates default triggering from rest collection in visible rows. A second exercise uses a default that references an earlier parameter, such as a width default derived from a supplied base value, and then attempts the reverse reference order to observe the error. That contrast teaches parameter initialisation order as a runtime rule rather than a style preference, and it prepares learners for scenario questions that hide invalid references inside plausible signatures.

Work in a fixed order on each exercise: write the smallest runnable example first, predict the output before running it, then change one detail at a time. JavaScript answers often turn on one distinction at a time, such as own property versus inherited property, or a method call versus a extracted function reference. Isolating that distinction in a tiny script prevents a large example from hiding the exact rule the exam is testing, and it gives you a repeatable check you can rerun after every edit.

## How it works in practice

The prefix default triggers for undefined and for a missing argument, rest collects the values, and spread supplies call arguments from an array.

```js
function joinValues(prefix = "item", ...values) {
  return prefix + ":" + values.join(",");
}
const parts = ["a", "b", "c"];
console.log(joinValues(undefined, ...parts));
console.log(joinValues("pet", "x"));
console.log(joinValues());
```

Passing undefined for prefix triggers the default, so the first line prints item:a,b,c with the spread array becoming rest values in order. The second call keeps the pet prefix and collects one value. The third call shows the default prefix with an empty rest array, so join produces an empty tail after the colon. Passing null for prefix would not trigger the default and would print the text null through concatenation instead. Exam questions hinge on undefined versus null triggering, rest position rules, and spread expansion order, and each outcome follows from the parameter contract stated here.

One more check is worth doing in review. Call the function once with no arguments, once with the intended values, and once with extra values, and write down what each parameter holds in each case. Defaults apply only when the argument is `undefined`, rest collects whatever remains, and spread expands a list into separate positions. Those three results describe the whole contract of the function. If a caller can pass fewer or more values than the signature expects, the test above shows the behaviour before a user finds it.

## Common pitfalls

- **Expecting defaults to trigger on null.** Defaults apply to undefined only, so null flows into the body as a supplied value.
- **Placing a rest parameter before other parameters.** Rest syntax requires the last position and collects everything after earlier parameters.
- **Referencing later parameters in defaults.** Parameter scope is temporal, so forward references throw errors.
- **Confusing spread calls with rest collection.** Spread expands outgoing arguments, while rest collects incoming trailing arguments into an array.
- **Treating literal spread as a deep copy.** Object and array spread copy references at nested levels only.

## Exam focus

- Predict default triggering for missing, undefined, and null arguments.
- Collect variable trailing arguments with a final rest parameter.
- Expand an array into call arguments with spread syntax.
- Compose new arrays and objects with literal spread and stated override order.

## Summary

- **Default parameters**: Trigger defaults on undefined only and evaluate them per call.
- **Parameter order and expressions**: Order defaults so each refers only to earlier names.
- **Rest parameters**: Collect trailing variable arguments into a rest array.
- **Spread in calls**: Expand iterables into positional call arguments with spread.
- **Spread in literals**: Use literal spread for shallow composition with override order awareness.
- **arguments object contrast**: Prefer rest arrays over the legacy arguments object.
