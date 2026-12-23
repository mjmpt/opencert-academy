---
id: jse-l-4.1d
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: en
title: "Looping over properties and values with for...in and for...of"
summary: "How for...in visits the enumerable property keys of an object and for...of visits the values of an iterable such as an array or a string, with the cases where each one fits and the errors they avoid or cause."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for...in
    title: "for...in (MDN)"
    checked: 2026-12-06
    expect: ["for...in", "enumerable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for...of
    title: "for...of (MDN)"
    checked: 2026-12-06
    expect: ["for...of", "iterable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
    title: "Loops and iteration (MDN)"
    checked: 2026-12-06
    expect: ["for...in", "for...of"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Price Total Returns `"0012"` Instead of `60`
Tomas has a customer object and a list of seat numbers. The support team wants a printout of every field of the customer, and the seat map needs the letters of a row code such as `"B12"`. His first attempt uses the counter loop from the last lesson for both, and it works only for the array. For the object there is no index, and for the string the code feels clumsy. JavaScript has two special loops for this: `for...in` for the **keys** of an object, and `for...of` for the **values** of a collection. Using the wrong one is an exam favourite, so this lesson is careful about the difference.
:::

## Keys versus values: `for...in` and `for...of`

### for...in: the keys of an object

The `for...in` loop goes through the **enumerable property keys** of an object. In each iteration the variable holds one key, as a **string**.

```js
const customer = { name: "Ada", age: 36, city: "London" };
for (const key in customer) {
  console.log(key + " = " + customer[key]);
}
```

The output is `name = Ada`, `age = 36` and `city = London`. Because the variable holds the key, you read the value with the bracket notation `customer[key]`. Dot notation would look for a property literally named `key`. Declare the variable with `const` or `let`, so that it is local to the loop.

The order follows the usual rule for object keys: keys that are whole numbers come first, in increasing order, and then the text keys in the order in which they were added.

### for...in and arrays

An array is an object whose keys are the index numbers. A `for...in` loop over an array therefore gives the indexes, and they come as **strings**.

```js
const seats = ["A1", "A2", "A3"];
for (const i in seats) {
  console.log(i, typeof i, seats[i]);
}
```

The output is `0 string A1`, `1 string A2` and `2 string A3`. Since the index is text, `i + 1` would join and give `"01"`. Also, `for...in` visits **all** enumerable keys, including any extra properties added to the array or inherited ones. For these reasons it is the wrong tool for arrays. Use `for...of` or an index loop.

### for...of: the values of an iterable

The `for...of` loop goes through the values of an **iterable** object. Arrays, strings, `Map`, `Set` and the results of methods such as `Object.keys()` are iterable. In each iteration the variable holds one value.

```js
const seats = ["A1", "A2", "A3"];
for (const seat of seats) {
  console.log(seat);
}
for (const letter of "B12") {
  console.log(letter);
}
```

The output is `A1`, `A2`, `A3`, then `B`, `1` and `2`. There is no index to manage, so there are no off-by-one errors. `break` and `continue` work as in other loops.

### A plain object is not iterable

A plain object has no iteration behaviour of its own, so using `for...of` on it raises a `TypeError`.

```js
const customer = { name: "Ada", age: 36 };
try {
  for (const value of customer) {
    console.log(value);
  }
} catch (error) {
  console.log(error.name);
}
```

The output is `TypeError`. To loop over an object with `for...of`, first turn it into an array: `Object.keys(obj)` gives the keys, `Object.values(obj)` gives the values, and `Object.entries(obj)` gives `[key, value]` pairs.

```js
const customer = { name: "Ada", age: 36 };
for (const key of Object.keys(customer)) {
  console.log(key);
}
for (const [key, value] of Object.entries(customer)) {
  console.log(key + ":" + value);
}
```

The output is `name`, `age`, `name:Ada` and `age:36`. The square brackets in `const [key, value]` unpack each pair into two variables.

### Getting the index with for...of

When you need both index and value, use the array method `entries()`, or keep a normal `for` loop.

```js
const seats = ["A1", "A2"];
for (const [index, seat] of seats.entries()) {
  console.log(index + 1 + ". " + seat);
}
```

The output is `1. A1` and `2. A2`.

### Choosing the right loop

| Task | Best loop | The variable holds |
|---|---|---|
| Visit every key of an object | `for...in` | A key (string) |
| Visit every value of an array or string | `for...of` | A value |
| Visit keys and values of an object | `for...of` with `Object.entries()` | A `[key, value]` pair |
| Need the index and a stop condition | `for` | A counter you control |
| Run an unknown number of times | `while` | Not applicable |

A short memory aid: `in` goes with **keys** (the *in*dex or name), `of` goes with **values**.

:::predict Predict the output: `let s = 0; for (const x in [10, 20]) { s += x; } console.log(s);`
It prints `001`. `for...in` yields array indexes as strings (`"0"` and `"1"`), so `0 + "0" + "1"` concatenates into `"001"` instead of adding numbers.
:::

## Browser code workbench: replace `for...in` with `for...of` on an array

Fix the price-total function below so it iterates over numeric values using `for...of` instead of string index keys using `for...in`.

```oca-lab
{
  "id": "jse-l-4-1d-for-of",
  "type": "code",
  "lang": "javascript",
  "file": "sum-prices.js",
  "title": "Sum an array correctly with for...of",
  "prompt": "Replace the for...in loop with for (const price of prices) and add price to total.",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "const prices = [10, 20, 30];\nlet total = 0;\nfor (const item in prices) {\n  total += item;\n}\nconsole.log(total);",
  "hint": "Change `in` to `of`: for (const price of prices) { total += price; }",
  "diagnostics": [
    { "match": "for\\s*\\(\\s*const\\s+\\w+\\s+in\\s+prices\\s*\\)", "why": "for...in yields string keys (\"0\", \"1\", \"2\") on arrays, causing string concatenation \"0012\". Use for...of instead." }
  ],
  "tests": [
    {
      "name": "Use for...of to iterate values",
      "mustMatch": "for\\s*\\(\\s*const\\s+\\w+\\s+of\\s+prices\\s*\\)",
      "okMsg": "Loop now reads each numeric price directly.",
      "failMsg": "Switch the loop header from for...in to for...of."
    },
    {
      "name": "Remove for...in from array loop",
      "mustNotMatch": "in\\s+prices",
      "okMsg": "No string-key iteration remains on prices.",
      "failMsg": "Remove for...in from the prices array loop."
    }
  ]
}
```

## Walkthrough: Support cards, row codes, and price totals

Tomas prints the support card of a customer and builds the seat-map labels with the two loops.

```js
const customer = { name: "Ada", plan: "basic", seats: 2 };
const lines = [];
for (const field in customer) {
  lines.push(`${field}: ${customer[field]}`);
}
console.log(lines.join(" | "));

const row = "B12";
const parts = [];
for (const ch of row) {
  parts.push(/[0-9]/.test(ch) ? "digit " + ch : "letter " + ch);
}
console.log(parts.join(", "));
```

The output is `name: Ada | plan: basic | seats: 2` and `letter B, digit 1, digit 2`. The first loop reads the keys, and the second reads the characters of the string.

Next he fixes a bug in a function that totals a price list. It used `for...in` and the total came out as a long text.

```js
const prices = [10, 20, 30];
let wrong = 0;
for (const i in prices) {
  wrong += i;
}
console.log(wrong);

let right = 0;
for (const price of prices) {
  right += price;
}
console.log(right);
```

The output is `0012` and `60`. In the first loop, `i` is the text `"0"`, `"1"` and `"2"`, and adding text to the number `0` joins them. The second loop receives the values, and the sum is `60`. He also adds a rule to the code review list: `for...in` is for objects only.

Last, he filters out a flag value with `continue` inside a `for...of` loop.

```js
const tickets = ["adult", "none", "child", "none", "senior"];
let valid = 0;
for (const type of tickets) {
  if (type === "none") {
    continue;
  }
  valid++;
}
console.log(valid);
```

The output is `3`. The support printout and the seat map ship the same day.

### Quick decision rule for code reviews

Before merging any loop, verify the collection type matches the loop syntax. Use `for...of` for arrays, strings, `Set`, `Map`, and `Object.entries(obj)`/`Object.keys(obj)`. Reserve `for...in` strictly for inspecting enumerable keys of plain objects, and always read the property value with bracket notation (`obj[key]`). Keeping that single boundary prevents both `"0012"` string concatenation bugs and `TypeError: obj is not iterable` crashes.

:::warning Common `for...in` and `for...of` pitfalls
- **Using `for...in` on an array.** It gives the indexes as strings and may include extra keys. Use `for...of`.
- **Using `for...of` on a plain object.** It raises a `TypeError`. Use `Object.entries()` first.
- **Using `customer.key` inside `for...in`.** It reads a property named `key`. Write `customer[key]`.
- **Doing arithmetic with the `for...in` variable.** It is a string, so `i + 1` joins the text.
- **Forgetting `const` or `let` in the loop head.** The variable may become global. Always declare it.
- **Relying on the order of the keys.** Whole-number keys come first, even if they were added last.
:::

:::exam-lens What JSE-4.1 (`for...in` and `for...of`) tests
- Predict the output of `for...in` and `for...of` on objects, arrays and strings.
- Know that `for...in` gives keys as strings and `for...of` gives values.
- Recognise the `TypeError` for `for...of` on a plain object.
- Use `Object.keys()`, `Object.values()` and `Object.entries()` to loop over objects.
- Choose the right loop for a described task.
:::

## Quick recap

- `for...in` visits the enumerable keys of an object, as strings.
- `for...of` visits the values of an iterable such as an array, a string, a `Map` or a `Set`.
- On arrays, `for...in` gives index strings, which is rarely what you want.
- A plain object is not iterable, so `for...of` on it raises a `TypeError`.
- `Object.keys()`, `Object.values()` and `Object.entries()` turn an object into arrays for `for...of`.
- `break` and `continue` work in both loops.
