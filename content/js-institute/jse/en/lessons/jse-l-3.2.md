---
id: jse-l-3.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.2]
lang: en
title: "User interaction with alert, confirm and prompt"
summary: "How the browser dialogs alert, confirm and prompt show messages and collect input, what each returns (undefined, a boolean, a string or null), and how to validate and convert the answer."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/alert
    title: "Window: alert() method (MDN)"
    checked: 2026-12-06
    expect: ["alert"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/confirm
    title: "Window: confirm() method (MDN)"
    checked: 2026-12-06
    expect: ["confirm"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/prompt
    title: "Window: prompt() method (MDN)"
    checked: 2026-12-06
    expect: ["prompt", "null"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Staff Cancellation Tool Crashes on Cancel
An internal browser tool asks staff for a customer name, confirms cancellation, and shows a completion notice using built-in browser dialogs (`alert`, `confirm`, and `prompt`). Whenever a staff member clicks Cancel on the name prompt, the script crashes with `TypeError: Cannot read properties of null`. When they type a seat count, adding `1` concatenates `"11"` instead of `2`. Knowing the exact return types of all three browser dialogs solves both bugs.
:::

## Browser-only, modal, blocking dialogs

`alert`, `confirm`, and `prompt` are methods on the browser's `window` object. They do **not** exist in Node.js: calling any of them server-side throws a `ReferenceError`.

All three dialogs are **modal** and **blocking**. JavaScript pauses execution on the call line until the user dismisses the dialog, and page interaction freezes while the dialog stays open. Production customer-facing pages avoid them in favor of HTML forms and custom UI dialogs, yet you must know their exact behavior and return values for JSE-40-01.

| Dialog | Buttons | Return value | Purpose |
|---|---|---|---|
| `alert(message)` | OK | `undefined` | Display a notice |
| `confirm(message)` | OK, Cancel | `true` or `false` | Ask a yes/no confirmation |
| `prompt(message, defaultValue)` | OK, Cancel, input box | `string` or `null` | Collect text input |

## `alert(message)`: notice with no return value

`alert()` shows a message and an OK button, returning `undefined`. Non-string arguments are coerced to strings before display (`alert(42)` displays `"42"`):

```js
alert("Booking saved");
const result = alert("Booking saved");
console.log(result);
```

After closing both dialogs, the console prints `undefined`.

## `confirm(message)`: boolean choice

`confirm()` presents OK and Cancel buttons. Clicking OK returns `true`; clicking Cancel or closing the dialog returns `false`:

```js
const sure = confirm("Cancel this booking?");
if (sure) {
  console.log("Cancelled");
} else {
  console.log("Kept");
}
```

Because `confirm()` returns a genuine boolean, pass its result directly to an `if` condition.

## `prompt(message, defaultValue)`: string or `null`

`prompt()` displays a text input alongside OK and Cancel buttons. An optional second argument pre-fills the input box. Its return value follows three strict cases:

| User action | Return value |
|---|---|
| Enters text and clicks OK | That text as a **`string`** |
| Leaves field empty and clicks OK | Empty string **`""`** |
| Clicks Cancel or dismisses dialog | **`null`** |

Two critical rules follow: first, `prompt()` **always** returns a string on OK (even if the user types digits), so convert numbers with `Number()`. Second, check `answer === null` **before** calling `.trim()` or reading `.length`, because calling a method on `null` throws a `TypeError`.

```js
const answer = prompt("How many seats?", "1");
console.log(typeof answer);
const seats = Number(answer);
console.log(seats + 1);
```

If the user accepts the default `"1"`, output is `string` and `2`. Without `Number()`, `"1" + 1` would evaluate to `"11"`.

:::predict Predict the outcome: a user leaves `prompt("Enter code")` completely empty and clicks OK. Is the returned value `null`, `undefined`, or `""`?
It is `""` (an empty string). `prompt()` returns `null` only when the user clicks Cancel or closes the dialog without confirming.
:::

## Validating `prompt()` input cleanly

A defensive input helper checks all four possible outcomes in order: Cancel (`null`), blank text (`""`), non-numeric text (`NaN`), and valid number:

```js
function askSeats() {
  const answer = prompt("How many seats?");
  if (answer === null) {
    return "cancelled";
  }
  const text = answer.trim();
  if (text === "") {
    return "empty";
  }
  const seats = Number(text);
  if (Number.isNaN(seats)) {
    return "not a number";
  }
  return seats;
}
```

Every branch handles a distinct user action cleanly without throwing a `TypeError` or passing `NaN` downstream.

## Walkthrough: Fixed staff cancellation tool

Tomas fixes the crash by checking `name === null` on the left side of `||` so short-circuit evaluation skips `name.trim()` when Cancel is clicked:

```js
const name = prompt("Customer name?");
if (name === null || name.trim() === "") {
  alert("No name given. Nothing was changed.");
} else {
  const cancel = confirm("Cancel the booking for " + name.trim() + "?");
  if (cancel) {
    alert("Booking cancelled for " + name.trim());
  } else {
    alert("Booking kept for " + name.trim());
  }
}
```

For seat pricing, he checks `typeof seats === "number"` before multiplying:

```js
const seats = askSeats();
if (typeof seats === "number") {
  const total = seats * 12.5;
  alert("Total: " + total + " EUR");
} else {
  alert("Please try again: " + seats);
}
```

If a staff member enters `4`, the dialog displays `Total: 50 EUR`. If they enter `"four"`, `askSeats()` returns `"not a number"` and the user sees `Please try again: not a number`.

### Practical design note: when to avoid built-in dialogs

Because `alert`, `confirm`, and `prompt` freeze the browser tab and cannot be styled or tested reliably in automated scripts, modern teams restrict them to quick prototypes or tiny internal utilities. Notice that even inside `if (name === null || name.trim() === "")`, the order of checks matters: reversing it to `name.trim() === "" || name === null` would crash immediately when the user clicks Cancel. Keeping the `null` guard first makes the validation safe across every user action.

### Step-by-step trace for every `prompt()` user action

When answering exam questions about browser dialogs, trace each possible button click separately:

- **User types `"42"` and clicks OK:** `prompt()` returns the string `"42"`, **not** the number `42`. `typeof answer` is `"string"`. Adding `1` without `Number()` produces `"421"`.
- **User types `"   "` (spaces only) and clicks OK:** `prompt()` returns `"   "`. Calling `answer.trim()` produces `""`, which your empty-input check should catch before calling `Number()` (since `Number("   ")` silently becomes `0`).
- **User clears the box and clicks OK:** `prompt()` returns `""` (empty string). It is falsy, yet it is **not** `null` or `undefined`.
- **User clicks Cancel or presses Escape:** `prompt()` returns `null`. Any method call such as `answer.trim()` or property read like `answer.length` throws a `TypeError`.

Also verify the return value of the other two dialogs carefully: `alert("Done")` displays `"Done"` and always evaluates to `undefined`, even if passed a number or object. `confirm("Proceed?")` always evaluates to a primitive boolean (`true` for OK, `false` for Cancel), so you never need to convert it with `Boolean()`.

### Testing browser-dialog logic in Node.js

Because `window.alert`, `window.confirm`, and `window.prompt` do not exist in Node.js, separating validation logic into a pure helper function (like validating a raw string argument rather than calling `prompt()` inside the math function) makes the logic easy to test in both environments without mocking browser globals. For example, a unit test suite in Node.js can feed `null`, `""`, `"   "`, `"abc"`, and `"4"` directly into the validator function and verify every return path in milliseconds.


### Test the decision logic in Node without pretending dialogs exist

The browser provides `prompt()`, but Node does not. Keep the environment-specific call small and pass its result to a pure function that can be tested on a server or in a unit test. The function below deliberately separates cancellation, blank text, invalid numbers, and valid positive seat counts.

```js
function parseSeats(answer) {
  if (answer === null) return { status: "cancelled" };
  const text = answer.trim();
  if (text === "") return { status: "empty" };
  const seats = Number(text);
  if (!Number.isInteger(seats) || seats <= 0) return { status: "invalid" };
  return { status: "ok", seats };
}
for (const answer of [null, "", "   ", "abc", "4", "0"]) {
  console.log(answer, parseSeats(answer));
}
```

Expected results are `cancelled` for Cancel, `empty` for both empty and whitespace-only input, `invalid` for `"abc"` and `"0"`, and `{ status: "ok", seats: 4 }` for `"4"`. A prompt that is accepted with an empty field returns `""`, not `null`; Cancel returns `null`. The order matters: calling `.trim()` before the null check throws a `TypeError`. Restricting the accepted value to a positive integer is a product rule for this seat-count example, not a special behavior of `prompt()`. If zero seats has a valid meaning in another feature, the validation condition must reflect that policy.

A small browser adapter can now call the dialog and hand off the returned value: `const result = parseSeats(prompt("How many seats?"));`. In a real page, prefer a form so users can correct input without repeatedly dismissing a blocking modal. For a compatibility ticket, however, trace the three distinct APIs: `alert()` returns `undefined`, `confirm()` returns a boolean, and `prompt()` returns a string or `null`. Do not test these browser methods in Node; test the pure parsing decision there, and manually verify the adapter in a browser. This separation produces useful rejection cases without inventing a fake `window` global.

:::warning Browser dialog pitfalls
- **Assuming `prompt()` returns a number when digits are entered.** It always returns a string (or `null` on Cancel).
- **Calling `answer.trim()` before checking `answer === null`.** Clicking Cancel throws `TypeError`.
- **Confusing `""` with `null`.** Empty OK returns `""`; Cancel returns `null`.
- **Calling dialogs in Node.js.** Raises `ReferenceError` because `window` does not exist outside browsers.
- **Saving the return value of `alert()`.** It is always `undefined`.
:::

:::exam-lens What JSE-3.2 tests
Expect questions on the exact return value of `alert()` (`undefined`), `confirm()` (`true`/`false`), and `prompt()` (`string`, `""`, or `null`), why `prompt()` numeric inputs need `Number()`, how short-circuit `null` checks prevent `TypeError`, and the fact that dialogs are browser-only and blocking.
:::

## Quick recap

- `alert`, `confirm`, and `prompt` belong to the browser `window` object and block script execution until closed.
- `alert()` returns `undefined`; `confirm()` returns a boolean; `prompt()` returns a string (including `""`) or `null` on Cancel.
- Always check `=== null` before calling string methods on a `prompt()` result.
- Convert numeric `prompt()` answers explicitly with `Number()` and validate with `Number.isNaN()`.
