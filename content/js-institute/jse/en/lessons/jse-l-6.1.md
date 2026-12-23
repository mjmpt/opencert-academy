---
id: jse-l-6.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-6.1]
lang: en
title: "Error types and exceptions"
summary: "How to tell a SyntaxError, a ReferenceError, a TypeError and a RangeError apart, how try, catch and finally work, what the error object holds, and how to throw and rethrow an error."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/try...catch
    title: "try...catch (MDN)"
    checked: 2026-12-06
    expect: ["try", "catch", "finally"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error
    title: "Error (MDN)"
    checked: 2026-12-06
    expect: ["Error", "message", "name"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/SyntaxError
    title: "SyntaxError (MDN)"
    checked: 2026-12-06
    expect: ["SyntaxError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/ReferenceError
    title: "ReferenceError (MDN)"
    checked: 2026-12-06
    expect: ["ReferenceError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/TypeError
    title: "TypeError (MDN)"
    checked: 2026-12-06
    expect: ["TypeError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RangeError
    title: "RangeError (MDN)"
    checked: 2026-12-06
    expect: ["RangeError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/throw
    title: "throw (MDN)"
    checked: 2026-12-06
    expect: ["throw", "exception"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Blank Page From Uncaught `TypeError` and `SyntaxError`
A bug ticket arrives for the booking site: "the page is blank and the console shows a TypeError". Tomas opens the file and finds `const seat = null;` followed by `seat.id`. The seat was never loaded, so the property read fails and the whole script stops. His first idea is to wrap the file in `try...catch`, but he has also typed a missing parenthesis somewhere else, and the page stays blank even with the `try` in place. Two different problems are mixed in one ticket: an error the engine raises while the code runs, and an error the engine finds before any code runs. This lesson separates them and shows how to handle the first one.
:::

## Error types, `try...catch...finally`, and `throw`

### Syntax errors stop the whole script

A **syntax error** means the code does not follow the rules of the language. The engine reads the whole script first, and if it finds a mistake it reports a `SyntaxError` and **nothing runs**, not even the lines before the mistake.

```js
function total(a, b) {
  return a + b;
console.log(total(2, 3));
```

This block throws a `SyntaxError`, because the closing brace of the function is missing. No output appears. A syntax error is found before the code runs, so no `try...catch` can catch it. The fix is to read the message and the line number the console gives, and to correct the code.

### The three runtime errors

A **ReferenceError** means a name does not exist, or exists but cannot be used yet.

```js
console.log(missingName);
```

This throws `ReferenceError: missingName is not defined`. The second case is the **temporal dead zone** of lesson 5.2: a `let` or `const` name is not usable before its line.

```js
console.log(greeting);
let greeting = "hello";
```

This throws `ReferenceError: Cannot access 'greeting' before initialization`. Both errors have the same name, so read the message to tell them apart.

A **TypeError** means the value is of the wrong type for what the code asks of it. Three common causes:

```js
const seat = null;
console.log(seat.id);
```

This throws `TypeError: Cannot read properties of null (reading 'id')`. Reading a property of `null` or `undefined` is the most frequent TypeError on a page.

```js
const fn = 42;
fn();
```

This throws `TypeError: fn is not a function`, because a number cannot be called. The same happens when a callback was called instead of passed, as lesson 5.2b showed.

```js
const limit = 5;
limit = 10;
```

This throws `TypeError: Assignment to constant variable.`, because a `const` name cannot be given a new value.

A **RangeError** means a value is outside the range the operation allows.

```js
const list = new Array(-1);
```

This throws `RangeError: Invalid array length`, because a length cannot be negative.

```js
const n = 2;
console.log(n.toFixed(101));
```

This throws `RangeError: toFixed() digits argument must be between 0 and 100`, because the method accepts at most 100 digits.

### try, catch and finally

A **try...catch** statement runs the code of the `try` block. If that code throws, the engine jumps to the `catch` block with the error. If nothing is thrown, the `catch` block is skipped. The optional `finally` block runs in both cases, and also when the `try` block returns. `Error` is the base constructor, so `TypeError`, `ReferenceError` and `RangeError` all arrive in the same `catch` block, and you tell them apart with `err.name`.

```js
function readCount(text) {
  try {
    const n = Number(text);
    if (Number.isNaN(n)) {
      throw new Error("not a number: " + text);
    }
    return n;
  } catch (err) {
    console.log("caught " + err.name + ": " + err.message);
    return 0;
  } finally {
    console.log("cleanup ran");
  }
}
console.log(readCount("abc"));
console.log(readCount("12"));
```

The output is `caught Error: not a number: abc`, `cleanup ran`, `0`, `cleanup ran` and `12`. The `finally` block ran after the failed call and after the good one, even though the `try` block returned in both cases. Note that the value printed by the caller comes after the lines inside the function, because the function returns only when the `finally` block is done. Use `finally` for the work that must happen always, such as closing a connection.

### The error object

The value the engine gives to `catch` is an **error object**. Its `name` says the type and its `message` describes the problem.

```js
const fn = 42;
try {
  fn();
} catch (err) {
  console.log(err.name);
  console.log(err.message);
}
```

The output is `TypeError` and `fn is not a function`. The error object also has a `stack` property, which holds the list of calls that led to the error; lesson 6.1b uses it when you debug. Test the `name` when you must react differently to different errors. Do not test the `message`, because its exact wording differs between engines and between versions.

### throw, rethrow and the optional catch binding

The `throw` statement raises an error yourself. By convention you throw a new `Error`, so that the object carries a name, a message and a stack trace.

```js
function loadSeat(id) {
  try {
    if (id === "") {
      throw new Error("empty seat id");
    }
    return id;
  } catch (err) {
    console.log("logged: " + err.message);
    throw err;
  }
}
try {
  loadSeat("");
} catch (err) {
  console.log("outer got: " + err.name);
}
```

The output is `logged: empty seat id` and `outer got: Error`. The function logged the problem and then **rethrew** it, so the caller could still handle it. Rethrow when you cannot deal with the error yourself: log what you know, then `throw err`. Do not throw a plain string, because a string has no `name` and no stack trace.

The parameter of `catch` is optional. When you do not need the error object, write `catch` with no parentheses.

```js
try {
  null.id;
} catch {
  console.log("caught with no binding");
}
```

The output is `caught with no binding`.

### The four types at a glance

| Error | When it happens | Example |
|---|---|---|
| `SyntaxError` | the code does not parse, so nothing runs | a missing `)` or `}` |
| `ReferenceError` | a name does not exist or is used before its line | `console.log(missing)` |
| `TypeError` | a value is not of the expected type | `null.id`, calling a number, assigning to a `const` |
| `RangeError` | a value is outside the allowed range | `new Array(-1)`, `toFixed(101)` |

```oca-walkthrough
{
  "id": "jse-l-6-1-try-catch-flow",
  "mode": "flow",
  "platform": "ECMAScript Exception Handling",
  "title": "Control flow through try, catch, and finally",
  "caption": "How runtime errors jump from try to catch while finally executes unconditionally before returning to the caller.",
  "trademark": "Illustrative control-flow diagram. JavaScript is a registered trademark of Oracle Corporation. ECMAScript is a standard of Ecma International.",
  "nodes": [
    { "id": "try", "role": "Protected Block", "label": "try { ... }" },
    { "id": "catch", "role": "Handler", "label": "catch (err) { ... }" },
    { "id": "finally", "role": "Cleanup", "label": "finally { ... }" },
    { "id": "after", "role": "Caller", "label": "Return / Continue" }
  ],
  "edges": [
    { "from": "try", "to": "catch", "label": "on throw" },
    { "from": "try", "to": "finally", "label": "no error" },
    { "from": "catch", "to": "finally", "label": "after handle" },
    { "from": "finally", "to": "after", "label": "exit" }
  ],
  "steps": [
    {
      "label": "1. Runtime error thrown inside try",
      "note": "Normal execution inside try stops immediately. Note that SyntaxError happens during parsing, so try...catch cannot catch it.",
      "activeNodes": ["try", "catch"],
      "activeEdge": "try->catch",
      "states": { "catch": "receives err object" },
      "badge": "Check err.name rather than err.message"
    },
    {
      "label": "2. finally runs whether try succeeded or threw",
      "note": "Even if try or catch executes a return statement or rethrows err, finally runs first for cleanup or logging.",
      "activeNodes": ["catch", "finally"],
      "activeEdge": "catch->finally",
      "states": { "finally": "always executes" },
      "badge": "Ideal for releasing resources"
    },
    {
      "label": "3. Control returns or rethrows to caller",
      "note": "If catch handled the error, execution continues normally. If catch rethrew err, propagation resumes upward after finally finishes.",
      "activeNodes": ["finally", "after"],
      "activeEdge": "finally->after",
      "states": { "after": "resumed" },
      "badge": "finally does not suppress rethrown errors"
    }
  ]
}
```

:::predict Predict the output order: a `try` block runs `return 1;`, and its `finally` block runs `console.log("clean");`. Does `"clean"` print before the caller receives `1`?
Yes. The `finally` block executes unconditionally before the function actually hands `1` back to its caller.
:::

## Walkthrough: Classifying errors and guarding seat-map reads

Tomas fixes the ticket in two steps. First he finds the type of each failure, because the type tells him where to look.

```js
function show(label, action) {
  try {
    action();
  } catch (err) {
    console.log(label + ": " + err.name);
  }
}
show("seat", () => null.id);
show("callback", () => {
  const fn = 42;
  fn();
});
show("length", () => new Array(-1));
show("digits", () => (2).toFixed(101));
```

The output is `seat: TypeError`, `callback: TypeError`, `length: RangeError` and `digits: RangeError`. The helper runs each action and prints only the type, which is enough to sort the failures into groups.

Then he wraps the part of the code that reads the seat map, so that one bad show does not stop the whole page.

```js
function seatCount(map) {
  try {
    if (map === null) {
      throw new Error("seat map is null");
    }
    return map.rows.length;
  } catch (err) {
    console.log("seatCount failed: " + err.message);
    return 0;
  } finally {
    console.log("seatCount done");
  }
}
console.log(seatCount(null));
console.log(seatCount({ rows: [1, 2, 3] }));
```

The output is `seatCount failed: seat map is null`, `seatCount done`, `0`, `seatCount done` and `3`. The page now shows `0` for a broken show instead of stopping. The `finally` block is there for the log line that must appear for every call. Tomas keeps the rule from the review: catch what you can handle, log it, and rethrow what you cannot.

:::warning Exception handling pitfalls
- **Trying to catch a syntax error.** A syntax error is found before the code runs, so no `catch` block sees it. Fix the code.
- **Catching and doing nothing.** An empty `catch` hides the bug and the page shows a wrong value. Log the error or rethrow it.
- **Throwing a string.** `throw "bad"` has no `name` and no stack trace. Throw `new Error("bad")`.
- **Testing the message instead of the name.** Messages change between engines and versions. Test `err.name`.
- **Expecting `finally` to cancel the error.** `finally` runs, but a rethrown error keeps going to the caller.
- **Wrapping every line in `try`.** It hides mistakes and slows the code down. Wrap the part that can really fail.
:::

:::exam-lens What JSE-6.1 (errors and exceptions) tests
- Name the four error types and give an example of each.
- Say that a `SyntaxError` stops the whole script before it runs.
- Write `try...catch...finally` and predict the order of the output.
- Read `err.name` and `err.message` from the caught error.
- Throw an `Error` yourself and rethrow one you cannot handle.
- Use the optional catch binding when the error object is not needed.
:::

## Quick recap

- A `SyntaxError` means the code does not parse, and nothing in the script runs.
- A `ReferenceError` means a name is missing or is used before its `let` or `const` line.
- A `TypeError` means the value is of the wrong type: a property of `null`, a call on a number, an assignment to a `const`.
- A `RangeError` means the value is outside the allowed range, such as a negative array length.
- `try` runs the risky code, `catch` handles the error, and `finally` runs always.
- The error object has a `name` and a `message`; test the name, not the message.
- `throw new Error("...")` raises your own error, and rethrowing passes an error you cannot handle to the caller.
