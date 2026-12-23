---
id: jse-l-3.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: en
title: "Arithmetic and assignment operators"
summary: "The arithmetic operators (plus, minus, multiply, divide, remainder, exponent), increment and decrement in prefix and postfix form, and the assignment operators with their compound forms."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Expressions_and_operators
    title: "Expressions and operators (MDN)"
    checked: 2026-12-06
    expect: ["assignment", "precedence"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Remainder
    title: "Remainder (%) (MDN)"
    checked: 2026-12-06
    expect: ["remainder"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Exponentiation
    title: "Exponentiation (**) (MDN)"
    checked: 2026-12-06
    expect: ["exponent"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Increment
    title: "Increment (++) (MDN)"
    checked: 2026-12-06
    expect: ["increment"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Assignment
    title: "Assignment (=) (MDN)"
    checked: 2026-12-06
    expect: ["assignment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Feature Ticket: Group Split Calculator Shows Off-by-One Count and Infinity
The booking site needs a bill-splitting calculator: compute a subtotal, add a service fee, divide the total across friends, determine whether seat counts are odd or even for table layout, and track page visits. On the first test run, two defects appear. First, a log message prints `Coming: 3` instead of `4` right after `friendsComing++`. Second, setting the group size to `0` prints `Infinity` instead of triggering an error. Fixing both requires exact knowledge of arithmetic, increment, and compound assignment operators.
:::

## Core arithmetic operators

An **operator** performs a computation on one or more values (**operands**). Unary operators act on one operand (`-x`, `+x`), while binary operators act on two (`a + b`).

| Operator | Name | Example | Result |
|---|---|---|---|
| `+` | Addition (or string concatenation) | `7 + 2` | `9` |
| `-` | Subtraction | `7-2` | `5` |
| `*` | Multiplication | `7 * 2` | `14` |
| `/` | Division | `7 / 2` | `3.5` |
| `%` | Remainder | `7 % 2` | `1` |
| `**` | Exponentiation | `2 ** 3` | `8` |

```js
console.log(7 + 2);
console.log(7 * 2);
console.log(7 / 2);
console.log(7 % 2);
console.log(2 ** 10);
console.log(10 % 3);
console.log(-7 % 3);
```

Output: `9`, `14`, `3.5`, `1`, `1024`, `1`, and `-1`.

JavaScript has no separate integer division operator; `7 / 2` always produces `3.5`. To obtain a whole number, round explicitly with `Math.floor()` (toward negative infinity), `Math.ceil()` (toward positive infinity), `Math.round()` (nearest integer), or `Math.trunc()` (drop fractional digits toward zero).

The **remainder** operator (`%`) returns what remains after division, taking the **sign of the left operand** (`-7 % 3` is `-1`). Its two most common uses are parity checks (`n % 2 === 0` for even integers) and wrap-around indexing (`index % 5` stays in `0` through `4`).

The **exponentiation** operator (`**`) is **right-associative**, so `2 ** 3 ** 2` groups as `2 ** (3 ** 2)` and evaluates to `512`, not `64`.

## Division by zero and rounding behavior

Unlike languages that throw an exception on division by zero, JavaScript follows IEEE 754 floating-point rules:

```js
console.log(5 / 0);
console.log(-5 / 0);
console.log(0 / 0);
console.log("abc" * 2);
console.log(Math.floor(7 / 2));
console.log(Math.round(2.5));
console.log(Math.trunc(-2.7));
```

Output: `Infinity`, `-Infinity`, `NaN`, `NaN`, `3`, `3`, and `-2`. Whenever a calculation divides by user input, guard against `0` beforehand or verify the result with `Number.isFinite()`.

Unary minus (`-x`) negates a value. Unary plus (`+x`) coerces its operand to a number (`+"5"` evaluates to `5`). Both bind more tightly than binary arithmetic operators.

## Prefix versus postfix increment and decrement

`++` adds `1` to a numeric variable and `--` subtracts `1`. Both forms mutate the variable, yet they return different values when used inside a larger expression:

- **Postfix (`x++` / `x--`):** evaluates to the **old** value, then updates the variable.
- **Prefix (`++x` / `--x`):** updates the variable first, then evaluates to the **new** value.

```js
let a = 5;
const b = a++;
console.log(a, b);
let c = 5;
const d = ++c;
console.log(c, d);
```

Output: `6 5` and `6 6`. When used as a standalone statement (`visits++;` or `++visits;`), both forms have identical effect. To keep code easy to review, avoid embedding `++` or `--` inside larger arithmetic expressions or log messages.

## Assignment and compound assignment operators

The simple assignment operator (`=`) stores the right-hand value into the left-hand variable and evaluates to the assigned value. Assignment is right-associative (`a = b = 3` sets both variables to `3`). **Compound assignment operators** combine arithmetic with reassignment:

| Operator | Equivalent | Example (starting `x = 10`) | Resulting `x` |
|---|---|---|---|
| `+=` | `x = x + 5` | `x += 5` | `15` |
| `-=` | `x = x-5` | `x -= 5` | `5` |
| `*=` | `x = x * 5` | `x *= 5` | `50` |
| `/=` | `x = x / 5` | `x /= 5` | `2` |
| `%=` | `x = x % 3` | `x %= 3` | `1` |
| `**=` | `x = x ** 2` | `x **= 2` | `100` |

`+=` also appends strings (`label += " EUR"`). Compound assignment cannot target a `const` variable because it attempts reassignment and throws a `TypeError`.

:::predict Predict the output: `let n = 4; console.log(n++ + ++n, n);`
It prints `10 6`. `n++` evaluates to `4` and increments `n` to `5`. Next, `++n` increments `n` to `6` and evaluates to `6`. Adding `4 + 6` produces `10`, and `n` ends at `6`.
:::

## Walkthrough: Building the bill-splitting calculator

Tomas keeps prices in integer cents to avoid IEEE 754 decimal artifacts:

```js
const subtotalCents = 4500;
const feePercent = 5;
let totalCents = subtotalCents;
totalCents += subtotalCents * feePercent / 100;
console.log(totalCents);

const friends = 4;
const shareCents = Math.ceil(totalCents / friends);
console.log(shareCents);

const leftoverCents = shareCents * friends - totalCents;
console.log(leftoverCents);
```

Output: `4725`, `1182`, and `3`. Multiplication and division evaluate left to right before `+=` assigns. Rounding each share up guarantees the group covers the bill, reporting the extra `3` cents explicitly as `leftoverCents`.

Next, he implements the seating parity check and visit counter:

```js
const seats = 7;
console.log(seats % 2 === 0 ? "even" : "odd");

let visits = 0;
visits++;
visits++;
visits += 10;
console.log(visits);

let label = "Seats: ";
label += seats;
console.log(label);
```

Output: `odd`, `12`, and `Seats: 7`.

Finally, he reproduces and fixes the postfix bug from the ticket:

```js
let friendsComing = 3;
console.log("Coming: " + friendsComing++);
console.log("Now: " + friendsComing);
```

Output: `Coming: 3`, then `Now: 4`. Moving `friendsComing++;` onto its own line before logging guarantees the displayed count reflects the updated guest list.

### Code review check: guarding numeric edge cases

In code reviews of calculator modules, Tomas watches for two extra edge cases. First, `Math.trunc(-2.7)` returns `-2`, whereas `Math.floor(-2.7)` returns `-3`; choosing the wrong rounding function flips totals for refunds or credits. Second, checking `if (friends <= 0)` before dividing prevents `Infinity` or `NaN` from leaking into invoice emails or database columns.

When a calculator stores intermediate subtotals using `let` and updates them via `+=` or `*=`, double-check the initial value type. Starting with `let total = "";` instead of `let total = 0;` turns every subsequent `+=` into string concatenation, silently turning `10` plus `5` into `"105"` with no runtime exception.


### Review ticket: make the split auditable before sending it

The support ticket says that the total is correct, but the per-person amount is one cent too high and the page sometimes prints `Infinity`. Trace the calculation with named intermediate values instead of compressing it into one expression. First decide what the product promises: here, every person pays a whole number of cents and the final remainder is reported, not silently discarded. Then guard invalid group sizes before division.

```js
function splitBill(subtotalCents, feePercent, friends) {
  if (!Number.isInteger(friends) || friends <= 0) return null;
  const feeCents = Math.round(subtotalCents * feePercent / 100);
  const totalCents = subtotalCents + feeCents;
  const shareCents = Math.ceil(totalCents / friends);
  return { totalCents, shareCents, extraCents: shareCents * friends - totalCents };
}
console.log(splitBill(4500, 5, 4));
console.log(splitBill(4500, 5, 0));
```

The first call accepts the ticket and produces `{ totalCents: 4725, shareCents: 1182, extraCents: 3 }`; the second rejects a zero-person split with `null`, before division can produce `Infinity`. The explicit rounding of the fee is a business decision because a percentage can yield fractional cents. `Math.round`, `Math.floor`, `Math.ceil`, and `Math.trunc` differ around negative values, so a refund path needs its own stated rule and tests.

When reviewing compound assignments, check both the starting type and the mutation point. `totalCents += feeCents` is readable if both operands are numbers and the variable is intentionally mutable. `const totalCents = ...` is safer when the total should not change later. Do not hide a state change inside a message such as `"Coming: " + friendsComing++`; the expression displays the old count. A clean patch increments on its own line, then logs the new state. Finally, test accepted cases such as four friends and rejected cases such as zero, a negative count, and a fractional count. This catches the boundary defect that a normal happy-path calculation misses.

:::warning Arithmetic operator pitfalls
- **Assuming `7 / 2` returns `3`.** Division in JavaScript always yields floating-point results (`3.5`). Use `Math.floor()` or `Math.trunc()` when you need an integer.
- **Confusing `%` with percentage.** `%` computes remainder, not percent. Compute percentage as `value * percent / 100`.
- **Expecting division by zero to crash.** It yields `Infinity`, `-Infinity`, or `NaN`. Validate divisors explicitly.
- **Mixing `x++` into log statements or expressions.** Postfix returns the old value before incrementing.
- **Forgetting right associativity of `**`.** `2 ** 3 ** 2` equals `512`, not `64`.
:::

:::exam-lens What JSE-3.1 (arithmetic and assignment) tests
Expect expression-tracing questions covering remainder sign (`-7 % 3`), right-associative exponentiation (`**`), postfix versus prefix `++`/`--` return values, compound assignment expansions (`+=`, `%=`, `**=`), and IEEE 754 division-by-zero outputs (`Infinity`, `-Infinity`, `NaN`).
:::

## Quick recap

- Core arithmetic operators are `+`, `-`, `*`, `/`, `%`, and `**`.
- Division by zero returns `Infinity` or `-Infinity`; `0 / 0` returns `NaN`.
- `x++` returns the old value and updates `x`; `++x` updates `x` first and returns the new value.
- `%` preserves the sign of the left operand; `**` groups right to left.
- Compound assignments (`+=`, `-=`, `*=`, `/=`, `%=`, `**=`) cannot modify `const` bindings.
