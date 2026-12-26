---
id: jsa-l-1.2b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.2]
lang: en
title: "Shallow and deep cloning strategies for objects"
summary: "Copy objects with spread and Object.assign understanding shallow limits, then clone nested data predictably with structuredClone or JSON where suitable."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/assign
    title: "Object.assign() (MDN)"
    checked: 2026-12-09
    expect: ["Object.assign", "target"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Spread_syntax
    title: "Spread syntax (MDN)"
    checked: 2026-12-09
    expect: ["spread syntax"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A draft editor copies a document object before making changes, expecting the saved version to stay untouched. The copy is made with a shallow spread, and after editing a nested author object the saved version changes as well. A second attempt copies with JSON serialization, and a function valued field disappears without warning. The ticket requires a clear distinction between shallow and deep copying, a safe choice for nested plain data, and an explanation of what each method cannot copy.
:::

## What you need to know

### Core ideas


**Shallow copying**: A shallow copy creates a new top level object whose property values are copied by reference for nested objects. Changing a nested object through the copy therefore also changes the original nested object, because both point to the same value. Shallow copies protect only the top level assignments, which is the most common cloning misunderstanding in exercise code. Call spread and Object.assign shallow and expect nested sharing.

**Spread and Object.assign copies**: Object spread and Object.assign build a new object by copying own enumerable properties from sources into a target. Neither method recurses into nested objects, and both evaluate getters while copying. They differ in error handling and target choice, but their depth behaviour is the same. Treat spread and assign as top level copy tools, not deep cloners.

**Deep copying plain data**: A deep copy duplicates nested objects and arrays so later edits to the copy leave the original unchanged at every level. structuredClone performs this for many built in data kinds, including nested plain data, arrays, maps, and sets. Choosing a deep copy is a decision about independence, not merely about creating a second variable name. Use structuredClone when nested independence is required for supported data.

### How the pieces fit together


**JSON round trip cloning**: Parsing JSON.stringify output creates independent plain data because serialization captures values as text and parsing rebuilds fresh objects. The round trip drops functions and undefined values, converts dates to strings, and fails on circular structures. It suits plain JSON shaped data that must cross a text boundary anyway. Use the JSON round trip only for plain data and expect type losses.

**References and mutation**: Two variables can refer to one object, so assignment alone never clones anything. Independence requires creating new containers at every level that must diverge. Naming which levels are shared is the practical test for any proposed copy expression in review comments. Ask which nested levels still share references after a copy.

**Circular structures**: A structure that refers back to itself cannot be serialized with JSON.stringify and throws a TypeError. Deep cloning tools that support cycles handle repeated references by tracking already copied objects. Circular data is a strong signal to choose a cloning method deliberately rather than reaching for JSON by habit. Check for cycles before choosing JSON based copying.

| Method | Top level new | Nested new | Drops or fails on |
|---|---|---|---|
| spread or assign | yes | no | nested independence |
| structuredClone | yes | yes | functions and DOM nodes |
| JSON round trip | yes | yes | functions, undefined, cycles |

### Checking your understanding

Practice by drawing the reference graph before and after each copy instead of reading the syntax alone. Draw boxes for the top level object and for each nested object, then draw arrows for each property that points to a nested box. A shallow copy adds a new top level box but reuses the same nested arrows, while a deep copy adds new boxes at every level. Once the drawing habit exists, questions about JSON copying become concrete as well: serialization flattens the graph to text, and parsing rebuilds a new graph with no shared boxes, at the cost of anything text cannot represent. That mental model transfers directly to debugging accidental shared mutation in larger programs.



## How it works in practice

The shallow copy shares the nested author object, while the structuredClone copy receives an independent author object, and the console lines prove the difference.

```js
const saved = { title: "Draft", author: { name: "Ada" } };
const shallow = { ...saved };
shallow.author.name = "Grace";
console.log(saved.author.name, shallow.author.name);
const deep = structuredClone(saved);
deep.author.name = "Lin";
console.log(saved.author.name, deep.author.name);
```

After the shallow spread, editing shallow.author.name also changes saved.author.name to Grace because both top level objects reference one author object. The structuredClone copy made afterwards receives its own author object, so setting its name to Lin leaves the saved name at Grace. That pair of outputs is the complete shallow versus deep distinction in miniature. A JSON round trip would also have produced independence for this plain data, yet it would have altered dates into strings and discarded any function valued fields. Exam questions commonly hide the shared nested reference behind an innocent top level copy, so tracing which objects are shared is the reliable solving step.


### Worked diagnostic: the draft changes through a nested reference

An editor saves a document, makes a shallow spread copy, and changes the author name in the copy. The saved document now shows the new name too. The top-level objects are different, but both still reference the same nested author object. The team’s backup check compared only saved !== draft, which establishes top-level identity and says nothing about nested independence.

The example performs the shallow edit first, then uses structuredClone on the resulting plain data and changes the cloned author. The first output shows shared nested state; the second shows the original and deep copy diverging. This method fits supported structured data, but it does not clone functions. JSON round-trip copying is narrower still: functions and undefined properties are lost, dates become strings, and cycles fail serialization. Choose the copying mechanism from the value kinds and the required independence, not from syntax familiarity.

For the document editor, define which fields may be shared. Immutable strings and numbers are safe as copied values, while nested mutable records and arrays need a new container if an edit must not affect the saved version. A regression test should change one nested object and one nested array and verify the source remains unchanged. If custom instances or functions are present, document their handling rather than assuming a general deep-copy operation preserves their behavior.

A clone policy should be attached to the document boundary, not added only at the one editor screen that exposed the bug. Other code may mutate nested arrays, attachments, or author metadata through a different path. State exactly which values are plain data, which are intentionally shared, and which require custom copying. That makes a later schema addition a reviewable change instead of a surprise mutation.

```js
const saved = { title: "Draft", author: { name: "Ada" } };
const shallow = { ...saved };
shallow.author.name = "Grace";
console.log(saved.author.name, shallow.author.name);
const deep = structuredClone(saved);
deep.author.name = "Lin";
console.log(saved.author.name, deep.author.name);
```

```text
Grace Grace
Grace Lin
```

:::predict Evidence: after a shallow spread copy, changing draft.author.name also changes saved.author.name although the top-level references differ. What does this show?
Spread made a shallow copy and kept the nested author reference shared. Use structuredClone for supported nested plain data when independent edits are required.
:::

```oca-lab
{
  "id": "jsa-l-1.2b-nested-clone",
  "type": "branch",
  "title": "Protect the saved document from nested edits",
  "prompt": "Use observed values to distinguish a shallow copy from an independent nested copy.",
  "start": "copy",
  "nodes": {
    "copy": {
      "prompt": "After a shallow spread copy, changing draft.author.name changes the saved document too. What should the editor use for supported plain nested data?",
      "choices": [
        {
          "label": "Use structuredClone(saved) before editing nested fields, then verify the source remains unchanged.",
          "verdict": "best",
          "outcome": "The copied author object is independent from the saved one.",
          "explain": "Spread creates a new top-level object but keeps nested object references.",
          "next": "coverage"
        },
        {
          "label": "Assign const draft = saved and treat it as a copy.",
          "verdict": "avoid",
          "outcome": "Both variables refer to the same top-level object.",
          "explain": "Assignment creates an alias and does not clone any level."
        },
        {
          "label": "Use shallow spread again because a second top-level object guarantees nested independence.",
          "verdict": "avoid",
          "outcome": "The nested author reference remains shared.",
          "explain": "Trace references at every mutable level that must diverge."
        }
      ]
    },
    "coverage": {
      "prompt": "The deep-copy path works for the document data. What should the regression test cover?",
      "choices": [
        {
          "label": "Edit a nested object and array in the copy and assert both remain unchanged in the saved source.",
          "verdict": "best",
          "outcome": "The test checks independence at each required mutable depth.",
          "explain": "Also document unsupported values such as functions rather than assuming they clone."
        },
        {
          "label": "Compare only draft !== saved.",
          "verdict": "avoid",
          "outcome": "Different top-level references can still share nested objects.",
          "explain": "Test the nested values that the editor changes."
        },
        {
          "label": "Add a function to the document and assume structuredClone preserves it.",
          "verdict": "avoid",
          "outcome": "Functions are not supported structured-clone values.",
          "explain": "Choose and test a policy for unsupported values separately."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling alias assignment a clone.** Assigning one object variable to another creates a second name for the same object, changing nothing about independence.
- **Expecting spread to clone nested objects.** Spread copies references at nested levels, so edits propagate back to the original.
- **Using JSON copying for rich values.** Functions vanish, dates become strings, and circular structures throw errors.
- **Ignoring shared arrays inside copied objects.** Arrays are objects, so nested arrays share in shallow copies as well.
- **Reaching for deep cloning by default.** Many updates need only a shallow copy with explicit replacement of the changed nested object.
:::

:::exam-lens Exam focus
- Predict whether editing a nested property on a spread copy changes the original object.
- Choose structuredClone for independent nested plain data and name values it cannot clone.
- State what a JSON round trip drops, converts, or rejects in copied data.
- Explain why simple assignment creates an alias rather than a copy.
:::

## Summary

- **Shallow copying**: Call spread and Object.assign shallow and expect nested sharing.
- **Spread and Object.assign copies**: Treat spread and assign as top level copy tools, not deep cloners.
- **Deep copying plain data**: Use structuredClone when nested independence is required for supported data.
- **JSON round trip cloning**: Use the JSON round trip only for plain data and expect type losses.
- **References and mutation**: Ask which nested levels still share references after a copy.
- **Circular structures**: Check for cycles before choosing JSON based copying.
