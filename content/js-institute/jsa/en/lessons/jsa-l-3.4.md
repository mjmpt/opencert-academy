---
id: jsa-l-3.4
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.4]
lang: en
title: "Extending built in objects and the risks involved"
summary: "Recognise the effects of modifying prototypes of built in objects, weigh extension against local wrappers, and avoid breaking enumeration and libraries."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
    title: "Array (MDN)"
    checked: 2026-12-09
    expect: ["Array"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
    title: "Object.prototype (MDN)"
    checked: 2026-12-09
    expect: ["prototype"]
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
A team considers adding a helper method to every array through Array.prototype so that application code can call it directly. The proposal promises convenience, yet a shared library then iterates an array with for in and unexpectedly meets the helper name. A second proposal patches String.prototype trim handling for one legacy screen. The design review asks when built in extension is ever acceptable, what breaks in enumeration and compatibility, and which local alternatives achieve the same result safely.
:::

## What you need to know

### Core ideas


**Shared prototype mutation**: Built in constructors own prototype objects shared by every instance, so adding a property to Array.prototype changes behaviour for all arrays in the realm. The change is global within that realm, not scoped to one module or feature. Library code, tests, and user scripts all inherit the modification whether they opted in or not. Describe built in prototype edits as realm wide shared changes.

**Enumeration visibility**: Methods added by assignment to a prototype are enumerable by default, so for in loops over instances can encounter the new names. Class style definitions and defineProperty can install non enumerable helpers that stay hidden from enumeration. Visibility choice determines whether iteration code breaks unexpectedly after extension. Install helpers non enumerably when extension is unavoidable.

**Collision and naming risk**: Names added to shared prototypes can collide with future language additions or with helpers installed by other libraries. A future built in method of the same name silently changes which implementation application code receives. Prefixed or namespaced helper names reduce collision odds without eliminating the global coupling. Prefer distinctive names and expect collision risk in shared realms.

### How the pieces fit together


**Local alternatives**: Plain helper functions, wrapper objects, and subclass types achieve most extension goals without global mutation. A local function trimCode(text) scopes behaviour to the callers that import it. Subclassing Array through extends is possible for specialised collections, with caveats around species behaviour and array creation methods. Reach for local helpers or subclasses before touching built in prototypes.

**Compatibility across realms**: Each realm, such as an iframe or worker context, carries its own built in prototypes, so an extension installed in one realm does not appear in another. Code that assumes universal availability after patching fails when values cross realm boundaries. instanceof checks face similar realm identity limits. Remember that prototype patching is per realm, not universal.

**Maintenance and standards direction**: Modern language practice discourages monkey patching built ins because libraries and future standards assume a clean surface. Polyfills for agreed standard features follow defined processes, while application convenience helpers belong in application modules. The review standard is to justify any shared surface change as a standards style polyfill rather than a convenience shortcut. Treat built in modification as a reviewed exception, not a coding style.

| Approach | Scope | Main risk |
|---|---|---|
| add to Array.prototype | all arrays in realm | enumeration and collisions |
| non enumerable helper | all arrays in realm | still global coupling |
| local function | importing modules | none beyond imports |
| subclass extends Array | subclass instances | species and creation caveats |

### Checking your understanding

Demonstrate the enumeration leak in a scratch script by adding an enumerable helper to Array.prototype, looping over a plain array with for in, and recording the extra key. Then remove the helper and repeat the loop to confirm the surface returns to indexes only. That before and after observation makes global scope tangible in a way prose cannot. Next, rewrite one hypothetical patched call site using a local helper function and compare import requirements between the two versions. The local version names its dependency at the module boundary, while the patched version hides the dependency in global mutation order, which explains why reviewers prefer explicit helpers in maintainable codebases and why exam options favour local solutions.

## How it works in practice

A local helper function returns the last element or null without touching Array.prototype, and the for in loop shows only index keys because nothing enumerable was added to the prototype.

```js
// local helper preferred
const lastOrNull = (arr) => (arr.length ? arr[arr.length-1] : null);
const values = [1, 2, 3];
console.log(lastOrNull(values), lastOrNull([]));
for (const key in values) {
  console.log("key", key);
}
```

The helper returns 3 for the populated array and null for the empty one, covering the edge case explicitly at the call site. The loop prints only the index keys 0, 1, and 2, demonstrating the clean enumeration surface that local helpers preserve. Had lastOrNull been assigned to Array.prototype by default assignment, enumerable helper names could leak into such loops and surprise unrelated code watching array behaviour. Exam scenarios ask learners to reject built in patching for application helpers and to predict enumeration fallout when patching is described, so naming scope, visibility, and collision risk provides the complete answer in each case.

### Diagnostic follow-up

A shared `for...in` loop begins returning `lastOrNull` after a library adds that helper by assignment to `Array.prototype`. Check whether the prototype property is enumerable and inherited by each array. Application helpers belong in local functions or a dedicated utility module, not on built-in prototypes. If a reviewed compatibility layer truly requires an extension, its descriptor and collision behavior must be deliberate and tested across consumers. Do not hide the symptom by filtering one helper name in a single loop; other code can still observe the changed prototype surface.

:::predict A `for...in` loop starts returning `lastOrNull` after a library assigns it to `Array.prototype`. What should be checked and corrected?
Check whether the inherited prototype property is enumerable. Move an application helper to local or module scope instead of patching the built-in prototype; test consumers for collisions rather than filtering one name in one loop.
:::

:::warning Common pitfalls
- **Patching Array.prototype for application convenience.** The change is realm wide and couples unrelated code to one team helper.
- **Adding enumerable helpers to shared prototypes.** for in loops over instances can encounter helper names and break downstream logic.
- **Choosing generic helper names.** Collisions with libraries or future built ins silently redirect calls.
- **Assuming patching crosses realm boundaries.** Iframes and workers carry separate built in prototypes.
- **Reaching for prototype edits before local helpers.** A plain imported function covers most cases with explicit scope and no global risk.
:::

:::exam-lens Exam focus
- State the realm wide scope of adding properties to built in prototypes.
- Predict enumeration fallout from enumerable helpers installed by assignment.
- Name collision and compatibility risks from shared surface modification.
- Choose local functions, wrappers, or subclasses over built in patching for application helpers.
:::

## Summary

- **Shared prototype mutation**: Describe built in prototype edits as realm wide shared changes.
- **Enumeration visibility**: Install helpers non enumerably when extension is unavoidable.
- **Collision and naming risk**: Prefer distinctive names and expect collision risk in shared realms.
- **Local alternatives**: Reach for local helpers or subclasses before touching built in prototypes.
- **Compatibility across realms**: Remember that prototype patching is per realm, not universal.
- **Maintenance and standards direction**: Treat built in modification as a reviewed exception, not a coding style.
