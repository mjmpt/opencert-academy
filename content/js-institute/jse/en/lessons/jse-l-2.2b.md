---
id: jse-l-2.2b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: en
title: "Boolean, null, undefined and typeof"
summary: "The remaining primitives: boolean values, null as an intentional empty value, undefined as the absence of a value, and the typeof operator, including its famous answer for null."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/typeof
    title: "typeof (MDN)"
    checked: 2026-12-23
    expect: ["typeof", "undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/undefined
    title: "undefined (MDN)"
    checked: 2026-12-23
    expect: ["undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/null
    title: "null (MDN)"
    checked: 2026-12-23
    expect: ["null"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Primitive
    title: "Primitive (MDN glossary)"
    checked: 2026-12-23
    expect: ["primitive", "BigInt"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/stringify
    title: "JSON.stringify() (MDN)"
    checked: 2026-12-23
    expect: ["undefined", "omitted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Invoices Printing Literal "undefined"
The booking site includes an optional "company name" field on checkout. Some orders arrive from the API with `null`, some omit the field entirely (`undefined`), and some contain an empty string `""`. Three customers receive PDF invoices printing the literal text `Company: undefined`. Tomas opens the ticket to fix the invoice template and clarify how JavaScript distinguishes `boolean`, `null`, `undefined`, and empty strings using `typeof`.
:::

## The primitive types in JavaScript

A **primitive** is a value that is not an object and cannot be mutated in place. The MDN glossary lists seven primitive data types in JavaScript: `string`, `number`, `bigint`, `boolean`, `undefined`, `symbol`, and `null`. The JSE-40-01 syllabus focuses on six of them: `boolean`, `number`, `bigint`, `string`, `null`, and `undefined`. Unlike objects and arrays, primitive values are immutable: reassigning a variable replaces the value stored in that binding rather than altering the original primitive.

## Booleans represent logical truth

The **`boolean`** type has exactly two values: `true` and `false`, written in lowercase without quotes. Comparison operators return booleans, and conditional branches (`if`, `while`, `for`) depend on them.

```js
const stock = 0;
const isAvailable = stock > 0;
console.log(isAvailable);
console.log(typeof isAvailable);
console.log("false" === false);
```

Output: `false`, `boolean`, and `false`. Do not confuse the string `"false"` with the boolean `false`. Any non-empty string evaluates to `true` inside an `if` condition, which causes subtle bugs when APIs or query strings send `"false"` as text instead of an actual boolean.

Also remember that JavaScript is case sensitive. Writing `True` or `False` with a capital first letter throws a `ReferenceError` unless you declared variables with those names.

## Missing values: `undefined` versus `null`

New developers often treat `undefined` and `null` as interchangeable, yet they signal different situations.

### Four common sources of `undefined`

`undefined` indicates that a value has not been set or does not exist. The engine produces it automatically in four everyday cases:

1. A `let` or `var` variable declared without an initializer holds `undefined`.
2. Reading an object property or array index that does not exist returns `undefined`.
3. A function that finishes without executing a `return` statement returns `undefined`.
4. A function parameter that the caller omits receives `undefined`.

```js
let company;
const order = { id: 7 };
function logIt() {}
console.log(company);
console.log(order.company);
console.log(logIt());
```

All three lines print `undefined`. That explains the broken invoice: `order.company` was absent on those orders, and string concatenation converted `undefined` directly into the text `"undefined"`.

### Intentional absence with `null`

`null` is a primitive value that a developer assigns **explicitly** to represent "no value here by design." JavaScript never assigns `null` automatically to a missing property. A search helper might return `null` when no matching customer exists, or a form model might store `null` when a user deliberately clears an optional field.

```js
let selectedSeat = null;
console.log(selectedSeat);
console.log(typeof selectedSeat);
```

Output: `null`, then `object`. That second line is one of JavaScript's most famous historical quirks from the earliest version of the language: `typeof null` evaluates to `"object"`, even though `null` is a primitive value and not an object.

## Inspecting types with `typeof`

The `typeof` operator returns a lowercase string describing its operand's type. You can write `typeof value` or `typeof(value)`.

| Value | `typeof` result | How to check reliably |
|---|---|---|
| `42`, `NaN`, `Infinity` | `"number"` | `typeof v === "number"` (plus `Number.isNaN(v)` for `NaN`) |
| `42n` | `"bigint"` | `typeof v === "bigint"` |
| `"text"`, `""` | `"string"` | `typeof v === "string"` |
| `true`, `false` | `"boolean"` | `typeof v === "boolean"` |
| `undefined` | `"undefined"` | `v === undefined` |
| `null` | `"object"` | `v === null` |
| `[1, 2]` | `"object"` | `Array.isArray(v)` |
| `{ a: 1 }` | `"object"` | `typeof v === "object" && v !== null && !Array.isArray(v)` |
| `function () {}` | `"function"` | `typeof v === "function"` |

Because `typeof` returns `"object"` for plain objects, arrays, and `null`, always pair `typeof` with direct `=== null` and `Array.isArray()` checks when distinguishing those three kinds of values.

### Comparing `undefined`, `null`, and `""`

| Value | Meaning | Typical origin | Strict equality | In a boolean condition |
|---|---|---|---|---|
| `undefined` | Never assigned or missing | JavaScript engine | Equal only to `undefined` | Falsy |
| `null` | Intentionally empty | Developer or API | Equal only to `null` | Falsy |
| `""` | Zero-character text | User input or default | Equal only to `""` | Falsy |

All three values are distinct under `===`. Under loose equality (`==`), `null == undefined` is `true`, and neither equals `""`, `0`, or `false`. Many codebases use `value == null` specifically to match both `null` and `undefined` in one expression, while stricter style guides prefer `value === undefined || value === null` for maximum clarity.

:::predict Predict the output: what does `console.log(typeof null, typeof [], undefined === null, undefined == null)` print?
It prints `object object false true`. Both `null` and arrays report `"object"` under `typeof`; `undefined` and `null` are distinct types under strict equality (`===`), yet loosely equal under `==`.
:::

## Walkthrough: Fixing the invoice template

Here is the original code that printed `"Company: undefined"`:

```js
const order = { id: 7, name: "Ada" };
console.log("Company: " + order.company);
```

Tomas replaces it with a helper function that handles missing (`undefined`), explicitly cleared (`null`), and blank (`""`) values consistently:

```js
function companyLine(order) {
  if (order.company === undefined || order.company === null || order.company === "") {
    return "Company: not given";
  }
  return "Company: " + order.company;
}
console.log(companyLine({ id: 7 }));
console.log(companyLine({ id: 8, company: null }));
console.log(companyLine({ id: 9, company: "" }));
console.log(companyLine({ id: 10, company: "Acme" }));
```

Output: `Company: not given` three times, followed by `Company: Acme`.

To audit what the checkout form actually sends across optional fields, Tomas runs a quick `typeof` inspection loop:

```js
const fields = [undefined, null, "", 0, false, "false"];
for (const value of fields) {
  console.log(typeof value);
}
```

Output: `undefined`, `object`, `string`, `number`, `boolean`, and `string`. The output confirms that `null` reports `"object"`, that `""` is a string, and that `"false"` arrives as text rather than a boolean.

In a code review note for the team, Tomas recommends one consistent convention: leave `undefined` for values the engine has not initialized or keys omitted from JSON, assign `null` only when code deliberately clears a field or returns "no match found," and normalize optional text inputs with explicit empty-string checks before rendering customer-facing documents. That prevents both literal `"undefined"` strings and accidental `"null"` strings from ever appearing on invoices again.

### Preserve optional-field meaning in JSON

The invoice ticket needs one more check at the API boundary. An absent key and a present key whose value is `null` can mean different things to the business. The first can mean that an older client did not send the field. The second can mean that a user deliberately cleared a company name. An empty string is different again: a client sent text, but it has no characters. Do not collapse all three states with a truthiness test if support staff need to know whether a value was omitted or cleared.

JSON adds a serialization rule that affects this diagnosis. When `JSON.stringify()` visits an object property whose value is `undefined`, it omits that property. A property with value `null` remains in the output, and a boolean `false` remains a boolean. The following fixture shows what the receiving service actually gets.

```js
const draft = {
  company: undefined,
  clearedCompany: null,
  subscribed: false,
  nickname: "",
};
console.log(JSON.stringify(draft));
```

The output is `{"clearedCompany":null,"subscribed":false,"nickname":""}`. There is no `company` key in that JSON text. After parsing, a program sees an absent property rather than a property whose value is `undefined`. This is why a request log cannot by itself prove what the user typed. The client must preserve the contract, and the server should validate the parsed shape before building the invoice.

For this endpoint, the team documents three display states: no `company` key means “not supplied,” `null` means “cleared,” and `""` means “blank.” A non-empty string is shown after trimming. The boolean `subscribed` must be a JSON boolean, not text such as `"false"`; `Boolean("false")` is `true` because every non-empty string is truthy. A strict comparison such as `payload.subscribed === true` accepts only the expected boolean value. It does not repair malformed input, but it prevents the text form from accidentally granting access or enabling a notification.

This distinction is useful when an API uses PATCH-style updates. A client may omit a field to leave its saved value alone, send `null` to clear it, or send a string to replace it. The exact meanings belong in the API contract, but JavaScript code must preserve the distinctions until that contract has been applied. Tests should include an omitted property, explicit `null`, an empty string, `false`, and ordinary text. Testing only the happy path hides the exact cases that produced the literal `undefined` invoice line.

:::warning Common type-checking mistakes
- **Checking `typeof x === "null"`.** That condition is always `false` because `typeof null` returns `"object"`. Use `x === null`.
- **Checking `typeof x === "array"`.** Always `false`. Use `Array.isArray(x)`.
- **Storing booleans as quoted strings.** `"false"` is truthy in an `if` check. Convert or validate booleans strictly.
- **Concatenating optional properties directly.** `"Company: " + order.company` prints `"Company: undefined"` when the key is missing.
- **Assigning `undefined` manually.** Prefer `null` to express intentional emptiness so `undefined` keeps meaning "not yet set."
:::

:::exam-lens What JSE-2.2 (booleans, null, undefined, typeof) tests
Expect questions on the exact string returned by `typeof` for every primitive (especially `typeof null === "object"`, `typeof [] === "object"`, and `typeof fn === "function"`), the four situations that produce `undefined`, how `null` differs from `undefined`, and how to safely test for `null` and arrays.
:::

## Quick recap

- `boolean` has two lowercase literals: `true` and `false`. Quoted `"false"` is a truthy string.
- `undefined` means a value is missing or uninitialized; `null` is assigned intentionally to mark an empty value.
- `typeof null` returns `"object"` due to a historical quirk; test with `value === null`.
- `typeof []` also returns `"object"`; test arrays with `Array.isArray(value)`.
- `typeof` on an undeclared identifier safely returns `"undefined"` without throwing.
