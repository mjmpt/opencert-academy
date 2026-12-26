---
id: jsa-l-3.3
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.3]
lang: en
title: "Regular expressions with RegExp literals and constructors"
summary: "Build patterns with literals and the RegExp constructor, use flags deliberately, test and extract matches, and manage lastIndex state."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp
    title: "RegExp (MDN)"
    checked: 2026-12-09
    expect: ["regular expression"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-09
    expect: ["String"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/match
    title: "String.prototype.match() (MDN)"
    checked: 2026-12-09
    expect: ["match()"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A log validator checks identifiers that must start with a letter and continue with letters, digits, or underscores. A pattern built from user supplied text breaks when the text contains slashes, and a global test in a loop alternates between true and false for the same input. The validator also needs the matched portion and its position, not merely a boolean. The ticket asks for correct pattern construction, flag selection, match extraction, and state handling for global expressions.
:::

## What you need to know

### Core ideas


**Literals versus constructor**: A regular expression literal such as /abc/ compiles a pattern written in source text, while new RegExp(pattern, flags) builds a pattern from a runtime string. Dynamic input therefore belongs in the constructor form, with escaping handled for literal text. Choosing the form is deciding whether the pattern is fixed source or computed data. Use literals for fixed patterns and the constructor for runtime patterns.

**Pattern building blocks**: Character classes such as [a-z] group alternatives at one position, quantifiers such as +, *, ?, and {2,4} control repetition, and anchors ^ and $ pin matches to text bounds. Dot matches any character except line terminators unless the s flag is set. Composing those blocks expresses the identifier rule directly. Build patterns from classes, quantifiers, and anchors deliberately.

**Flags**: Flags modify matching: g enables global search across the string, i ignores case, m changes line anchors, s lets dot cross lines, u enables unicode aware handling, and y sticks matches at lastIndex. Flags are part of the expression value and affect method behaviour, especially global state. Stating flags per task prevents alternating results in loops. Choose flags by task need and state their method side effects.

### How the pieces fit together


**test and exec**: RegExp test returns a boolean answer for whether a match exists, while exec returns match details including index and capture groups or null. With the global flag, both resume from lastIndex and update it, which causes alternating loop results on repeated calls. Resetting lastIndex or avoiding global state fixes loop validators. Use test for booleans and exec for details while watching lastIndex.

**Capture groups**: Parentheses create capture groups whose matched text exec returns in a result array after the full match. Non capturing groups written (?:...) group without storing a capture slot. Group numbering follows opening parenthesis order, which matters when extraction indexes are predicted in exercises. Predict capture positions from opening parenthesis order.

**Escaping in runtime patterns**: Constructing a pattern from arbitrary text requires escaping regular expression metacharacters or the text will be interpreted as pattern syntax. Slashes need no escaping in constructor strings, while literals require care around the delimiter. Dynamic patterns built without escaping are a common source of surprising matches and errors. Escape literal text before using it as a runtime pattern.

| Tool | Result | Global state effect |
|---|---|---|
| test | boolean | advances lastIndex when global |
| exec | match array or null | advances lastIndex when global |
| literal /x/g | RegExp value | carries lastIndex across calls |
| new RegExp(str) | RegExp from data | same flag rules |

### Checking your understanding

Write the identifier pattern in stages and test each stage against a small corpus before adding the next element. Start with a single allowed character class, then add the leading letter requirement, then add the repetition quantifier, and finally add anchors. Logging which corpus entries each stage accepts shows exactly which block enforces which rule. A second exercise calls a global test three times on the same valid input and prints lastIndex after each call. Observing the alternating true and false pattern, then fixing it by resetting lastIndex or dropping the global flag for validation, turns a notorious trap into a named mechanism that can be recognised in scenario code on sight.

When an `exec` loop reaches the end of `a12 b34`, the final call returns null and resets a global expression's `lastIndex`. If another caller reuses the same expression before the loop finishes, that shared state can change the next match position. Keep extraction state local to one operation, and keep boolean validators non-global. A repeated-input test catches both the stale-index defect and accidental cross-request sharing.

## How it works in practice

Anchors and a character class validate identifiers, then a global pattern repeatedly executes over the text logging each match text and position.

```js
const idPattern = /^[A-Za-z][A-Za-z0-9_]*$/;
console.log(idPattern.test("user_42"), idPattern.test("2user"));
const globalPattern = /[0-9]+/g;
const text = "a12 b34";
let match;
while ((match = globalPattern.exec(text)) !== null) {
  console.log(match[0], match.index);
}
```

The identifier test accepts user_42 and rejects 2user because the anchored pattern demands a leading letter before the allowed continuation characters. The exec loop advances through the string by the global lastIndex rule, logging 12 at index 1 and 34 at index 4. Without the global flag the same loop would repeat the first match forever, while a global test in a validation loop would alternate results through leftover lastIndex state. Exam questions probe construction form, anchor meaning, flag effects, and extraction details as separate decisions, and naming lastIndex behaviour settles the loop traps that prose alone misses.

### Diagnostic follow-up

The same global expression returns false on the second `.test()` call for the same valid identifier. Inspect the regex flags and `lastIndex`; global and sticky expressions are stateful across tests. For a boolean validator, remove the `g` flag or reset `lastIndex` before each test. For extraction, keep the global flag and iterate with `exec`, observing each match and index until it returns null. Do not share one global validator across requests without resetting its state, because the next result can depend on the previous call.

:::predict A global identifier pattern accepts a value once, then rejects the same value on the next `.test()` call. What state should be checked?
Inspect `lastIndex` and the `g` or `y` flag. Remove stateful flags for boolean validation or reset `lastIndex`; retain global iteration for extraction with `exec` until null. Test repeated calls with the same valid input.
:::

:::warning Common pitfalls
- **Building patterns from raw user text without escaping.** Metacharacters in the text become pattern syntax and change matching behaviour.
- **Using a global expression for repeated validation tests.** lastIndex carryover makes identical inputs alternate between pass and fail.
- **Forgetting anchors in whole string validation.** An unanchored pattern finds a valid substring inside invalid text.
- **Expecting dot to match line breaks by default.** Dot excludes line terminators unless the s flag is present.
- **Counting capture groups without checking parenthesis order.** Result indexes follow opening order, including nested groups.
:::

:::exam-lens Exam focus
- Choose literal versus constructor form based on whether the pattern is fixed or computed.
- Predict test and exec results with anchors, classes, quantifiers, and flags.
- Explain lastIndex advancement for global and sticky expressions in loops.
- Extract full matches and capture groups with their indexes from exec results.
:::

## Summary

- **Literals versus constructor**: Use literals for fixed patterns and the constructor for runtime patterns.
- **Pattern building blocks**: Build patterns from classes, quantifiers, and anchors deliberately.
- **Flags**: Choose flags by task need and state their method side effects.
- **test and exec**: Use test for booleans and exec for details while watching lastIndex.
- **Capture groups**: Predict capture positions from opening parenthesis order.
- **Escaping in runtime patterns**: Escape literal text before using it as a runtime pattern.
