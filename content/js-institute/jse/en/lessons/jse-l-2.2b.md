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
    checked: 2026-12-06
    expect: ["typeof", "undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/undefined
    title: "undefined (MDN)"
    checked: 2026-12-06
    expect: ["undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/null
    title: "null (MDN)"
    checked: 2026-12-06
    expect: ["null"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Primitive
    title: "Primitive (MDN glossary)"
    checked: 2026-12-06
    expect: ["primitive", "BigInt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A form on the booking site has an optional "company name" field. Some orders arrive with `null`, some with `undefined` and some with an empty string, and the invoice code prints the word "undefined" on the paper invoices of three customers. The ticket says: "Stop printing undefined, and tell me what the difference is between all these empty things." Tomas needs to understand the last three primitives, `boolean`, `null` and `undefined`, and the `typeof` operator he will use to tell them apart.

## What you need to know

### The seven primitive types

A **primitive** is a value that is not an object and has no methods of its own that change it. The MDN glossary lists the primitive data types: string, number, bigint, boolean, undefined, symbol and null. This course covers six of them, because the exam objective names boolean, number, bigint, string, null and undefined. A primitive value is immutable: you can replace it, but you cannot change it in place.

### Boolean

The **boolean** type has exactly two values: `true` and `false`. They are written in lower case, without quotes. A boolean is the result of every comparison, and it drives every `if` and loop condition.

```js
const stock = 0;
const isAvailable = stock > 0;
console.log(isAvailable);
console.log(typeof isAvailable);
console.log("false" === false);
```

The output is `false`, `boolean` and `false`. The string `"false"` is text, and it is not the boolean `false`. A common beginner bug is to store `"false"` as text and then use it as a condition, because any non-empty string is true in a condition.

### undefined

`undefined` is the value of something that has no value yet. It appears in four everyday ways.

1. A variable declared without a value holds `undefined`.
2. Reading a property that does not exist on an object returns `undefined`.
3. A function that has no `return` statement returns `undefined`.
4. A parameter that is not passed in the call is `undefined` inside the function.

```js
let company;
const order = { id: 7 };
function logIt() {}
console.log(company);
console.log(order.company);
console.log(logIt());
```

All three lines print `undefined`. This is what Tomas finds on the invoice: the code printed the `company` property, which never existed on those orders.

### null

`null` is a value you assign **on purpose** to say "there is no value here". A developer writes `null`. The engine does not produce it for a missing property. For example, a search function may return `null` when it finds nothing, and a form field may be set to `null` after the user clears it.

```js
let selectedSeat = null;
console.log(selectedSeat);
console.log(typeof selectedSeat);
```

The output is `null` and then `object`. That second line is a well-known historical quirk: `typeof null` is `"object"`, even though `null` is a primitive and not an object. Keep this fact in mind. It is one of the favourite details in exams.

### typeof

The `typeof` operator returns a string that tells the type of its operand. You can write it with or without brackets: `typeof x` or `typeof(x)`.

| Value | `typeof` result |
|---|---|
| `42`, `NaN` | `"number"` |
| `42n` | `"bigint"` |
| `"text"` | `"string"` |
| `true` | `"boolean"` |
| `undefined` | `"undefined"` |
| `null` | `"object"` |
| `[1, 2]` | `"object"` |
| `{ a: 1 }` | `"object"` |
| a function | `"function"` |

The last rows show a limit: `typeof` cannot tell an array from a plain object. For arrays, use `Array.isArray(value)`. For `null`, compare directly with `value === null`.

### undefined versus null versus empty string

These three values are often confused.

| Value | Meaning | Who creates it | In a condition |
|---|---|---|---|
| `undefined` | No value was ever given | The engine | Treated as false |
| `null` | Intentionally empty | The developer | Treated as false |
| `""` | A string with zero characters | The user or developer | Treated as false |

The three are different values, so `===` treats them as different. The next lessons explain why they all act like `false` in a condition, and what `==` does with them.

### Checking for a value safely

To test whether a variable has a real value, compare in the way that matches your intention.

```js
const company = undefined;
console.log(company === undefined);
console.log(company === null);
console.log(company == null);
```

The output is `true`, `false` and `true`. The last line uses loose equality, where `null == undefined` is `true` and only those two match. Many teams allow `== null` for exactly this purpose, while the strict form is easier to read. Pick one style and use it across the project.

## How it works in practice

Tomas opens the invoice code. It builds the company line like this.

```js
const order = { id: 7, name: "Ada" };
console.log("Company: " + order.company);
```

The output is `Company: undefined`, because `order.company` does not exist, and the plus operator turns `undefined` into the text `"undefined"`. He fixes it with a check, and a fallback for the empty string and for the two empty values.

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

The four lines print `Company: not given` three times and `Company: Acme`. All three kinds of empty are handled in one place.

To find out what the form really sends, he adds one debug line with `typeof` for each field.

```js
const fields = [undefined, null, "", 0, false, "false"];
for (const value of fields) {
  console.log(typeof value);
}
```

The six lines print `undefined`, `object`, `string`, `number`, `boolean` and `string`. The list shows that `null` reports `object`, and that `"false"` is a string. The ticket is closed with a short comment: the property was missing, not null.

## Common pitfalls

- **Using `typeof` to detect `null`.** It returns `"object"`. Use `value === null`.
- **Using `typeof` to detect arrays.** It also returns `"object"`. Use `Array.isArray()`.
- **Writing booleans as text.** `"true"` and `"false"` are strings, and both are true in a condition. Use the real values.
- **Printing a property that may not exist.** The text `undefined` appears on screen. Check first, or give a default.
- **Assigning `undefined` on purpose.** Use `null` for "empty by intention", and let `undefined` mean "never set".
- **Capitalising `True` or `False`.** JavaScript is case sensitive. `True` is a name that does not exist, and it raises a `ReferenceError`.

## Exam focus

- List the primitive types and give the `typeof` result for a given value, including `null`.
- Tell `undefined` from `null` and name situations where each appears.
- Know the four common sources of `undefined`.
- Choose a correct way to test for `null`, `undefined` or an array.
- Know that `true` and `false` are lower case and are not strings.

## Summary

- Boolean has two values, `true` and `false`, written without quotes.
- `undefined` means no value was set. The engine produces it for missing values.
- `null` is a value that a developer sets to say "empty on purpose".
- `typeof null` is `"object"`, a historical quirk. `typeof` of an array is also `"object"`.
- `typeof` of a function is `"function"`.
- Compare with `=== null` or `=== undefined`, and use `Array.isArray()` for arrays.
