---
id: jse-l-2.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: en
title: "Numbers, BigInt and strings"
summary: "The number type (IEEE 754 doubles, NaN, Infinity, safe integers), the BigInt type for very large integers, and strings: quotes, template literals, length, indexing and immutability."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-23
    expect: ["IEEE 754", "MAX_SAFE_INTEGER", "Infinity"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/BigInt
    title: "BigInt (MDN)"
    checked: 2026-12-23
    expect: ["BigInt", "Number.MAX_SAFE_INTEGER"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-23
    expect: ["UTF-16", "length"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Template_literals
    title: "Template literals (MDN)"
    checked: 2026-12-23
    expect: ["template literal"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/stringify
    title: "JSON.stringify() (MDN)"
    checked: 2026-12-23
    expect: ["Attempting to serialize BigInt values will throw"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three Tickets: Floating-Point Prices, Corrupted Order IDs, and Email Formatting
Three unrelated bug tickets arrive on the same morning. First, a customer reports: "Checkout displayed my total as `0.30000000000000004` euros." Second, the order-ID service starts repeating the same identifier once numbers pass `9007199254740992`. Third, the confirmation email builder has a fragile chain of `+` concatenations missing spaces. Solving all three requires knowing how JavaScript represents `number`, `BigInt`, and `string` values.
:::

## The `number` type and IEEE 754 precision

JavaScript has one standard numeric type for both integers and decimals: a **64-bit IEEE 754 double-precision floating-point** value. Literals include `42`, `3.14`, `-7`, and scientific notation such as `2e3` (`2000`).

Because binary floating-point cannot represent certain base-10 fractions (like `0.1` and `0.2`) exactly, small rounding artifacts appear during arithmetic:

```js
console.log(0.1 + 0.2);
console.log(0.1 + 0.2 === 0.3);
console.log((0.1 + 0.2).toFixed(2));
```

Output: `0.30000000000000004`, `false`, and `0.30`. Notice that `toFixed(2)` returns a **string**, not a number, which makes it suitable for display formatting. For currency math, store integer minor units (such as whole cents) and convert to decimals only when rendering output.

### Special numeric values: `Infinity` and `NaN`

Three special values belong to the `number` type:

- `Infinity` and `-Infinity` result from dividing a non-zero number by `0` or overflowing the maximum representable magnitude.
- `NaN` ("Not a Number") signals an invalid numeric result such as `0 / 0` or `Number("hello")`. Crucially, `typeof NaN` is `"number"`, and `NaN` is never equal to itself under `===`.

```js
console.log(1 / 0);
console.log(0 / 0);
console.log(typeof NaN);
console.log(NaN === NaN);
console.log(Number.isNaN(NaN));
```

Output: `Infinity`, `NaN`, `number`, `false`, and `true`. Always test for `NaN` using `Number.isNaN(value)`.

### Safe integers and `Number.MAX_SAFE_INTEGER`

IEEE 754 doubles represent integers exactly only up to `Number.MAX_SAFE_INTEGER` (`9007199254740991`, equal to $2^{53}-1$). Beyond that boundary, distinct integers round to the same binary representation:

```js
console.log(Number.MAX_SAFE_INTEGER);
console.log(9007199254740992 === 9007199254740993);
```

Output: `9007199254740991`, then `true`. Two different order IDs silently collided.

## Arbitrary-precision integers with `BigInt`

The **`BigInt`** primitive stores integers of arbitrary precision. Create one by appending `n` to an integer literal or calling `BigInt()`:

```js
const big = 9007199254740993n;
console.log(big + 2n);
console.log(typeof big);
```

Output: `9007199254740995n` and `bigint`. Keep two strict rules in mind:

1. You cannot mix `BigInt` and `number` in arithmetic (`1n + 1` throws a `TypeError`). Convert explicitly when combining them.
2. `BigInt` division truncates toward zero with no fractional part (`5n / 2n` evaluates to `2n`).

## Strings and template literals

A **string** represents text as an immutable sequence of UTF-16 code units. You can delimit string literals with single quotes (`'...'`), double quotes (`"..."`), or backticks (`` `...` ``). Single and double quotes behave identically.

```js
const first = 'Ada';
const last = "Lovelace";
console.log(first.length);
console.log(first[0]);
console.log(first + " " + last);
console.log(last.toUpperCase());
```

Output: `3`, `A`, `Ada Lovelace`, and `LOVELACE`. Indexes start at `0`. Because strings are **immutable**, methods such as `toUpperCase()` or `trim()` always return a new string without altering the original. Assigning `first[0] = "E"` fails silently in non-strict mode (or throws in strict mode).

Use backslash escapes to include special characters inside quoted strings: `\"` for a double quote, `\n` for a newline, and `\\` for a literal backslash.

### Template literals

A **template literal** uses backticks, supports multiline text directly, and interpolates any JavaScript expression inside `${...}`:

```js
const name = "Ada";
const total = 12.5 * 2;
console.log(`Hello ${name}, your total is ${total} euros.`);
```

Output: `Hello Ada, your total is 25 euros.` Template literals eliminate fragile `+` concatenation chains and spacing mistakes.

| Primitive type | Example literals | `typeof` | Key constraint |
|---|---|---|---|
| `number` | `42`, `3.14`, `NaN`, `Infinity` | `"number"` | IEEE 754 double; exact integers up to `MAX_SAFE_INTEGER` |
| `bigint` | `42n`, `9007199254740993n` | `"bigint"` | Cannot mix directly with `number`; truncating division |
| `string` | `"hi"`, `'hi'`, `` `hi` `` | `"string"` | Immutable UTF-16 code units; zero-based indexing |

:::predict Predict the output: what does `typeof (10 / 0)` evaluate to, and what happens if you run `10n + 1`?
`typeof (10 / 0)` evaluates to `"number"` because `Infinity` is a value of type `number`. Running `10n + 1` throws a `TypeError` because JavaScript forbids mixing `BigInt` and `number` in arithmetic.
:::

## Walkthrough: Resolving all three tickets

First, Tomas switches checkout calculations to integer cents and formats only at display time:

```js
const itemOneCents = 10;
const itemTwoCents = 20;
const totalCents = itemOneCents + itemTwoCents;
const euros = (totalCents / 100).toFixed(2);
console.log(`Total: ${euros} EUR`);
```

Output: `Total: 0.30 EUR`.

Second, he confirms the order ID exceeds safe integer precision and moves ID arithmetic to `BigInt`:

```js
const orderId = 9007199254740993n;
const next = orderId + 1n;
console.log(next);
console.log(Number.isSafeInteger(9007199254740993));
```

Output: `9007199254740994n` and `false`.

Third, he cleans the customer name and builds the confirmation message using a template literal:

```js
const customer = "  ada lovelace ";
const clean = customer.trim();
const label = clean[0].toUpperCase() + clean.slice(1);
console.log(`Dear ${label}, your order is confirmed.`);
console.log(label.length);
```

Output: `Dear Ada lovelace, your order is confirmed.` and `12`. Because strings are immutable, every step captures the returned string (`clean`, `label`) instead of expecting `trim()` or `toUpperCase()` to mutate `customer` in place.

### Practical checks when reading numeric and string inputs

In real production services, numbers and strings collide constantly at system boundaries: query parameters, CSV exports, form inputs, and JSON payloads from partner APIs. Three quick defensive habits prevent most data corruption bugs:

- Check `Number.isSafeInteger(id)` before doing arithmetic on numeric database IDs or invoice sequences. If an API sends 64-bit integer identifiers, store them as strings or `BigInt` values rather than standard IEEE 754 `number` values.
- Remember that `toFixed(n)` formats numbers for humans and returns a `string`, not a rounded `number`. Perform all sums, discounts, and tax calculations in integer minor units (cents) before calling `toFixed(2)` on the final display string.
- Never discard the return value of string methods such as `trim()`, `slice()`, `toLowerCase()`, or `toUpperCase()`. Because strings are immutable, calling `customer.trim();` on its own line does nothing useful unless you assign the returned string to a binding.
- Prefer template literals whenever assembling messages that combine variables and punctuation. Nested `+` concatenation easily drops spaces or accidentally triggers string coercion across numeric terms.

When reviewing exam snippets, always check the exact type produced by each step (`number`, `bigint`, or `string`) and watch for mixed `BigInt` plus `number` expressions, which always throw a `TypeError` at runtime.

### Preserve numeric values across API boundaries

The checkout page is only one boundary. An order identifier may travel from a database driver to JavaScript, then into JSON and another service. If the identifier is parsed into a `number` above the safe-integer limit, it can change before the application compares or displays it. Converting that rounded value to `BigInt` later does not restore the lost digits. Keep a large identifier as a decimal string in JSON, and convert the string to `BigInt` only in code that needs exact integer arithmetic.

`BigInt` also needs an explicit wire format. Standard `JSON.stringify()` throws a `TypeError` when it encounters a `BigInt`; it does not silently convert it to a string. This fixture catches the serialization failure and shows a string field that a partner API can preserve exactly.

```js
const orderId = 9007199254740993n;
try {
  console.log(JSON.stringify({ orderId }));
} catch (error) {
  console.log(error.name);
}

const wireBody = JSON.stringify({ orderId: orderId.toString() });
console.log(wireBody);
const received = JSON.parse(wireBody);
console.log(BigInt(received.orderId) + 1n);
```

The output is `TypeError`, `{"orderId":"9007199254740993"}` and `9007199254740994n`. The conversion is safe here because the API contract declares the identifier as a string. A consumer must follow the same contract; it must not parse that field as a `number` first.

Precision and display are separate decisions. For money, keep integer cents while calculating and round or format only at the user interface. For a quantity received from a form, validate the original type and range before converting it. `Number("12x")` produces `NaN`; `Number.isNaN()` detects that result without coercing unrelated inputs. A value of `Infinity` is still a `number`, so use a finite-number check when the business rule requires a bounded quantity. These checks turn an invalid partner payload into a useful validation error instead of a misleading zero or an invoice total that cannot be reproduced.

Text has a similar boundary detail. JavaScript string indexes and `length` count UTF-16 code units. A visible symbol outside the basic multilingual plane can use two code units, so a one-symbol label can report a length of two. Use `.length` when the requirement is a JavaScript code-unit limit. If a form asks for user-perceived characters, its product rule must specify how to count Unicode code points or grapheme clusters rather than assuming `.length` counts what a person sees.

:::warning Numeric and string gotchas
- **Comparing floating-point totals with `===`.** `0.1 + 0.2 === 0.3` evaluates to `false`. Use integer cents for money.
- **Forgetting that `toFixed()` returns a string.** Adding `"0.30" + 1` concatenates `"0.301"` instead of summing numbers.
- **Testing `value === NaN`.** Always evaluates to `false`; use `Number.isNaN(value)`.
- **Mixing `BigInt` and `number`.** Convert explicitly before arithmetic to prevent `TypeError`.
- **Ignoring string immutability.** Discarding the return value of `trim()` or `toUpperCase()` leaves the original variable unchanged.
:::

:::exam-lens What JSE-2.2 (numbers, BigInt, strings) tests
Expect questions on IEEE 754 precision (`0.1 + 0.2`), `typeof NaN` returning `"number"`, `NaN === NaN` returning `false`, `BigInt` `n` suffix and mixing `TypeError`, `Number.MAX_SAFE_INTEGER`, string immutability, zero-based indexing, `length`, and `${...}` interpolation in template literals.
:::

## Quick recap

- `number` uses 64-bit IEEE 754 doubles, so some decimals have small rounding errors and safe integers stop at `Number.MAX_SAFE_INTEGER`.
- `Infinity` results from dividing non-zero numbers by `0`; `NaN` signals invalid numeric operations and is checked with `Number.isNaN()`.
- `BigInt` handles arbitrarily large integers exactly but cannot be mixed directly with `number`.
- Strings are immutable UTF-16 sequences; use template literals (`` `...${expr}...` ``) for clean interpolation.
