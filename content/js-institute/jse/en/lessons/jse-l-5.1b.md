---
id: jse-l-5.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.1]
lang: en
title: "Scope in functions, default and rest parameters"
summary: "How local and global scope work inside functions, how nested functions read outer variables, how a closure keeps its variable, and how default and rest parameters make signatures flexible."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["scope", "return"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Default_parameters
    title: "Default parameters (MDN)"
    checked: 2026-12-06
    expect: ["default"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/rest_parameters
    title: "Rest parameters (MDN)"
    checked: 2026-12-06
    expect: ["rest"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Scope
    title: "Scope (MDN glossary)"
    checked: 2026-12-06
    expect: ["scope"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Ticket: Shared Global `discount` and Rigid Parameter List
A code review of the booking module finds three problems. A variable `discount` is declared at the top of the file and changed by two different functions, so nobody knows its value at a given moment. A helper that totals prices takes exactly three parameters, so a booking with four items is wrongly priced. A counter for the ticket numbers has to remember its last value between calls without being a global. These problems are about scope and about the shape of parameter lists, and Tomas needs the tools to fix them: local variables, rest parameters and closures.
:::

## Function scope, closures, default and rest parameters

### Local and global variables in functions

A variable declared inside a function with `let`, `const` or `var` is **local**: it exists only while the function runs, and only code inside the function can see it. The parameters are local too. Each call creates fresh local variables, so two calls do not share them.

```js
let counter = 100;
function show() {
  const counter = 5;
  console.log(counter);
}
show();
console.log(counter);
```

The output is `5` and `100`. The function's `counter` shadows the global one. A function **can read** a variable from an enclosing scope, and it can also change it if it is declared with `let` or `var`.

```js
let total = 0;
function add(n) {
  total += n;
}
add(5);
add(10);
console.log(total);
```

The output is `15`. This is exactly the pattern that makes `discount` hard to follow in the review: any function may change it, from anywhere. A safer design passes the value in as an argument and returns the new value.

### Lexical scope

JavaScript uses **lexical scope**: what a function can see is decided by where it is **written**, not by where it is called. A function written inside another function can use the outer function's variables.

```js
function outer() {
  const city = "Lisbon";
  function inner() {
    return "Hello from " + city;
  }
  return inner();
}
console.log(outer());
console.log(typeof city);
```

The output is `Hello from Lisbon` and `undefined`. The inner function reads `city`, but code outside `outer` cannot. When a name is not found in the current scope, the engine looks in the enclosing scope, and then in the next one outward, up to the global scope. This chain is the **scope chain**.

### Accidental globals

If you assign to a name that was never declared, sloppy mode creates a **global** variable. This is a classic bug, and in strict mode the assignment raises a `ReferenceError`.

```js
function setPrice() {
  price = 20;
}
setPrice();
console.log(price);
```

In a classic script this prints `20`, because `price` became global. Always declare variables with `const` or `let`.

### Closures

A **closure** is a function together with the variables it can see from the place where it was written. If the inner function is returned, it keeps using the outer variable even after the outer function has finished. This lets you keep private state without a global.

```js
function makeTicketCounter() {
  let last = 1000;
  return function next() {
    last++;
    return last;
  };
}
const counterA = makeTicketCounter();
const counterB = makeTicketCounter();
console.log(counterA());
console.log(counterA());
console.log(counterB());
```

The output is `1001`, `1002` and `1001`. Each call to `makeTicketCounter` creates its own `last`, and each returned function keeps its own. Nobody outside can change `last` directly.

### Default parameters

A default value after `=` is used when the argument is missing or `undefined`. A default can be any expression, and it can use earlier parameters.

```js
function priceWithFee(price, fee = price * 0.1) {
  return price + fee;
}
console.log(priceWithFee(100));
console.log(priceWithFee(100, 5));
console.log(priceWithFee(100, null));
```

The output is `110`, `105` and `100`. The value `null` is **not** replaced, because only `undefined` triggers the default. With `null` as the fee, `100 + null` is `100`.

### Rest parameters

A **rest parameter** has three dots before its name and must be the last parameter. It collects all remaining arguments into a real array.

```js
function sum(...numbers) {
  let result = 0;
  for (const n of numbers) {
    result += n;
  }
  return result;
}
console.log(sum());
console.log(sum(1, 2));
console.log(sum(1, 2, 3, 4));

function label(prefix, ...parts) {
  return prefix + ":" + parts.join("/");
}
console.log(label("seat", "A", 12));
```

The output is `0`, `3`, `10` and `seat:A/12`. This solves the four-item booking, since the function accepts any number of prices. In the other direction, the **spread** syntax `...list` in a call expands an array into separate arguments: `Math.max(...[4, 9, 2])` is `9`.

| Feature | Syntax | Purpose |
|---|---|---|
| Local variable | `const x` inside the function | Private to one call |
| Default parameter | `function f(a, b = 1)` | Fill in a missing or `undefined` argument |
| Rest parameter | `function f(...args)` | Collect any number of arguments in an array |
| Spread in a call | `f(...list)` | Pass array items as separate arguments |
| Closure | Inner function returned | Keep private state between calls |

:::predict Predict the output: `function addFee(price, fee = 10) { return price + fee; } console.log(addFee(100, undefined), addFee(100, null));`
It prints `110 100`. Default parameters trigger only for missing arguments or `undefined`. Passing `null` bypasses the default and coerces `null` to `0` in `100 + null`.
:::

## Browser code workbench: refactor to default and rest parameters

Update the helper below so it uses a rest parameter (`...prices`) instead of three fixed parameters, and adds a default parameter `discount = 0` inside `applyDiscount(price, discount = 0)` without reading any outer global variable.

```oca-lab
{
  "id": "jse-l-5-1b-rest-default",
  "type": "code",
  "lang": "javascript",
  "file": "pricing-helpers.js",
  "title": "Use rest parameters and pure default parameters",
  "prompt": "Update sumPrices to accept (...prices) and update applyDiscount to accept (price, discount = 0) with no reliance on globalDiscount.",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "let globalDiscount = 10;\nfunction applyDiscount(price) {\n  return price - price * globalDiscount / 100;\n}\nfunction sumPrices(a, b, c) {\n  return a + b + c;\n}",
  "hint": "Use function applyDiscount(price, discount = 0) and function sumPrices(...prices) { return prices.reduce((s, p) => s + p, 0); }.",
  "diagnostics": [
    { "match": "globalDiscount", "why": "Remove references to globalDiscount so applyDiscount depends only on its parameters." }
  ],
  "tests": [
    {
      "name": "Add default parameter discount = 0",
      "mustMatch": "function\\s+applyDiscount\\s*\\(\\s*price\\s*,\\s*discount\\s*=\\s*0\\s*\\)",
      "okMsg": "applyDiscount is now pure and defaults missing discount to 0.",
      "failMsg": "Write function applyDiscount(price, discount = 0)."
    },
    {
      "name": "Use rest parameter ...prices",
      "mustMatch": "function\\s+sumPrices\\s*\\(\\s*\\.\\.\\.prices\\s*\\)",
      "okMsg": "sumPrices now handles any number of item prices.",
      "failMsg": "Write function sumPrices(...prices)."
    },
    {
      "name": "Remove outer globalDiscount dependency",
      "mustNotMatch": "globalDiscount",
      "okMsg": "No hidden global state remains.",
      "failMsg": "Remove globalDiscount completely."
    }
  ]
}
```

## Walkthrough: Replacing globals, fixed args, and shared state

Tomas fixes the three findings of the review. First he removes the shared `discount` and passes it as a parameter, with a default.

```js
function applyDiscount(price, discountPercent = 0) {
  return price - price * discountPercent / 100;
}
console.log(applyDiscount(200));
console.log(applyDiscount(200, 10));
console.log(applyDiscount(200, 25));
```

The output is `200`, `180` and `150`. No global variable is read or written, so every call can be understood from its arguments alone and tested without setup.

Then the price total. He replaces the fixed list of three parameters with a rest parameter.

```js
function totalPrice(...prices) {
  return prices.reduce((sum, p) => sum + p, 0);
}
console.log(totalPrice(10, 20, 30));
console.log(totalPrice(10, 20, 30, 40));
const cart = [5, 5, 5, 5, 5];
console.log(totalPrice(...cart));
```

The output is `60`, `100` and `25`. The helper works for a cart of any length, and the spread call passes an array. (The method `reduce` is explained with the other array methods; here it adds the numbers up, starting from 0.)

Finally the ticket numbers with a closure, shown in the section above. He puts the counter in a small module, so that the only way to get a number is to call `next()`. The final check is a test with two counters, to show that they do not interfere. The review is closed, and the team agrees on one rule for functions: no hidden shared variables, and every variable declared at the smallest scope that needs it.

:::warning Scope, default, and rest parameter pitfalls
- **Changing a global variable inside a function.** It makes the code hard to follow. Pass values in and return results.
- **Forgetting that parameters are local.** Reassigning a primitive parameter does not change the caller's variable.
- **Assigning to an undeclared name.** It creates a global in sloppy mode. Declare it.
- **Expecting `null` to trigger a default.** Only `undefined` does.
- **Placing a rest parameter anywhere but last.** That is a syntax error.
- **Reading an inner variable from outside.** It is out of scope. Return it or restructure.
:::

:::exam-lens What JSE-5.1 (scope, defaults, rest, closures) tests
- Trace which variable a name refers to when local and global names are equal.
- Explain that inner functions can read outer variables, but not the reverse.
- Use default parameters, and know that only `undefined` triggers them.
- Write and call a function with a rest parameter.
- Recognise a closure that keeps a private counter.
:::

## Quick recap

- Variables and parameters declared in a function are local to each call.
- A function can read variables of its enclosing scopes, following the scope chain from inside to outside.
- Assigning to an undeclared name can create a global. Always declare.
- A closure keeps the outer variables alive, which gives private state.
- A default parameter is used when the argument is missing or `undefined`.
- A rest parameter, written `...name` and always last, collects extra arguments into an array.
