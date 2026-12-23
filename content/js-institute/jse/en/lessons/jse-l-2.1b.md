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

:::brief Bug Ticket: Leaking Loop Counter and Early `undefined` Discount
Two bug reports hit the booking site sprint board. First: "The final discount label displays `20` instead of `5` after the loop finishes." Tomas finds a `for` loop that declares `var discount` inside the loop body, overwriting an outer variable with the same name. Second: "A helper logs `undefined` even though `price` is assigned three lines below." Both bugs come from how JavaScript resolves scope, shadowing, and hoisting.
:::

## The three levels of scope

The **scope** of a variable defines the region of code where its identifier is visible and usable. Tight scopes prevent unrelated parts of a program from accidentally colliding on variable names. JavaScript uses three primary scopes:

- **Global scope:** Declared outside any function or block, visible everywhere in the script.
- **Function scope:** Declared inside a function body, visible only within that function.
- **Block scope:** Declared inside `{ ... }` (such as an `if` branch or `for` loop) with `let` or `const`, visible only inside that block.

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

Output: `booking Ada inside block`, then `undefined`, then `undefined`. `note` dies at the closing brace of the `if` block, and `user` dies at the closing brace of `showUser`. Calling `typeof` on an out-of-scope identifier returns `"undefined"` without throwing an error.

### Why `var` leaks out of blocks

Because `var` is **function-scoped**, it ignores block boundaries like `if` statements and `for` loops:

```js
for (var i = 0; i < 3; i++) {
  // loop body
}
console.log(i);
```

This prints `3` after the loop ends. Replacing `var` with `let` keeps `j` confined to the loop:

```js
for (let j = 0; j < 3; j++) {
  // loop body
}
console.log(typeof j);
```

This prints `undefined`. Always declare loop counters with `let` so they cannot pollute the surrounding function.

## Variable shadowing

**Shadowing** occurs when an inner scope declares a variable with the exact same name as an outer scope. Inside the inner scope, references resolve to the inner binding while the outer binding remains untouched.

```js
let level = "outer";
function demo() {
  let level = "inner";
  console.log(level);
}
demo();
console.log(level);
```

Output: `inner`, then `outer`. Shadowing is legal, yet it confuses readers during debugging. Prefer distinct, descriptive names in nested scopes. Note that you cannot mix `let` and `var` for the same identifier inside the *same* scope (`let x = 1; var x = 2;` throws a `SyntaxError`). A nested block may shadow an outer binding because it creates a new scope.

## Hoisting and the temporal dead zone

Before executing a scope line by line, the JavaScript engine registers declarations during a creation phase. That behavior is called **hoisting**.

- **`var` declarations** are hoisted to the top of their enclosing function (or global scope) and initialized to `undefined`. The assignment stays on its original line.
- **Function declarations** (`function greet() {}`) are hoisted with their full body, so they can be called before the line where they appear.
- **Function expressions** assigned to a variable (`const run = function() {}`) follow the variable's hoisting rule, not the function declaration rule.
- **`let` and `const` declarations** are registered in the block scope, yet remain **uninitialized** until execution reaches their declaration line. The region from the start of the block until that line is the **temporal dead zone (TDZ)**. Reading a TDZ binding throws a `ReferenceError`.

```oca-walkthrough
{
  "id": "jse-l-2-1b-scope-tdz",
  "mode": "flow",
  "platform": "JavaScript Execution Context",
  "title": "Creation phase versus execution phase for var, let, and const",
  "caption": "Why reading var early yields undefined while reading let or const early throws ReferenceError in the temporal dead zone.",
  "trademark": "Illustrative execution diagram. JavaScript is a registered trademark of Oracle Corporation. ECMAScript is a standard of Ecma International.",
  "nodes": [
    { "id": "create", "role": "Phase 1", "label": "Creation Phase (Hoist)" },
    { "id": "tdz", "role": "Binding State", "label": "TDZ (let / const)" },
    { "id": "varInit", "role": "Binding State", "label": "var = undefined" },
    { "id": "exec", "role": "Phase 2", "label": "Line-by-Line Execution" }
  ],
  "edges": [
    { "from": "create", "to": "tdz", "label": "register let/const" },
    { "from": "create", "to": "varInit", "label": "register var" },
    { "from": "tdz", "to": "exec", "label": "initialized at line" },
    { "from": "varInit", "to": "exec", "label": "assigned at line" }
  ],
  "steps": [
    {
      "label": "1. Engine scans the scope before running line 1",
      "note": "Declarations are registered in the scope environment record. No user code has executed yet.",
      "activeNodes": ["create"],
      "states": { "create": "scanning scope" },
      "badge": "Applies to every function and block"
    },
    {
      "label": "2. var is initialized to undefined; let and const enter TDZ",
      "note": "Reading var before its declaration returns undefined silently. Reading let or const before its line fails loudly with ReferenceError.",
      "activeNodes": ["tdz", "varInit"],
      "activeEdge": "create->tdz",
      "states": { "tdz": "uninitialized", "varInit": "undefined" },
      "badge": "TDZ protects against silent undefined bugs"
    },
    {
      "label": "3. Execution reaches declaration lines",
      "note": "Assignments run in source order. Once a let or const line executes, it leaves the TDZ and holds its value for the rest of the block.",
      "activeNodes": ["exec"],
      "activeEdge": "tdz->exec",
      "states": { "exec": "bindings live" },
      "badge": "Declare at the top of the smallest scope"
    }
  ]
}
```

Compare `var` and `let` when read before their declaration lines:

```js
console.log(price);
var price = 20;
console.log(price);

try {
  console.log(discount);
  let discount = 10;
} catch (error) {
  console.log(error.name);
}
```

Output: `undefined`, `20`, and `ReferenceError`. Failing loudly with `ReferenceError` catches ordering mistakes immediately instead of propagating `undefined` into arithmetic where it turns into `NaN`.

| Behavior | `var` | `let` | `const` |
|---|---|---|---|
| Scope boundary | Function | Block | Block |
| Read before declaration | `undefined` | `ReferenceError` (TDZ) | `ReferenceError` (TDZ) |
| Redeclare in same scope | Allowed | `SyntaxError` | `SyntaxError` |
| Leaks out of `if` / `for` | Yes | No | No |

:::predict Predict the output: if a global `let x = 1` exists and a function runs `console.log(x); let x = 2;`, does it print `1` or throw a `ReferenceError`?
It throws a `ReferenceError`. The inner `let x = 2` shadows the outer `x` throughout the entire function scope, so `console.log(x)` hits the inner `x` while it is still in the temporal dead zone.
:::

## Walkthrough: Fixing both booking-site tickets

Here is the minimal reproduction of the discount bug:

```js
var discount = 5;
for (var i = 0; i < 3; i++) {
  var discount = i * 10;
}
console.log(discount);
```

Because `var` ignores the `for` block, `var discount` inside the loop overwrites the outer `discount`, printing `20` instead of `5`. Switching to `let` and a distinct inner name fixes the bug completely:

```js
let discount = 5;
for (let i = 0; i < 3; i++) {
  const stepDiscount = i * 10;
  console.log(stepDiscount);
}
console.log(discount);
```

Now the loop prints `0`, `10`, `20`, and the final line prints `5`.

For the second ticket, Tomas moves the variable declaration above its first read and changes it to `const`. Even if someone later rearranges lines, the TDZ triggers an immediate `ReferenceError` in unit tests instead of silently producing `undefined`.

### Global variables, module boundaries, and maintainable naming

Variables declared in the global scope can be read and mutated by any script loaded on the same page. On a real web application that loads analytics, checkout, and chat widgets, two unrelated files declaring the same global variable name will collide and overwrite each other's state. Keeping declarations inside functions or blocks limits the blast radius of every variable so bugs stay localized.

Tomas writes a concise checklist for the team wiki to prevent future scope tickets:

- Declare every binding with `const` by default and `let` only when reassignment is necessary.
- Place declarations at the top of the smallest block that actually needs them.
- Never reuse an outer variable name for an inner counter, temporary value, or loop parameter.
- Treat any `var` declaration in a pull request as a bug risk to verify carefully before approving.

These habits also make reading exam snippets faster: trace each identifier outward from the innermost enclosing block or function until you hit its declaration, checking whether `let`/`const` is still inside its TDZ or whether `var` hoisted to the enclosing function boundary.

:::warning Scope and hoisting traps
- **Reading a `var` loop counter after the loop.** It remains alive and holds the final incremented value. Use `let`.
- **Expecting outer variables inside a function that declares the same name with `let`.** Local hoisting puts the inner binding in the TDZ from the very top of the block.
- **Assigning without declaring.** In non-strict mode, assigning to an undeclared variable leaks a global variable. Always use `const` or `let`.
- **Calling a function expression before initialization.** `const run = () => {}` cannot be called before the line where it is assigned.
:::

:::exam-lens What JSE-2.1 (scope and hoisting) tests
Expect code-tracing questions on variable shadowing (inner versus outer values), `var` leaking out of blocks, `undefined` when reading hoisted `var`, `ReferenceError` in the TDZ for `let`/`const`, and `typeof` returning `"undefined"` on an undeclared identifier.
:::

## Quick recap

- Scope controls where an identifier is visible: global, function, or block.
- `let` and `const` are block-scoped; `var` is function-scoped and leaks out of `if` and `for` blocks.
- Shadowing hides an outer binding inside an inner scope without modifying the outer value.
- `var` is hoisted with value `undefined`; `let` and `const` sit in the temporal dead zone until their declaration line executes.
- Keep scopes as small as possible and avoid reusing outer variable names.
