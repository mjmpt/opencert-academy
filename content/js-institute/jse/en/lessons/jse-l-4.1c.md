---
id: jse-l-4.1c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: en
title: "Loops: while, do...while, for, break and continue"
summary: "How to repeat code with while, do...while and for, how loop counters and conditions work, how break and continue change a loop, and how to avoid infinite loops and off-by-one errors."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
    title: "Loops and iteration (MDN)"
    checked: 2026-12-06
    expect: ["for statement", "do...while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/while
    title: "while (MDN)"
    checked: 2026-12-06
    expect: ["while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/do...while
    title: "do...while (MDN)"
    checked: 2026-12-06
    expect: ["do...while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for
    title: "for (MDN)"
    checked: 2026-12-06
    expect: ["for"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/continue
    title: "continue (MDN)"
    checked: 2026-12-06
    expect: ["continue"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Infinite Loop Freezes Booking Calendar Tab
The booking site must print a list of the next seven days for the calendar widget, add up the prices in a cart, ask the user for a valid seat count until the answer is acceptable, and find the first sold-out show in a list. Each job repeats the same code several times, which is the reason for a **loop**. Tomas picks `for` for the calendar, `while` for the sum, `do...while` for the prompt and `break` for the search. In his first attempt, one loop never ends and freezes the browser tab. The lesson explains the loops and how to keep them under control.
:::

## Repeating work with `while`, `do...while`, and `for`

### Why loops

A **loop** repeats a block of code while a condition holds. Each pass through the block is an **iteration**. Loops save you from copying code, and they work for lists of any size.

### while

The `while` loop checks the condition **before** each iteration. If the condition is falsy at the start, the body never runs.

```js
let count = 3;
while (count > 0) {
  console.log("count is " + count);
  count--;
}
console.log("done");
```

The output is `count is 3`, `count is 2`, `count is 1` and `done`. The body must change something that the condition depends on, here `count--`. If it does not, the loop is **infinite**. A loop like `while (true)` runs forever unless the body uses `break` or `return`.

### do...while

The `do...while` loop runs the body **first** and checks the condition **after**. It always runs at least once.

```js
let tries = 0;
do {
  tries++;
  console.log("try " + tries);
} while (tries < 1);
```

The output is `try 1`. A `while (tries < 1)` loop would give the same output here, but it would not run at all if `tries` started at 1. The typical use is input that must be asked at least once, such as a prompt that repeats until the answer is valid. Note the semicolon after the closing parenthesis of `while`.

```js
let value = 10;
do {
  console.log("body ran once with " + value);
} while (value < 5);
```

The output is `body ran once with 10`, even though the condition is false from the start.

### for

The `for` loop puts the three control parts of a counter loop in one line, separated by semicolons.

```js
for (let i = 0; i < 3; i++) {
  console.log("i is " + i);
}
```

The parts are: the **initialization** (`let i = 0`), run once before the loop; the **condition** (`i < 3`), checked before each iteration; and the **update** (`i++`), run after each iteration. The output is `i is 0`, `i is 1` and `i is 2`. Declare the counter with `let`, so that it exists only inside the loop. Any of the three parts may be left empty, but the semicolons stay.

A `for` loop is the natural tool for going through an array by index, and for counting down or in steps.

```js
const names = ["Ada", "Grace", "Linus"];
for (let i = 0; i < names.length; i++) {
  console.log(i + ": " + names[i]);
}
for (let n = 10; n > 0; n -= 4) {
  console.log(n);
}
```

The output is `0: Ada`, `1: Grace`, `2: Linus`, then `10`, `6` and `2`. The condition `i < names.length` stops one step before the length, because the last index is `length-1`. Using `<=` instead would read an index that does not exist and give `undefined`.

### break

The `break` statement ends the **nearest** loop at once. The code after the loop runs next. It is the way to stop a search when the item is found.

```js
const shows = ["Hamlet", "Cats", "Chess", "Cats"];
let firstIndex = -1;
for (let i = 0; i < shows.length; i++) {
  if (shows[i] === "Cats") {
    firstIndex = i;
    break;
  }
}
console.log(firstIndex);
```

The output is `1`. The loop stopped at the first match and did not look at the later items.

### continue

The `continue` statement skips the rest of the **current iteration** and goes on with the next one. In a `for` loop, the update part still runs.

```js
for (let i = 1; i <= 5; i++) {
  if (i % 2 === 0) {
    continue;
  }
  console.log(i);
}
```

The output is `1`, `3` and `5`. The even numbers were skipped. In a `while` loop, `continue` jumps back to the condition, so the update must come before it, or the loop may never end.

### Nested loops

A loop inside a loop runs its full cycle for each iteration of the outer loop. A `break` ends only the inner loop. Two loops of three iterations each give nine runs of the inner body.

```js
for (let row = 1; row <= 2; row++) {
  let line = "";
  for (let col = 1; col <= 3; col++) {
    line += row * col + " ";
  }
  console.log(line.trim());
}
```

The output is `1 2 3` and `2 4 6`.

| Loop | Checks condition | Runs at least once | Best for |
|---|---|---|---|
| `while` | Before each pass | No | Unknown number of passes |
| `do...while` | After each pass | Yes | Input that must be asked once |
| `for` | Before each pass | No | Counting, index loops |

:::predict Predict the output: `let x = 10; do { x++; } while (x < 5); console.log(x);`
It prints `11`. A `do...while` loop executes its body once before checking the condition, so `x` increments from `10` to `11` before `11 < 5` stops the loop.
:::

## Browser code workbench: fix the off-by-one loop and add early exit

Fix the loop condition so it stops before `stock.length` (preventing an out-of-bounds `undefined` read), declare `i` with `let`, and exit early with `break` when the first sold-out slot (`0`) is found.

```oca-lab
{
  "id": "jse-l-4-1c-loop-guard",
  "type": "code",
  "lang": "javascript",
  "file": "first-sold-out.js",
  "title": "Fix off-by-one condition, counter scope, and early break",
  "prompt": "Change var i to let i, fix i <= stock.length to i < stock.length, and add break; after recording soldOutAt = i.",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "const stock = [5, 3, 0, 7, 0];\nlet soldOutAt = -1;\nfor (var i = 0; i <= stock.length; i++) {\n  if (stock[i] === 0) {\n    soldOutAt = i;\n  }\n}\nconsole.log(soldOutAt);",
  "hint": "Use let i = 0; i < stock.length; i++ and add break; right after soldOutAt = i;.",
  "diagnostics": [
    { "match": "i\\s*<=\\s*stock\\.length", "why": "Off-by-one bug: stock[stock.length] is undefined. Use i < stock.length." },
    { "match": "for\\s*\\(\\s*var\\s+i", "why": "var leaks the loop counter outside the loop. Use let i." }
  ],
  "tests": [
    {
      "name": "Declare counter with let and stop before length",
      "mustMatch": "for\\s*\\(\\s*let\\s+i\\s*=\\s*0\\s*;\\s*i\\s*<\\s*stock\\.length",
      "okMsg": "Counter is block-scoped and stays strictly inside valid array bounds.",
      "failMsg": "Write for (let i = 0; i < stock.length; i++)."
    },
    {
      "name": "Exit loop on first match with break",
      "mustMatch": "soldOutAt\\s*=\\s*i\\s*;\\s*break\\s*;",
      "okMsg": "Loop stops at index 2 instead of overwriting with index 4.",
      "failMsg": "Add break; immediately after soldOutAt = i;."
    }
  ]
}
```

## Walkthrough: Calendar, cart total, search, and retry prompt

Tomas completes the four jobs. First the calendar and the cart total.

```js
const days = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
let calendar = "";
for (let i = 0; i < days.length; i++) {
  calendar += days[i] + (i < days.length-1 ? ", " : "");
}
console.log(calendar);

const prices = [12, 8, 15];
let total = 0;
let index = 0;
while (index < prices.length) {
  total += prices[index];
  index++;
}
console.log(total);
```

The output is `Mon, Tue, Wed, Thu, Fri, Sat, Sun` and `35`. In the `while` loop, `index++` is what ends the loop. His first attempt left that line out, and the loop never ended: the condition stayed true, and the tab froze. The cure was to add the update, and from then on he checks every loop for the line that moves it toward its end.

Then the search for the first sold-out show and a loop that skips bad data.

```js
const stock = [5, 3, 0, 7, 0];
let soldOutAt = -1;
for (let i = 0; i < stock.length; i++) {
  if (stock[i] === 0) {
    soldOutAt = i;
    break;
  }
}
console.log(soldOutAt);

const raw = ["4", "x", "6", "", "2"];
let sum = 0;
for (let i = 0; i < raw.length; i++) {
  const n = Number(raw[i]);
  if (Number.isNaN(n) || raw[i] === "") {
    continue;
  }
  sum += n;
}
console.log(sum);
```

The output is `2` and `12`. The search stops at index 2. The sum loop skips `"x"` and the empty string and adds only `4`, `6` and `2`.

The prompt loop with `do...while` asks until the answer is acceptable. The code runs in a browser.

```js
let seats;
do {
  seats = Number(prompt("How many seats (1 to 10)?"));
} while (Number.isNaN(seats) || seats < 1 || seats > 10);
console.log("Seats chosen: " + seats);
```

The dialog appears at least once, and it reappears as long as the number is out of range. The tool is shipped, and the calendar, the total, the search and the prompt all work.

:::warning Common loop pitfalls
- **Forgetting the update.** `while (i < 5)` without `i++` never ends. Check that each loop moves toward its end.
- **Off-by-one in the condition.** Use `i < array.length`, not `<=`, for index loops.
- **Using `continue` in a `while` before the update.** The loop can stay on the same value forever.
- **Declaring the `for` counter with `var`.** It remains visible after the loop. Use `let`.
- **Expecting `break` to leave nested loops.** It ends only the closest one.
- **Forgetting that `do...while` always runs once.** Use `while` if the body must be skipped for some inputs.
:::

:::exam-lens What JSE-4.1 (loops) tests
- Trace a loop and give its output, including the final value of the counter.
- Choose the right loop for a described task.
- Predict the effect of `break` and `continue`.
- Spot an infinite loop and an off-by-one error.
- Know that `do...while` runs its body at least once.
:::

## Quick recap

- `while` checks first, `do...while` checks last, and `for` combines start, test and update.
- A loop needs a way to end: change the condition or use `break` or `return`.
- `break` leaves the nearest loop. `continue` skips to the next iteration.
- Loop over arrays with `i < array.length`.
- Declare counters with `let`.
- Test the first, the last and the empty case of every loop.
