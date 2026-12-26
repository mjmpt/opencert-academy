---
id: jsa-l-1.2
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.2]
lang: en
title: "Enumerating keys, values, and entries safely"
summary: "List own enumerable keys, values, and entries with Object.keys, Object.values, Object.entries, and for in loops."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/keys
    title: "Object.keys() (MDN)"
    checked: 2026-12-09
    expect: ["Object.keys", "own enumerable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/entries
    title: "Object.entries() (MDN)"
    checked: 2026-12-09
    expect: ["Object.entries"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/values
    title: "Object.values() (MDN)"
    checked: 2026-12-09
    expect: ["Object.values"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A reporting script must print every setting supplied by a user object, including its name and value, without printing inherited helper names from the prototype. The first attempt loops with for in and prints unexpected names from the chain. A second attempt uses Object.keys but loses track of which value belongs to which key when the values are logged separately. The ticket asks for a reliable enumeration pattern, an explanation of own enumerable properties, and a warning about property order for integer shaped keys.
:::

## What you need to know

### Core ideas


**Own enumerable properties**: Enumeration tools generally report own enumerable string keyed properties, which are the properties that data shaped objects normally expose. Non enumerable and symbol keyed properties follow different rules and are skipped by the common Object.keys family. Knowing which properties are enumerable explains why some stored data never appears in a report. Name own enumerable properties as the default enumeration set.

**Object.keys and Object.values**: Object.keys returns an array of own enumerable string keys, and Object.values returns the matching values in the same order. Used together they describe the object contents, although pairing two separate calls is less direct than using entries. Integer shaped keys are ordered numerically first, followed by string keys in insertion order. Use keys for names and values for contents, and note integer key ordering.

**Object.entries and destructuring**: Object.entries returns key and value pairs as two element arrays, which pair naturally with array destructuring in a loop. This keeps each name attached to its value during a single pass, preventing mismatch when values change between separate calls. Entries are the usual choice for reports that must print both sides together. Use entries when names and values must stay paired in one pass.

### How the pieces fit together


**for in loops**: A for in loop iterates enumerable property names including inherited ones, so it can print prototype names that Object.keys would omit. Guarding each iteration with a hasOwn test restores own only behaviour when that is the intent. Without the guard, enumeration of plain objects can surprise readers who expect data fields only. Guard for in loops with hasOwn when only supplied fields should print.

**Symbol keyed properties**: Symbol keyed properties are skipped by Object.keys, Object.values, and Object.entries because those methods report string keys. They remain reachable by direct access with the symbol. Reports built from the Object methods therefore describe the string keyed surface only, which is a deliberate design rather than an omission. Remember that symbol keys need direct access or Object.getOwnPropertySymbols.

**Enumeration order**: Integer index keys appear in ascending numeric order, then remaining string keys appear in insertion order, and symbols follow their own listing. This partial predictability helps reports but should not be mistaken for full insertion order across mixed key kinds. Code that needs exact data order should keep an explicit array of names. State the integer first ordering rule when predicting enumeration output.

| Method | Returns | Includes inherited |
|---|---|---|
| Object.keys | key strings | no |
| Object.values | values | no |
| Object.entries | key value pairs | no |
| for in | key strings | yes, unless guarded |

### Checking your understanding

A strong exercise is to predict enumeration output for an object literal written in a deliberately awkward order, such as a string key, then a numeric key, then another string key. Write the prediction before running the code, including the numeric key position, and then compare. Repeat the exercise with a prototype property added through Object.create so that for in sees an inherited name while Object.keys does not. Recording both outputs side by side teaches which tool answers which question. In professional code the same habit prevents reports from mixing supplied data with inherited helpers, and it explains why entries loops are preferred when a report must keep names and values together during one pass.



## How it works in practice

The script prints paired entries first, then compares the separate keys and values arrays, and finally shows the guarded for in pattern for own fields only.

```js
const user = { name: "Ada", level: 3, "2": "second" };
for (const [key, value] of Object.entries(user)) {
  console.log(key, value);
}
console.log(Object.keys(user), Object.values(user));
for (const key in user) {
  if (Object.hasOwn(user, key)) console.log("own", key);
}
```

The entries loop prints each name beside its value in one pass, with the integer shaped key "2" ordered before the string keys name and level. The separate keys and values calls return matching arrays in that same order, which lets a reader verify the pairing rule directly. The guarded for in loop prints only own keys, demonstrating the hasOwn guard that excludes inherited enumerable names. If the guard were removed, names inherited from the prototype could enter a report that was meant to describe supplied user data. Exam questions test exactly that guard, the entries destructuring pattern, and the integer first ordering of enumeration results.


### Worked diagnostic: the report must keep each setting paired

A support report lists the correct setting names and the correct values, but some values appear beside the wrong name after a later transformation. The original implementation called Object.keys and Object.values separately, then filtered one resulting array. Separate snapshots no longer have matching positions. The object has integer-shaped keys as well, so plain insertion order is not the rule the report should assume.

The synthetic trace uses Object.entries to retain each key and value in one pair. Its output places 2 before 10 even though 10 was written first, because integer-index keys are ordered numerically before other string keys. A for...in loop also sees an inherited enumerable source property, while Object.keys reports only own enumerable string keys. Guarding the loop with Object.hasOwn restores the intended user-data view. Symbol keys remain outside the Object.keys family and need a deliberate separate path if a report includes them.

Use entries when a report needs both sides together. Use keys or values when only one side is needed, and avoid relying on mixed-key insertion order as a business sequence. If exact order matters, keep an explicit array of names. In a regression test, assert both the paired values and the intended own-only scope so a later prototype change cannot silently add helper fields to customer output.

When the object is assembled from several sources, establish the final reporting snapshot before enumerating it. That keeps the report from combining key names from one state with values from another. If a separate sorting rule is required, sort the entry pairs themselves so each key remains attached to its value throughout the transformation.

```js
const prototype = { source: "template" };
const user = Object.assign(Object.create(prototype), { "10": "ten", name: "Ada", "2": "two" });
console.log(Object.entries(user).map(([key, value]) => key + "=" + value).join("|"));
const all = [];
for (const key in user) all.push(key);
console.log(all.join(","));
console.log(Object.keys(user).join(","));
```

```text
2=two|10=ten|name=Ada
2,10,name,source
2,10,name
```

For a changing settings object, collect the entries and render each pair in the same loop rather than retaining parallel arrays for later joins. If a key has been deleted between two phases, one array can no longer describe the same shape as the other. The report owner should also decide whether symbols are part of the output contract, because the string-keyed methods intentionally omit them. Keep that decision explicit in the report test and do not silently stringify symbols into labels.

:::predict Evidence: separate keys and values arrays become misaligned after filtering, while for...in includes inherited source. Which enumeration pattern matches an own key-value report?
Use Object.entries to keep each pair together, and guard for...in with Object.hasOwn if that loop is required. Integer-shaped keys appear first in numeric order.
:::


:::warning Common pitfalls
- **Using unguarded for in for data reports.** Inherited enumerable names can appear in output meant for supplied fields only.
- **Pairing keys and values from separate snapshots.** Values can change between calls, while entries keep each pair together.
- **Expecting plain insertion order for integer keys.** Numeric keys sort first in ascending order regardless of literal position.
- **Assuming symbol keys appear in Object.keys output.** The common enumeration methods report string keys only.
- **Treating enumeration order as a storage promise for all key kinds.** Only the documented partial order should be relied upon.
:::

:::exam-lens Exam focus
- Select Object.entries when a report must print each key beside its value in one pass.
- Guard a for in loop with hasOwn when enumeration must be limited to own properties.
- Predict the order of integer shaped keys relative to string keys in enumeration output.
- State which properties Object.keys omits, including inherited and symbol keyed entries.
:::

## Summary

- **Own enumerable properties**: Name own enumerable properties as the default enumeration set.
- **Object.keys and Object.values**: Use keys for names and values for contents, and note integer key ordering.
- **Object.entries and destructuring**: Use entries when names and values must stay paired in one pass.
- **for in loops**: Guard for in loops with hasOwn when only supplied fields should print.
- **Symbol keyed properties**: Remember that symbol keys need direct access or Object.getOwnPropertySymbols.
- **Enumeration order**: State the integer first ordering rule when predicting enumeration output.
