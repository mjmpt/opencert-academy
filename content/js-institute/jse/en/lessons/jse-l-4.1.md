---
id: jse-l-4.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: en
title: "Decisions with if, else if, else and the conditional operator"
summary: "How to choose between actions with if, else if and else, how conditions are evaluated, and how the conditional (ternary) operator and block braces keep code clear."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/if...else
    title: "if...else (MDN)"
    checked: 2026-12-23
    expect: ["if"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
    title: "Control flow and error handling (MDN)"
    checked: 2026-12-23
    expect: ["if...else", "switch"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Conditional_operator
    title: "Conditional operator (MDN)"
    checked: 2026-12-23
    expect: ["condition"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/isFinite
    title: "Number.isFinite() (MDN)"
    checked: 2026-12-23
    expect: ["non-numbers always return false"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Customer Age 70 Sees Two Ticket Prices
The booking site must show a ticket price that depends on age: free under 5, child price from 5 to 17, adult price from 18 to 64, senior price from 65. It must also print a message about the weather forecast and a label "Open" or "Closed". Tomas writes the pricing with several separate `if` statements, and the page shows two prices for a customer who is 70 years old. The fix is a chain of `else if`. The same lesson covers the short ternary form for the open and closed label.
:::

## Branching with `if`, `else if`, and `else`

### The if statement

An **`if` statement** runs a block of code only when a condition is truthy. The condition goes in parentheses, and the code goes in braces.

```js
const stock = 3;
if (stock > 0) {
  console.log("In stock");
}
console.log("Done");
```

The output is `In stock` and `Done`. If `stock` were `0`, only `Done` would print. The condition can be any expression. The engine converts it to a boolean, using the truthy and falsy rules, so `if (name)` is false for an empty string.

### else

An `else` block runs when the condition is falsy. Exactly one of the two blocks runs.

```js
const age = 20;
if (age >= 18) {
  console.log("adult");
} else {
  console.log("minor");
}
```

The output is `adult`.

### else if chains

When there are more than two outcomes, chain the checks with `else if`. The engine tests the conditions **from top to bottom** and runs the block of the **first** true one. It then skips the rest of the chain. A final `else` handles all remaining cases.

```js
function ticketType(age) {
  if (age < 5) {
    return "free";
  } else if (age < 18) {
    return "child";
  } else if (age < 65) {
    return "adult";
  } else {
    return "senior";
  }
}
console.log(ticketType(3));
console.log(ticketType(5));
console.log(ticketType(17));
console.log(ticketType(18));
console.log(ticketType(70));
```

The output is `free`, `child`, `child`, `adult` and `senior`. The order of the checks is important: because the first check that is true wins, each later check only needs the lower limit. The bug in the scenario came from separate `if` statements. A 70 year old satisfied both `age >= 18` and `age >= 65`, so two prices were printed.

### Always use braces

An `if` without braces controls only the next statement. This is legal but fragile.

```js
const logged = false;
if (logged)
  console.log("Welcome");
  console.log("Always printed");
```

The output is `Always printed`, although the indentation suggests it belongs to the `if`. Adding a second line to a braceless `if` is a classic bug. Use braces, even for one line.

### Conditions: common forms

- A comparison: `if (age >= 18)`.
- A combination: `if (isMember && age >= 18)`.
- A value test: `if (name)` is true for any non-empty text.
- A negation: `if (!list.length)` is true for an empty list.

A very common mistake is writing `=` instead of `===` in a condition. The statement `if (x = 5)` **assigns** 5 to `x`, and the result `5` is truthy, so the block always runs.

```js
let x = 0;
if (x = 5) {
  console.log("always runs, x is " + x);
}
```

The output is `always runs, x is 5`.

### Nesting and early exit

You can place an `if` inside another. Deep nesting is hard to read. In functions, you can often use a `return` for the failing case first, and keep the main path flat.

```js
function discount(isMember, seats) {
  if (!isMember) {
    return 0;
  }
  if (seats > 4) {
    return 20;
  }
  return 10;
}
console.log(discount(false, 6));
console.log(discount(true, 6));
console.log(discount(true, 2));
```

The output is `0`, `20` and `10`.

### The conditional (ternary) operator

The **conditional operator** is the only operator with three operands: `condition ? valueIfTrue : valueIfFalse`. It is an expression, so it returns a value that you can store or print.

```js
const hour = 14;
const label = hour >= 9 && hour < 17 ? "Open" : "Closed";
console.log(label);
console.log(`We are ${hour < 12 ? "morning" : "afternoon"}`);
```

The output is `Open` and `We are afternoon`. Use it for short choices of a value. For several outcomes or several statements, use `if`. A ternary inside another ternary works but is hard to read.

| Need | Use |
|---|---|
| Run code only if something is true | `if` |
| Two paths of code | `if ... else` |
| Several exclusive outcomes | `if ... else if ... else` |
| Choose one value for a variable | `condition ? a : b` |

:::predict Predict the output: `let status = 0; if (status = 2) { console.log("ok", status); }`
It prints `ok 2`. Writing a single `=` performs assignment instead of comparison, stores `2` in `status`, and evaluates to `2` (truthy), so the branch always executes.
:::

## Walkthrough: Rewriting ticket pricing with boundary tests

Tomas rewrites the pricing with a chain and puts the numbers in constants, so the limits are easy to change.

```js
const CHILD_PRICE = 8;
const ADULT_PRICE = 15;
const SENIOR_PRICE = 11;

function priceFor(age) {
  if (Number.isNaN(age) || age < 0) {
    return "invalid age";
  } else if (age < 5) {
    return 0;
  } else if (age < 18) {
    return CHILD_PRICE;
  } else if (age < 65) {
    return ADULT_PRICE;
  }
  return SENIOR_PRICE;
}
console.log(priceFor(4));
console.log(priceFor(10));
console.log(priceFor(40));
console.log(priceFor(70));
console.log(priceFor(-1));
console.log(priceFor(NaN));
```

The output is `0`, `8`, `15`, `11`, `invalid age` and `invalid age`. The first branch guards against bad input, so the other branches can trust the number. Each customer gets exactly one price.

Next he adds the opening label with the conditional operator, and a warning when the stock is low.

```js
const hour = 18;
const stock = 2;
const status = hour >= 9 && hour < 17 ? "Open" : "Closed";
console.log(status);

if (stock === 0) {
  console.log("Sold out");
} else if (stock < 5) {
  console.log("Only " + stock + " left");
} else {
  console.log("Plenty left");
}
```

The output is `Closed` and `Only 2 left`. The test code covers the boundary values 4, 5, 17, 18, 64 and 65, because errors in conditions are most often an off-by-one at the border: `<` against `<=`. The pull request is approved, and the double price on the page is gone.

### Code review notes on readability and guard clauses

When reviewing conditional logic, check three things quickly. First, make sure mutually exclusive branches use `else if` rather than independent `if` statements that can fire twice. Second, keep guard clauses for invalid inputs (such as `Number.isNaN(age) || age < 0`) at the top of the function so the remaining branches can assume clean data. Third, verify that every `if` body uses curly braces `{ ... }` even for single lines, because adding a log statement later to a braceless `if` creates a silent bug.

### Validate inputs before choosing a branch

A well-ordered `else if` chain still needs an input contract. A form field arrives as text, even when it looks like an age. Relational operators can coerce a numeric string such as `"17"`, while an invalid string behaves differently from a number. `Number.isFinite()` checks both the type and whether the number is finite. It returns `false` for text, `NaN`, and either infinity, so the guard can reject those inputs before range comparisons run.

The sample below adds an invalid string and an infinite value to the age cases. Both take the first guard clause. A valid number reaches exactly one pricing branch. The client should normally parse and report form errors before calling this business function, but the function still defends its own contract because it can also be called from tests, an import job, or another module.

```js
function checkedPriceFor(age) {
  if (!Number.isFinite(age) || age < 0) {
    return "invalid age";
  } else if (age < 5) {
    return 0;
  } else if (age < 18) {
    return 8;
  } else if (age < 65) {
    return 15;
  }
  return 11;
}
console.log(checkedPriceFor(17));
console.log(checkedPriceFor("17"));
console.log(checkedPriceFor(Infinity));
```

The output is `8`, `invalid age`, and `invalid age`. `Number.isFinite()` does not convert the string to `17`. This is deliberate: parsing and validation are separate steps, so the function cannot silently accept malformed input. If the form parser intentionally converts the field, its caller can pass the resulting number after checking the conversion result.

For each branch, list the values that should enter it before writing comparisons. Here, ages from zero up to but not including five are free; five through seventeen use the child price; eighteen through sixty-four use the adult price; and sixty-five or greater use the senior price. Then test one value below, on, and above each boundary. This catches both a misplaced threshold and a separate `if` that prints a second price. The `else if` chain is appropriate because these ranges are exclusive. Independent `if` statements are appropriate only when the actions are allowed to happen together, such as logging both “member” and “low stock” messages.

:::warning Common conditional pitfalls
- **Using separate `if` statements for exclusive cases.** Several can be true at once. Use `else if`.
- **Putting the checks in the wrong order.** The first true condition wins, so the order changes the result.
- **Omitting braces.** Only the first line belongs to the `if`. Always use braces.
- **Writing `=` instead of `===`.** It assigns and the result is truthy. The block always runs.
- **Off-by-one at the boundary.** `age > 18` and `age >= 18` differ for 18. Test the border values.
- **Nesting ternaries.** They are hard to read. Switch to `if`.
:::

:::exam-lens What JSE-4.1 (conditionals) tests
- Trace which branch of an `if` / `else if` / `else` chain runs for a given input.
- Predict the effect of a missing brace and of `=` inside a condition.
- Use truthy and falsy values as conditions.
- Rewrite a simple `if` / `else` as a conditional expression, and the reverse.
- Choose `<` or `<=` and `>` or `>=` for boundary values.
:::

## Quick recap

- `if` runs a block when the condition is truthy, and `else` runs when it is not.
- An `else if` chain runs the first true branch and skips the rest.
- Always write braces around blocks.
- `=` assigns and `===` compares. Mixing them up is a common bug.
- `condition ? a : b` returns one of two values, and suits short choices.
- Test the border values of every range.
