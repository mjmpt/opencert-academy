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

## Scenario

The booking site needs a shopping cart. Tomas is told: "The cart is a list of items. Show how many there are, add a new one, remove the last one, and check if the voucher is already in the list." A list of values in order is exactly what an array is for. He has only used single variables so far, and the idea of one variable with many values, each with its own position, is new.

## What you need to know

### What an array is

An **array** is an ordered list of values. You create one with square brackets, with values separated by commas. The values are called **elements**, and they can be of any type, mixed or not.

```js
const cart = ["pen", "notebook", "stapler"];
const mixed = [1, "two", true, null];
const empty = [];
console.log(cart);
console.log(mixed.length);
console.log(empty.length);
```

The output is `[ 'pen', 'notebook', 'stapler' ]`, `4` and `0`.

### Index and length

Each element has an **index**, its position, and indexes start at **0**. MDN describes arrays as zero-indexed: the first element is at index 0 and the last at `length-1`. You read or change an element with square brackets.

```js
const cart = ["pen", "notebook", "stapler"];
console.log(cart[0]);
console.log(cart[2]);
console.log(cart[3]);
cart[1] = "folder";
console.log(cart);
console.log(cart[cart.length - 1]);
```

The output is `pen`, `stapler`, `undefined`, `[ 'pen', 'folder', 'stapler' ]` and `stapler`. Reading an index that does not exist gives `undefined`, not an error. The last element is always at `array.length-1`.

The `length` property is the number of elements, and it is always one more than the highest index. It updates by itself when elements are added.

### Adding and removing at the end

Two methods work on the end of the array.

- `push(value)` adds one or more elements at the end and returns the **new length**.
- `pop()` removes the last element and returns it.

```js
const cart = ["pen"];
const newLength = cart.push("book");
console.log(newLength);
console.log(cart);
const removed = cart.pop();
console.log(removed);
console.log(cart);
```

The output is `2`, `[ 'pen', 'book' ]`, `book` and `[ 'pen' ]`. Both methods change the array itself. Two more methods work on the start: `shift()` removes the first element and `unshift(value)` adds one at the start.

### Searching

`includes(value)` returns `true` if the array contains the value, and `false` if not. The method `indexOf(value)` returns the index of the first match, or `-1` if there is none.

```js
const cart = ["pen", "voucher", "book"];
console.log(cart.includes("voucher"));
console.log(cart.includes("lamp"));
console.log(cart.indexOf("book"));
console.log(cart.indexOf("lamp"));
```

The output is `true`, `false`, `2` and `-1`. These checks compare with strict equality, so `"1"` and `1` are different.

### Copying part of an array

`slice(start, end)` returns a **new** array with a shallow copy of the elements from `start` up to, but not including, `end`. The original array is not changed. With no arguments, it copies the whole array.

```js
const items = ["a", "b", "c", "d"];
console.log(items.slice(1, 3));
console.log(items.slice(2));
console.log(items);
```

The output is `[ 'b', 'c' ]`, `[ 'c', 'd' ]` and `[ 'a', 'b', 'c', 'd' ]`.

### Arrays are objects

The `typeof` of an array is `"object"`. Arrays are stored by reference. If you assign an array to a second variable, both names point to the **same** list, and a change through one name shows through the other.

```js
const a = [1, 2];
const b = a;
b.push(3);
console.log(a);
console.log(a === [1, 2, 3]);
console.log(Array.isArray(a));
```

The output is `[ 1, 2, 3 ]`, `false` and `true`. Two separate arrays with the same content are never equal with `===`, because the comparison looks at identity, not at content. To check whether a value is an array, use `Array.isArray()`.

| Method | Changes the array? | Returns |
|---|---|---|
| `push(x)` | Yes | New length |
| `pop()` | Yes | The removed last element |
| `shift()` | Yes | The removed first element |
| `unshift(x)` | Yes | New length |
| `includes(x)` | No | `true` or `false` |
| `indexOf(x)` | No | Index or `-1` |
| `slice(a, b)` | No | A new array |

### Nested arrays

An element can itself be an array. A table of rows and columns is an array of arrays. Read it with two indexes: `grid[1][0]` is the first element of the second row.

## How it works in practice

Tomas builds the cart for the booking site and puts the four requests of the ticket in order.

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

The output is `Items in cart: 3`, `Voucher already added`, `Removed: voucher` and `[ 'ticket-adult', 'ticket-child' ]`. Each requested feature is one line of code.

He then adds a "first two items" preview, and tests that it does not alter the cart.

```js
const cart = ["ticket-adult", "ticket-child", "voucher"];
const preview = cart.slice(0, 2);
preview.push("extra");
console.log(preview);
console.log(cart);
console.log(cart[10]);
```

The output is `[ 'ticket-adult', 'ticket-child', 'extra' ]`, then the cart with its three items, and `undefined`. The preview is a separate array, so adding to it left the cart alone. The last line shows that reading a position past the end gives `undefined`.

Finally he warns his teammate about the reference rule. In an earlier branch, a function received the cart and called `push` on it, and the caller's list grew without anyone noticing. Passing `cart.slice()` makes a copy when the function should not change the original. The ticket is closed.

## Common pitfalls

- **Counting from 1.** The first element is index 0. `cart[1]` is the second element.
- **Using `array.length` as the last index.** The last index is `length-1`. `cart[cart.length]` is `undefined`.
- **Assuming `slice` changes the array.** It returns a copy. The original stays the same.
- **Comparing arrays with `===`.** Two arrays with the same content are different objects. Compare element by element.
- **Thinking `const` makes an array fixed.** `const` blocks reassigning the name, but `push` and `pop` still work.
- **Copying with `=`.** `const b = a` creates a second name for the same array. Use `slice()` to copy.

## Exam focus

- Create arrays, read and write elements by index, and predict `undefined` for a missing index.
- Know which methods change the array and what they return.
- Use `length` correctly, including the last-element idiom.
- Explain why `typeof []` is `"object"` and how to test for an array.
- Predict the effect of assigning an array to a second variable.

## Summary

- An array is an ordered list written with square brackets and indexed from 0.
- `length` is the number of elements. The last element is at `length-1`.
- `push` and `pop` change the end of the array and `push` returns the new length.
- `includes` and `indexOf` search without changing the array. `slice` returns a copy of part of it.
- Arrays are objects and are shared by reference, so assigning one does not copy it.
- Two arrays with the same content are not strictly equal.
