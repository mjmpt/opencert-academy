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
    checked: 2026-12-06
    expect: ["block-scoped", "temporal dead zone"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/const
    title: "const (MDN)"
    checked: 2026-12-06
    expect: ["reassign"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
    title: "Grammar and types (MDN)"
    checked: 2026-12-06
    expect: ["hoisting", "undefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A teammate sends Tomas a code review comment: "Why is `total` declared with `var`? Use `const` here and `let` there, and rename `x1` to something readable." Tomas has used `var` in every tutorial he followed. He now has to learn what the three keywords do, when each one is the right choice, and which naming rules the language enforces. The review is blocking a release, so he wants to get it right.

## What you need to know

### What a variable is

A **variable** is a named place in memory that holds a value. You give it a name, store a value, and use the name later. The value can be a number, a piece of text, a list and more. JavaScript is **dynamically typed**: the variable itself has no fixed type. The value has one, and the same variable can hold a number now and text later (if it is declared in a way that allows reassignment).

```js
let count = 3;
console.log(count);
count = "three";
console.log(count);
```

This prints `3` and then `three`. Changing the type like this is legal, but it is a source of bugs, so keep one kind of value per variable.

### let: a variable you can change

`let` declares a re-assignable, block-scoped variable. You can give it a value when you declare it, or later.

```js
let score = 10;
score = score + 5;
console.log(score);

let pending;
console.log(pending);
```

The first `console.log` prints `15`. A `let` variable declared without a value holds `undefined`, so the second prints `undefined`. You may not declare the same name twice with `let` in the same scope. Doing so is a `SyntaxError` found before the script runs.

### const: a name that cannot be reassigned

`const` declares a **constant**: a name that cannot be assigned again after its first value. A `const` must be given a value in the same statement. Trying to assign a new value later raises a `TypeError`.

```js
const TAX_RATE = 0.2;
console.log(TAX_RATE);
try {
  TAX_RATE = 0.25;
} catch (error) {
  console.log(error.name);
}
```

The output is `0.2` and then `TypeError`. A `const` declaration without a value, such as `const a;`, is a `SyntaxError`.

One important detail: `const` protects the **binding**, not the value inside it. If the constant holds an object or an array, you may still change the contents. You just cannot point the name at a different object.

```js
const cart = ["pen"];
cart.push("book");
console.log(cart);
```

This prints `[ 'pen', 'book' ]`. The array changed, and the name `cart` still points to the same array.

### var: the older form

Before 2015 the only keyword was `var`. It still works, and you will meet it in old code. It differs from `let` and `const` in two ways that matter. It is **function-scoped** instead of block-scoped, and it allows the same name to be declared twice in one scope. The next lesson covers scope in detail. For now, the practical rule is: in new code, use `const` by default, use `let` when the value must change, and avoid `var`.

| Keyword | Reassign allowed | Redeclare in same scope | Scope | Needs a value at declaration |
|---|---|---|---|---|
| `let` | Yes | No | Block | No |
| `const` | No | No | Block | Yes |
| `var` | Yes | Yes | Function | No |

### Naming rules

A name (an **identifier**) must follow these rules.

- It may contain letters, digits, the underscore `_` and the dollar sign `$`.
- It must not start with a digit. `1stPlace` is a syntax error, `place1` is fine.
- It is **case sensitive**: `total`, `Total` and `TOTAL` are three different names.
- It must not be a reserved word such as `let`, `const`, `if`, `for` or `function`.
- It may not contain spaces or hyphens: `user-name` is read as `user` minus `name`.

By convention, names of ordinary variables use **camelCase** (`totalPrice`, `isLoggedIn`). Constants that hold fixed settings are often written in capitals with underscores (`MAX_ITEMS`). Choose names that say what the value means. `x1` tells the next reader nothing, while `ticketCount` does.

### Declaring several variables, and assigning later

You can declare several variables in one statement by separating them with commas, but one declaration per line reads better. You can also declare first and assign later.

```js
let firstName, lastName;
firstName = "Ada";
lastName = "Lovelace";
console.log(firstName + " " + lastName);
```

The output is `Ada Lovelace`. Declaring a name creates it. A plain assignment such as `firstName = "Ada"` only works on a name that already exists. Assigning to a name that was never declared is an error in strict mode and a risky accident in sloppy mode, so always declare first.

## How it works in practice

Tomas rewrites the checkout script that the reviewer flagged. The old version looked like this.

```js
var total = 0;
var x1 = 12.5;
var x2 = 4;
var total = x1 * x2;
console.log(total);
```

It works, but `var` allowed `total` to be declared twice without any warning, and `x1` and `x2` have no meaning. He rewrites it.

```js
const unitPrice = 12.5;
const quantity = 4;
let total = 0;
total = unitPrice * quantity;
console.log(total);
```

The output is `50`. He used `const` for values that do not change (`unitPrice`, `quantity`) and `let` for `total`, which gets a value later. If he or a teammate tries to change `quantity` by mistake, the engine raises a `TypeError` instead of silently using a wrong number.

Next he writes a quick table of the rules, in the pull request description, so the team has a reference. He also runs three checks in the console to see the errors with his own eyes.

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

The three lines print `SyntaxError`, `SyntaxError` and `TypeError`. Redeclaring with `let` and a `const` without a value are both caught when the code is parsed, so they are syntax errors. Reassigning a `const` is caught when the assignment runs, so it is a type error. The review comment is resolved, and the pull request is merged the same afternoon.

## Common pitfalls

- **Using `var` out of habit.** It allows redeclaration and has function scope, both of which hide mistakes. Prefer `const` and `let`.
- **Declaring a `const` without a value.** `const rate;` is a syntax error. Give it a value right away.
- **Thinking `const` makes an object frozen.** It only blocks reassigning the name. The contents of an array or object can still change.
- **Starting a name with a digit or using a hyphen.** `2ndTry` and `user-name` are not valid identifiers.
- **Mixing letter case.** `userName` and `username` are different variables. A typo creates a `ReferenceError` or a new, empty variable.
- **Redeclaring a `let` name.** Declare once, then assign. Writing `let` twice for the same name in one scope is a syntax error.

## Exam focus

- Choose between `let`, `const` and `var` for a described situation.
- Predict the result of reassigning a `const` and of declaring a `const` without a value.
- Recognise valid and invalid identifiers, and remember case sensitivity.
- Know that a `let` variable without a value holds `undefined`.
- Know that `const` does not stop changes to the contents of an array or object.

## Summary

- `let` declares a variable you can change. `const` declares a name that cannot be reassigned.
- `var` is the older keyword: function-scoped, redeclarable, best avoided in new code.
- A `const` needs a value at declaration. Reassigning it raises a `TypeError`.
- Names are case sensitive, cannot start with a digit and cannot be reserved words.
- `const` guards the name, not the contents of an object or array.
- Use `const` by default and `let` only when the value must change.
