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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The booking site has an age gate: customers under 18 need a guardian's name. A bug report says that a customer who typed `18` in the age box was treated as a minor, and that another one who typed `7` was allowed through, although 7 is below 18. Both come from the comparison operators working on text. Tomas must write comparisons that always give the intended answer, and he must know what each operator does with different types.

## What you need to know

### The comparison operators

A **comparison operator** compares two values and returns a boolean: `true` or `false`. The result is used by `if`, loops and the logical operators.

| Operator | Meaning | Example | Result |
|---|---|---|---|
| `===` | Strictly equal | `3 === 3` | `true` |
| `!==` | Strictly not equal | `3 !== "3"` | `true` |
| `==` | Loosely equal | `3 == "3"` | `true` |
| `!=` | Loosely not equal | `3 != "3"` | `false` |
| `<` | Less than | `2 < 5` | `true` |
| `>` | Greater than | `2 > 5` | `false` |
| `<=` | Less than or equal | `5 <= 5` | `true` |
| `>=` | Greater than or equal | `4 >= 5` | `false` |

### Strict equality

The strict equality operator `===` returns `true` only if both operands have the same type and the same value. It does no conversion. Its partner `!==` is the strict inequality. For this reason `===` and `!==` are the default choice in modern JavaScript code.

```js
console.log(1 === 1);
console.log(1 === "1");
console.log("a" === "a");
console.log(true === 1);
console.log(null === undefined);
console.log(NaN === NaN);
```

The output is `true`, `false`, `true`, `false`, `false` and `false`. Even `true === 1` is `false`, since a boolean and a number differ in type. `NaN` is the one value that is not strictly equal to itself.

### Loose equality

The loose operator `==` first converts the operands to a common type if their types differ, and then compares. That is the origin of many surprises. Its rules are long, but a few cases are enough for the exam.

```js
console.log(1 == "1");
console.log(0 == false);
console.log("" == 0);
console.log(null == undefined);
console.log(null == 0);
console.log([] == false);
```

The output is `true`, `true`, `true`, `true`, `false` and `true`. The pair `null == undefined` is `true`, and `null` does not loosely equal any other value, which is why `null == 0` is `false`. Because loose equality has so many special cases, teams usually ban it, or allow it only for the comparison `value == null`, which checks `null` and `undefined` at once.

### Relational operators on numbers

The operators `<`, `>`, `<=` and `>=` compare numbers by value. The comparison with `NaN` is always `false`, in both directions.

```js
console.log(5 > 3);
console.log(5 >= 5);
console.log(NaN < 1);
console.log(NaN >= 1);
```

The output is `true`, `true`, `false` and `false`. This means that `!(a < b)` is not always the same as `a >= b`. When `NaN` can occur, check it first.

### Relational operators on strings

When both operands are strings, JavaScript compares them **one character at a time**, using the character codes. Digits sort before capital letters, and capital letters sort before small letters.

```js
console.log("apple" < "banana");
console.log("Zebra" < "apple");
console.log("10" < "9");
console.log("10" < 9);
console.log("abc" < "abcd");
```

The output is `true`, `true`, `true`, `false` and `true`. Capital `Z` sorts before small `a`, so `"Zebra" < "apple"` is true. The text `"10" < "9"` is true because the first characters `"1"` and `"9"` decide it. When one side is a number, the text is converted: `"10" < 9` is `false`, because `10 < 9` is false. A shorter string that is the start of a longer one is smaller.

This is exactly the age-gate bug. The age box gives text. Comparing `"7" >= "18"` is a string comparison, in which `"7"` is greater than `"1"`, so the minor was let through.

### Comparing objects and arrays

Objects and arrays are compared by **identity**, not by content. Two separate objects with the same properties are not equal, and neither are two arrays with the same elements. Only a name that points to the very same object is equal to itself.

```js
const a = { id: 1 };
const b = { id: 1 };
const c = a;
console.log(a === b);
console.log(a === c);
console.log([1, 2] === [1, 2]);
```

The output is `false`, `true` and `false`. To compare content, compare the properties one by one.

### Chaining comparisons does not work as in maths

The expression `1 < x < 10` does not mean "x is between 1 and 10". It is evaluated from left to right: `1 < x` gives a boolean, and that boolean is converted to `0` or `1` and compared with `10`. The result is always `true`. Write both parts and join them with the logical AND: `x > 1 && x < 10`.

```js
const x = 50;
console.log(1 < x < 10);
console.log(x > 1 && x < 10);
```

The output is `true` and `false`.

## How it works in practice

Tomas fixes the age gate. He converts the text to a number and validates it, then compares with `>=`.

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

The output is `adult`, `guardian needed`, `enter a number` and `enter a number`. The value `18` is accepted because `>=` includes the boundary. The text `7` is below 18 because the comparison is now numeric.

Then he reviews all the comparisons in the booking module with the table of operators beside him. He finds three more problems and fixes them.

```js
const role = "admin";
console.log(role == "admin");
console.log(role === "admin");
console.log(role !== "guest");

const seats = [12, 4, 30];
console.log(seats.sort());
console.log(seats.sort((p, q) => p-q));
```

The first three lines print `true`, `true` and `true`, and the strict versions go into the code. The default `sort()` compares elements as **strings**, so the numbers come out as `[ 12, 30, 4 ]`. The sort with a comparison function, `(p, q) => p-q`, orders them numerically as `[ 4, 12, 30 ]`. The bug with the seat list was the same family as the age-gate bug: text order used on numbers.

## Common pitfalls

- **Comparing form text as if it were a number.** `"7" >= "18"` is a string comparison. Convert with `Number()` first.
- **Using `==` and trusting the result.** It converts types in surprising ways. Use `===`.
- **Testing `x === NaN`.** It is always false. Use `Number.isNaN(x)`.
- **Comparing objects or arrays with `===`.** Different objects are never equal, whatever their content.
- **Writing `1 < x < 10`.** It is always true. Use `x > 1 && x < 10`.
- **Sorting numbers without a comparison function.** The default order is alphabetical.

## Exam focus

- Predict results of `==` and `===` for mixed types, `null`, `undefined` and `NaN`.
- Know how strings are compared and why `"10" < "9"` is true.
- Choose `>=` or `>` correctly for boundary cases.
- Explain why two objects with equal content are not `===`.
- Write a correct range check with `&&`.

## Summary

- Comparison operators return `true` or `false`.
- `===` and `!==` compare type and value. `==` and `!=` convert types first. Prefer the strict forms.
- `NaN` is not equal to anything, including itself, and every relational comparison with it is `false`.
- Strings compare character by character. A string against a number is converted to numbers.
- Objects and arrays compare by identity.
- Chained comparisons need `&&`.
