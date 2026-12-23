---
id: jse-l-3.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: en
title: "Comparison operators"
summary: "How to compare values with strict and loose equality, inequality, and the relational operators, including how strings, mixed types, NaN and objects behave."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Strict_equality
    title: "Strict equality (===) (MDN)"
    checked: 2026-12-06
    expect: ["==="]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Equality
    title: "Equality (==) (MDN)"
    checked: 2026-12-06
    expect: ["=="]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Expressions_and_operators
    title: "Expressions and operators (MDN)"
    checked: 2026-12-06
    expect: ["comparison", "typeof"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/isNaN
    title: "Number.isNaN() (MDN)"
    checked: 2026-12-23
    expect: ["Number.isNaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
    title: "Array.prototype.sort() (MDN)"
    checked: 2026-12-23
    expect: ["sort"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Age Gate Lets a 7-Year-Old Through and Blocks an 18-Year-Old
The booking site enforces an age gate: visitors under `18` require a guardian. Two conflicting bug reports arrive: someone entering `7` passed as an adult, while someone entering `18` had issues. Tomas inspects the validation function and finds it comparing raw form strings (`"7" >= "18"`) alphabetically instead of numerically. Understanding every comparison operator fixes the gate and eliminates similar sorting bugs.
:::

## Overview of comparison operators

Every comparison operator evaluates two operands and returns a boolean (`true` or `false`).

| Operator | Meaning | Example | Result |
|---|---|---|---|
| `===` | Strictly equal (no coercion) | `3 === 3` | `true` |
| `!==` | Strictly not equal (no coercion) | `3 !== "3"` | `true` |
| `==` | Loosely equal (with coercion) | `3 == "3"` | `true` |
| `!=` | Loosely not equal (with coercion) | `3 != "3"` | `false` |
| `<` | Less than | `2 < 5` | `true` |
| `>` | Greater than | `2 > 5` | `false` |
| `<=` | Less than or equal | `5 <= 5` | `true` |
| `>=` | Greater than or equal | `4 >= 5` | `false` |

## Strict equality (`===`) versus loose equality (`==`)

Strict equality (`===`) returns `true` only when both operands share the exact same type and value. No implicit conversion takes place:

```js
console.log(1 === 1);
console.log(1 === "1");
console.log("a" === "a");
console.log(true === 1);
console.log(null === undefined);
console.log(NaN === NaN);
```

Output: `true`, `false`, `true`, `false`, `false`, and `false`.

Loose equality (`==`) coerces operands to a common type before comparing, creating subtle edge cases:

```js
console.log(1 == "1");
console.log(0 == false);
console.log("" == 0);
console.log(null == undefined);
console.log(null == 0);
console.log([] == false);
```

Output: `true`, `true`, `true`, `true`, `false`, and `true`. Default to `===` and `!==` in production code. The lone exception some teams allow is `value == null` when deliberately matching both `null` and `undefined`.

## Relational operators on numbers and strings

For numbers, `<`, `>`, `<=`, and `>=` compare numeric magnitude. Any relational comparison involving `NaN` evaluates to `false`:

```js
console.log(5 > 3);
console.log(5 >= 5);
console.log(NaN < 1);
console.log(NaN >= 1);
```

Output: `true`, `true`, `false`, and `false`.

When **both** operands are strings, JavaScript compares character by character using UTF-16 code units (digits before uppercase letters, uppercase before lowercase):

```js
console.log("apple" < "banana");
console.log("Zebra" < "apple");
console.log("10" < "9");
console.log("10" < 9);
console.log("abc" < "abcd");
```

Output: `true`, `true`, `true`, `false`, and `true`. That directly explains the age-gate failure: comparing string `"7"` against string `"18"` checks `'7'` versus `'1'`, so `"7" >= "18"` evaluated to `true`.

## Object identity and chained comparisons

Objects and arrays compare by **reference identity**, not contents:

```js
const a = { id: 1 };
const b = { id: 1 };
const c = a;
console.log(a === b);
console.log(a === c);
console.log([1, 2] === [1, 2]);
```

Output: `false`, `true`, and `false`.

Also never chain comparisons like `1 < x < 10`. JavaScript evaluates left to right: `(1 < x)` returns a boolean, which coerces to `0` or `1`, and both are less than `10`:

```js
const x = 50;
console.log(1 < x < 10);
console.log(x > 1 && x < 10);
```

Output: `true` and `false`. Always write compound range checks explicitly with `&&`.

:::predict Predict the output: `console.log("2" > "12", 2 > "12", [1] === [1]);`
It prints `true false false`. `"2" > "12"` compares characters (`"2" > "1"` is `true`). `2 > "12"` converts `"12"` to numeric `12` (`false`). `[1] === [1]` compares two distinct array references (`false`).
:::

## Browser code workbench: fix loose equality and NaN checks

Update the validator below to use strict equality (`===`), replace the broken `raw === NaN` check with `Number.isNaN(age)`, and fix the chained range check using `&&`.

```oca-lab
{
  "id": "jse-l-3-1b-comparisons",
  "type": "code",
  "lang": "javascript",
  "file": "age-gate.js",
  "title": "Fix strict equality, NaN detection, and range checks",
  "prompt": "Replace raw == \"18\" with strict === on the converted Number, replace age === NaN with Number.isNaN(age), and rewrite 18 <= age <= 120 using &&.",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "function checkAge(raw) {\n  const age = Number(raw);\n  if (age === NaN) return \"invalid\";\n  if (raw == \"18\") return \"exact boundary\";\n  if (18 <= age <= 120) return \"adult\";\n  return \"minor\";\n}",
  "hint": "Use Number.isNaN(age), age === 18, and age >= 18 && age <= 120.",
  "diagnostics": [
    {
      "match": "age\\s*===\\s*NaN",
      "why": "NaN is never strictly equal to itself. Replace age === NaN with Number.isNaN(age)."
    },
    {
      "match": "raw\\s*==\\s*[\"']18[\"']",
      "why": "Avoid loose equality on raw text. Compare the converted number using age === 18."
    }
  ],
  "tests": [
    {
      "name": "Use Number.isNaN(age)",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*Number\\.isNaN\\(\\s*age\\s*\\)\\s*\\)",
      "okMsg": "NaN is now detected reliably.",
      "failMsg": "Replace age === NaN with Number.isNaN(age)."
    },
    {
      "name": "Use strict equality age === 18",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*age\\s*===\\s*18\\s*\\)",
      "okMsg": "Strict numeric comparison replaces loose equality.",
      "failMsg": "Use age === 18 instead of raw == \"18\"."
    },
    {
      "name": "Use logical && for range check",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*age\\s*>=\\s*18\\s*&&\\s*age\\s*<=\\s*120\\s*\\)",
      "okMsg": "Range check now evaluates both bounds properly.",
      "failMsg": "Replace 18 <= age <= 120 with age >= 18 && age <= 120."
    }
  ]
}
```

## Walkthrough: Fixing the age gate and numeric sorting

Tomas converts the input string before comparing, validates against blank input and `NaN`, and checks the `18` boundary with `>=`:

```js
function ageGate(ageText) {
  const age = Number(ageText);
  if (ageText.trim() === "" || Number.isNaN(age)) {
    return "enter a number";
  }
  if (age >= 18) {
    return "adult";
  }
  return "guardian needed";
}
console.log(ageGate("18"));
console.log(ageGate("7"));
console.log(ageGate("abc"));
console.log(ageGate(""));
```

Output: `adult`, `guardian needed`, `enter a number`, and `enter a number`.

During the same audit, he discovers a related sorting bug where `seats.sort()` without a comparator orders seat numbers alphabetically as strings:

```js
const role = "admin";
console.log(role == "admin");
console.log(role === "admin");
console.log(role !== "guest");

const seats = [12, 4, 30];
console.log(seats.sort());
console.log(seats.sort((p, q) => p - q));
```

Output: `true`, `true`, `true`, `[ 12, 30, 4 ]`, and `[ 4, 12, 30 ]`. Passing `(p, q) => p-q` forces numeric ascending order.

### Why teams ban `==` and default `.sort()` on numeric lists

Two comparison bugs account for a surprising share of real-world JavaScript incidents. First, loose equality (`==`) creates surprising equivalence classes that defeat human intuition: `"" == 0` is `true`, `false == "0"` is `true`, and `[] == ""` is `true`, yet `"" == "0"` is `false`. Debugging a condition where an empty array matches `0` wastes hours. Enforcing `===` and `!==` via a linter eliminates those surprises outright because mismatched types immediately evaluate to `false`.

Second, `Array.prototype.sort()` converts elements to strings by default even when every element in the array is a `number`. A dashboard displaying `[12, 4, 30]` sorted as `[12, 30, 4]` looks subtly plausible on small test data (`[1, 2, 3]`) and breaks visibly only when two-digit numbers appear. Always supply a numeric comparator `(a, b) => a-b` for ascending order or `(a, b) => b-a` for descending order.

### Boundary testing checklist for every conditional

Off-by-one comparison bugs hide right on the border between two ranges (`>` versus `>=`, `<` versus `<=`). Whenever you write an age gate, discount tier, or quota limit, test at least three values per boundary: one below the limit, the exact limit itself, and one above the limit. For `age >= 18`, verify `17`, `18`, and `19`, plus invalid inputs like `""`, `"abc"`, and `NaN` (where every relational comparison returns `false`).

### Comparing strings case-insensitively

Remember that UTF-16 code unit ordering places all uppercase English letters (`"A"` through `"Z"`, codes 65 through 90) before lowercase letters (`"a"` through `"z"`, codes 97 through 122). As a result, `"Zebra" < "apple"` evaluates to `true`. When sorting or checking user-entered names where case should not change order, normalize both operands with `toLowerCase()` before comparing, or use `localeCompare()` for human-readable alphabetical lists.


### Review ticket: prove the age gate at its boundaries

A release review found two different failures in the same endpoint: malformed text passed an unreliable `age === NaN` test, and the chained expression `18 <= age <= 120` admitted values that were not inside the intended range. Translate the ticket into explicit cases before editing: accept numeric ages from 18 through 120 inclusive; reject blank or nonnumeric text, 17, and 121. The corrected helper makes the conversion and each decision visible.

```js
function checkAge(raw) {
  if (typeof raw !== "string" || raw.trim() === "") return "invalid";
  const age = Number(raw);
  if (Number.isNaN(age)) return "invalid";
  if (age === 18) return "exact boundary";
  if (age >= 18 && age <= 120) return "adult";
  return "minor or outside policy";
}
for (const value of ["17", "18", "45", "121", "abc", ""]) {
  console.log(value, checkAge(value));
}
```

This accepts `"18"` as the exact boundary and `"45"` as an adult. It rejects `"abc"` and the blank string as invalid, and it does not classify `"121"` as an adult. The last label is deliberately broader than `"minor"`: the range test rejects ages over 120 too, so calling every rejected number a minor would be inaccurate. If this function is used for legal eligibility, the permitted range must come from the product's actual policy; the example only demonstrates comparison mechanics.

The lab's three checks are structural, so verify behavior with a small table as well as reading the regex feedback. `age === NaN` fails because `NaN` is unequal to every value, including itself. The expression `18 <= age <= 120` first turns `18 <= age` into a boolean and then compares that boolean numerically with `120`; it does not form a range. Two comparisons joined by `&&` express both boundaries. Also test sorting independently: default `array.sort()` converts elements to strings, so `[2, 12, 100]` can become `[100, 12, 2]`; use a numeric comparator, such as `values.sort((left, right) => left < right ? -1 : left > right ? 1 : 0)`, for ascending order.

:::warning Comparison operator traps
- **Comparing numeric strings directly.** `"7" >= "18"` is `true` in character-code order. Convert first.
- **Using `x === NaN`.** Always `false`. Use `Number.isNaN(x)`.
- **Chaining `1 < x < 10`.** Always evaluates to `true`. Join two comparisons with `&&`.
- **Sorting numbers with default `.sort()`.** Default sorting converts elements to strings (`[12, 30, 4]`).
- **Comparing objects or arrays with `===`.** Compares references, not structure or values.
:::

:::exam-lens What JSE-3.1 (comparison operators) tests
Expect questions contrasting `===` and `==` on mixed types (`null`, `undefined`, `""`, `0`, `false`), predicting string versus numeric relational comparisons (`"10" < "9"` versus `"10" < 9`), spotting broken `1 < x < 10` ranges, checking object reference identity, and explaining `NaN` comparisons.
:::

## Quick recap

- Prefer `===` and `!==` over `==` and `!=` to avoid implicit coercion.
- `NaN` is never equal to itself, and all `<`, `>`, `<=`, `>=` comparisons with `NaN` return `false`.
- Two strings compare character by character in UTF-16 order; convert numeric inputs with `Number()` first.
- Objects and arrays compare by reference identity.
- Always write range checks with `&&` (for example `x > 1 && x < 10`).
