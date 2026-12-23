---
id: jse-l-5.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: en
title: "Function expressions and arrow functions"
summary: "How a function can be stored in a variable, how arrow syntax shortens a function, what hoisting allows and what it does not, and why an arrow function has no own this or arguments."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/function
    title: "function expression (MDN)"
    checked: 2026-12-06
    expect: ["function expression", "hoisted"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-06
    expect: ["this", "arguments"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["function expression", "arrow function"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Ticket: Arrow Helper Crashes Before Declaration and Loses `this`
The booking site team has a new style rule: short helpers are written as arrow functions. Tomas converts six helpers in the booking module. Two things go wrong. In one file he calls a helper above the line where he stored it in a `const`, and the page stops with a `ReferenceError`. In another place he turns a method of the cart object into an arrow function, and `this.items` inside it is no longer the cart. Neither problem is a mystery once you know two facts. A function stored in a variable is a **value**, and that value is created when its line runs. An arrow function takes its `this` from the scope around it, not from the object that calls it. Lesson 5.1 covered declarations, parameters and `return`. This lesson covers the other two ways to write a function.
:::

## Function expressions versus arrow functions

### A function expression stores a function in a variable

A **function expression** is a function written as part of another expression, most often on the right side of an assignment. The variable then holds the function, and you call it like any other value.

```js
const double = function (n) {
  return n * 2;
};
console.log(double(4));
```

The output is `8`. The variable `double` and the function object are two different things: the variable is a name, and the function is the value it holds. That is why a function can be passed to another function, stored in an array or returned from a function, as the next lessons show.

### Declarations are hoisted, expressions are not

A function declaration is available in its whole scope, including the lines above it. Lesson 5.1 showed that you may call a declaration before its own line. A function expression does not get that. Its variable is created when the line runs, so code above that line cannot use it.

```js
const greet = function (name) {
  return "Hello, " + name;
};
console.log(greet("Ada"));
```

The output is `Hello, Ada`. Now move the call above the definition.

```js
console.log(greet("Ada"));
const greet = function (name) {
  return "Hello, " + name;
};
```

This block prints nothing. It throws `ReferenceError: Cannot access 'greet' before initialization`. The name exists in the scope but is not usable until its line runs; that stretch is the **temporal dead zone**. With `var` the failure is different but just as real: the variable exists as `undefined`, so the call throws `TypeError: greet is not a function`. The rule to keep: **use a function expression only after the line that creates it**.

### Named function expressions

A function expression may have a name.

```js
const sumTo = function total(n) {
  if (n <= 1) {
    return 1;
  }
  return n + total(n-1);
};
console.log(sumTo(4));
```

The output is `10`. The name `total` belongs to the function itself and is visible **only inside its body**. It is useful for a function that calls itself, which lesson 5.2c explains, and for stack traces, where the line shows the name instead of the word "anonymous". Outside the function the name does not exist, so `console.log(total)` throws a `ReferenceError`. An arrow function cannot be named this way. It gets its `name` from the variable it is assigned to, so it cannot call itself by a private name.

### Arrow syntax

An arrow function puts the parameter list on the left of `=>` and the body on the right.

```js
const square = n => n * n;
const add = (a, b) => a + b;
const shout = () => "ready";
console.log(square(5));
console.log(add(2, 3));
console.log(shout());
```

The output is `25`, `5` and `ready`. Three details of the parameter list:

- With **one parameter** you may drop the parentheses: `n => n * n`.
- With **no parameter** you must keep them: `() => "ready"`.
- With **two or more parameters** you need them: `(a, b) => a + b`.

A body without braces is a **concise body**. Its value is returned automatically, with no `return` word, and you may not write `return` there, because `return n * n` is not an expression. A body in braces is a **block body**. It runs several statements and needs an explicit `return`.

```js
const label = (text) => {
  const upper = text.toUpperCase();
  return upper + "!";
};
console.log(label("hi"));
```

The output is `HI!`. The body uppercases the text and adds the exclamation mark.

An object literal cannot be a concise body, because the opening brace starts a block. Wrap it in parentheses.

```js
const makeSeat = (row, number) => ({ row: row, number: number });
console.log(makeSeat(3, 12));
```

The output is `{ row: 3, number: 12 }`. Without the outer parentheses, the engine reads the braces as a block, and the function returns `undefined`.

### An arrow has no own this or arguments

A method written with the shorthand `function` gets `this` from the object that calls it. An arrow function does not. It takes `this` from the scope where it was written, and that scope never changes.

```js
const cart = {
  items: 2,
  describePlain: function () {
    return "plain: " + this.items;
  },
  describeArrow: () => "arrow: " + this.items
};
console.log(cart.describePlain());
console.log(cart.describeArrow());
```

The output is `plain: 2` and `arrow: undefined`. The arrow was written at the top level of the script, so its `this` is the top level, and there is no `items` property there. This is why an arrow is the wrong tool for a method that needs the object, and the right tool for a callback inside a method, where you want the object to stay in reach.

Inside an ordinary function, `arguments` holds the arguments of **that** function. An arrow function has no `arguments` of its own, so the name resolves to the arguments of the enclosing function.

```js
function outer(a) {
  const readFirst = () => arguments[0];
  const readOwn = function () {
    return arguments[0];
  };
  return readFirst() + " " + readOwn();
}
console.log(outer(7));
```

The output is `7 undefined`. The arrow saw the `7` of `outer`, and the ordinary function saw its own empty `arguments`. An arrow also cannot be used with `new`, because it has no `prototype` and is not a constructor.

### Which form to use

| Form | Usable above its line | Own `this` | Own `arguments` | Works with `new` |
|---|---|---|---|---|
| Function declaration | Yes | Yes | Yes | Yes |
| Function expression | No | Yes | Yes | Yes |
| Arrow function | No | No, it takes the outer `this` | No | No |

:::predict Predict the output: `const make = () => { id: 1 }; console.log(make());`
It prints `undefined`. Without wrapping parentheses, `{ id: 1 }` is parsed as a block body with a label `id:` and no `return` statement. Write `() => ({ id: 1 })` to return an object literal.
:::

## Walkthrough: Converting helpers and fixing method `this`

Tomas rewrites the booking helpers. He keeps a declaration for the helpers that other files call, and uses arrows for the small ones that stay next to their use.

```js
const priceWithFee = (price, feePercent = 5) => price + price * feePercent / 100;
const formatTicket = (first, last) => last.toUpperCase() + ", " + first;
const isWeekend = (day) => day === "Sat" || day === "Sun";
const summary = (items) => {
  let total = 0;
  for (let i = 0; i < items.length; i++) {
    total += items[i];
  }
  return { count: items.length, total: total };
};

console.log(priceWithFee(20));
console.log(formatTicket("Ada", "Lovelace"));
console.log(isWeekend("Sun"));
console.log(isWeekend("Mon"));
console.log(summary([20, 8, 15]));
```

The output is `21`, `LOVELACE, Ada`, `true`, `false` and `{ count: 3, total: 43 }`. The first three are concise bodies, so they need no `return`. The last one counts with a loop and returns an object, so it uses a block body and parentheses around the object.

Then he fixes the two bugs from the ticket. The helper that was called too early moves **below** its definition, and the file now loads in the right order.

```js
const seatLabel = (row, number) => "row " + row + ", seat " + number;
console.log(seatLabel(3, 12));
```

The output is `row 3, seat 12`. The second fix is the method that needed the object. Tomas keeps it as a normal method, because it reads `this.items`, and he writes the callback inside it as an arrow so that `this` still means the cart.

```js
const cart = {
  items: 3,
  describeLater: function () {
    const say = () => "cart with " + this.items + " items";
    return say();
  }
};
console.log(cart.describeLater());
```

The output is `cart with 3 items`. The arrow took `this` from `describeLater`, where it is the cart. If `say` had been written as a plain `function`, its `this` would have been the cart as well, because the caller is the method; the arrow simply removes the doubt. The reviewer merges the change with one note in the style guide: arrows for short callbacks, normal functions for methods.

:::warning Function expression and arrow pitfalls
- **Using a function expression before its line.** The variable is in its temporal dead zone, so the call throws a `ReferenceError`. Declare first, call after.
- **Forgetting the parentheses around a returned object.** `() => { row: 3 }` is a block, and the result is `undefined`. Write `() => ({ row: 3 })`.
- **Writing `return` in a concise body.** `n => return n * 2` is a `SyntaxError`. A concise body returns its value on its own.
- **Expecting `this` to be the object.** An arrow takes `this` from the scope around it. Use a normal method when the body needs the object.
- **Using an arrow as a constructor.** `new` on an arrow throws a `TypeError`, because an arrow is not a constructor.
- **Reading `arguments` inside an arrow.** You get the arguments of the enclosing function, which may be empty or belong to another function.
:::

:::exam-lens What JSE-5.2 (expressions and arrows) tests
- Tell a function declaration from a function expression, and say which one is hoisted.
- Predict the `ReferenceError` when a function expression is used above its line.
- Write an arrow function with one parameter, no parameter and several parameters.
- Predict the value of a concise body and of a block body, including the object literal case.
- Explain why `this` inside an arrow is not the object that calls it.
- Say what `arguments` means inside an arrow function.
:::

## Quick recap

- A function expression stores a function in a variable, so the function is a value like any other.
- Declarations are hoisted and can be called above their line. Expressions cannot, and using one too early throws a `ReferenceError`.
- A named function expression keeps its name inside the body only, which helps recursion and stack traces.
- Arrow syntax drops the parentheses for a single parameter, and a concise body returns its value without `return`.
- A block body needs `return`, and a returned object literal needs parentheses.
- An arrow function has no own `this`, no own `arguments`, no `prototype` and cannot be used with `new`.
