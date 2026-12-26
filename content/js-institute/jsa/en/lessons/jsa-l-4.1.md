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

:::brief Scenario
A formatting function accepts a prefix, a suffix, and a variable list of values to join. Optional arguments arrive as undefined from some callers, and a first implementation treats missing values as the literal text undefined. A second function must forward its received arguments to a logger that accepts any count. An array of values then needs to become separate call arguments without writing a loop. The ticket asks for defaults, rest collection, and spread expansion with precise argument rules.
:::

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

### Diagnostic follow-up

A caller passes `null` as the prefix and receives `null:a,b`, while a caller that passes `undefined` receives `item:a,b`. The function's default applies only to a missing argument or `undefined`; `null` is an explicit value. Check the call sites and decide whether null is valid data or should also trigger a fallback. If both null and undefined mean “use the default,” normalize with a nullish check in the function body. Preserve rest order and verify spread expansion with a short array so argument positions are visible.

:::predict One caller passes `undefined` and gets `item:a,b`; another passes `null` and gets `null:a,b`. What parameter rule explains the difference?
A default parameter applies to missing or `undefined` arguments, not `null`. Decide whether null is valid; if it also means absent, normalize with `??` in the function body. Keep rest collection and spread order explicit in tests.
:::

```oca-lab
{
  "id": "jsa-l-4.1-branch",
  "type": "branch",
  "title": "Predict defaults and spread arguments",
  "prompt": "Use the actual call results to distinguish null from undefined.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language specification. OpenCert Academy is independent of JavaScript standards bodies.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`joinValues(undefined, ...parts)` prints `item:a,b`. Why does the default run?",
      "choices": [
        {
          "label": "The first argument is undefined, so the prefix default applies; spread supplies two rest values in order.",
          "verdict": "best",
          "outcome": "Both parameter rules match the observed output.",
          "explain": "A missing argument would also trigger the default.",
          "next": "second"
        },
        {
          "label": "Spread converts undefined to null before the call.",
          "verdict": "avoid",
          "outcome": "Spread expands array elements and does not rewrite the first argument.",
          "explain": "Read each argument position separately."
        },
        {
          "label": "Rest values overwrite the prefix parameter.",
          "verdict": "avoid",
          "outcome": "Rest collects only arguments after the named prefix parameter.",
          "explain": "Count positions in the call."
        }
      ]
    },
    "second": {
      "prompt": "If the call instead passes null as the first argument, what output follows?",
      "choices": [
        {
          "label": "`item:a,b`, because any empty-like value triggers defaults.",
          "verdict": "avoid",
          "outcome": "Only undefined or a missing argument activates this default.",
          "explain": "Null remains an explicit argument."
        },
        {
          "label": "`item:null,a,b`, because null becomes the first rest value.",
          "verdict": "avoid",
          "outcome": "The first positional parameter is prefix, not part of rest.",
          "explain": "Track the signature positions."
        },
        {
          "label": "`null:a,b`, because null does not trigger a default parameter and the rest values remain in order.",
          "verdict": "best",
          "outcome": "The result matches the parameter contract.",
          "explain": "If null should mean absent, normalize it explicitly with a nullish check."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting defaults to trigger on null.** Defaults apply to undefined only, so null flows into the body as a supplied value.
- **Placing a rest parameter before other parameters.** Rest syntax requires the last position and collects everything after earlier parameters.
- **Referencing later parameters in defaults.** Parameter scope is temporal, so forward references throw errors.
- **Confusing spread calls with rest collection.** Spread expands outgoing arguments, while rest collects incoming trailing arguments into an array.
- **Treating literal spread as a deep copy.** Object and array spread copy references at nested levels only.
:::

:::exam-lens Exam focus
- Predict default triggering for missing, undefined, and null arguments.
- Collect variable trailing arguments with a final rest parameter.
- Expand an array into call arguments with spread syntax.
- Compose new arrays and objects with literal spread and stated override order.
:::

## Summary

- **Default parameters**: Trigger defaults on undefined only and evaluate them per call.
- **Parameter order and expressions**: Order defaults so each refers only to earlier names.
- **Rest parameters**: Collect trailing variable arguments into a rest array.
- **Spread in calls**: Expand iterables into positional call arguments with spread.
- **Spread in literals**: Use literal spread for shallow composition with override order awareness.
- **arguments object contrast**: Prefer rest arrays over the legacy arguments object.
