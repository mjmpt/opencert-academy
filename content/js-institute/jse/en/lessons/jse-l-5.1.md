---
id: jse-l-5.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.1]
lang: en
title: "Defining and calling functions"
summary: "How to declare functions, call them with arguments, use parameters and return values, what happens when arguments are missing or extra, and how a function ends at return."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["function declaration", "return"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/function
    title: "function declaration (MDN)"
    checked: 2026-12-06
    expect: ["function"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Default_parameters
    title: "Default parameters (MDN)"
    checked: 2026-12-06
    expect: ["default"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Tomas notices that the booking code has the same lines in six places: calculate a price with a fee, format a name, check an email. Every change has to be made six times, and one place always gets forgotten. His lead says: "Put it in a function." A **function** is a named block of code that you write once and use as often as needed. It is the most important building block of the language, and a large part of the exam is about it.

## What you need to know

### Declaring a function

A **function declaration** uses the keyword `function`, a name, a list of parameters in parentheses and a body in braces.

```js
function greet(name) {
  return "Hello, " + name;
}
```

Writing the declaration only **defines** the function. Nothing runs until you **call** it. Function names follow the same rules as variable names, and by convention they are verbs in camelCase: `calculateTotal`, `formatName`, `isValidEmail`.

### Calling a function

You call a function by writing its name followed by parentheses, with the values to pass.

```js
function greet(name) {
  return "Hello, " + name;
}
const message = greet("Ada");
console.log(message);
console.log(greet("Grace"));
```

The output is `Hello, Ada` and `Hello, Grace`. The call is an **expression**: its value is whatever the function returns. If you write the name without parentheses, `greet`, you get the function itself, not a call.

### Parameters and arguments

The names in the declaration are **parameters**. The values you pass in the call are **arguments**. Each argument is matched to the parameter in the same position.

```js
function total(price, quantity) {
  return price * quantity;
}
console.log(total(4, 3));
console.log(total(4));
console.log(total(4, 3, 99));
```

The output is `12`, `NaN` and `12`. With only one argument, `quantity` is `undefined`, and `4 * undefined` is `NaN`. A third argument that no parameter receives is ignored. JavaScript does not check the number of arguments. A **default parameter value** fills in a missing argument.

```js
function total(price, quantity = 1) {
  return price * quantity;
}
console.log(total(4));
console.log(total(4, 3));
console.log(total(4, undefined));
```

The output is `4`, `12` and `4`. A default is used when the argument is missing or is `undefined`.

### The return statement

The `return` statement ends the function and hands a value back to the caller. Code after `return` in the same path never runs.

```js
function check(n) {
  if (n < 0) {
    return "negative";
  }
  return "ok";
  console.log("never reached");
}
console.log(check(-1));
console.log(check(5));
```

The output is `negative` and `ok`. A function with no `return`, or with a `return` that has no value, gives back `undefined`.

```js
function noReturn() {
  const x = 5;
}
function emptyReturn() {
  return;
}
console.log(noReturn());
console.log(emptyReturn());
```

Both calls print `undefined`. A frequent bug is a function that prints with `console.log` but does not return anything, so that the caller receives `undefined`.

A function can return only one value, but that value may be an array or an object that holds several.

```js
function minMax(list) {
  return { min: Math.min(...list), max: Math.max(...list) };
}
console.log(minMax([4, 9, 2]));
```

The output is `{ min: 2, max: 9 }`.

One more trap: a `return` followed by a line break returns `undefined`, because the engine adds a semicolon after `return`. Start the returned expression on the same line.

### Functions are hoisted

A function declaration is available in its whole scope, also **before** the line where it is written. You may call it above its declaration.

```js
console.log(double(4));
function double(n) {
  return n * 2;
}
```

The output is `8`. This is not true for functions stored in variables, as the next lesson shows.

### Arguments: values and references

Primitive arguments are passed as **copies of the value**. Changing the parameter does not change the caller's variable. Objects and arrays are passed as **references** to the same object, so changing a property inside the function changes the caller's object too.

```js
function changeAll(n, list, obj) {
  n = 99;
  list.push("new");
  obj.done = true;
}
let num = 1;
const arr = ["old"];
const o = {};
changeAll(num, arr, o);
console.log(num, arr, o);
```

The output is `1 [ 'old', 'new' ] { done: true }`. The number stayed the same, while the array and the object changed.

| Concept | Where it appears | Example |
|---|---|---|
| Parameter | In the declaration | `price`, `quantity` in `function total(price, quantity)` |
| Argument | In the call | `4`, `3` in `total(4, 3)` |
| Return value | After `return` | `price * quantity` |
| Default value | After `=` in the parameter | `quantity = 1` |

## How it works in practice

Tomas turns the six repeated blocks into three small functions and calls them from everywhere.

```js
function calculateTotal(price, quantity = 1, feePercent = 5) {
  const subtotal = price * quantity;
  return subtotal + subtotal * feePercent / 100;
}

function formatName(first, last) {
  return last.toUpperCase() + ", " + first;
}

function isValidEmail(text) {
  return text.includes("@") && text.indexOf("@") > 0;
}

console.log(calculateTotal(20));
console.log(calculateTotal(20, 3));
console.log(calculateTotal(20, 3, 0));
console.log(formatName("Ada", "Lovelace"));
console.log(isValidEmail("ada@example.com"));
console.log(isValidEmail("@example.com"));
```

The output is `21`, `63`, `60`, `LOVELACE, Ada`, `true` and `false`. Each function does one job, has a clear name, and returns a value instead of printing it. The caller decides what to do with the result: show it, store it or test it. A function that returns is much easier to test than one that writes to the page.

When he tests the old code, he finds the missing-argument bug in the price calculation. A caller passed only the price and got `NaN` on the page. The default parameter `quantity = 1` removes the problem.

He also writes a short function that shows the difference between printing and returning.

```js
function printDouble(n) {
  console.log(n * 2);
}
function returnDouble(n) {
  return n * 2;
}
const a = printDouble(4);
const b = returnDouble(4);
console.log(a);
console.log(b);
```

The output is `8`, `undefined` and `8`. The first call printed `8` as a side effect and returned `undefined`, so `a` holds `undefined`. The second call returned `8`, and `b` holds it. The reviewer asks for the rule to go into the team guide: a function should either calculate and return, or act and return nothing, and the name should say which one.

## Common pitfalls

- **Printing instead of returning.** The caller then receives `undefined`. Use `return`.
- **Forgetting the parentheses in a call.** `greet` is the function, and `greet()` is the call.
- **Missing arguments.** The parameter is `undefined`, and arithmetic gives `NaN`. Use default values or check the input.
- **Putting code after `return`.** It never runs.
- **Starting the returned value on a new line.** `return` followed by a line break returns `undefined`.
- **Changing an object argument by accident.** The caller's object changes too. Copy it first if you must not alter it.

## Exam focus

- Write and call a function, and tell parameters from arguments.
- Predict the return value, including `undefined` when `return` is missing.
- Know what happens with too few and too many arguments, and use default values.
- Explain that a function declaration is hoisted.
- Predict whether a caller's variable changes when a function modifies its parameter.

## Summary

- A function is declared with `function name(parameters) { ... }` and run by calling `name(arguments)`.
- `return` ends the function and gives back a value. Without it the result is `undefined`.
- Missing arguments are `undefined`, and extra arguments are ignored.
- Default values fill in missing arguments.
- Function declarations are hoisted and can be called before their line.
- Primitives are passed by value, objects and arrays by reference.
