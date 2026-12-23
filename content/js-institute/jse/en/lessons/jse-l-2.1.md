---
id: jse-l-2.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.1]
lang: en
title: "Declaring variables and constants with let, const and var"
summary: "How to declare variables with let, constants with const, and why var is the older form, with naming rules, initial values, reassignment and the errors that go with each."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/let
    title: "let (MDN)"
    checked: 2026-12-23
    expect: ["block-scoped", "temporal dead zone"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/const
    title: "const (MDN)"
    checked: 2026-12-23
    expect: ["reassign"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
    title: "Grammar and types (MDN)"
    checked: 2026-12-23
    expect: ["hoisting", "undefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Ticket: Legacy `var` Declarations Blocking Release
A teammate leaves a review comment on Tomas's checkout pull request: "Why is `total` declared with `var` and redeclared two lines later? Use `const` for fixed inputs, `let` for values that change, and rename `x1` and `x2` to meaningful identifiers." Tomas has copied `var` from older tutorials and needs a clear mental model of how `let`, `const`, and `var` differ.
:::

## Variables and dynamic typing

A **variable** is a named binding that holds a value. JavaScript is **dynamically typed**: variables do not carry a fixed type annotation. Values carry types, so a single variable declared with `let` or `var` can hold a number on one line and a string on the next.

```js
let count = 3;
console.log(count);
count = "three";
console.log(count);
```

This prints `3` and then `three`. Although JavaScript allows changing a variable's value type at runtime, mixing types in the same variable makes bugs harder to trace. Keep one logical data type per variable whenever possible.

## Comparing `let`, `const`, and `var`

Modern JavaScript provides `const` and `let` (both introduced in ES2015 / ES6), alongside the legacy `var` keyword.

### Reassignable bindings with `let`

`let` declares a **block-scoped** variable that can be reassigned later. If you omit an initializer, JavaScript initializes it to `undefined`. Redeclaring the same name with `let` in the same scope raises a `SyntaxError` before execution begins.

```js
let score = 10;
score = score + 5;
console.log(score);

let pending;
console.log(pending);
```

This prints `15` and then `undefined`.

### Immutable bindings with `const`

`const` declares a **block-scoped** constant binding that must be initialized when declared and cannot be reassigned afterward. Omitting the initializer (for example `const rate;`) is a `SyntaxError`. Attempting to reassign a `const` at runtime raises a `TypeError`.

```js
const TAX_RATE = 0.2;
console.log(TAX_RATE);
try {
  TAX_RATE = 0.25;
} catch (error) {
  console.log(error.name);
}
```

This prints `0.2` and then `TypeError`.

A frequent exam trap: `const` locks the **binding**, not the internal contents of an object or array. You can mutate properties or push elements onto a `const` array; you simply cannot reassign the variable name to a different array reference.

```js
const cart = ["pen"];
cart.push("book");
console.log(cart);
```

Output: `[ 'pen', 'book' ]`. The variable `cart` still points to the same array instance.

### Legacy `var` declarations

Before ES2015, `var` was the only keyword available. Unlike `let` and `const`, `var` is **function-scoped** (ignoring `if` and `for` blocks) and silently allows redeclaring the same name in the same scope. In new code, default to `const`, switch to `let` only when reassignment is required, and avoid `var` unless maintaining legacy code.

| Keyword | Reassign allowed | Redeclare in same scope | Scope | Initializer required |
|---|---|---|---|---|
| `let` | Yes | No (`SyntaxError`) | Block | No (defaults to `undefined`) |
| `const` | No (`TypeError`) | No (`SyntaxError`) | Block | Yes (`SyntaxError`) |
| `var` | Yes | Yes (silent overwrite) | Function | No (defaults to `undefined`) |

:::predict Predict the error type: what happens when you write `const limit;` without assigning a value? What about assigning `limit = 10` after `const limit = 5;`?
`const limit;` fails at parse time with a `SyntaxError` because a `const` declaration requires an initializer. Reassigning `limit = 10` after `const limit = 5;` fails at runtime with a `TypeError`.
:::

## Identifier naming rules and conventions

Every variable name (**identifier**) must follow ECMAScript syntax rules:

- Allowed characters include letters, digits, underscore (`_`), and dollar sign (`$`).
- Names cannot start with a digit: `1stPlace` is a `SyntaxError`, while `place1` is valid.
- Identifiers are **case sensitive**: `total`, `Total`, and `TOTAL` are three distinct bindings.
- Reserved keywords such as `let`, `const`, `if`, `for`, and `function` cannot be used as variable names.
- Spaces and hyphens are illegal: JavaScript parses `user-name` as `user` minus `name`.

By convention, developers write ordinary variables in **camelCase** (`unitPrice`, `ticketCount`, `isLoggedIn`) and fixed configuration constants in **UPPER_SNAKE_CASE** (`MAX_ITEMS`, `DEFAULT_TIMEOUT_MS`). Descriptive names prevent misreading during code reviews.

## Walkthrough: Refactoring the checkout snippet

The original code that triggered the review comment used `var` and vague names:

```js
var total = 0;
var x1 = 12.5;
var x2 = 4;
var total = x1 * x2;
console.log(total);
```

Although it prints `50`, `var` silently hid the accidental duplicate declaration of `total`, and `x1` and `x2` force readers to guess which number is price and which is quantity. Tomas refactors it:

```js
const unitPrice = 12.5;
const quantity = 4;
let total = 0;
total = unitPrice * quantity;
console.log(total);
```

The output is still `50`, and the intent is now enforced by the engine. Any accidental reassignment of `unitPrice` or `quantity` immediately throws a `TypeError`.

Tomas also verifies the three declaration errors in Node.js so he can cite exact error types in the pull request comment:

```js
try {
  eval("let a = 1; let a = 2;");
} catch (error) {
  console.log(error.name);
}
try {
  eval("const b;");
} catch (error) {
  console.log(error.name);
}
try {
  const c = 1;
  c = 2;
} catch (error) {
  console.log(error.name);
}
```

The three lines print `SyntaxError`, `SyntaxError`, and `TypeError`. Parse-time errors (redeclaring `let` or missing a `const` initializer) produce `SyntaxError`; runtime reassignment of a `const` produces `TypeError`.

Note also that declaring multiple variables on one line (`let firstName, lastName;`) is valid syntax, but one declaration per line is easier to read and produces cleaner git diffs. Always declare variables explicitly before assigning to them; assigning to an undeclared name throws a `ReferenceError` in strict mode and accidentally creates a global variable in non-strict mode.

### Why `let` and `const` catch bugs earlier during code review

When Tomas reviews legacy checkout modules across the repository, he notices how often `var` masks copy-paste mistakes. A developer declares `var fee = 2.5;` near the top of a fifty-line function, scrolls down, forgets the variable already exists, and declares `var fee = 0;` for an optional promo waiver. JavaScript runs the file with zero warnings and silently clobbers the original shipping fee. With `let` or `const`, the parser rejects the duplicate name immediately with a `SyntaxError` before any user sees a wrong invoice.

Similarly, distinguishing `const` from `let` communicates intent to every future reader. When a pull request uses `const` for `unitPrice`, `quantity`, and `taxRate`, reviewers immediately know those bindings are fixed inputs throughout the function body. They only need to trace reassignment paths for the few variables explicitly marked `let`, such as `subtotal` or `runningTotal`. That habit shrinks debugging time on production tickets because state changes stand out visually.

### Scope and initialization in a maintenance diff

The keywords also differ before a value is assigned. A `var` declaration belongs to its enclosing function and is initialized to `undefined` before execution reaches the declaration. Its later assignment stays at the line where it appears. A `let` or `const` binding belongs to its block. From the start of that block until its declaration is initialized, the binding is in the temporal dead zone. Reading it during that period throws a `ReferenceError`, even when the name also exists in an outer scope.

This review fixture shows why scope and initialization must be checked separately. It logs the value of a hoisted `var`, demonstrates that a `var` inside an `if` block still changes the function binding, and then contrasts that result with two block-scoped `const` bindings.

```js
function reviewLegacyFee() {
  console.log("var before assignment:", legacyFee);
  var legacyFee = 12;
  if (true) {
    var legacyFee = 8;
  }
  console.log("var after block:", legacyFee);
}
reviewLegacyFee();

{
  const fee = 12;
  {
    const fee = 8;
    console.log("inner const:", fee);
  }
  console.log("outer const:", fee);
}

function checkInitialization() {
  try {
    console.log(plan);
  } catch (error) {
    console.log("before initialization:", error.name);
  }
  const plan = "approved";
  console.log("after initialization:", plan);
}
checkInitialization();
```

The first two lines are `var before assignment: undefined` and `var after block: 8`. The inner and outer constants print `8` and `12`. The final function reports `ReferenceError` before printing `approved`. The name `plan` is already reserved by the inner lexical binding, so the lookup cannot fall back to another binding while the temporal dead zone is active.

When a review asks whether a declaration can be moved, inspect its complete enclosing block and every earlier read. Replacing `var` with `let` can fix a leak outside an `if` or loop, but it can also reveal a duplicate declaration or a read before initialization. A safe refactor therefore checks the smallest intended scope first, then runs the affected tests. Do not repair a duplicate by merely renaming it if both lines were supposed to update one shared value. Decide whether the code needs one mutable binding or two independent block-local values, then make that choice visible with `let` or `const`.

:::warning Common declaration pitfalls
- **Assuming `const` freezes objects and arrays.** `const` prevents reassigning the identifier, not mutating array elements or object properties.
- **Using `var` out of habit.** Redeclaration and function scoping mask subtle bugs in larger functions.
- **Missing a `const` initializer.** Writing `const total;` always throws a `SyntaxError`.
- **Inconsistent casing.** `userName` and `username` refer to completely different variables.
:::

:::exam-lens What JSE-2.1 (declarations) tests
Be ready to distinguish `SyntaxError` (redeclaring `let`/`const` in the same scope, missing `const` initializer, invalid identifier syntax) from `TypeError` (reassigning a `const`), confirm that `let` without an initializer equals `undefined`, and explain why `cart.push("item")` succeeds even when `cart` is declared with `const`.
:::

## Quick recap

- Default to `const` for bindings that should not be reassigned; use `let` when reassignment is needed; avoid `var` in new code.
- `const` protects the binding reference, not the mutability of objects or arrays inside it.
- Uninitialized `let` and `var` variables hold `undefined`; uninitialized `const` causes a `SyntaxError`.
- Identifiers are case sensitive, may use letters, digits, `_`, and `$`, cannot begin with a digit, and cannot be reserved words.
