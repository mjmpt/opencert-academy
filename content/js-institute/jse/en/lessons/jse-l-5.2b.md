---
id: jse-l-5.2b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: en
title: "Callbacks"
summary: "How a function can be passed to another function, the difference between fn and fn(), what forEach, map, filter and sort do with a callback, and how setTimeout runs a callback later."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Callback_function
    title: "Callback function (MDN glossary)"
    checked: 2026-12-06
    expect: ["callback function"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/forEach
    title: "Array.prototype.forEach() (MDN)"
    checked: 2026-12-06
    expect: ["forEach", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/map
    title: "Array.prototype.map() (MDN)"
    checked: 2026-12-06
    expect: ["map", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/filter
    title: "Array.prototype.filter() (MDN)"
    checked: 2026-12-06
    expect: ["filter", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
    title: "Array.prototype.sort() (MDN)"
    checked: 2026-12-06
    expect: ["compareFn", "sort"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/setTimeout
    title: "Window.setTimeout() (MDN)"
    checked: 2026-12-06
    expect: ["setTimeout", "delay"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: `tickets.forEach(printTicket())` Throws TypeError
The booking site keeps a list of tickets and has four jobs to do with it: print each ticket, get the list of prices, keep only the cheap tickets, and order the shows by price. Tomas writes four `for` loops, and the reviewer asks him to pass a function to each job instead. Tomas converts one line and the page breaks: he wrote `tickets.forEach(printTicket())` with parentheses, so the function ran at once and `forEach` received its result. The reviewer points at the line and says: "A **callback** is a function you hand to another function, so that function decides when to run it." This lesson is about that idea, and about the array methods that are built on it.
:::

## Passing functions as callbacks

### A function is a value, so pass it instead of calling it

Lesson 5.2 showed that a function can be stored in a variable. The same fact gives you a **callback function**: a function you pass as an argument to another function. The receiving function calls it when it is ready.

```js
function greet(name) {
  return "Hello, " + name;
}
const shout = greet;
console.log(shout("Ada"));
```

The output is `Hello, Ada`. The name `shout` and the name `greet` now refer to the same function object. Nothing ran until the call. A callback is used in the same way: the function you pass is not called by you, it is called by the code that receives it.

This is the mistake in the ticket. Write the name alone to pass the function, and write parentheses to call it.

```js
function printTicket(ticket) {
  console.log(ticket.show + " has " + ticket.seats + " seats");
}
const tickets = [{ show: "Hamlet", seats: 2 }];
tickets.forEach(printTicket);
```

The output is `Hamlet has 2 seats`. Here is the broken version.

```js
function report(name) {
  console.log("report for " + name);
}
const names = ["Ada", "Grace"];
names.forEach(report());
```

This block prints `report for undefined` and then throws `TypeError: undefined is not a function`. The parentheses called `report` immediately, with no argument, and `forEach` received the result of that call, which is `undefined`. The rule: **pass `printTicket`, do not pass `printTicket()`**.

### forEach

`forEach` runs a callback once for each element of the array, in order. The callback receives the element, its index and the array itself, and most of the time you use only the first one. `forEach` returns `undefined`; its job is the side effect, such as printing. A `return` inside the callback acts like `continue`, because it ends only that pass. There is no `break`, so use a plain `for` loop when you must stop early.

```js
const prices = [20, 8, 15];
prices.forEach(function (price, index) {
  console.log(index + ": " + price);
});
```

The output is `0: 20`, `1: 8` and `2: 15`. The callback here is a function expression written right in the call. Lesson 5.2 showed the arrow form, which is shorter for the same job: `prices.forEach((price) => console.log(price))`.

### map and filter

`map` builds a **new** array from the values your callback returns. `filter` builds a **new** array from the elements whose callback result is truthy. Neither touches the original array.

```js
const prices = [20, 8, 15];
const withFee = prices.map((p) => p * 1.05);
const cheap = prices.filter((p) => p < 15);
console.log(withFee);
console.log(cheap);
```

The output is `[ 21, 8.4, 15.75 ]` and `[ 8 ]`. `map` returned one value per element, and `filter` kept only the element that passed the test. Both left `prices` unchanged, which you can check by printing it.

### sort and the compare function

`sort` orders the elements of the array. By default it converts the elements to text and compares them, which surprises everyone once: `[10, 9, 2].sort()` gives `[ 10, 2, 9 ]`, because `"10"` comes before `"2"` as text. To compare numbers, pass a **compare function** that returns a negative number when the first item comes first, zero when they are equal, and a positive number when the second item comes first.

```js
const numbers = [10, 9, 2];
console.log(numbers.sort());
console.log([10, 9, 2].sort((a, b) => a-b));
```

The output is `[ 10, 2, 9 ]` and `[ 2, 9, 10 ]`. Note that `sort` changes the array it is called on and returns that same array. The first line therefore reordered `numbers` as well. Copy with `slice()` first when you must keep the original order.

### setTimeout and later callbacks

So far the callback runs while your code is still running. `setTimeout` is different: it schedules the callback to run **later**, after the current code has finished, and after at least the given delay. The delay is a number of **milliseconds**.

```js
console.log("start");
setTimeout(() => console.log("later"), 0);
console.log("end");
```

The console shows `start`, then `end`, and `later` last, even though it is written in the middle. The delay `0` does not mean "now"; it means "as soon as the current code is done". A delay of `200` waits about a fifth of a second. This is how a page keeps working while it waits for something else.

### Which method does what

| Method | What it does with the callback | Returns | Changes the original array |
|---|---|---|---|
| `forEach` | runs it once per element | `undefined` | no |
| `map` | runs it once per element and collects the results | a new array | no |
| `filter` | runs it once per element and keeps the truthy ones | a new array | no |
| `sort` | compares pairs of elements | the same array, ordered | yes |
| `setTimeout` | runs it once, later | a timer id | no |

:::predict Predict the output order: `console.log("A"); setTimeout(() => console.log("B"), 0); console.log("C");`
It prints `A`, `C`, then `B`. Even with a delay of `0`, `setTimeout` queues the callback to execute after the current synchronous code finishes.
:::

## Walkthrough: Replacing loops with `forEach`, `map`, `filter`, and `sort`

Tomas replaces the four loops with callbacks, and the code gets shorter and easier to read.

```js
const tickets = [
  { show: "Hamlet", seats: 2, price: 20 },
  { show: "Cats", seats: 4, price: 15 },
  { show: "Chess", seats: 1, price: 8 }
];

function printTicket(ticket) {
  console.log(ticket.show + ": " + ticket.seats + " seats");
}

tickets.forEach(printTicket);

const prices = tickets.map((t) => t.price);
const cheap = tickets.filter((t) => t.price < 15);
tickets.sort((a, b) => a.price-b.price);

console.log(prices);
console.log(cheap.map((t) => t.show));
console.log(tickets.map((t) => t.show));
```

The output is `Hamlet: 2 seats`, `Cats: 4 seats`, `Chess: 1 seats`, `[ 20, 15, 8 ]`, `[ 'Chess' ]` and `[ 'Chess', 'Cats', 'Hamlet' ]`. The last line shows that `sort` changed `tickets` itself: the shows are now in price order. Tomas adds `const ordered = tickets.slice().sort(...)` wherever the original order must survive.

The callback in `forEach` is a named function, because the same function is also used elsewhere. The callbacks in `map`, `filter` and `sort` are arrows written at the point of use, because they are one line and belong to that call only.

The last job is the reminder that goes out after the booking is saved.

```js
console.log("booking saved");
setTimeout(function () {
  console.log("reminder sent");
}, 0);
console.log("done with the booking");
```

The console shows `booking saved`, then `done with the booking`, and `reminder sent` last. The reminder is a callback that runs after the current code, which is exactly what the ticket asked for: the page must not wait for the mail system.

:::warning Callback pitfalls
- **Calling the callback instead of passing it.** `forEach(print())` runs the function at once and passes its result, which is usually `undefined`, and then throws a `TypeError`.
- **Expecting `return` inside `forEach` to stop the loop.** It only ends that one call of the callback. Use a `for...of` loop with `break` when you need to stop early.
- **Using a plain function as a callback and expecting `this` to be your object.** Inside a plain callback `this` is not the object. An arrow function takes `this` from the scope around it, as lesson 5.2 explains.
- **Changing the array while `forEach` runs it.** Adding or removing items during the loop gives unpredictable results. Build a new array with `map` or `filter` instead.
- **Forgetting that `sort` changes the original array.** Copy with `slice()` first when the old order matters.
- **Expecting the default sort to compare numbers.** Without a compare function the elements are compared as text, so `10` comes before `2`.
- **Trusting the exact time of `setTimeout`.** The callback runs after at least the delay, and the browser may run it later still.
:::

:::exam-lens What JSE-5.2 (callbacks) tests
- Tell a callback from a call, and write `forEach(fn)` rather than `forEach(fn())`.
- Predict the output of `forEach`, `map` and `filter` on a small array.
- Write a compare function that sorts numbers, and say what a negative, zero and positive result mean.
- Know that `sort` changes the array and that the default sort compares text.
- Explain that `setTimeout` runs its callback later, after the current code, and that the delay is in milliseconds.
:::

## Quick recap

- A callback is a function passed to another function, which decides when to run it.
- Pass the name `fn`; writing `fn()` calls it at once and passes the result.
- `forEach` runs the callback per element and returns `undefined`; `map` and `filter` return new arrays.
- `sort` takes a compare function and changes the array in place; without one it compares text.
- `setTimeout` runs a callback later, after the current code, with a delay in milliseconds.
- Callbacks are the base of both the array methods and the timed code you meet next.
