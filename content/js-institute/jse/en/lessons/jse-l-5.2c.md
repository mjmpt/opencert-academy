---
id: jse-l-5.2c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: en
title: "Simple recursion"
summary: "What recursion is, how a base case and a recursive case work together, how factorial, a sum and a countdown are written with recursion, and what happens when the base case is missing."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Recursion
    title: "Recursion (MDN glossary)"
    checked: 2026-12-06
    expect: ["recursion", "base case"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/Too_much_recursion
    title: "Too much recursion (MDN)"
    checked: 2026-12-06
    expect: ["too much recursion", "InternalError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["recursion"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Seat Counter Crashes With Stack Overflow on Deep Data
The booking site stores the seats of a show as rows of rows: an array whose items are themselves arrays. The team must count every seat. Tomas writes a nested `for` loop, and it works while the data has two levels. Then an import arrives with three levels, and the code becomes three loops, then four. The reviewer suggests **recursion**: one function that calls itself, once per level, with the same code at every depth. Tomas tries it, forgets the part that stops the calls, and the page dies with a stack error. The ticket says: "the seat counter crashes on deep data". This lesson explains the two parts of a recursive function and what happens when the second part is missing.
:::

## Base case, recursive case, and the call stack

### A function that calls itself, with two parts

**Recursion** is a way of solving a problem by letting a function call itself on a smaller piece of the same problem. Each call handles one piece and leaves the rest to the next call. The pattern fits data that contains itself, such as rows of rows, a folder inside a folder, or a menu inside a menu. It also fits problems defined in terms of themselves, such as a factorial.

A recursive function is an ordinary function. It has parameters, a body and a `return`, exactly as lesson 5.1 described. The only new idea is the call inside its own body.

Every recursive function has two parts:

- The **base case** is the input where the answer is known at once. The function returns without calling itself.
- The **recursive case** does a little work on the input and then calls the function again on a smaller piece of it.

The base case must be tested first, because it is what ends the chain of calls. The recursive case must make the input smaller, or the calls never end.

### Factorial

The factorial of a number multiplies it by every number below it. By definition, `0!` and `1!` are `1`, and `n!` is `n` times `(n-1)!`. That definition is already recursive.

```js
function factorial(n) {
  if (n <= 1) {
    return 1;
  }
  return n * factorial(n-1);
}
console.log(factorial(5));
console.log(factorial(0));
```

The output is `120` and `1`. The base case is `n <= 1`, and the recursive case multiplies `n` by the factorial of `n-1`. Each call makes `n` smaller, so the base case is reached after five calls for `factorial(5)`.

### The sum of an array

The same shape works on a list. The sum of an array is the first item plus the sum of the rest, and the sum of an empty array is `0`.

```js
function sum(list) {
  if (list.length === 0) {
    return 0;
  }
  return list[0] + sum(list.slice(1));
}
console.log(sum([4, 8, 15, 2, 1]));
```

The output is `30`. The base case is the empty array, and the recursive case takes `list[0]` and calls itself with `list.slice(1)`, which is the array without its first item. Lesson 5.2b used `slice()` to copy an array; here it makes the input smaller by one.

### A countdown

A recursive function does not have to return a value. It can act at each step and stop at the base case.

```js
function countdown(n) {
  if (n <= 0) {
    console.log("launch");
    return;
  }
  console.log(n);
  countdown(n-1);
}
countdown(3);
```

The output is `3`, `2`, `1` and `launch`. The base case prints the last line and returns, so no further call is made. This is the same job a `while` loop does with a counter, as lesson 4.1c showed.

### The call stack and a missing base case

Every call puts a frame on the **call stack**, which holds the work of that call: its parameters, its local variables and where to come back to. A recursive call adds another frame on top. The frames are removed as the calls return, from the deepest one backwards.

```js
function trace(n) {
  console.log("enter " + n);
  if (n > 0) {
    trace(n-1);
  }
  console.log("leave " + n);
}
trace(2);
```

The output is `enter 2`, `enter 1`, `enter 0`, `leave 0`, `leave 1` and `leave 2`. The "enter" lines run on the way down and the "leave" lines on the way up. Each frame waits for the call inside it, which is why the stack grows with the depth of the recursion.

If the recursive case never reaches the base case, the frames pile up until the stack is full.

```js
function always(n) {
  return always(n-1);
}
always(5);
```

This block does not print anything. It throws `RangeError: Maximum call stack size exceeded`, which is the message of Chrome, Node and the other engines that use V8. Firefox reports the same problem as `InternalError` with the message "too much recursion". The exact number of calls that fit depends on the engine and on how much work each call does, so a recursion that is safe on one machine may be too deep on another. The fix is always the same: check that the input gets smaller and that the base case is reached.

### Recursion or a loop?

| Question | Recursion | Loop |
|---|---|---|
| Data that contains itself, such as rows of rows | a natural fit | needs one loop per level |
| Counting over a known range | works, but each step costs a stack frame | simpler and cheaper |
| Risk of a stack overflow | yes, when the base case is missing or the depth is large | no |
| Memory used per step | one stack frame per call | one set of variables |
| Readability for a simple job | lower, the reader follows the calls | higher |

```oca-walkthrough
{
  "id": "jse-l-5-2c-recursion-stack",
  "mode": "flow",
  "platform": "JavaScript Call Stack",
  "title": "How recursion pushes and unwinds stack frames",
  "caption": "Trace factorial(3) as each call pushes a frame, hits the base case, and unwinds return values back to the caller.",
  "trademark": "Illustrative call-stack diagram. JavaScript is a registered trademark of Oracle Corporation. ECMAScript is a standard of Ecma International.",
  "nodes": [
    { "id": "f3", "role": "Frame 1", "label": "factorial(3)" },
    { "id": "f2", "role": "Frame 2", "label": "factorial(2)" },
    { "id": "f1", "role": "Base Case", "label": "factorial(1) -> 1" },
    { "id": "ret", "role": "Result", "label": "Return 6" }
  ],
  "edges": [
    { "from": "f3", "to": "f2", "label": "3 * f(2)" },
    { "from": "f2", "to": "f1", "label": "2 * f(1)" },
    { "from": "f1", "to": "ret", "label": "unwind" }
  ],
  "steps": [
    {
      "label": "1. Push frames on the way down",
      "note": "factorial(3) waits for factorial(2), which waits for factorial(1). Each waiting call occupies its own stack frame.",
      "activeNodes": ["f3", "f2"],
      "activeEdge": "f3->f2",
      "states": { "f3": "waiting", "f2": "waiting" },
      "badge": "Without a base case, frames overflow the stack"
    },
    {
      "label": "2. Hit the base case at n <= 1",
      "note": "factorial(1) returns 1 immediately without making another recursive call, stopping stack growth.",
      "activeNodes": ["f1"],
      "activeEdge": "f2->f1",
      "states": { "f1": "returns 1" },
      "badge": "Always check the base case first"
    },
    {
      "label": "3. Unwind return values back to caller",
      "note": "factorial(2) computes 2 * 1 = 2, then factorial(3) computes 3 * 2 = 6. All frames are popped cleanly.",
      "activeNodes": ["f1", "ret"],
      "activeEdge": "f1->ret",
      "states": { "ret": "6" },
      "badge": "Last frame in, first frame out (LIFO)"
    }
  ]
}
```

:::predict Predict the output: `function up(n) { if (n === 0) return; up(n-1); console.log(n); } up(3);`
It prints `1`, `2`, `3`. Because `console.log(n)` sits *after* the recursive call, logging happens only as the call stack unwinds from the base case back upward.
:::

## Walkthrough: Recursive seat counter versus loop version

Tomas writes the seat counter for the booking site. The function takes the rows and returns the number of seats.

```js
function countTickets(rows) {
  if (rows.length === 0) {
    return 0;
  }
  return rows[0].length + countTickets(rows.slice(1));
}
console.log(countTickets([[3, 4], [2], [5, 5]]));
console.log(countTickets([]));
```

The output is `5` and `0`. The base case is the empty list of rows, and the recursive case adds the number of seats of the first row to the count of the rest. The data can be as deep as the import brings, and the code does not change.

He keeps the loop version next to it, because the reviewer asks him to show both.

```js
function countTicketsLoop(rows) {
  let total = 0;
  for (let i = 0; i < rows.length; i++) {
    total += rows[i].length;
  }
  return total;
}
console.log(countTicketsLoop([[3, 4], [2], [5, 5]]));
```

The output is `5`, the same result with one loop and no stack frames. The team agrees on a rule for the module: recursion for data that nests, such as a menu or a folder tree, and a loop for a flat list. Tomas also adds the empty case to his tests, because that is the base case, and a base case that is never tested is a base case that may be wrong.

The last use is the release check, which counts down the days left before a show opens.

```js
function daysLeft(days) {
  if (days <= 0) {
    console.log("the show is open");
    return;
  }
  console.log("days left: " + days);
  daysLeft(days-1);
}
daysLeft(2);
```

The output is `days left: 2`, `days left: 1` and `the show is open`. The function acts at each step and stops at the base case, like the countdown above.

:::warning Recursion pitfalls
- **Forgetting the base case.** The calls never end, the stack fills up and the engine throws a stack overflow error.
- **Not making the input smaller.** `factorial(n)` inside `factorial(n)` calls forever. Reduce the input on every call.
- **Testing the base case last.** Put the check at the top, so the function returns before it recurses.
- **Recursing on a huge or unbounded depth.** Each call costs a stack frame. Prefer a loop for long flat work.
- **Expecting the same message everywhere.** V8 engines say "Maximum call stack size exceeded" with a `RangeError`; Firefox says "too much recursion" with an `InternalError`.
- **Using recursion where a loop is clearer.** A flat list does not need it. Reach for recursion when the data nests.
:::

:::exam-lens What JSE-5.2 (recursion) tests
- Name the two parts of a recursive function and say which one ends the calls.
- Trace `factorial`, a sum or a countdown and predict the output.
- Explain that each call adds a frame to the call stack.
- Say what happens when the base case is missing, and name the error for the engine you use.
- Choose between recursion and a loop for a given job.
:::

## Quick recap

- Recursion is a function that calls itself on a smaller piece of the same problem.
- Every recursive function needs a base case, which returns without calling, and a recursive case, which makes the input smaller.
- Factorial, the sum of an array and a countdown all follow the same two part shape.
- Each call adds a frame to the call stack, and the frames come off as the calls return.
- Without a base case the stack overflows: a `RangeError` in V8 engines, an `InternalError` in Firefox.
- Use recursion for data that contains itself, and a loop for flat, long work.
