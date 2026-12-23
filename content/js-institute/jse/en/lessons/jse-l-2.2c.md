---
id: jse-l-2.2c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: en
title: "Arrays"
summary: "Creating arrays, reading and writing elements by index, length, push, pop, includes and slice, and why arrays are objects that change in place."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
    title: "Array (MDN)"
    checked: 2026-12-06
    expect: ["zero-indexed", "length", "push"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/push
    title: "Array.prototype.push() (MDN)"
    checked: 2026-12-06
    expect: ["new length"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/pop
    title: "Array.prototype.pop() (MDN)"
    checked: 2026-12-06
    expect: ["pop"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/slice
    title: "Array.prototype.slice() (MDN)"
    checked: 2026-12-06
    expect: ["slice"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/includes
    title: "Array.prototype.includes() (MDN)"
    checked: 2026-12-06
    expect: ["includes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Feature Ticket: Shopping Cart Operations Without Mutating Previews
The booking site needs a shopping cart backed by an array. Tomas must display the item count, append new items, remove the most recently added item, verify whether a voucher code is already present, and generate a two-item preview without accidentally altering the real cart. During code review, his lead also flags a subtle bug where assigning `const preview = cart;` caused preview edits to mutate the live shopping cart.
:::

## Creating arrays and zero-based indexing

An **array** is an ordered list of values enclosed in square brackets (`[...]`). Its elements can hold any data type, including mixed types or nested arrays:

```js
const cart = ["pen", "notebook", "stapler"];
const mixed = [1, "two", true, null];
const empty = [];
console.log(cart);
console.log(mixed.length);
console.log(empty.length);
```

Output: `[ 'pen', 'notebook', 'stapler' ]`, `4`, and `0`.

MDN describes JavaScript arrays as **zero-indexed**: the first element lives at index `0`, and the last element lives at index `array.length-1`. Reading past the end returns `undefined` instead of throwing an error:

```js
const cart = ["pen", "notebook", "stapler"];
console.log(cart[0]);
console.log(cart[2]);
console.log(cart[3]);
cart[1] = "folder";
console.log(cart);
console.log(cart[cart.length - 1]);
```

Output: `pen`, `stapler`, `undefined`, `[ 'pen', 'folder', 'stapler' ]`, and `stapler`. The `length` property updates automatically whenever elements are added or removed.

## Core array methods: mutating versus non-mutating

Every developer must remember two facts about each array method: **does it mutate the original array in place**, and **what value does it return**?

### Adding and removing elements

- `push(value)` appends one or more elements to the end and returns the **new length** (not the array itself).
- `pop()` removes the last element and returns the **removed element** (or `undefined` if empty).
- `unshift(value)` inserts elements at the beginning and returns the new length.
- `shift()` removes the first element and returns it.

```js
const cart = ["pen"];
const newLength = cart.push("book");
console.log(newLength);
console.log(cart);
const removed = cart.pop();
console.log(removed);
console.log(cart);
```

Output: `2`, `[ 'pen', 'book' ]`, `book`, and `[ 'pen' ]`.

### Searching and slicing without mutation

- `includes(value)` returns `true` if the value exists in the array and `false` otherwise.
- `indexOf(value)` returns the first matching index, or `-1` when not found. Both search methods use strict equality semantics (so `"1"` does not match `1`).
- `slice(start, end)` returns a **new shallow copy** from `start` up to (but excluding) `end`, leaving the original array untouched. Calling `slice()` with no arguments copies the entire array.

```js
const items = ["a", "b", "c", "d"];
console.log(items.includes("b"));
console.log(items.indexOf("c"));
console.log(items.indexOf("z"));
console.log(items.slice(1, 3));
console.log(items);
```

Output: `true`, `2`, `-1`, `[ 'b', 'c' ]`, and `[ 'a', 'b', 'c', 'd' ]`.

| Method | Mutates original? | Return value |
|---|---|---|
| `push(x)` | Yes | New `length` |
| `pop()` | Yes | Removed last element |
| `shift()` | Yes | Removed first element |
| `unshift(x)` | Yes | New `length` |
| `includes(x)` | No | Boolean (`true` or `false`) |
| `indexOf(x)` | No | First index or `-1` |
| `slice(start, end)` | No | New copied array |

## Arrays are objects stored by reference

In JavaScript, `typeof []` returns `"object"`. Arrays are assigned **by reference**: assigning `const b = a` creates a second variable pointing to the exact same array in memory, not an independent copy.

```js
const a = [1, 2];
const b = a;
b.push(3);
console.log(a);
console.log(a === [1, 2, 3]);
console.log(Array.isArray(a));
```

Output: `[ 1, 2, 3 ]`, `false`, and `true`. Comparing two distinct arrays with `===` compares object identity rather than contents, so `[1, 2, 3] === [1, 2, 3]` is `false`. Always check whether a value is an array using `Array.isArray(value)`.

Nested arrays work the same way: a two-dimensional grid is an array whose elements are arrays. Reading `grid[1][0]` accesses the first element of the second row.

:::predict Predict the output: `const list = ["a", "b"]; const result = list.push("c"); console.log(result, list.length);`
It prints `3 3`. `push()` mutates `list` in place and returns the new length (`3`), not the array itself.
:::

## Browser code workbench: fix the shared-array preview bug

Edit the snippet below so `preview` is an independent copy of the first two items created with `slice(0, 2)`, then append `"extra"` to `preview` without mutating `cart`.

```oca-lab
{
  "id": "jse-l-2-2c-array-slice",
  "type": "code",
  "lang": "javascript",
  "file": "cart-preview.js",
  "title": "Build a non-mutating cart preview with slice()",
  "prompt": "Fix the bug below so preview copies only the first two items of cart using slice(0, 2) instead of referencing cart directly, and check that voucher exists with includes().",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "const cart = [\"ticket-adult\", \"ticket-child\", \"voucher\"];\nconst preview = cart;\npreview.push(\"extra\");\nconst hasVoucher = cart.indexOf(\"voucher\");\nconsole.log(cart.length, preview.length, hasVoucher);",
  "hint": "Replace const preview = cart; with const preview = cart.slice(0, 2); and use cart.includes(\"voucher\") for hasVoucher.",
  "diagnostics": [
    { "match": "const\\s+preview\\s*=\\s*cart\\s*;", "why": "Assigning cart directly shares the same array reference. Use cart.slice(0, 2) to create an independent copy." }
  ],
  "tests": [
    {
      "name": "Copy first two items with slice(0, 2)",
      "mustMatch": "\\.slice\\(\\s*0\\s*,\\s*2\\s*\\)",
      "okMsg": "preview is now a shallow copy containing only the first two items.",
      "failMsg": "Use cart.slice(0, 2) so cart is not mutated when preview changes."
    },
    {
      "name": "Check voucher membership with includes()",
      "mustMatch": "cart\\.includes\\(\\s*[\"']voucher[\"']\\s*\\)",
      "okMsg": "includes() cleanly returns a boolean.",
      "failMsg": "Replace indexOf with cart.includes(\"voucher\") for a direct boolean check."
    },
    {
      "name": "Keep cart free from direct alias assignment",
      "mustNotMatch": "const\\s+preview\\s*=\\s*cart\\s*;",
      "okMsg": "No shared reference alias remains.",
      "failMsg": "Remove the direct reference assignment const preview = cart;"
    }
  ]
}
```

## Walkthrough: Putting the cart together

Tomas combines all four ticket requirements cleanly:

```js
const cart = [];
cart.push("ticket-adult");
cart.push("ticket-child");
cart.push("voucher");
console.log(`Items in cart: ${cart.length}`);

if (cart.includes("voucher")) {
  console.log("Voucher already added");
}

const lastItem = cart.pop();
console.log(`Removed: ${lastItem}`);
console.log(cart);
```

Output: `Items in cart: 3`, `Voucher already added`, `Removed: voucher`, and `[ 'ticket-adult', 'ticket-child' ]`.

Then he verifies that slicing the preview leaves the live cart untouched:

```js
const cart = ["ticket-adult", "ticket-child", "voucher"];
const preview = cart.slice(0, 2);
preview.push("extra");
console.log(preview);
console.log(cart);
console.log(cart[10]);
```

Output: `[ 'ticket-adult', 'ticket-child', 'extra' ]`, `[ 'ticket-adult', 'ticket-child', 'voucher' ]`, and `undefined`. The live cart keeps all three original items because `slice()` returned a brand-new array, and reading index `10` returns `undefined` safely instead of crashing.

### Code review checklist for array handling in JavaScript

Before approving any pull request that manipulates arrays, Tomas checks four common edge cases that cause real production defects:

1. **Empty array handling.** Calling `pop()` or `shift()` on an empty array returns `undefined` rather than throwing an exception, and `cart[cart.length-1]` evaluates to `cart[-1]`, which is also `undefined`. Always guard array reads when an empty list is possible.
2. **Accidental mutation across helper calls.** Passing an array into a helper function passes a reference to the original array. If the helper calls `push()`, `pop()`, `shift()`, or `unshift()`, the caller's copy changes silently. Use `arr.slice()` or the spread syntax `[...arr]` whenever a helper needs its own working copy.
3. **Return value confusion.** Beginners frequently chain or assign the result of `push()` expecting the updated array (`const updated = cart.push("item")`). Remember that `push()` and `unshift()` return the **new numeric length**, whereas `pop()` and `shift()` return the **removed element**.
4. **Shallow copy limits.** `slice()` duplicates the outer array container only. If the array contains objects (for example `[{ sku: "A1", qty: 1 }]`), both the original array and the sliced copy still point to the exact same item objects inside.

Keeping those four distinctions clear prevents hard-to-diagnose state bugs and makes array code-tracing questions on JSE-40-01 straightforward.

### Comparing `slice()` and `indexOf()` edge cases

Remember that `slice(start, end)` accepts optional negative indexes counting backward from the end of the array: `items.slice(-2)` returns the last two items without changing `items`. When `indexOf(value)` searches for an element that appears multiple times, it returns only the **first** matching index; when absent, it returns `-1`. Always check `items.indexOf(x) !== -1` (never `if (items.indexOf(x))`), because index `0` is falsy and would falsely look like "not found." For simple membership tests where you do not need the position, `includes()` reads more clearly and avoids that index-zero bug entirely.

:::warning Array pitfalls that break production code
- **Forgetting zero-based indexing.** The first item is index `0` and the last item is `cart[cart.length-1]`. `cart[cart.length]` is always `undefined`.
- **Treating `push()` return value as the array.** `const next = arr.push("x");` stores a number (the new length), not an array.
- **Expecting `const b = a` to copy an array.** It creates an alias to the same object. Use `a.slice()` to copy.
- **Comparing two arrays with `===`.** Separate arrays with identical elements evaluate to `false`.
- **Confusing `slice()` with mutating methods.** `slice()` leaves the original intact; `push()`, `pop()`, `shift()`, and `unshift()` modify it in place.
:::

:::exam-lens What JSE-2.2 (arrays) tests
Expect questions tracing array indexes and `length`, predicting the return value of `push()` (new length) versus `pop()` (removed element), verifying `indexOf()` returns `-1` when absent, distinguishing `slice()` non-mutation from `const b = a` aliasing, and identifying `typeof [] === "object"`.
:::

## Quick recap

- Arrays are zero-indexed, ordered lists created with `[...]`.
- The last valid index is `array.length-1`; reading out of bounds yields `undefined`.
- `push`/`pop` and `unshift`/`shift` mutate the array in place; `includes`, `indexOf`, and `slice` do not.
- Arrays are objects stored by reference: `const copy = arr.slice()` creates a shallow copy.
