---
id: jsa-l-4.2
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.2]
lang: en
title: "Closures, scope capture, and IIFE patterns"
summary: "Explain lexical scope and closures over captured variables, build private state factories, and recognise immediately invoked function expressions."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Closure
    title: "Closure (MDN)"
    checked: 2026-12-09
    expect: ["closure"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-09
    expect: ["arrow functions"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A counter factory must return functions that share one hidden count per created counter but never expose the count directly. A loop based version creates handlers that all report the final loop value instead of the value at creation time. An isolated initialisation block is also needed so temporary variables do not leak into surrounding script scope. The ticket asks for closure capture rules, per iteration binding with let, and the IIFE pattern for scoped setup code.

## What you need to know

### Core ideas


**Lexical scope**: Variables are resolved according to where code is written, through the chain of enclosing scopes up to the global scope. Functions carry their defining scope chain with them when they leave that scope, which is the foundation of closures. Runtime call location does not change the captured chain for ordinary variable resolution. Resolve names through the defining scope chain, not the calling code.

**Closures over variables**: A closure is a function that retains references to variables from its defining environment after that environment would otherwise be finished. Counters built this way keep private state reachable only through returned functions. Each factory invocation creates a fresh environment, so counters created separately do not share captured variables. Create one environment per factory call for independent private state.

**Shared capture in loops**: A single loop variable declared with var is one binding shared across iterations, so closures created in the loop all read the final value. Block scoped let creates a fresh binding per iteration, giving each closure its own captured value. The declaration kind therefore decides whether handlers see iteration values or the end state. Use let in loops when closures must capture per iteration values.

### How the pieces fit together


**IIFE structure**: An immediately invoked function expression creates a function and calls it in the same expression, commonly wrapped in parentheses for statement position. Variables declared inside stay scoped to that invocation and do not leak outward. The pattern historically provided module style isolation before block scoping became routine. Use an IIFE for one shot scoped initialisation in script style code.

**Capture by reference**: Closures capture variables by reference rather than by frozen value copies, so later assignments through any path are visible on the next closure call. Counter increments demonstrate the live binding behaviour directly. Readers who expect snapshot semantics predict stale values where live updates occur. Treat captured variables as live bindings, not snapshots.

**Scope and privacy**: Returned closure functions are the only surface over captured state, which provides privacy without class private fields. Multiple returned functions from one factory share that one environment intentionally, such as increment and read functions. Privacy by closure is therefore a scope design choice with clear sharing rules. Share one factory environment deliberately among cooperating returned functions.

| Declaration in loop | Bindings created | Closure reads |
|---|---|---|
| var i | one shared binding | final value in handlers |
| let i | one per iteration | iteration value per handler |
| factory variable | one per call | that call private state |

### Checking your understanding

Probe capture liveness by creating a closure over a let variable, changing the variable after creation, and calling the closure to observe the new value. That small experiment separates reference capture from value copying in one output line. Next, build three loop handlers with var and again with let, printing their results side by side to visualise shared versus per iteration bindings. Finish by wrapping a setup block in an IIFE and confirming that its temporary variables are unreachable outside while its side effects on outer objects persist. Those three observations cover the closure topics scenario questions rotate through: lifetime, sharing, and scope isolation for setup code.

Keep a short lab notebook habit for this course: record the snippet, the predicted value, the actual value, and one sentence naming the rule that explains any mismatch. That habit converts surprise output into a named rule, which is exactly the skill scenario questions measure. Revisit mismatches the next day with a fresh snippet built from the rule alone, so the rule is recalled rather than merely recognized on the page.

## How it works in practice

Two factory counters keep independent hidden counts through closures, and let scoped loop handlers each capture their own iteration value.

```js
function makeCounter(start) {
  let count = start;
  return {
    increment() { count++; return count; },
    value() { return count; }
  };
}
const a = makeCounter(10);
const b = makeCounter(0);
console.log(a.increment(), a.value(), b.value());
const handlers = [];
for (let i = 0; i < 3; i++) {
  handlers.push(() => i);
}
console.log(handlers.map((h) => h()));
```

Incrementing the first counter twice through its returned functions moves its private count from 10 to 12, while the second counter remains at zero because factory calls create separate environments. The handlers array returns 0, 1, and 2 because let creates a fresh binding per iteration, so each arrow closure captures its own value. Replacing let with var would collapse all three results to 3 through one shared binding. Exam questions present exactly those loop and factory arrangements and ask for printed sequences, and the binding analysis decides the answer before any function runs. Naming how many bindings exist is the core solving step.

## Common pitfalls

- **Capturing a var loop variable in handlers.** One shared binding makes every handler read the final loop value.
- **Expecting closures to snapshot values.** Captured bindings stay live, so later writes are visible on subsequent calls.
- **Sharing one factory environment accidentally.** Functions returned together share state by design and must be grouped deliberately.
- **Declaring setup variables at script top level without isolation.** An IIFE or block scope prevents temporary names from leaking outward.
- **Assuming returned functions expose captured variables.** Privacy holds until code deliberately returns accessors over the captured bindings.

## Exam focus

- Predict closure results for factories with independent captured environments.
- Distinguish var and let capture in loops that create handlers.
- State that closures capture live bindings resolved lexically.
- Explain IIFE scoping for isolated initialisation code.

## Summary

- **Lexical scope**: Resolve names through the defining scope chain, not the calling code.
- **Closures over variables**: Create one environment per factory call for independent private state.
- **Shared capture in loops**: Use let in loops when closures must capture per iteration values.
- **IIFE structure**: Use an IIFE for one shot scoped initialisation in script style code.
- **Capture by reference**: Treat captured variables as live bindings, not snapshots.
- **Scope and privacy**: Share one factory environment deliberately among cooperating returned functions.
