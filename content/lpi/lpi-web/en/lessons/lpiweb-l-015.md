---
id: lpiweb-l-015
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-034.2
lang: en
title: Model a service inventory with JavaScript values
summary: Choose and convert JavaScript values while keeping a maintenance inventory consistent.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
  title: Grammar and types (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - JavaScript has five kinds of variable declarations
  - Seven data types that are primitives
  - parseInt only returns whole numbers
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
  title: Array (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - Reflects the number of elements in an array
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
  title: Object (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - Object.keys()
  - own enumerable string properties
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A small hosting provider is replacing a spreadsheet used during planned maintenance. The spreadsheet mixes server names, availability flags, port numbers, and notes in loosely structured cells. A web page will display the records and calculate how many systems are ready for a change window. The developer needs predictable JavaScript values so that a displayed count is not accidentally concatenated with text and a missing note is not confused with an intentional blank.
:::

## What you need to know

### Variables describe changing bindings

A variable name refers to a value. Use `const` when the binding will not be reassigned, and `let` when later code must bind that name to another value. Both are block scoped. `const` does not freeze an object or array. It prevents assigning a different value to the binding, while the referenced collection can still be changed. This distinction matters when a maintenance list is updated in place.

`var` is function scoped and has older hoisting behavior. New code is easier to reason about when it uses `const` by default and `let` for intentional reassignment. Declare variables before using them. A variable declared without an initial value is `undefined`, which is different from `null`, an explicit value often used to mean that no value is currently present.

### Primitives and objects

JavaScript has primitive values such as Boolean, null, undefined, Number, BigInt, String, and Symbol. For introductory web work, the common values are Boolean, Number, String, null, and undefined. Objects are a separate category. Arrays are objects designed for ordered indexed entries. Plain objects group named properties, such as a host name with its status and maintenance window.

Use a Boolean for a true-or-false state. Use a Number for a measured count, port, or duration. Use a String for labels and identifiers. Keep identifiers as strings if arithmetic is not meaningful. For instance, a value like `"0084"` may be a ticket number whose leading zeroes matter. Converting it to a number would lose that formatting.

An array is suitable for a sequence whose order matters. An object is suitable for the properties of one record. A useful inventory can therefore be an array of objects. Each record then has a clear place for the hostname, whether it is ready, and the planned port. Avoid parallel arrays, such as one array of names and a second of flags. Their positions can drift apart after insertion or deletion.

### Conversion and comparison

HTML form controls commonly expose text. A text value that looks numeric remains a string until your code converts it. The `+` operator can add numbers, but it can also join a string and a number. For example, `"4" + 2` produces the string `"42"`. The subtraction operator converts numeric strings, but relying on surprising implicit conversions makes code difficult to review.

Use `Number(value)` when the complete value should represent a number. Check the result with `Number.isFinite` if the input may be invalid. Use `parseInt(value, 10)` when an integer prefix is intended, and include the radix. `parseInt` returns whole numbers, so it is not suitable for preserving decimals. For a strict count, validate that the input is finite and integral before accepting it.

Use strict equality, `===` and `!==`, for comparisons in ordinary application code. It compares values without first converting unlike types. Thus the number `4` and string `"4"` are different. This exposes data quality issues instead of silently treating them as identical. Truthiness is useful for simple branches, but it can blur distinctions: `0`, empty string, `null`, and `undefined` are all falsy. If zero is a valid count, test explicitly for the condition you mean.

### Arrays and object properties

Array indexes start at zero. An array's `length` reflects its highest index plus one, and adding or removing entries changes the sequence. Methods such as `push` add an item at the end. `for...of` iterates values in sequence, which is often the clearest way to inspect inventory records. The `for...in` statement iterates property names, so it is generally the wrong tool for reading array values.

Object properties are accessed with dot notation when the property name is known, as in `host.status`. Bracket notation accepts an expression, which is helpful when a property name comes from a variable. Reading a property that does not exist yields `undefined`. Check property names carefully because a misspelling can look like an absent value rather than producing a syntax error.

## How it works in practice

A change coordinator provides a JSON-like set of records to a browser page. Start with a consistent shape, then convert and validate any values that originate as text. The following example is ordinary JavaScript and can run in a browser console or Node.js:

```js
const hosts = [
  { name: "edge-01", ready: true, port: 8443, note: null },
  { name: "edge-02", ready: false, port: 8443, note: "awaiting backup" },
];

let readyCount = 0;
for (const host of hosts) {
  if (host.ready === true) {
    readyCount += 1;
  }
}

const rawLimit = "2";
const limit = Number(rawLimit);
if (!Number.isFinite(limit) || !Number.isInteger(limit)) {
  throw new TypeError("Limit must be a whole number");
}

const display = `Ready: ${readyCount} of ${hosts.length}`;
console.log(display);
console.log(hosts[0].note === null);
```

The array contains two objects. Each object has the same properties, so rendering code can handle every record in the same way. The `readyCount` binding uses `let` because the loop increments it. The record collection uses `const` because the name continues to refer to the same array, even though its contents could be modified.

The explicit check `host.ready === true` requires a Boolean true value. If source data unexpectedly supplies the string `"true"`, the check does not pass. That is desirable when the data contract says readiness is Boolean. If input is untrusted or comes from an API, validate the shape at the boundary rather than letting malformed values travel through the page.

The text limit is converted with `Number`. Validation rejects values such as `"two"`, an empty string after appropriate trimming policy, or a decimal when the requirement is a whole count. A production form should also enforce a domain-specific range. The example focuses on type and integer validation; it does not imply a universal permitted limit.

The final lines make two different display decisions. A template literal creates readable text from values without using `+` to mix types. The note check distinguishes explicit `null` from a typo that would produce `undefined`. If the user interface needs to show a blank for both cases, make that choice at the presentation boundary while retaining the distinction in the underlying record.

### Choosing a structure

| Need | Suitable value | Reason |
|---|---|---|
| Ordered maintenance records | Array of objects | Keeps each record together and preserves order |
| One host's named fields | Object | Names express the meaning of each value |
| Readiness state | Boolean | Conditions can test the state directly |
| Port or count | Number | Numeric operations and range checks are possible |
| Host label or ticket ID | String | Preserves textual identity and formatting |
| Explicitly absent note | `null` | Signals an intentional empty value |

When a record is updated, decide whether to mutate the existing object or build a replacement. Either can work in a small script, but predictable changes are easier to inspect when one operation updates one field. Avoid changing a collection in several unrelated places. A function can centralize a conversion or validation rule, reducing the chance that one form path accepts a value another rejects.

### Worked diagnostic: a text value changes the count display

The maintenance page has two host records, one ready host, and a text limit of `"2"`. The status shows `Ready: 1 of 2`, while a later sum using `readyCount + rawLimit` produces `"12"`. The evidence points to two representations: the record's readiness is a Boolean, and the form limit is a String until converted. Convert the complete limit with `Number`, reject non-finite or non-integral values for a whole-count field, and keep the display template explicit. Also inspect `note`: the first record stores `null`, whereas a misspelled property would yield `undefined`. Do not collapse those states in the data model just because the user interface eventually renders both as blank.

:::predict Two hosts contain one Boolean `ready: true`; the form supplies the text `"2"`. `readyCount + rawLimit` displays `"12"`, but the intended arithmetic is 3. What should be checked and converted?
Confirm that the limit contract is a whole-number count, convert the full text with `Number`, and validate it with `Number.isFinite` and `Number.isInteger` before addition. Keep readiness as a Boolean and use a template literal for display. The concatenated result shows that the raw form value remained a string.
:::

:::warning Common pitfalls
- **Using `+` with an unconverted form value.** The result may be concatenated text. Convert deliberately, then validate the numeric result.
- **Assuming `const` makes an array immutable.** It only fixes the binding. Use an immutable update pattern if the surrounding application requires one.
- **Using a truthiness test for a value where zero is valid.** Compare against the intended condition explicitly.
- **Treating `null` and `undefined` as interchangeable.** Decide whether the value is intentionally empty or missing due to an absent property.
- **Using `for...in` to read array entries.** It yields property names. Use `for...of` for the values.
- **Keeping associated fields in separate arrays.** Store each record as an object inside one array so indexes cannot become misaligned.
:::

:::exam-lens Exam focus
- Distinguish primitive values from object values and select a suitable type for a field.
- Explain what `const` protects and what it does not protect.
- Recognize when conversion is required before arithmetic or comparison.
- Choose arrays for ordered collections and objects for named properties.
- Predict the behavior of strict comparisons, indexes, and basic array iteration.
:::

## Summary

- JavaScript bindings can point to values of different types during execution.
- `const` prevents reassignment of a binding, while referenced arrays and objects can still change.
- Convert text deliberately and validate values before using them as counts or measurements.
- Use arrays for ordered records and objects for the named fields within each record.
- Strict comparisons make type differences visible during review.
