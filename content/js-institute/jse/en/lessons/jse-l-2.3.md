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

## Scenario

The booking site has a quantity box. A customer types 3, and the total comes out as 33 instead of 9 euros. Another customer types "abc" and the total shows `NaN`. Tomas finds the cause: the value read from a form field is always **text**, and the code did arithmetic on text. The cure is to convert the value deliberately, check the result, and show a message when the input is not a number. This is called **explicit type conversion**, also known as type casting.

## What you need to know

### Why conversion is needed

Data that comes from outside the program, for example from a form field, a prompt box, a URL or a file, usually arrives as a string. Calculations need numbers, and conditions need booleans. **Explicit conversion** means you write the call that changes the type, so the code shows your intention. This is different from **implicit conversion**, which the engine does without being asked, and which is the topic of the next lesson.

### Number()

`Number(value)` converts its argument to a number, using the whole value. If any part cannot be read as a number, the result is `NaN`.

```js
console.log(Number("42"));
console.log(Number("  7.5  "));
console.log(Number("12px"));
console.log(Number(""));
console.log(Number(true));
console.log(Number(null));
console.log(Number(undefined));
```

The output is `42`, `7.5`, `NaN`, `0`, `1`, `0` and `NaN`. Surrounding spaces are ignored. An empty string becomes `0`, which can hide a missing input, so check for empty text before you convert.

### parseInt() and parseFloat()

`parseInt(text)` and `parseFloat(text)` read a number from the **start** of a string and stop at the first character that does not fit. They return `NaN` only if the very first characters are not a number.

```js
console.log(parseInt("12px"));
console.log(parseInt("3.9"));
console.log(parseFloat("3.9kg"));
console.log(parseInt("abc"));
console.log(parseInt("101", 2));
```

The output is `12`, `3`, `3.9`, `NaN` and `5`. `parseInt` cuts off the decimal part without rounding. Its optional second argument is the **radix**, the number base. `parseInt("101", 2)` reads the text as binary and gives 5. MDN advises always passing the radix, usually `10`, so the intention is clear.

The two families differ in strictness, as the table shows.

| Input | `Number()` | `parseInt()` | `parseFloat()` |
|---|---|---|---|
| `"42"` | `42` | `42` | `42` |
| `"42.7"` | `42.7` | `42` | `42.7` |
| `"12px"` | `NaN` | `12` | `12` |
| `""` | `0` | `NaN` | `NaN` |
| `"abc"` | `NaN` | `NaN` | `NaN` |

Use `Number()` for strict checks ("is the whole text a number?") and `parseInt` or `parseFloat` when you want the leading number of a text such as `"20px"`.

### Testing for NaN

A failed conversion gives `NaN`, and `NaN` is not equal to anything. Test with `Number.isNaN(value)`. The older global `isNaN(value)` first converts its argument to a number, so `isNaN("hello")` is `true` because `"hello"` converts to `NaN`. `Number.isNaN("hello")` is `false`, because the string itself is not the value `NaN`.

```js
console.log(Number.isNaN(Number("hello")));
console.log(Number.isNaN("hello"));
console.log(isNaN("hello"));
```

The output is `true`, `false` and `true`.

### String() and toString()

`String(value)` converts any value to text. `value.toString()` does the same for values that have the method, but it fails on `null` and `undefined`. `toFixed(n)` on a number returns a string with a fixed count of decimals.

```js
console.log(String(123));
console.log(String(true));
console.log(String(null));
console.log((255).toString(16));
console.log((9.5).toFixed(2));
```

The output is `123`, `true`, `null`, `ff` and `9.50`. The argument of `toString` is the radix, so `(255).toString(16)` gives hexadecimal text.

### Boolean()

`Boolean(value)` converts a value to `true` or `false`. A fixed list of values is converted to `false`, and these are called **falsy**: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` and `NaN`. Everything else gives `true`.

```js
console.log(Boolean(0));
console.log(Boolean("0"));
console.log(Boolean(""));
console.log(Boolean(" "));
console.log(Boolean([]));
console.log(Boolean({}));
```

The output is `false`, `true`, `false`, `true`, `true` and `true`. The text `"0"` is true because it is a non-empty string. An empty array and an empty object are also true. The double not, `!!value`, is a short way to write `Boolean(value)`.

### Converting other types

The same functions work on arrays, objects and booleans, and the results are worth knowing because they appear in code you will read.

```js
console.log(Number([]));
console.log(Number([5]));
console.log(Number([1, 2]));
console.log(Number({}));
console.log(String([1, 2, 3]));
console.log(String({}));
console.log(Number(false));
```

The output is `0`, `5`, `NaN`, `NaN`, `1,2,3`, `[object Object]` and `0`. An array with one element converts like that element, an empty array becomes `0`, and a longer array becomes `NaN` as a number or a comma-joined text as a string. Plain objects turn into the useless text `[object Object]`. If you ever see that text on a page, a whole object was printed where one property was meant.

### Choosing the right conversion

A short decision list helps in code reviews. When the input must be a clean number, such as a quantity or an age, use `Number()` and then check `Number.isNaN()` and the range. When the input has a unit or other trailing text, such as `"20px"` or `"3 items"`, use `parseInt()` or `parseFloat()`. When you need text for output, use a template literal or `String()`. When you need a yes or no from any value, use `Boolean()` or `!!`. Writing the conversion explicitly, close to where the data enters the program, keeps the rest of the code free of surprises.

## How it works in practice

Tomas fixes the quantity box in three steps: read, convert, validate.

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

The output is `3`, `null`, `null`, `null` and `9`. Blank text, text that is not a number, decimals and numbers below one are all rejected before any maths happens. The original bug is also clear: with text, `"3" + 3` joins the texts into `"33"`, while after conversion `3 * 3` is `9`.

He then writes a small price formatter for the screen, which returns a string with two decimals.

```js
const price = Number("19.9");
const display = price.toFixed(2) + " EUR";
console.log(display);
console.log(typeof price.toFixed(2));
console.log(parseFloat("19.90 EUR"));
```

The output is `19.90 EUR`, `string` and `19.9`. He uses `Number()` for the form field, because a field with extra text should be rejected, and `parseFloat` only for an imported text that has a unit at the end.

After the release, support reports no more `NaN` totals. The team adds `parseQuantity` to the shared helpers file.

## Common pitfalls

- **Forgetting that form values are text.** `"3" + 3` is `"33"`. Convert first.
- **Trusting `Number("")`.** It is `0`, not `NaN`. Check for empty text.
- **Using `parseInt` without a radix.** Always pass 10 so the intention is clear.
- **Expecting `parseInt` to round.** `parseInt("3.9")` is `3`. It cuts off the decimals.
- **Calling `toString()` on `null` or `undefined`.** It raises a `TypeError`. Use `String(value)`.
- **Using the global `isNaN` on text.** It converts first. Use `Number.isNaN` on the converted value.

## Exam focus

- Predict the result of `Number()`, `parseInt()`, `parseFloat()`, `String()` and `Boolean()` on given inputs.
- Know that `Number()` rejects any bad text, while `parseInt` and `parseFloat` read the leading part.
- List the falsy values and recognise truthy surprises such as `"0"` and `[]`.
- Test for `NaN` correctly.
- Know that data read from form fields and prompts is a string.

## Summary

- Explicit conversion means calling `Number()`, `String()`, `Boolean()`, `parseInt()` or `parseFloat()` yourself.
- `Number("12px")` is `NaN`, `parseInt("12px")` is `12`, and `Number("")` is `0`.
- `parseInt` accepts a radix as the second argument. Pass it every time.
- The falsy values are `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` and `NaN`.
- Use `Number.isNaN()` to test a converted value.
- Validate input after converting it.
