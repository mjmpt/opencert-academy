---
id: jse-l-6.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-6.1]
lang: en
title: "Debugging and troubleshooting"
summary: "How to tell a syntax error, a runtime error and a logic error apart, how to read a console message, how to print values with console methods, and how to use the debugger and a step by step method."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_went_wrong
    title: "What went wrong? (MDN)"
    checked: 2026-12-06
    expect: ["syntax error", "logic error"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/debugger
    title: "debugger (MDN)"
    checked: 2026-12-06
    expect: ["debugger", "breakpoint"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console
    title: "console (MDN)"
    checked: 2026-12-06
    expect: ["console", "log"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console/error_static
    title: "console.error() (MDN)"
    checked: 2026-12-06
    expect: ["error"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Wrong Checkout Total With Empty Console
Two tickets arrive on the same morning. The first says: "the checkout total is wrong", and the console is empty. The page shows a number, but it is far too small, and no error appears anywhere. The second says: "the page is blank", and the console shows one line with the word `SyntaxError` and a line number. Tomas knows the second kind of problem from lesson 6.1, but the first one is harder: the code runs, nothing complains, and the result is simply wrong. Debugging is a set of skills, not luck: read the message, print the values, pause the code at the right place, and change one thing at a time. This lesson is about those skills.
:::

## Classifying errors and using debugging tools

### Three kinds of error

A problem in a script is one of three kinds, and the kind decides how you look for it.

| Kind | What you see | Where it comes from |
|---|---|---|
| Syntax error | the script does not run at all; the console shows a message and a line | code that breaks the rules of the language |
| Runtime error | the script stops at one line with an error message | a value of the wrong type, a missing name, a bad argument |
| Logic error | the script runs to the end and gives a wrong result | a wrong formula, a wrong condition, a wrong loop bound |

A syntax error is found before the code runs, so nothing happens at all. A runtime error stops the code at the line that failed, as lesson 6.1 described. A logic error is the hardest, because the code does what you wrote, not what you meant.

### Reading the console message

When the engine reports an error, the console shows three useful things: the **type** of the error, the **message**, and the **file and line number** where it happened. Read them in that order. The type tells you what kind of mistake it is. The message tells you which value was wrong. The line number takes you to the place.

The console also keeps a **stack trace**, the list of calls that led to the error, deepest last. When the error comes from a function you called, the trace shows the path: your code called a helper, and the helper failed. Open the first line that belongs to your own code.

```js
const seats = null;
console.log(seats.row);
```

This block throws `TypeError: Cannot read properties of null (reading 'row')`. The message names the value (`null`) and the property (`row`), and the line number points at the call. The fix is not to add a `try`; it is to find out why `seats` is `null`.

### Printing values with the console

`console.log` prints values to the console. It is the first tool to reach for, and it works everywhere, including on a phone where the tools are not available.

Print a label together with the value, so that you know what you are looking at:

`console.log("total:", total)`

Print the value at each step of a loop, to see where it goes wrong. Print the type too when the value may be of the wrong type: `console.log(typeof value)`. The habit that saves time is to print the **inputs** and the **result** of the function that gives the wrong answer, and to compare them with what you expect.

Remove the debug lines before you merge. A file full of `console.log` calls is noise for the next reader.

`console.error` prints a message at the error level. The console shows it in its error colour, which makes it stand out among the other lines, and it does not stop the code. Use it for a problem you want to notice, and for the errors you catch in a `catch` block, as lesson 6.1 showed.

`console.error("seat map is null", err)` prints the message and the error object together.

`console.table` prints an array of objects as a grid, with one row per item and a column for each property. It is the fastest way to look at a list of records, such as the tickets of a show, instead of reading one long line per item.

`console.table(tickets)` shows the index, then `show` and `seats` as columns. Use it while debugging and remove it with the other debug code.

### The debugger statement

The `debugger` statement tells the engine to pause the code at that point. It works **only when the developer tools are open**. With the tools closed, the statement does nothing and the code runs straight through.

Put `debugger;` on the line before the code you want to inspect, run the page with the tools open, and the code stops there. You can then look at the variables, step through the next lines, and close the page or remove the statement when you are done. It is a quick way to stop at one place without clicking in the tools.

### Breakpoints and stepping

A **breakpoint** is a pause that you set in the developer tools instead of in the code. Open the file in the sources panel, click the line number, and the line is marked. When the code reaches it, it pauses before running that line.

While the code is paused you can:

- **step over**, which runs the current line and stops at the next one, without going inside a function call;
- **step into**, which goes inside the function that the current line calls;
- **step out**, which finishes the current function and stops where it was called;
- **resume**, which runs on to the next breakpoint.

The tools show the values of the variables in scope at that moment, and you can change a value and continue, to test an idea without editing the file. The call stack panel shows which functions are waiting for which.

### A method that works

1. **Reproduce.** Make the problem happen again, with the same steps and the same data. A bug you cannot reproduce is a bug you cannot fix.
2. **Isolate.** Cut the code down to the smallest piece that still shows the problem. Remove what is not involved.
3. **Inspect the values.** Print them or watch them at the moment of the bug. Compare with what you expected.
4. **Fix.** Change one thing, the one the values point to.
5. **Retest.** Run the same steps that found the bug, and add a test that would have caught it.

:::predict Predict the behavior: you place `debugger;` in a production script and open the page without opening browser developer tools. Does the page pause?
No. The `debugger` statement pauses execution only when developer tools are actively open; otherwise the engine ignores it and continues normally.
:::

## Walkthrough: Tracing logic errors step by step

The first ticket is the wrong total. Tomas reproduces it: a price of 100 with a discount of 20 percent gives a total far below zero.

```js
function withDiscount(price, percent) {
  return price-price*percent;
}
console.log(withDiscount(100, 20));
```

The output is `-1900`. No error, no message, just a wrong number: a logic error.

He isolates the problem by printing the parts of the calculation.

```js
function withDiscount(price, percent) {
  const cut = price * percent;
  console.log("price " + price + " percent " + percent + " cut " + cut);
  return price-cut;
}
console.log(withDiscount(100, 20));
```

The output is `price 100 percent 20 cut 2000` and `-1900`. The printed line shows the mistake at once: `percent` is 20, not 0.20, so the cut is twenty times too large. The formula needs the division by 100.

```js
function withDiscount(price, percent) {
  const cut = price * percent / 100;
  console.log("price " + price + " percent " + percent + " cut " + cut);
  return price-cut;
}
console.log(withDiscount(100, 20));
```

The output is `price 100 percent 20 cut 20` and `80`. One change, retested with the same steps, and the total is right. Tomas removes the debug line and keeps a test that checks `withDiscount(100, 20)` gives `80`.

The second ticket is a wrong average. The page shows `NaN` and no error appears.

```js
function average(list) {
  let total = 0;
  for (let i = 0; i <= list.length; i++) {
    total += list[i];
  }
  return total / list.length;
}
console.log(average([10, 20, 30]));
```

The output is `NaN`. The loop condition uses `<=`, so the last pass reads `list[3]`, which does not exist, and adding `undefined` to a number gives `NaN`. This is the off-by-one error of lesson 4.1c, and it is a logic error, because the code runs to the end.

```js
function average(list) {
  let total = 0;
  for (let i = 0; i < list.length; i++) {
    total += list[i];
  }
  return total / list.length;
}
console.log(average([10, 20, 30]));
```

The output is `20`. Tomas sets a breakpoint on the `total +=` line, steps through the three passes and watches `i` and `total`, which is how he saw the fourth pass coming. He writes the rule for the team in the ticket: when the result is `NaN`, print the values inside the loop before changing anything.

:::warning Debugging pitfalls
- **Leaving debug code in the file.** Remove the `console.log` and `debugger` lines before you merge, or the next reader pays for them.
- **Reading only the first words of the message.** The file and line number are the useful part, and the stack trace shows the path that led there.
- **Assuming that no error means no bug.** A logic error runs to the end and gives a wrong result. Compare the result with what you expect.
- **Changing several things at once.** Fix one thing, retest, then move on. Otherwise you do not know what worked.
- **Guessing instead of inspecting.** Print the value at the moment of the bug, or watch it at a breakpoint. A guess costs more time than a print.
- **Expecting `debugger` to work with the tools closed.** The statement does nothing until the developer tools are open.
- **Chasing a syntax error with `try...catch`.** The script never runs, so no block can catch it. Lesson 6.1 explains why.
:::

:::exam-lens What JSE-6.1 (debugging) tests
- Tell a syntax error, a runtime error and a logic error apart, and say what you see in each case.
- Read a console message and use the type, the message and the line number.
- Use `console.log` and `console.error` to inspect values while debugging.
- Explain that the `debugger` statement pauses only when the developer tools are open.
- Describe what stepping over, stepping into and stepping out do at a breakpoint.
- Follow the method: reproduce, isolate, inspect the values, fix one thing, retest.
:::

## Quick recap

- A syntax error stops the script before it runs, a runtime error stops it at one line, and a logic error gives a wrong result.
- The console message gives the error type, the message and the line number; the stack trace shows the calls.
- `console.log` prints values, `console.error` prints them in the error colour, and `console.table` shows a list as a grid.
- The `debugger` statement pauses the code only when the developer tools are open.
- A breakpoint pauses at a line you mark, and stepping lets you run one line at a time while the values are visible.
- Work in order: reproduce, isolate, inspect, fix one thing, retest.
