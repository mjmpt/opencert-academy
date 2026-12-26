---
id: jsa-l-1.3
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.3]
lang: en
title: "Methods, this context, and receiver dependent calls"
summary: "Define object methods, explain how this binds at call time, and predict results when methods are extracted or called plainly."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-09
    expect: ["arrow functions"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Function/bind
    title: "Function.prototype.bind() (MDN)"
    checked: 2026-12-09
    expect: ["bind()"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A counter object exposes an increment method that updates its count field through this. Called as counter.increment(), the script works. A button handler then receives the extracted function and calls it without a receiver, and the count update fails. A second example borrows the same method onto another object with call, and the result surprises the team because the borrowed method updates the new receiver. The ticket asks for one explanation of method definition, receiver binding, and extraction that a reviewer can apply to every call site.
:::

## What you need to know

### Core ideas


**Methods as properties**: A method is a property whose value is a function, normally defined with the concise method syntax inside an object literal or class body. The function value itself does not capture an object when it is defined. Any coupling to a particular object arises later, at call time, through the receiver used for that invocation. Define the method once and describe the receiver separately at each call.

**The this binding**: Inside an ordinary function, this refers to the receiver of the current call rather than to the place where the function was written. A method call obj.method() sets this to obj, while a plain call setThis() sets this to undefined in strict mode or the global object in sloppy mode. That call time rule explains both the working counter and the failing handler. Predict this from the call expression, never from the definition site.

**Method extraction**: Extracting a method into a variable copies the function reference without its receiver. Calling the variable later therefore loses the original object context, even though the function text mentions this fields. Extraction is safe only when the function does not depend on a receiver or when a new receiver is supplied explicitly. Treat extraction as losing context unless the function is receiver independent.

### How the pieces fit together


**Explicit receivers**: The call and apply methods invoke a function with a chosen this value, and bind returns a new function preset with that receiver. These tools make borrowed methods work on a different receiver deliberately. They are the repair for extraction when direct method syntax is not available at the call site. Use call, apply, or bind when a function must run with a chosen receiver.

**Arrow functions and lexical this**: Arrow functions do not create their own this binding and instead capture this from the enclosing scope at definition time. They are useful for callbacks that must keep the surrounding receiver. The tradeoff is that arrows are unsuitable as ordinary methods when per call receiver variation is required. Use arrows for captured receiver callbacks, not for receiver varying methods.

**Strict mode receiver rules**: In strict mode a plain call passes undefined as this, so reading this.count throws. In sloppy mode the global object replaces a missing receiver, producing confusing global assignments instead of a clear error. Modules and class bodies run in strict mode, which makes receiver loss visible early. Expect strict mode to expose lost receivers as errors rather than global writes.

| Call form | this value | Typical outcome |
|---|---|---|
| obj.method() | obj | receiver fields update |
| const f = obj.method then f() | no receiver | fails or uses global object |
| method.call(other) | other | borrowed receiver updates |
| arrow callback inside method | enclosing receiver | captured context kept |

### Checking your understanding

Trace receiver values in a table with one row per call expression. For each row, write the expression, the receiver it supplies, and the field that the body will touch. Rows for a plain extracted call show no receiver, rows for a method call show the object before the dot, and rows for call show the argument supplied. Building that table for the counter example reveals why the same function text can update different objects. A valuable variation is to replace the ordinary method with an arrow function property and rerun the table: the extracted arrow keeps the captured counter receiver, which surprises readers who expect extraction to behave uniformly. Naming the function kind before tracing the call prevents that surprise.



## How it works in practice

The counter increments through a normal method call, then the extracted function is invoked with an explicit receiver, and finally the same method is borrowed onto a second object.

```js
const counter = {
  count: 0,
  increment() { this.count++; }
};
counter.increment();
const extracted = counter.increment;
extracted.call(counter);
console.log(counter.count);
const other = { count: 10 };
counter.increment.call(other);
console.log(other.count);
```

The first call sets this to counter and raises count to 1. Extraction alone would lose that receiver, so extracted.call(counter) supplies counter explicitly and raises the count to 2. Borrowing the method with call(other) then updates the second object to 11, proving that the function body follows whichever receiver the call supplies. No line changes the stored function, yet three different receiver outcomes occur, which is the central lesson. Exam scenarios present exactly these forms and ask what a field contains afterwards, so tracing the receiver in each call expression settles the question without guessing from the function definition.


### Worked diagnostic: the extracted callback updates the wrong receiver

A counter works when the caller uses counter.increment(), but a callback receives the extracted function and runs it later. The function body reads and writes this.count; extraction copied the function reference but not the counter receiver. In strict mode, a plain extracted call has this set to undefined and the field access fails. If the callback is deliberately bound to another object, the method updates that supplied receiver.

The example uses call for both invocations so the output is deterministic and does not depend on sloppy-mode global substitution. The first explicit receiver takes the counter from 0 to 1. The borrowed call changes the other object from 10 to 11 and leaves the original counter untouched. If an event callback must always use the original counter, create a bound function or an arrow callback in a context that already has the desired receiver. Do not assume the function remains attached to its original property after extraction.

At the call site, identify the expression before the function name and ask what receiver it supplies. A method call supplies the object before the dot, call supplies its first argument, and a plain strict-mode call supplies no receiver. Add a callback test that invokes the handler through the actual event path and checks both objects. This verifies receiver behavior at the boundary where the incident occurs.

```js
const counter = {
  count: 0,
  increment() { this.count++; }
};
const extracted = counter.increment;
extracted.call(counter);
const other = { count: 10 };
extracted.call(other);
console.log(counter.count, other.count);
```

```text
1 11
```

When the function crosses an event boundary, decide whether the API should receive a bound function or a small wrapper that calls the method. A bound function has its receiver fixed when bind is called; a wrapper can also control which event arguments are forwarded. Test the actual callback registration and removal path, since each API may require the same function identity for cleanup. A correct direct call alone does not establish that the callback lifecycle is correct.

:::predict Evidence: an extracted increment callback is invoked with call(other), and other.count rises from 10 to 11. Which object does the method body update?
It updates the receiver supplied to call, which is other. Extraction does not preserve the original receiver; bind or pass the intended receiver explicitly.
:::

:::warning Common pitfalls
- **Assuming this is fixed at definition time.** Ordinary functions receive this from each call, so the call expression decides the receiver.
- **Extracting methods into callbacks without binding.** The receiver is lost and field reads fail or target the wrong object.
- **Using arrow functions as receiver varying methods.** Arrows capture the enclosing receiver and ignore later call contexts.
- **Expecting sloppy mode global substitution to help.** It hides receiver loss by writing to the global object instead of failing clearly.
- **Forgetting that call supplies the receiver explicitly.** Borrowed methods update the supplied object, not the object they were written beside.
:::

:::exam-lens Exam focus
- Predict this for method calls, plain calls, extracted calls, and call or apply invocations.
- Explain why extracting a method breaks receiver dependent field access.
- Contrast ordinary method this binding with arrow function lexical capture.
- State the strict mode result when a receiver dependent function is called plainly.
:::

## Summary

- **Methods as properties**: Define the method once and describe the receiver separately at each call.
- **The this binding**: Predict this from the call expression, never from the definition site.
- **Method extraction**: Treat extraction as losing context unless the function is receiver independent.
- **Explicit receivers**: Use call, apply, or bind when a function must run with a chosen receiver.
- **Arrow functions and lexical this**: Use arrows for captured receiver callbacks, not for receiver varying methods.
- **Strict mode receiver rules**: Expect strict mode to expose lost receivers as errors rather than global writes.
