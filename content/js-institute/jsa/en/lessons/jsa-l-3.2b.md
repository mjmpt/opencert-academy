---
id: jsa-l-3.2b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.2]
lang: en
title: "Math utilities, rounding, and numeric edge cases"
summary: "Use Math rounding and range helpers correctly, generate bounded random values, and recognise NaN, Infinity, and precision behaviour."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math
    title: "Math (MDN)"
    checked: 2026-12-09
    expect: ["Math"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-09
    expect: ["Number"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-09
    expect: ["String"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A pricing script rounds currency amounts, clamps a discount percentage into a permitted range, and picks a random coupon index. The first version rounds halves toward positive infinity where finance expects half away from zero handling in review notes. A random index occasionally equals the array length and selects undefined. A search routine then produces NaN comparisons that never match. The ticket asks for precise Math choices, bounded random formulas, and explicit NaN handling.
:::

## What you need to know

### Core ideas


**Rounding methods**: Math.round returns the nearest integer with halves rounding toward positive infinity, while Math.floor moves toward negative infinity, Math.ceil toward positive infinity, and Math.trunc toward zero. Selecting a rounding method is selecting a direction rule for negative values as well as for halves. Currency display usually rounds the absolute value and reapplies the sign deliberately. Choose each rounding method by its direction and half rule.

**Precision formatting**: toFixed formats a number with a chosen count of decimal digits by converting to a string after decimal rounding. Returning that string into arithmetic causes concatenation or reconversion traps, so formatting belongs at display time. toPrecision controls significant digits for measurement style output with similar string results. Format with toFixed last and keep numbers numeric during computation.

**Range and sign helpers**: Math.min and Math.max support clamping patterns such as bounding a percentage between 0 and 100. Math.abs supports absolute value rounding workflows, and Math.sign reports positive, negative, or zero direction. Composing these helpers expresses range rules without hand written branches. Compose min, max, and abs for clamping and direction checks.

### How the pieces fit together


**Random generation**: Math.random returns a pseudo random value in the interval from 0 inclusive to 1 exclusive. Integer selection up to an exclusive bound uses Math.floor(Math.random()*count), which cannot reach count itself. Multiplying by count with a rounding method can overflow the final index, which explains occasional undefined selections. Generate indexes with floor so the exclusive bound is respected.

**NaN behaviour**: NaN results from invalid numeric operations and conversion failures, and every comparison involving NaN is false, including equality with itself. Number.isNaN tests strictly for the NaN value without coercion surprises. Loops and searches must handle NaN explicitly or they silently skip matching rows. Test NaN with Number.isNaN and handle it as its own case.

**Infinity and safe range**: Division by zero yields Infinity with a sign in floating point arithmetic, and overflow beyond the representable range also becomes Infinity. Integer arithmetic stays exact only inside the safe integer range. Scripts that branch on magnitude should check finiteness before formatting or indexing. Check Number.isFinite before display or index calculations.

| Helper | Negative input behaviour | Returns |
|---|---|---|
| Math.round | halves toward positive infinity | integer number |
| Math.floor | toward negative infinity | integer number |
| Math.ceil | toward positive infinity | integer number |
| Math.trunc | toward zero | integer number |
| Number.isNaN | true only for NaN | boolean |

### Checking your understanding

Tabulate Math.round, Math.floor, Math.ceil, and Math.trunc for the values 1.5, negative 1.5, 1.9, and negative 1.1 before running any code. Predicting the table exposes the half and direction rules that prose descriptions blur. Next, run a loop that picks random indexes from a small array a thousand times and counts any undefined selections under both the floor formula and a round based formula. The floor formula produces none, while the round formula occasionally produces the out of range index. Observing that distribution once cements the exclusive bound reasoning. A final check formats a computed total with toFixed and then attempts arithmetic on the formatted string to demonstrate why formatting stays at display time in production code.

For deterministic index tests, let the picker accept a random source with `Math.random` as its default. A test source returning 0 selects index 0; one returning a value just below 1 selects the last valid index. Test an empty array as a separate contract because no valid index exists. This isolates the inclusive and exclusive bounds from the randomness itself, and makes a regression repeatable without changing production behavior.

## How it works in practice

The script contrasts rounding directions for a negative half, clamps a percentage, detects NaN from bad text, and selects a coupon with a floor based index.

```js
const clampPct = (v) => Math.min(100, Math.max(0, v));
const pick = (arr) => arr[Math.floor(Math.random()*arr.length)];
console.log(Math.round(-1.5), Math.floor(-1.5), Math.ceil(-1.5));
console.log(clampPct(120), Number.isNaN(Number("bad")));
const coupons = ["A", "B", "C"];
console.log(typeof pick(coupons), pick(coupons) !== undefined);
```

Rounding negative one point five gives negative one for round, negative two for floor, and negative one for ceil, which proves that direction rules differ beyond the familiar half case. The clamp helper bounds 120 to 100 by composing max and min in the correct order. Number.isNaN on a failed conversion returns true, giving the validation branch a reliable test. The random picker multiplies by array length and floors, so indexes stay within 0 to 2 for a three item array and never select past the end. Exam scenarios combine rounding direction, exclusive random bounds, and NaN propagation, and each is settled by naming the helper contract precisely.

### Diagnostic follow-up

A coupon picker returns `undefined` intermittently even though the input contains three coupons. Inspect the random-index formula and the runtime length used at selection time. `Math.floor(Math.random() * length)` stays below the positive array length because `Math.random()` is less than 1; directly multiplying and rounding can produce the length itself. Also check the empty-array case, where no index is valid, and validate converted numbers with `Number.isNaN` before comparisons. Do not repair a NaN comparison by changing the random source; the failures come from separate input and boundary contracts.

:::predict A three-coupon picker sometimes returns `undefined`. What formula and edge cases should the review check?
Use `Math.floor(Math.random() * arr.length)` for a non-empty array, since the random value is less than 1. Handle an empty array explicitly, and validate numeric conversions with `Number.isNaN` before comparison. Do not round the scaled index.
:::

:::warning Common pitfalls
- **Using round for every rounding need.** Floor, ceil, and trunc differ on negatives and halves, so the direction rule must be chosen.
- **Selecting random indexes with round.** Rounding can produce the length value itself, selecting undefined past the end.
- **Arithmetic on toFixed results.** toFixed returns a string, so later addition concatenates unless converted back deliberately.
- **Comparing values with NaN directly.** All NaN comparisons are false, so Number.isNaN is the reliable test.
- **Ignoring Infinity from overflow or division by zero.** Formatting and indexing Infinity produce nonsense downstream.
:::

:::exam-lens Exam focus
- Predict Math.round, floor, ceil, and trunc results for negative halves and fractions.
- Build a clamp expression with Math.min and Math.max for a bounded percentage.
- Generate a random integer index that respects an exclusive upper bound.
- Detect NaN and non finite values with Number.isNaN and Number.isFinite.
:::

## Summary

- **Rounding methods**: Choose each rounding method by its direction and half rule.
- **Precision formatting**: Format with toFixed last and keep numbers numeric during computation.
- **Range and sign helpers**: Compose min, max, and abs for clamping and direction checks.
- **Random generation**: Generate indexes with floor so the exclusive bound is respected.
- **NaN behaviour**: Test NaN with Number.isNaN and handle it as its own case.
- **Infinity and safe range**: Check Number.isFinite before display or index calculations.
