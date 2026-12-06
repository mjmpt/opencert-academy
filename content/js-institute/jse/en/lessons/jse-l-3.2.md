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

## Scenario

The booking site has a quick internal tool for staff: it asks for the name of a customer, asks whether to cancel a booking, and then shows a message that the action is done. The lead says: "Keep it simple. Use the built-in dialogs, no libraries." The three built-in browser dialogs are `alert`, `confirm` and `prompt`. Tomas uses them, and finds that cancelling a prompt makes the code crash, and that typing a number gives text. To handle input correctly, he needs to know exactly what each dialog returns.

## What you need to know

### Dialogs belong to the browser

`alert`, `confirm` and `prompt` are methods of the browser's `window` object, so they exist in a browser page and **not in Node.js**. Calling `alert("hi")` in Node.js raises a `ReferenceError`. Because `window` is the global object, you can write `alert()` or `window.alert()`.

All three dialogs are **modal** and **blocking**. The page cannot be used while a dialog is open, and the script stops at the call until the user closes it. This makes them easy to learn and poor for real products, which use forms on the page instead. For the exam, you must know how each one works.

### alert()

`alert(message)` shows a dialog with the message and an OK button. It returns `undefined`. It has nothing to return, because the user can only close it.

```js
alert("Booking saved");
const result = alert("Booking saved");
console.log(result);
```

The dialog shows the text `Booking saved`, and the last line prints `undefined`. A value that is not a string is converted to text first, so `alert(42)` shows `42`.

### confirm()

`confirm(message)` shows a dialog with the message and two buttons: OK and Cancel. It returns a **boolean**: `true` if the user pressed OK, and `false` for Cancel (or closing the dialog).

```js
const sure = confirm("Cancel this booking?");
if (sure) {
  console.log("Cancelled");
} else {
  console.log("Kept");
}
```

If the user presses OK, the output is `Cancelled`. If the user presses Cancel, it is `Kept`. Because the result is already a boolean, you can use it straight in an `if`.

### prompt()

`prompt(message, defaultValue)` shows a dialog with the message, a text field, and OK and Cancel buttons. The second argument is optional and fills the field in advance. The return value depends on what the user does.

| User action | Return value |
|---|---|
| Types text and presses OK | The text, as a **string** |
| Presses OK with an empty field | An empty string `""` |
| Presses Cancel or closes the dialog | `null` |

Two points follow from the table. First, the result of `prompt` is **always a string**, even if the user types digits, so use `Number()` to convert. Second, you must handle `null` before you call any string method, because `null.trim()` raises a `TypeError`.

```js
const answer = prompt("How many seats?", "1");
console.log(typeof answer);
const seats = Number(answer);
console.log(seats + 1);
```

If the user accepts the default `1`, the output is `string` and `2`. Without `Number()`, the sum would be the text `"11"`.

### Validating the answer

A complete input routine does four things: handle `null` (Cancel), trim the text, check for an empty string, and convert and test the number.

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

The function returns `"cancelled"`, `"empty"`, `"not a number"` or a number, so every user action is covered.

### Choosing the right dialog

| Dialog | Buttons | Returns | Use it to |
|---|---|---|---|
| `alert(msg)` | OK | `undefined` | Tell the user something |
| `confirm(msg)` | OK, Cancel | `true` or `false` | Ask a yes or no question |
| `prompt(msg, default)` | OK, Cancel, text field | string or `null` | Ask for a value |

## How it works in practice

Tomas builds the staff tool in three steps. In each step, the dialog result drives an `if`. The code below runs in a browser page.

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

Suppose the user types `Ada` and presses OK. The second dialog asks `Cancel the booking for Ada?`. If the user presses OK, the last dialog shows `Booking cancelled for Ada`. If the user presses Cancel at the first dialog, `name` is `null`, and the tool shows `No name given. Nothing was changed.`

The first version of the tool had a bug, which Tomas can now explain. It called `name.trim()` straight away. When the user cancelled, `name` was `null`, and the code raised `TypeError: Cannot read properties of null`. Checking `name === null` first, in a short-circuit condition, avoids the error, because `||` skips the right side if the left is true.

For the seat count, he reuses the validation function and then performs a calculation with the number.

```js
const seats = askSeats();
if (typeof seats === "number") {
  const total = seats * 12.5;
  alert("Total: " + total + " EUR");
} else {
  alert("Please try again: " + seats);
}
```

If the user types `4`, the dialog shows `Total: 50 EUR`. If the user types `four`, the function returns `"not a number"` and the dialog shows `Please try again: not a number`. The `typeof` check separates a real number from the error words.

The team keeps the dialogs for this internal tool and records in the wiki that customer pages use real form fields with `defer` scripts, because dialogs block the whole page and cannot be styled.

## Common pitfalls

- **Treating the `prompt` result as a number.** It is a string. Convert with `Number()`.
- **Calling a string method on a cancelled prompt.** The result is `null`. Check for `null` first.
- **Confusing empty and cancelled.** `""` means OK with nothing typed, `null` means Cancel.
- **Using the dialogs in Node.js.** They are browser methods and raise a `ReferenceError` elsewhere.
- **Expecting `alert` to return something useful.** It returns `undefined`.
- **Using dialogs for a public page.** They block the whole page and cannot be styled. Use a form.

## Exam focus

- Name what each dialog displays and what it returns: `undefined`, boolean, string or `null`.
- Predict the result of `prompt` for OK with text, OK with no text and Cancel.
- Convert and validate a `prompt` answer before using it in arithmetic.
- Use a `confirm` result in a condition.
- Know that the dialogs are modal, blocking and browser only.

## Summary

- `alert(message)` shows a message with an OK button and returns `undefined`.
- `confirm(message)` returns `true` for OK and `false` for Cancel.
- `prompt(message, default)` returns the typed string, `""` for empty OK and `null` for Cancel.
- The result of `prompt` is always text, so convert numbers with `Number()`.
- Handle `null` before string methods.
- The dialogs block the page and exist only in browsers.
