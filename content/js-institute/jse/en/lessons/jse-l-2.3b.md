---
id: jse-l-2.3b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.3]
lang: en
title: "Implicit conversion and truthy and falsy values"
summary: "How JavaScript converts values on its own in arithmetic, string joins, comparisons and conditions, and the rules for plus versus minus, loose equality, and truthy and falsy values."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Addition
    title: "Addition (+) (MDN)"
    checked: 2026-12-06
    expect: ["concatenat"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Equality
    title: "Equality (==) (MDN)"
    checked: 2026-12-06
    expect: ["=="]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Truthy
    title: "Truthy (MDN glossary)"
    checked: 2026-12-06
    expect: ["truthy"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Falsy
    title: "Falsy (MDN glossary)"
    checked: 2026-12-06
    expect: ["falsy", "0n"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A code review comment on a pull request says: "`if (cartCount == '0')` works today but it will bite us." Another developer shows a screenshot of a bug: the page printed a "price + tax" total as `1015` instead of `25`. Tomas learned explicit conversion in the last lesson, but both bugs come from **implicit conversion**: the engine changed the type of a value without being asked. To read other people's code, and to answer exam questions on this topic, he has to learn the rules by heart.

## What you need to know

### What implicit conversion is

**Implicit conversion**, or **type coercion**, happens when an operator or a statement expects one type and receives another. JavaScript quietly converts the value to a type that fits, and carries on. It does not raise an error. This is convenient in small scripts and dangerous in big ones, because the result may not be what you meant.

### The plus operator: text wins

The `+` operator has two jobs: adding numbers and joining strings. If **either** operand is a string, `+` joins them as text, and converts the other operand to a string.

```js
console.log("10" + 5);
console.log(10 + 5);
console.log("Total: " + 10 + 5);
console.log(10 + 5 + " units");
console.log(1 + true);
console.log("a" + null);
```

The output is `105`, `15`, `Total: 105`, `15 units`, `2` and `anull`. Operations run from left to right. In `"Total: " + 10 + 5`, the first plus makes the text `"Total: 10"`, and the second adds `5` as text. In `10 + 5 + " units"`, the addition of the two numbers happens first. The booleans in arithmetic become numbers: `true` is `1` and `false` is `0`.

### Other arithmetic operators: numbers win

The operators `-`, `*`, `/`, `%` and `**` always work on numbers. They convert both operands with the rules of `Number()`.

```js
console.log("10" - 5);
console.log("6" * "7");
console.log("8" / 2);
console.log("abc" * 2);
console.log(true * 5);
console.log(null + 1);
console.log(undefined + 1);
```

The output is `5`, `42`, `4`, `NaN`, `5`, `1` and `NaN`. The value `null` becomes `0`, while `undefined` becomes `NaN`. This difference between plus and minus is the main source of bugs and of exam questions. The same text `"10"` becomes a number under minus and stays text under plus.

A unary plus in front of a value is a short way to convert to number: `+"42"` is `42`.

### Loose and strict equality

There are two equality operators.

- `==` is **loose equality**. If the two operands have different types, it converts them before comparing.
- `===` is **strict equality**. It compares without converting, so values of different types are never equal.

```js
console.log(5 == "5");
console.log(5 === "5");
console.log(0 == "");
console.log(0 == "0");
console.log("" == "0");
console.log(null == undefined);
console.log(null == 0);
console.log(NaN == NaN);
```

The output is `true`, `false`, `true`, `true`, `false`, `true`, `false` and `false`. The row `0 == ""` and `0 == "0"` is `true`, but `"" == "0"` is `false`, so loose equality is not even transitive. The rules for `null` are special: `null == undefined` is `true`, and neither equals any other value with `==`. `NaN` is never equal to anything, even with `===`.

The advice is simple: use `===` and `!==` as your default. They are predictable.

### Truthy and falsy

In a condition (`if`, `while`, the `?:` operator, `&&`, `||`, `!`), the engine converts the value to a boolean. A value that becomes `true` is called **truthy**, and one that becomes `false` is **falsy**. There are exactly eight falsy values: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` and `NaN`. All other values are truthy, including surprises such as `"0"`, `"false"`, `[]` and `{}`.

```js
const values = [0, "0", "", " ", [], {}, null, NaN, "false"];
for (const v of values) {
  console.log(v ? "truthy" : "falsy");
}
```

The output, line by line, is `falsy`, `truthy`, `falsy`, `truthy`, `truthy`, `truthy`, `falsy`, `falsy` and `truthy`.

### Comparison operators

The relational operators `<`, `>`, `<=` and `>=` compare two numbers numerically. If both operands are strings, they compare them **alphabetically** by character code. If one is a string and one is a number, the string is converted to a number.

```js
console.log(10 > 9);
console.log("10" > "9");
console.log("10" > 9);
console.log("a" < "b");
```

The output is `true`, `false`, `true` and `true`. Two strings, `"10"` and `"9"`, compare character by character, and `"1"` comes before `"9"`, so `"10" > "9"` is `false`. A mix of text and number is converted to numbers first.

| Expression | Result | Rule |
|---|---|---|
| `"5" + 2` | `"52"` | Plus joins when one side is text |
| `"5"-2` | `3` | Minus converts to numbers |
| `"5" * "2"` | `10` | Multiplication converts to numbers |
| `5 == "5"` | `true` | Loose equality converts |
| `5 === "5"` | `false` | Strict equality does not convert |
| `null == undefined` | `true` | Special rule |
| `[] ? "yes" : "no"` | `"yes"` | Arrays are truthy |

## How it works in practice

Tomas reproduces the `1015` bug. A value read from a field is text, and the code adds tax to it.

```js
const price = "10";
const tax = 15;
console.log(price + tax);
console.log(Number(price) + tax);
console.log(+price + tax);
```

The output is `1015`, `25` and `25`. Plus saw one string, so it joined. Converting first with `Number()` or the unary plus gives the intended total. He fixes the code to convert at the place where the value enters the program.

Then he reviews the comment about the cart. The old code compared a count with text.

```js
const cartCount = 0;
console.log(cartCount == "0");
console.log(cartCount == "");
console.log(cartCount === 0);
console.log(!cartCount);
```

The output is `true`, `true`, `true` and `true`. The first two comparisons only work because of coercion, and the second one is clearly a bug magnet: the number zero equals an empty string. He rewrites the check as `cartCount === 0`, which says exactly what it means.

Finally he scans the project for conditions that treat `0` as "missing". A search box returned no results when the user typed the number 0, because the code had `if (value)`. The fix is to compare against `undefined` or `null` explicitly.

```js
function describe(value) {
  if (value === undefined || value === null) {
    return "missing";
  }
  return "got " + value;
}
console.log(describe(0));
console.log(describe(undefined));
```

The output is `got 0` and `missing`. The review is approved with one condition: the team adds a lint rule that asks for `===`.

## Common pitfalls

- **Adding text and numbers.** `"10" + 5` is `"105"`. Convert with `Number()` first.
- **Expecting minus to join text.** `"10"-5` is `5`. Minus always works on numbers.
- **Using `==` out of habit.** It converts values and gives surprising answers. Use `===`.
- **Testing `if (value)` when `0` or `""` is valid.** Those are falsy. Compare with `undefined` or `null` explicitly.
- **Treating `"0"` or `[]` as false.** They are truthy. Only the eight falsy values give `false`.
- **Comparing numbers stored as text.** `"10" > "9"` is `false`. Convert before comparing.

## Exam focus

- Predict the output of expressions that mix strings, numbers, booleans and `null`.
- Remember the left-to-right evaluation of plus with strings.
- Tell `==` from `===` and know special cases such as `null == undefined`.
- List the falsy values and classify given values as truthy or falsy.
- Explain why `"10" > "9"` is `false`.

## Summary

- Implicit conversion happens without a request from the programmer.
- Plus joins as text if either side is a string. The other arithmetic operators convert to numbers.
- `true` becomes `1`, `false` becomes `0`, `null` becomes `0`, `undefined` becomes `NaN`.
- `==` converts types, `===` does not. Prefer `===`.
- The eight falsy values are `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` and `NaN`. All others are truthy.
- Two strings are compared alphabetically, not by numeric value.
