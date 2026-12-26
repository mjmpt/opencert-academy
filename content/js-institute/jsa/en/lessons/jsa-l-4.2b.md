---
id: jsa-l-4.2b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.2]
lang: en
title: "Binding context and higher order functions with decorators"
summary: "Fix receivers with bind, pass functions as values to higher order functions, and compose behaviour with wrapper style decorators."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Function/bind
    title: "Function.prototype.bind() (MDN)"
    checked: 2026-12-09
    expect: ["bind()"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-09
    expect: ["arrow functions"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Closure
    title: "Closure (MDN)"
    checked: 2026-12-09
    expect: ["closure"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A button object registers its own method as an event handler, and the handler loses its receiver when the event fires. A retry helper must accept an operation function and call it several times without duplicating loop code. A logging wrapper then needs to observe calls to another function while preserving its arguments, receiver, and return value. The ticket asks for context binding fixes, higher order function composition, and a decorator wrapper that changes observation without changing behaviour.
:::

## What you need to know

### Core ideas


**Functions as values**: A function value can be stored, passed as an argument, returned, and invoked later by a holder. Higher order functions are those that accept or return functions, enabling shared control flow such as repetition, mapping, and retry policies. Treating functions as ordinary values explains handler registration and callback based library design. Pass and return function values to share control flow in helpers.

**Receiver loss in callbacks**: Registering an object method as a bare function reference drops the receiver when the registrar later calls it plainly. The method then reads this fields from the wrong context or throws in strict mode. The fault lies in extraction at registration time, not in the later invocation site alone. Bind receivers at registration when handlers need object context.

**Function.prototype.bind**: Bind returns a new function preset with a chosen this value and optional leading arguments. The bound receiver survives later plain calls, which repairs event handler registration. Rebinding a bound function cannot replace its original receiver, so binding decisions are durable once made for that wrapper. Fix a receiver persistently with bind at the extraction point.

### How the pieces fit together


**call and apply invocation**: Call and apply invoke a function immediately with a supplied receiver, applying arguments unpacked or as an array respectively. They suit one shot borrowing and forwarding variable argument lists. Bind differs by producing a reusable configured function instead of invoking at once. Invoke immediately with call or apply, and configure for later with bind.

**Higher order repetition helpers**: A helper such as repeat(fn, times) centralises loop control while the supplied function provides per step behaviour. Callers compose behaviour by choosing functions rather than copying loops. Callback arguments may also include index or attempt information for richer policies. Centralise control flow in helpers and supply behaviour as functions.

**Decorator wrappers**: A decorator pattern wraps a function with another function that adds observation or transformation around the original call. The wrapper forwards arguments and receiver with apply style invocation and returns the original result. Logging, timing, and caching wrappers follow this shape without modifying the wrapped function definition. Wrap behaviour around a call while forwarding receiver and result.

| Technique | Timing | Receiver control |
|---|---|---|
| call | immediate | supplied at invocation |
| apply | immediate with array args | supplied at invocation |
| bind | returns new function | fixed on bound function |
| higher order helper | caller decides | callbacks receive helper context |

### Checking your understanding

Reproduce receiver loss first by extracting an object method into a variable and calling it plainly in strict mode, recording the thrown error or wrong read. Then repair the same call three ways in separate snippets: a wrapper arrow that calls the method on its object, an explicit call with the receiver, and bind at extraction time. Comparing the three repairs shows which contexts each technique fits, since bind suits stored handlers while call suits immediate invocation. Next, wrap a simple function with logging and confirm that arguments, receiver dependent results, and return values pass through unchanged. That pass through check is the acceptance test for decorator wrappers in scenario questions, where broken forwarding is the planted fault.

## How it works in practice

The repeat helper drives a supplied squaring function, bind preserves the account receiver for later plain calls, and the logging wrapper forwards the call while observing its result.

```js
function repeat(fn, times) {
  const results = [];
  for (let i = 0; i < times; i++) results.push(fn(i));
  return results;
}
const account = {
  balance: 20,
  read() { return this.balance; }
};
const boundRead = account.read.bind(account);
function withLog(fn) {
  return function(...args) {
    const out = fn.apply(this, args);
    console.log("saw", out);
    return out;
  };
}
console.log(repeat((i) => i*i, 3), boundRead());
console.log(withLog(boundRead)());
```

The repeat helper returns 0, 1, and 4 because the supplied callback computes squares for indexes 0 through 2. The bound reader returns 20 even when called as a plain variable, because bind fixed the account receiver at creation. The logging wrapper invokes the bound function through apply with the wrapper receiver and arguments, logs the observed result, and returns it unchanged to the caller. Exam questions layer those mechanisms by asking what a handler reads after registration, what a helper returns for given inputs, and whether a wrapper preserves results. Separating fixing, invoking, and wrapping steps answers each layer without conflation.

### Diagnostic follow-up

A detached button handler reads `undefined` for its balance, while `account.read()` returns 20. The method is being called without its original receiver. Confirm whether registration stores a bound function or a closure that calls the method on the account object. For a general decorator, inspect whether it forwards both arguments and receiver with `apply` and returns the original result. Test an event-style plain call and an explicit call with arguments; logging should observe behavior without replacing it. Do not repair a receiver problem by copying the balance into a global variable.

:::predict `account.read()` returns 20, but the detached handler reads `undefined`. What evidence identifies the issue?
Compare the receiver in the direct call with the detached call. Bind the method or use a closure that calls it on `account`. For wrappers, verify `apply` forwards receiver and arguments and that the wrapper returns the original result.
:::

:::warning Common pitfalls
- **Registering object methods without binding.** Receivers are lost at extraction, so handlers fail when invoked later by libraries.
- **Confusing bind with immediate invocation.** Bind returns a configured function, while call and apply invoke straight away.
- **Trying to rebind a bound function to a new receiver.** The first fixed receiver wins for bound functions.
- **Writing wrappers that drop arguments or receiver.** Decorators must forward both through apply style invocation to preserve behaviour.
- **Duplicating loops for each callback behaviour.** Higher order helpers centralise control flow and accept behaviour as values.
:::

:::exam-lens Exam focus
- Repair receiver loss for stored handlers with bind or wrapper arrows.
- Distinguish immediate call and apply invocation from bind configuration.
- Predict helper results when callbacks receive index or attempt arguments.
- Wrap a function with observation while forwarding receiver, arguments, and return value.
:::

## Summary

- **Functions as values**: Pass and return function values to share control flow in helpers.
- **Receiver loss in callbacks**: Bind receivers at registration when handlers need object context.
- **Function.prototype.bind**: Fix a receiver persistently with bind at the extraction point.
- **call and apply invocation**: Invoke immediately with call or apply, and configure for later with bind.
- **Higher order repetition helpers**: Centralise control flow in helpers and supply behaviour as functions.
- **Decorator wrappers**: Wrap behaviour around a call while forwarding receiver and result.
