---
id: jsa-l-3.1b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.1]
lang: en
title: "Arrays with functional methods, plus Sets and Maps"
summary: "Transform and aggregate arrays with map, filter, and reduce, deduplicate with Set, and store keyed data with Map in insertion order."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/map
    title: "Array.prototype.map() (MDN)"
    checked: 2026-12-09
    expect: ["map()"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/reduce
    title: "Array.prototype.reduce() (MDN)"
    checked: 2026-12-09
    expect: ["reduce()"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Set
    title: "Set (MDN)"
    checked: 2026-12-09
    expect: ["Set"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Map
    title: "Map (MDN)"
    checked: 2026-12-09
    expect: ["Map"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A sales report must keep only paid invoices, compute each taxed total, and sum the result. Nested loops work but are hard to review, and a first functional rewrite mutates the source array during filtering. A separate customer list contains duplicates that must collapse while keeping names intact, and lookup code repeatedly scans an array of objects by identifier. The ticket asks for a functional pipeline over arrays, a Set for uniqueness, and a Map for keyed access with predictable iteration.
:::

## What you need to know

### Core ideas


**map transformations**: Array map builds a new array by applying a callback to each element and collecting return values. It does not modify the receiver array, which makes pipelines reviewable because each stage produces a fresh value. Callbacks receive value, index, and array arguments in that order. Use map to derive a new array without mutating the source.

**filter selection**: Array filter keeps elements for which the callback returns a truthy value, producing a shorter new array. Selection callbacks express predicates such as paid status or amount thresholds directly. Like map, filter leaves the source unchanged, so stages compose without hidden mutation. Use filter to select elements by a stated predicate.

**reduce aggregation**: Array reduce folds elements into one accumulator value using a callback and an initial value. Summation is the common case, yet reduce also builds objects and grouped structures when the accumulator starts empty. An explicit initial value defines behaviour for empty arrays and prevents accidental string accumulation from the first element. Supply an initial accumulator value and state the folded result type.

### How the pieces fit together


**find, some, and every**: find returns the first matching element or undefined, some reports whether any element matches, and every reports whether all elements match. Each answers a different question, so choosing among them is a matter of matching the question wording. They stop early when the answer is decided, unlike full transformations. Match find, some, and every to first, any, and all questions.

**Set uniqueness and membership**: A Set stores unique values with SameValueZero equality, so duplicates collapse during construction or addition. Membership tests with has run in average constant time rather than a linear scan. Iteration follows insertion order for values first added to the set. Use Set for deduplication and fast membership questions.

**Map keyed storage**: A Map stores key and value pairs with keys of any type, preserving insertion order during iteration. Unlike plain objects, numeric and string keys remain distinct, and get returns undefined for absent keys while has distinguishes stored undefined values. Maps suit data derived lookups where scans would otherwise repeat. Use Map when key types vary or insertion order must be kept.

| Method or type | Returns | Mutates source |
|---|---|---|
| map | new transformed array | no |
| filter | new selected array | no |
| reduce | one accumulator value | no |
| Set has | boolean membership | no |
| Map get | stored value or undefined | no |

### Checking your understanding

Rewrite a nested loop report twice, first with separate filter, map, and reduce statements, then with the same operations chained in one expression. Compare readability and intermediate values by logging each stage in the separated version. The separated version reveals which stage the original loop mixed together, usually selection and transformation. A second exercise builds a Map from array objects and then performs lookups with a numeric key, a string key, and a missing key, recording has and get results separately. That contrast between has and get for stored undefined values is a frequent exam trap, and observing it once prevents later confusion in validation code.

## How it works in practice

The pipeline filters paid invoices, maps taxed amounts, reduces to a total, deduplicates names through a Set, and indexes invoices in a Map by numeric identifier.

```js
const invoices = [
  { id: 1, paid: true, amount: 100 },
  { id: 2, paid: false, amount: 50 },
  { id: 3, paid: true, amount: 25 }
];
const taxed = invoices.filter((i) => i.paid).map((i) => i.amount*1.2);
const total = taxed.reduce((sum, v) => sum+v, 0);
const names = ["Ada", "Ada", "Lin"];
const unique = [...new Set(names)];
const byId = new Map(invoices.map((i) => [i.id, i]));
console.log(total, unique, byId.get(3).amount, byId.has(9));
```

Filtering keeps amounts 100 and 25, mapping applies the tax factor to produce 120 and 30, and reducing with an initial zero yields 150. Spreading a Set of names into an array deduplicates while keeping first insertion order, giving Ada and Lin. The Map stores numeric keys as numbers, so get(3) returns the third invoice while a string key lookup would miss, and has(9) reports false for the absent identifier. Exam questions test pipeline order, initial accumulator effects, callback argument slices, and the type strictness difference between Map keys and object keys in one compact scenario pattern.

### Worked diagnostic: the Map key type explains a missing lookup

An invoice list contains an object with numeric `id: 3`, and the application builds `new Map(invoices.map((i) => [i.id, i]))`. The lookup `byId.get(3)` returns the invoice, while `byId.get("3")` returns `undefined`; Map keeps numeric and string keys distinct. A later check using only `get` also cannot tell an absent key from a present key whose stored value is `undefined`, so use `has` when presence itself matters. For totals, preserve the pipeline order: filter paid invoices, map their amounts, and reduce with an initial `0`. That initial accumulator defines the result for an empty selection as the numeric zero. Verify each stage on a small list before comparing the final aggregate.

:::predict The Map was built from numeric invoice IDs, so `byId.get(3)` succeeds and `byId.get("3")` is undefined. What check distinguishes a missing key from a stored undefined value?
Use `byId.has(key)` to test whether that exact typed key is present. Map treats numeric `3` and string `"3"` as different keys, and `get` alone returns `undefined` in both the missing-key case and the stored-undefined case. Keep the reduce initial value when aggregating filtered results.
:::

:::warning Common pitfalls
- **Mutating the source array inside map or filter callbacks.** Functional methods return new arrays, and hidden source mutation defeats pipeline reasoning.
- **Omitting the reduce initial value.** The first element becomes the accumulator, which changes types and breaks empty array handling.
- **Using find for any or every questions.** Each method answers a different quantifier question and returns a different kind of result.
- **Expecting Set deduplication to sort values.** Sets keep insertion order of first occurrence, so output order follows input order.
- **Looking up numeric Map keys with strings.** Map keys keep their type, so key 3 and key "3" are different entries.
:::

:::exam-lens Exam focus
- Order filter, map, and reduce stages and predict the final aggregated value.
- State the effect of the reduce initial value on empty arrays and on accumulator type.
- Choose find, some, or every from first, any, and all wording in a scenario.
- Deduplicate with Set and look up typed keys with Map, separating has from get.
:::

## Summary

- **map transformations**: Use map to derive a new array without mutating the source.
- **filter selection**: Use filter to select elements by a stated predicate.
- **reduce aggregation**: Supply an initial accumulator value and state the folded result type.
- **find, some, and every**: Match find, some, and every to first, any, and all questions.
- **Set uniqueness and membership**: Use Set for deduplication and fast membership questions.
- **Map keyed storage**: Use Map when key types vary or insertion order must be kept.
