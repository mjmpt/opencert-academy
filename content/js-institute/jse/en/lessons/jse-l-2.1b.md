---
id: jse-l-2.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.1]
lang: en
title: "Scope, shadowing and hoisting"
summary: "Where a variable can be seen (global, function and block scope), how an inner name shadows an outer one, and how hoisting and the temporal dead zone treat var, let and const."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/let
    title: "let (MDN)"
    checked: 2026-12-06
    expect: ["temporal dead zone", "block-scoped"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/var
    title: "var (MDN)"
    checked: 2026-12-06
    expect: ["function-scoped", "hoist"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Hoisting
    title: "Hoisting (MDN glossary)"
    checked: 2026-12-06
    expect: ["hoist"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Scope
    title: "Scope (MDN glossary)"
    checked: 2026-12-06
    expect: ["scope"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A bug report arrives for the booking site: "The discount label shows the wrong number after the loop finishes." Tomas finds a `for` loop that declares its counter with `var`, and then later code that reads the same name outside the loop. A second ticket says that a variable is `undefined` when it "should be there already", even though the code declares it a few lines below. Both bugs have the same root: scope and hoisting. To fix them, Tomas needs to know exactly where each declaration is visible and when it becomes usable.

## What you need to know

### What scope means

The **scope** of a variable is the part of the program where its name can be used. Outside that part, the name does not exist. Scope keeps one piece of code from changing another's variables by accident. JavaScript has three kinds you must know.

- **Global scope.** A variable declared outside any function or block is visible everywhere in the script.
- **Function scope.** A variable declared inside a function is visible only inside that function.
- **Block scope.** A **block** is the code between `{` and `}`, for example the body of an `if` or a `for`. `let` and `const` declared in a block are visible only inside it.

```js
const site = "booking";
function showUser() {
  const user = "Ada";
  if (true) {
    const note = "inside block";
    console.log(site, user, note);
  }
  console.log(typeof note);
}
showUser();
console.log(typeof user);
```

The output is `booking Ada inside block`, then `undefined`, then `undefined`. The `note` constant lives only in the `if` block, and `user` lives only in the function. The `typeof` operator returns `"undefined"` for a name that is out of scope, instead of raising an error.

### var ignores blocks

`var` is **function-scoped**. A `var` declared inside an `if` or a `for` is visible in the whole function, not only in the block. This is the cause of Tomas's first bug.

```js
for (var i = 0; i < 3; i++) {
  // loop body
}
console.log(i);
```

This prints `3`. The counter `i` is still alive after the loop and holds the last value. With `let` the same code fails, which is the safer behaviour.

```js
for (let j = 0; j < 3; j++) {
  // loop body
}
console.log(typeof j);
```

This prints `undefined`, because `j` exists only inside the loop. Use `let` for counters so that they cannot leak.

### Shadowing

**Shadowing** happens when an inner scope declares a name that already exists in an outer scope. Inside the inner scope, the new name hides the outer one. The outer variable is not changed.

```js
let level = "outer";
function demo() {
  let level = "inner";
  console.log(level);
}
demo();
console.log(level);
```

The output is `inner`, then `outer`. The function's `level` shadows the global one for as long as the function runs. Shadowing is legal and sometimes useful, but it can confuse readers. If you see an unexpected value, check whether an inner declaration is hiding the name you meant.

One restriction: you cannot use `var` and `let` for the same name in the same scope. `let x = 1; var x = 2;` in one scope is a syntax error. A `let` inside a nested block may shadow an outer `var` or `let`, because it is a different scope.

### Hoisting

**Hoisting** describes how declarations are processed before the code runs. The engine reads the scope first and registers the names, then it executes line by line. For `var`, the name is registered and given the value `undefined` at the top of its function. The assignment stays where you wrote it.

```js
console.log(price);
var price = 20;
console.log(price);
```

This prints `undefined` and then `20`. It does not raise an error, because `price` already exists when the first line runs, but its value has not been assigned yet. That explains Tomas's second ticket.

Function declarations are hoisted completely: you can call them before the line where they are written. Function expressions assigned to a variable are not, because only the variable name is hoisted.

### The temporal dead zone

`let` and `const` are also processed before execution, but they are not given a starting value. From the start of the block until the declaration line runs, the name is in the **temporal dead zone (TDZ)**. Reading it in that period raises a `ReferenceError`.

```js
try {
  console.log(discount);
  let discount = 10;
} catch (error) {
  console.log(error.name);
}
```

The output is `ReferenceError`. This is better than the silent `undefined` from `var`, because the mistake is reported at once. MDN states that `let` declarations can only be accessed after the place of declaration is reached.

| Behaviour | `var` | `let` | `const` |
|---|---|---|---|
| Scope | Function | Block | Block |
| Use before declaration | `undefined` | `ReferenceError` (TDZ) | `ReferenceError` (TDZ) |
| Redeclare in same scope | Allowed | Syntax error | Syntax error |
| Leaks out of a loop or `if` | Yes | No | No |

### Global variables and good habits

Variables in the global scope can be read and changed by any code, including scripts from other files on the page. Too many of them make bugs hard to trace. Keep variables as local as possible, declare them at the top of the scope where they are used, and give every inner variable its own meaningful name instead of reusing an outer one.

## How it works in practice

Tomas reproduces the first bug in a small file. A discount is calculated inside a loop, and the page then shows the value after the loop.

```js
var discount = 5;
for (var i = 0; i < 3; i++) {
  var discount = i * 10;
}
console.log(discount);
```

The output is `20`, not `5`. The second `var discount` is the same variable as the first, because `var` ignores the loop block. The loop overwrote the original value. He rewrites it with `let`, giving the loop its own variable.

```js
let discount = 5;
for (let i = 0; i < 3; i++) {
  const stepDiscount = i * 10;
  console.log(stepDiscount);
}
console.log(discount);
```

The loop prints `0`, `10`, `20`, and the last line prints `5`. The outer `discount` is unchanged because the loop works on its own `stepDiscount`.

For the second ticket, he finds a call to a helper variable before its `var` line. He moves the declaration to the top of the function and changes it to `const`. If anyone moves the line down again, the code now raises a `ReferenceError` immediately, and the fault shows in the very first test run.

He writes a three-line rule for the team wiki: declare with `const` or `let` at the top of the smallest scope that needs the name, never reuse an outer name, and treat any `var` in a code review as a question to answer. The tickets are closed, and the discount label shows the right number.

## Common pitfalls

- **Reading a `var` loop counter after the loop.** It still exists and holds the final value. Use `let` in `for`.
- **Reusing an outer name inside a function.** The inner name shadows the outer one, and the outer value looks unchanged or ignored. Rename the inner variable.
- **Expecting `var` to raise an error before its line.** It yields `undefined`. The wrong value may travel a long way before it causes a visible bug.
- **Calling a function expression before it is assigned.** `const run = function() {}` is not hoisted like a function declaration. Calling `run()` earlier raises an error.
- **Creating accidental globals.** Assigning to a name never declared may create a global in sloppy mode. Always declare with `let` or `const`.
- **Using a `let` or `const` before its line.** The temporal dead zone raises a `ReferenceError`. Declare first, use after.

## Exam focus

- Name the three scopes and say which keywords are block scoped and which are function scoped.
- Predict the output of code where an inner declaration shadows an outer one.
- Explain hoisting for `var` and the temporal dead zone for `let` and `const`.
- Know that `typeof` on an undeclared name returns `"undefined"`, while reading it raises a `ReferenceError`.
- Say why a `var` counter is still readable after a loop.

## Summary

- Scope is the part of a program where a name is visible: global, function or block.
- `let` and `const` are block scoped. `var` is function scoped and ignores blocks.
- An inner declaration with the same name shadows the outer one without changing it.
- `var` is hoisted with the value `undefined`. `let` and `const` are in the temporal dead zone until their line runs.
- Reading a name in the temporal dead zone raises a `ReferenceError`.
- Keep scopes small and names unique to avoid surprises.
