---
id: jse-l-2.3
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.3]
lang: en
title: "Explicit type conversion"
summary: "Converting values on purpose with Number, String, Boolean, parseInt, parseFloat and toString, and what each returns for text, empty values and invalid input."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/parseInt
    title: "parseInt() (MDN)"
    checked: 2026-12-06
    expect: ["radix", "NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/parseFloat
    title: "parseFloat() (MDN)"
    checked: 2026-12-06
    expect: ["parseFloat", "NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-06
    expect: ["NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Boolean
    title: "Boolean (MDN)"
    checked: 2026-12-06
    expect: ["Boolean", "falsy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Quantity Box Produces "33" and NaN Totals
A customer enters `3` in the booking site's quantity box and sees a subtotal of `33` instead of `9` euros. Another enters `"abc"` and checkout displays `NaN EUR`. Tomas inspects the input handler and finds the root cause: browser form fields, URL query parameters, and `prompt()` dialogs always deliver **strings**. Performing arithmetic directly on unvalidated text invites bugs. The fix is **explicit type conversion** (type casting) paired with validation at the input boundary.
:::

## Converting values deliberately to numbers

JavaScript offers three core functions for converting text into numeric values: `Number()`, `parseInt()`, and `parseFloat()`. Choosing the right one depends on how strict your validation needs to be.

### Strict conversion with `Number()`

`Number(value)` parses the **entire** input as a numeric value. Leading and trailing whitespace are ignored, yet any unexpected trailing character causes the result to be `NaN`:

```js
console.log(Number("42"));
console.log(Number("  7.5  "));
console.log(Number("12px"));
console.log(Number(""));
console.log(Number(true));
console.log(Number(null));
console.log(Number(undefined));
```

Output: `42`, `7.5`, `NaN`, `0`, `1`, `0`, and `NaN`. Watch out for `Number("")` returning `0`: an empty form field can masquerade as a valid zero unless you check for blank text before converting.

### Leading-number parsing with `parseInt()` and `parseFloat()`

`parseInt(text, radix)` and `parseFloat(text)` read from the **start** of a string and stop at the first character that cannot belong to the number. They return `NaN` only when the string does not begin with a valid number:

```js
console.log(parseInt("12px", 10));
console.log(parseInt("3.9", 10));
console.log(parseFloat("3.9kg"));
console.log(parseInt("abc", 10));
console.log(parseInt("101", 2));
```

Output: `12`, `3`, `3.9`, `NaN`, and `5`. Notice two crucial rules: `parseInt()` truncates decimals without rounding (`"3.9"` becomes `3`), and its optional second argument sets the **radix** (base). `parseInt("101", 2)` parses binary and returns `5`. MDN recommends always passing the radix explicitly (usually `10`).

| Input | `Number()` | `parseInt(x, 10)` | `parseFloat()` |
|---|---|---|---|
| `"42"` | `42` | `42` | `42` |
| `"42.7"` | `42.7` | `42` | `42.7` |
| `"12px"` | `NaN` | `12` | `12` |
| `""` | `0` | `NaN` | `NaN` |
| `"abc"` | `NaN` | `NaN` | `NaN` |

### Validating `NaN` safely: `Number.isNaN()` versus global `isNaN()`

A failed conversion produces `NaN`. Never test `x === NaN` (always `false`). Prefer **`Number.isNaN(value)`**, which checks whether `value` is literally the numeric value `NaN` without coercing it first. By contrast, the legacy global `isNaN(value)` converts non-numbers to numbers before checking, producing surprising results on strings:

```js
console.log(Number.isNaN(Number("hello")));
console.log(Number.isNaN("hello"));
console.log(isNaN("hello"));
```

Output: `true`, `false`, and `true`.

## Converting to strings and booleans

### `String()` versus `.toString()`

`String(value)` safely converts *any* value, including `null` and `undefined`, into text. Calling `value.toString()` works on numbers, booleans, arrays, and objects, yet throws a `TypeError` when called on `null` or `undefined`. On numbers, `toString(radix)` formats in another base, and `toFixed(n)` formats a decimal string:

```js
console.log(String(123));
console.log(String(true));
console.log(String(null));
console.log((255).toString(16));
console.log((9.5).toFixed(2));
```

Output: `123`, `true`, `null`, `ff`, and `9.50`.

### `Boolean()` and the eight falsy values

`Boolean(value)` returns `false` only for JavaScript's exact eight **falsy** values: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined`, and `NaN`. Every other value converts to `true`:

```js
console.log(Boolean(0));
console.log(Boolean("0"));
console.log(Boolean(""));
console.log(Boolean(" "));
console.log(Boolean([]));
console.log(Boolean({}));
```

Output: `false`, `true`, `false`, `true`, `true`, and `true`. Notice that `"0"`, a single space `" "`, an empty array `[]`, and an empty object `{}` are all truthy. Writing `!!value` is a compact idiom equivalent to `Boolean(value)`.

### Converting arrays and plain objects

You will also encounter explicit conversions applied to objects and arrays in exam snippets:

```js
console.log(Number([]));
console.log(Number([5]));
console.log(Number([1, 2]));
console.log(Number({}));
console.log(String([1, 2, 3]));
console.log(String({}));
console.log(Number(false));
```

Output: `0`, `5`, `NaN`, `NaN`, `1,2,3`, `[object Object]`, and `0`. Seeing `[object Object]` rendered on a web page almost always means code called `String()` or concatenated an entire object instead of accessing one of its properties.

:::predict Predict the output: `console.log(Number(""), parseInt("", 10), Number("15px"), parseInt("15px", 10));`
It prints `0 NaN NaN 15`. `Number("")` turns empty text into `0`, while `parseInt("", 10)` returns `NaN`. On `"15px"`, `Number()` rejects trailing letters (`NaN`), whereas `parseInt()` extracts the leading `15`.
:::

## Walkthrough: Validating the quantity box

Tomas writes a reusable `parseQuantity(text)` helper that trims whitespace, rejects empty strings, converts strictly with `Number()`, and verifies integer bounds:

```js
function parseQuantity(text) {
  const trimmed = text.trim();
  if (trimmed === "") {
    return null;
  }
  const quantity = Number(trimmed);
  if (Number.isNaN(quantity) || !Number.isInteger(quantity) || quantity < 1) {
    return null;
  }
  return quantity;
}

const unitPrice = 3;
console.log(parseQuantity("3"));
console.log(parseQuantity("abc"));
console.log(parseQuantity(" "));
console.log(parseQuantity("2.5"));
console.log(unitPrice * parseQuantity("3"));
```

Output: `3`, `null`, `null`, `null`, and `9`. Blank input, non-numeric text, and fractional quantities are all rejected cleanly before arithmetic runs.

For rendering prices and reading imported weights that carry unit suffixes, Tomas separates the two conversion strategies clearly:

```js
const price = Number("19.9");
const display = price.toFixed(2) + " EUR";
console.log(display);
console.log(typeof price.toFixed(2));
console.log(parseFloat("19.90 EUR"));
```

Output: `19.90 EUR`, `string`, and `19.9`. Strict `Number()` guards user-entered fields where trailing junk should fail, while `parseFloat()` extracts the leading number from structured strings with trailing units.

### Practical decision checklist for code reviews

Before writing a conversion, ask what invalid input should do:

- Reject `"12px"` and accept only pure numeric text: use `Number(trimmed)` after checking `trimmed !== ""`, then verify `Number.isNaN()` and range.
- Extract a leading integer from `"20px"` or `"08"` in base 10: use `parseInt(text, 10)` and explicitly pass radix `10`.
- Extract a leading decimal from `"3.9kg"`: use `parseFloat(text)`.
- Format any value safely (including `null` or `undefined`) into text: use `String(value)` rather than `value.toString()`.
- Convert to a boolean explicitly: use `Boolean(value)` or `!!value`.

Converting explicitly right where external data enters the function keeps every downstream calculation predictable and easy to read.

### Tracing tricky conversion combinations

Exam questions often chain two conversions together or test boundary inputs where `Number()` and `parseInt()` disagree. Walk through each expression from the inside out:

- `Number(" ")` evaluates to `0` because `Number()` strips leading and trailing whitespace and converts the resulting empty string to `0`.
- `parseInt(" ", 10)` evaluates to `NaN` because there are no leading digits after trimming whitespace.
- `Number("0x10")` evaluates to `16` (hexadecimal prefix), while `parseInt("0x10", 10)` stops at `"x"` and returns `0` because the radix is explicitly base `10`.
- `String(null)` returns `"null"` and `String(undefined)` returns `"undefined"`, neither throwing an error.
- `Boolean(" ")` returns `true` because a string containing a space has `length` `1` and is therefore non-empty.
- `Boolean(NaN)` returns `false` because `NaN` is one of JavaScript's exact eight falsy values.

When debugging form handlers, logging both `typeof value` and the exact string wrapped in quotes (for example `JSON.stringify(value)`) exposes stray spaces, empty strings, and unexpected `null` values instantly before conversion runs.

:::warning Common conversion pitfalls
- **Assuming `Number("")` returns `NaN`.** It returns `0`. Always reject blank strings explicitly before calling `Number()`.
- **Calling `toString()` on `null` or `undefined`.** Throws a `TypeError`. Use `String(value)` instead.
- **Expecting `parseInt()` to round decimals.** `parseInt("3.9", 10)` truncates to `3`.
- **Using legacy global `isNaN()` on strings.** `isNaN("abc")` returns `true` after coercion; prefer `Number.isNaN()`.
- **Forgetting that `Boolean("0")` and `Boolean([])` are `true`.** Only the eight falsy values convert to `false`.
:::

:::exam-lens What JSE-2.3 (explicit conversion) tests
Expect questions comparing `Number()`, `parseInt(text, radix)`, and `parseFloat()` on strings like `"12px"`, `"3.9"`, `""`, and `"abc"`, using radix `2` or `16` with `parseInt()` and `toString()`, listing all eight falsy values, and distinguishing `Number.isNaN()` from global `isNaN()`.
:::

## Quick recap

- Form fields, URLs, and prompts arrive as strings; convert them explicitly at the input boundary.
- `Number()` validates the whole string (`"12px"` -> `NaN`, `""` -> `0`); `parseInt()`/`parseFloat()` read only the leading number.
- Always pass a radix to `parseInt()` (for example `parseInt(text, 10)`).
- Use `String(value)` to avoid `TypeError` on `null` and `undefined`.
- Use `Number.isNaN()` to detect failed numeric conversions reliably.
