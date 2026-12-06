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
    checked: 2026-12-06
    expect: ["IEEE 754", "MAX_SAFE_INTEGER", "Infinity"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/BigInt
    title: "BigInt (MDN)"
    checked: 2026-12-06
    expect: ["BigInt", "Number.MAX_SAFE_INTEGER"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-06
    expect: ["UTF-16", "length"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Template_literals
    title: "Template literals (MDN)"
    checked: 2026-12-06
    expect: ["template literal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The booking site shows a total price, and a customer writes in: "Your page says my two items cost 0.30000000000000004 euros." A second report comes from the order-number generator: after number 9007199254740993 the last digits are wrong. And the confirmation e-mail template needs to put a name and a total into one sentence without a mess of plus signs. Tomas must explain all three, and the explanations lead straight to how JavaScript stores numbers, what BigInt is for, and how strings and template literals work.

## What you need to know

### The number type

JavaScript has one ordinary number type for both integers and decimals. A value of this type is a **double-precision 64-bit binary format IEEE 754** number. You write them as literals: `42`, `3.14`, `-7`, `2e3` (which is 2000).

Because the format is binary, some decimal fractions cannot be stored exactly. This is not a JavaScript bug. It is how floating-point numbers work in many languages.

```js
console.log(0.1 + 0.2);
console.log(0.1 + 0.2 === 0.3);
console.log((0.1 + 0.2).toFixed(2));
```

The three lines print `0.30000000000000004`, `false` and `0.30`. The `toFixed(2)` method returns a **string** with two decimals, which is good for showing a price, but it is text, not a number. Never compare two decimal results with `===`. For money, a common practice is to keep amounts in whole cents and divide only when displaying.

### Special number values

The number type includes three special values.

- `Infinity` and `-Infinity` are the result of dividing by zero, or of values too large to store.
- `NaN` means "Not a Number". It is the result of a failed numeric operation, such as `0 / 0` or `Number("hello")`. `NaN` is of type number, and it is not equal to anything, not even itself.

```js
console.log(1 / 0);
console.log(0 / 0);
console.log(typeof NaN);
console.log(NaN === NaN);
console.log(Number.isNaN(NaN));
```

The output is `Infinity`, `NaN`, `number`, `false`, `true`. To test for `NaN`, use `Number.isNaN(value)`.

### Safe integers and the limit

Integers are exact only up to a limit: `Number.MAX_SAFE_INTEGER`, which is 9007199254740991 (2 to the power of 53, minus 1). Past it, different integers can end up with the same stored value. That is the cause of the wrong order numbers in the scenario.

```js
console.log(Number.MAX_SAFE_INTEGER);
console.log(9007199254740992 === 9007199254740993);
```

The output is `9007199254740991` and then `true`, which shows that two different integers have become equal.

### BigInt

The **BigInt** type stores integers of any size exactly. You make a BigInt by adding `n` to the end of an integer literal or by calling `BigInt()`.

```js
const big = 9007199254740993n;
console.log(big + 2n);
console.log(typeof big);
```

The output is `9007199254740995n` and `bigint`. Two rules matter. First, you cannot mix BigInt and Number in arithmetic. `1n + 1` raises a `TypeError`. Convert one side first. Second, a BigInt has no decimals: `5n / 2n` gives `2n`. Use BigInt only when you really need exact large integers, such as long order numbers.

### Strings

A **string** is a sequence of characters, used for text. Write it between single quotes, double quotes or backticks. Single and double quotes behave the same. MDN describes strings as sequences of UTF-16 code units, which is why a few special characters count as two in `length`.

```js
const first = 'Ada';
const last = "Lovelace";
console.log(first.length);
console.log(first[0]);
console.log(first + " " + last);
console.log(last.toUpperCase());
```

The output is `3`, `A`, `Ada Lovelace` and `LOVELACE`. Indexes start at 0. The `length` property gives the number of characters. Strings are **immutable**: methods such as `toUpperCase()` return a new string and leave the original unchanged, and assigning to `first[0]` does nothing.

To put a quote of the same kind inside a string, use the other kind, or an **escape** with a backslash: `"She said \"hi\""`. Common escapes are `\n` for a new line and `\\` for one backslash.

### Template literals

A **template literal** uses backticks. It can hold line breaks, and it inserts the value of any expression written as `${...}`.

```js
const name = "Ada";
const total = 12.5 * 2;
console.log(`Hello ${name}, your total is ${total} euros.`);
```

The output is `Hello Ada, your total is 25 euros.` This replaces long chains of `+` and is the neat answer to the e-mail template.

| Type | Example literal | `typeof` | Notes |
|---|---|---|---|
| Number | `42`, `3.14`, `NaN` | `number` | IEEE 754 double, exact integers up to `MAX_SAFE_INTEGER` |
| BigInt | `42n` | `bigint` | Exact big integers, cannot mix with Number |
| String | `"hi"`, `'hi'`, `` `hi` `` | `string` | Immutable, indexes from 0 |

## How it works in practice

Tomas fixes the three tickets one by one. For the price, the team stores amounts as whole cents and builds the display text at the end.

```js
const itemOneCents = 10;
const itemTwoCents = 20;
const totalCents = itemOneCents + itemTwoCents;
const euros = (totalCents / 100).toFixed(2);
console.log(`Total: ${euros} EUR`);
```

The output is `Total: 0.30 EUR`. All additions happen on exact integers, and only the final line produces a decimal string.

For the order numbers, he checks whether a value is still safe, and uses BigInt for the long ones.

```js
const orderId = 9007199254740993n;
const next = orderId + 1n;
console.log(next);
console.log(Number.isSafeInteger(9007199254740993));
```

The output is `9007199254740994n` and `false`. The BigInt keeps every digit. The function `Number.isSafeInteger()` returns `false` for the plain number, which warns him not to store the id as a Number.

For the e-mail, he builds the sentence with a template literal and a few string operations.

```js
const customer = "  ada lovelace ";
const clean = customer.trim();
const label = clean[0].toUpperCase() + clean.slice(1);
console.log(`Dear ${label}, your order is confirmed.`);
console.log(label.length);
```

The output is `Dear Ada lovelace, your order is confirmed.` and `12`. The `trim()` method removes spaces at both ends. He notes that the result capitalises only the first letter and tells the lead that full name formatting needs more code. All three tickets are closed.

## Common pitfalls

- **Comparing decimals with `===`.** `0.1 + 0.2 === 0.3` is `false`. Round for display, or work in whole cents.
- **Treating `toFixed()` as a number.** It returns a string. Converting back with `Number()` is possible, but then the rounding problems return.
- **Testing for NaN with `===`.** `NaN === NaN` is `false`. Use `Number.isNaN()`.
- **Mixing BigInt and Number.** `10n + 1` raises a `TypeError`. Convert deliberately.
- **Storing very long ids as numbers.** Past `Number.MAX_SAFE_INTEGER`, digits are lost. Use a string or a BigInt.
- **Expecting a string method to change the string.** Strings are immutable. Save the returned value.

## Exam focus

- Name the primitive types covered here and give a literal for each.
- Explain why `0.1 + 0.2` is not exactly `0.3` and what `NaN` and `Infinity` mean.
- Use `length`, indexing, concatenation, template literals and a few string methods.
- Know that BigInt uses the `n` suffix and cannot be mixed with Number.
- Use `Number.isNaN()` rather than `=== NaN`.

## Summary

- Numbers are IEEE 754 doubles. Decimal results can carry tiny errors.
- `NaN` is not equal to itself. `Infinity` results from division by zero.
- Integers are exact up to `Number.MAX_SAFE_INTEGER`. BigInt (`123n`) stores larger integers exactly.
- Strings are immutable sequences of characters with a zero-based index and a `length`.
- Template literals use backticks and `${...}` to insert values.
- Methods on strings return new values.
