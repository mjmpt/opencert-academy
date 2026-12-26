---
id: jsa-l-3.1
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.1]
lang: en
title: "Numbers, strings, and dates in everyday scripts"
summary: "Handle numeric conversion and limits, string inspection and slicing, and date construction, formatting, and comparison safely."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-09
    expect: ["Number"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-09
    expect: ["String"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date
    title: "Date (MDN)"
    checked: 2026-12-09
    expect: ["Date"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An invoice script sums amounts that arrive as strings, formats a customer name for display, and computes a due date thirty days after issue. The total becomes a concatenated string in one branch, a sliced name cuts through a surrogate pair in a test fixture, and two dates at midnight in different zones compare unexpectedly. The ticket requires predictable conversions for numbers, index based string methods with their limits, and date creation from timestamps with explicit zone awareness.
:::

## What you need to know

### Core ideas


**Number conversion**: Number(value) converts strings, booleans, and null according to fixed rules, returning NaN when text cannot be read as a number. Arithmetic operators convert operands before computing, except that addition concatenates when either operand is a string. That exception explains totals that become text instead of sums in mixed type data. Convert explicitly before arithmetic and never trust addition with mixed types.

**Numeric limits and integers**: JavaScript numbers are double precision values, so integers beyond the safe range lose exactness and very large or small results become Infinity. Number.isSafeInteger identifies integers that arithmetic still represents exactly. Money style code must account for that boundary rather than assuming arbitrary precision integers. Check safe integer range before exact integer arithmetic in scripts.

**String length and indexing**: String length counts UTF-16 code units, and bracket indexing returns the code unit at a position rather than a user perceived character. Characters outside the basic multilingual plane occupy two code units, so naive slicing can split them. Methods such as slice operate on code unit positions and inherit that caveat. Treat string indexes as code unit positions, not grapheme positions.

### How the pieces fit together


**Common string methods**: slice extracts a substring by code unit positions, includes, startsWith, indexOf, trim, split, and replace perform everyday inspection and cleanup tasks. Immutability means each method returns a new string while the receiver stays unchanged. Chaining such methods is common because results feed directly into the next operation. Use immutable string methods in chains and keep the original value separate.

**Date construction**: A Date object represents a millisecond timestamp from the Unix epoch, created from the current time, a timestamp number, or a parsed date string. Local time getters apply the host zone, while UTC getters expose the stored instant without zone shifts. Parsing formats without a zone designator follows implementation rules that make explicit timestamps safer for storage. Store instants as timestamps and format with explicit getters for the needed zone.

**Date arithmetic**: Adding days is typically done by adjusting the day field or adding a millisecond count, while month and year arithmetic needs care at month ends. Comparing dates compares timestamps through valueOf conversion, so relational operators work on instants rather than formatted text. Formatting for display happens last, after computation on instants. Compute on timestamps and format only for presentation.

| Value kind | Watch out for | Safer tool |
|---|---|---|
| mixed addition | string concatenation | explicit Number conversion |
| large integers | precision loss | Number.isSafeInteger check |
| astral characters | two code units | code point aware iteration |
| dates in zones | local getter shifts | UTC getters or explicit zone |

### Checking your understanding

Run a conversion table exercise with the strings "10", "10px", the empty string, null, and true. For each value record Number(value), the result of adding 1 with the plus operator, and the result of subtracting 1 with the minus operator. The table reveals that plus behaves differently from other arithmetic operators when a string participates, which is the root of the invoice total bug. A parallel string exercise uses a name containing an accented character and an emoji, printing length, individual indexes, and a slice result. Observing code unit counts directly prevents later confusion when display slicing meets international text in real data.

## How it works in practice

Amounts convert explicitly with a fallback for invalid text, a name is sliced and uppercased, and a UTC date advances by thirty days before ISO formatting.

```js
const amounts = ["10", "2.5", "bad"];
let total = 0;
for (const a of amounts) { total += Number(a) || 0; }
const name = "Ada Lovelace";
const short = name.slice(0, 3).toUpperCase();
const due = new Date(Date.UTC(2026, 0, 31));
due.setUTCDate(due.getUTCDate() + 30);
console.log(total, short, due.toISOString().slice(0, 10));
```

The total is 12.5 because each string converts to a number before addition and the invalid entry contributes zero through the fallback. The sliced name shows the three code unit prefix in uppercase, demonstrating slice position semantics on plain text. The due date starts from a UTC timestamp, advances through UTC getters and setters, and prints 2026-03-02 in ISO date prefix form, avoiding host zone shifts during computation. Exam scenarios combine conversion traps, index semantics, and zone aware date math in one script, and each trap is avoided by naming the representation in use: number value, code unit index, or timestamp instant.

### Worked diagnostic: a date-only display hides the stored instant

A billing script starts with `new Date(Date.UTC(2026, 0, 31))`, adds 30 days through `setUTCDate`, and prints the ISO date prefix. The result is `2026-03-02`, because January has 31 days and the arithmetic advances the timestamp through UTC calendar fields. A separate local getter can display a different calendar date if the host timezone is behind UTC; that does not mean the stored instant changed. For a stable audit value, preserve the timestamp or ISO representation and format with an explicit zone for the user interface. Also convert amount strings with `Number` before adding, because `+` can concatenate when one operand is text. Keep numeric conversion and date-zone reasoning as separate checks in the incident record.

:::predict The UTC date begins at 2026-01-31, advances with `setUTCDate(getUTCDate() + 30)`, and its ISO prefix becomes `2026-03-02`. Why should a host-local display not be used to dispute that result?
The stored instant and UTC arithmetic determine the ISO value; local getters apply the host timezone and can show another calendar date. Preserve the timestamp and format using an explicitly selected zone. Separately, convert numeric text before addition so string concatenation cannot alter totals.
:::

```oca-lab
{
  "id": "jsa-l-3-1-validate-number-and-utc-date-evidence",
  "type": "branch",
  "title": "Validate numeric input and UTC date evidence",
  "prompt": "Separate text conversion from date-zone presentation.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A billing row contains the text amount 10px. `Number(amount)` is `NaN`, and `amount + 1` produces the text 10px1. Which handling preserves a numeric total without silently accepting a partial parse?",
      "choices": [
        {"label": "Use `parseInt(amount, 10)` and accept `10` as the complete amount.", "verdict": "avoid", "outcome": "A prefix parse can accept malformed input and conceal the invalid suffix.", "explain": "Validate the whole conversion result before aggregation."},
        {"label": "Convert with `Number`, check `Number.isFinite`, and reject or explicitly handle invalid input before summing.", "verdict": "best", "outcome": "The row is recognized as invalid rather than concatenated or partly accepted.", "explain": "`+` concatenates when text participates, and `Number` returns NaN for that text.", "next": "second"},
        {"label": "Add the text directly and convert the final concatenated string later.", "verdict": "avoid", "outcome": "The intermediate result is text and may not represent the intended amount.", "explain": "Convert and validate each input before arithmetic."}
      ]
    },
    "second": {
      "prompt": "The report also starts from `new Date(Date.UTC(2026, 0, 31))` and adds 30 calendar days with UTC methods. What should the expected ISO date prefix be?",
      "choices": [
        {"label": "2026-03-02, then format separately for any explicitly chosen local zone.", "verdict": "best", "outcome": "UTC calendar arithmetic advances the instant to March 2, 2026.", "explain": "Local display getters can show a different date without changing the stored timestamp."},
        {"label": "`2026-02-30`, because adding 30 days keeps the same month.", "verdict": "avoid", "outcome": "Date arithmetic normalizes across month boundaries.", "explain": "January has 31 days; the UTC result is in March."},
        {"label": "The date is unknown until the host's local timezone is checked.", "verdict": "avoid", "outcome": "The ISO representation is UTC and does not depend on host-local formatting.", "explain": "Keep instant calculation separate from user-facing zone display."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Adding strings and expecting numeric sums.** The plus operator concatenates when a string participates, so convert first.
- **Summing invalid numeric text without a fallback.** Number conversion yields NaN, and NaN then poisons every later total.
- **Assuming string indexes count visible characters.** Indexes count UTF-16 code units, so astral characters occupy two positions.
- **Parsing zone free date strings for storage.** Local interpretation shifts instants between hosts, while timestamps stay absolute.
- **Comparing formatted date text.** Relational comparison works on timestamps, so format only after computing differences.
:::

:::exam-lens Exam focus
- Predict plus and minus results for mixed string and number operands.
- State Number conversion outcomes for invalid text, empty text, null, and booleans.
- Explain code unit indexing for slice and bracket access on strings.
- Compute date offsets on timestamps with UTC methods and format results last.
:::

## Summary

- **Number conversion**: Convert explicitly before arithmetic and never trust addition with mixed types.
- **Numeric limits and integers**: Check safe integer range before exact integer arithmetic in scripts.
- **String length and indexing**: Treat string indexes as code unit positions, not grapheme positions.
- **Common string methods**: Use immutable string methods in chains and keep the original value separate.
- **Date construction**: Store instants as timestamps and format with explicit getters for the needed zone.
- **Date arithmetic**: Compute on timestamps and format only for presentation.
