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

## Scenario

The booking site needs a small price calculator. Tomas must compute a subtotal, add a service fee, split the total between friends, decide whether the number of seats is odd or even for a seating plan, and keep a counter of page visits. Every one of these jobs is a plain arithmetic or assignment operation. The ticket looks easy, but the first test run shows that `friends++` gives an unexpected number in a message and that `total / 0` does not crash. To fix both, Tomas needs a precise picture of what each operator does.

## What you need to know

### Operators and operands

An **operator** is a symbol that performs an operation. The values it works on are its **operands**. An operator with two operands, such as `a + b`, is **binary**. An operator with one operand, such as `-a`, is **unary**. An expression made of operators and operands produces a value.

### The arithmetic operators

| Operator | Name | Example | Result |
|---|---|---|---|
| `+` | Addition (and string join) | `7 + 2` | `9` |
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

The output is `9`, `14`, `3.5`, `1`, `1024`, `1` and `-1`. Division always returns a decimal result when the numbers do not divide evenly, because JavaScript has no separate integer division. To get a whole-number result, round the result with `Math.floor()` (round down), `Math.ceil()` (round up), `Math.round()` (nearest) or `Math.trunc()` (cut off the decimals).

The **remainder** operator `%` returns what is left after the division. Its sign follows the **first** operand, so `-7 % 3` is `-1`. The typical use is the even and odd test: `n % 2 === 0` is true for even numbers. It is also used to wrap a counter around, for example `index % 5` always lies between 0 and 4.

The **exponentiation** operator `**` raises the left operand to the power of the right one. `2 ** 3` means 2 times 2 times 2. It groups from the right, so `2 ** 3 ** 2` is `2 ** 9`, which is `512`.

### Special results

Dividing by zero does not raise an error in JavaScript. It produces `Infinity` (or `-Infinity`), and `0 / 0` produces `NaN`. Arithmetic on a value that cannot be a number also gives `NaN`.

```js
console.log(5 / 0);
console.log(-5 / 0);
console.log(0 / 0);
console.log("abc" * 2);
console.log(Math.floor(7 / 2));
console.log(Math.round(2.5));
console.log(Math.trunc(-2.7));
```

The output is `Infinity`, `-Infinity`, `NaN`, `NaN`, `3`, `3` and `-2`. If a result will be shown to a user, check it with `Number.isFinite()` first.

### Unary minus and plus

A unary minus changes the sign: `-x`. A unary plus converts its operand to a number: `+"5"` is `5`. Both bind more tightly than the binary operators.

### Increment and decrement

The operator `++` adds one to a variable, and `--` subtracts one. Each comes in two forms.

- **Postfix** (`x++`): the expression returns the **old** value, then the variable changes.
- **Prefix** (`++x`): the variable changes first, and the expression returns the **new** value.

```js
let a = 5;
const b = a++;
console.log(a, b);
let c = 5;
const d = ++c;
console.log(c, d);
```

The output is `6 5` and `6 6`. After either form, the variable itself holds the new value. The difference matters only if you use the value of the expression. A line that just says `visits++;` behaves the same as `++visits;`. Because the difference is easy to misread, many teams use the operators only as separate statements.

### Assignment operators

The basic assignment `=` stores the value on the right in the variable on the left. It also returns the assigned value, and it groups from the right, so `a = b = 3` sets both. The **compound assignment** operators combine an operation with an assignment.

| Operator | Same as | Example (start `x = 10`) | New `x` |
|---|---|---|---|
| `+=` | `x = x + 5` | `x += 5` | `15` |
| `-=` | `x = x-5` | `x -= 5` | `5` |
| `*=` | `x = x * 5` | `x *= 5` | `50` |
| `/=` | `x = x / 5` | `x /= 5` | `2` |
| `%=` | `x = x % 3` | `x %= 3` | `1` |
| `**=` | `x = x ** 2` | `x **= 2` | `100` |

The `+=` operator also joins strings: `message += " more"` appends text. A compound assignment cannot be used on a `const`, because it assigns.

## How it works in practice

Tomas writes the calculator. The prices are held in whole cents so that no decimal errors appear, and the percentages are applied with integer maths.

```js
const subtotalCents = 4500;
const feePercent = 5;
let totalCents = subtotalCents;
totalCents += subtotalCents * feePercent / 100;
console.log(totalCents);

const friends = 4;
const shareCents = Math.ceil(totalCents / friends);
console.log(shareCents);

const leftoverCents = shareCents * friends-totalCents;
console.log(leftoverCents);
```

The output is `4725`, `1182` and `3`. The service fee of 5 percent adds 225 cents. The total is divided by four and rounded up, so each friend pays 1182 cents, and the group pays three cents too much, which the code reports as `leftoverCents`. Multiplication and division in `subtotalCents * feePercent / 100` run from left to right and before the `+=`.

Next he adds the seating logic and the visit counter.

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

The output is `odd`, `12` and `Seats: 7`. The `%` test shows that seven is odd, the counter reaches 12, and `+=` with a string joins the number as text.

His first bug was this line, which he now understands.

```js
let friendsComing = 3;
console.log("Coming: " + friendsComing++);
console.log("Now: " + friendsComing);
```

The output is `Coming: 3` and `Now: 4`. The postfix form returned the old value inside the text. He changes the code so that the counter increases on its own line, and the message uses the final value. The calculator ships with a test that covers division by zero, because a group size of zero would otherwise produce `Infinity` on the page.

## Common pitfalls

- **Expecting integer division.** `7 / 2` is `3.5`. Use `Math.floor()` or `Math.trunc()` when you need a whole number.
- **Reading `%` as a percentage.** It is the remainder. A percentage is `value * percent / 100`.
- **Using `x++` inside a bigger expression without thinking.** It returns the old value. Use `++x` or a separate line.
- **Forgetting that division by zero does not fail.** The result is `Infinity` or `NaN`, and it can flow into the page.
- **Using `+=` on a string when you wanted a number.** `"5" += 1` style code makes text. Convert first.
- **Assuming `-7 % 3` is positive.** The sign follows the left operand.

## Exam focus

- Compute results of arithmetic expressions, including `%`, `**` and division by zero.
- Tell prefix from postfix and predict both the variable and the expression value.
- Expand compound assignments such as `+=` and `*=`.
- Know the results `Infinity`, `-Infinity` and `NaN`.
- Use `%` for even and odd tests.

## Summary

- Arithmetic operators are `+`, `-`, `*`, `/`, `%` and `**`. Division gives decimals, and `%` gives a remainder.
- Dividing by zero gives `Infinity`, and `0 / 0` gives `NaN`.
- `x++` returns the old value, `++x` returns the new one, and both change the variable.
- Compound assignments such as `+=` combine an operation and an assignment.
- `**` groups from the right, and `+=` also joins strings.
- Round with `Math.floor`, `Math.ceil`, `Math.round` or `Math.trunc` for whole numbers.
