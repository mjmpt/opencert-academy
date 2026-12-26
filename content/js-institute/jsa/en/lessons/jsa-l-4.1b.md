---
id: jsa-l-4.1b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.1]
lang: en
title: "Object destructuring and options object parameters"
summary: "Destructure objects and arrays with defaults and renaming, then use a single options object parameter for readable named arguments."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Rest_parameters
    title: "Rest parameters (MDN)"
    checked: 2026-12-09
    expect: ["rest parameters"]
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
A chart function historically takes six positional parameters for width, height, title, theme, locale, and animation flags. Callers routinely swap theme and locale, producing wrong output without errors. A refactor accepts one options object and destructures it inside the function with defaults for optional fields. A second call site uses array destructuring with skipped positions and a rest tail. The ticket requires destructuring patterns, renaming, defaults, and options object design that prevents positional swaps.
:::

## What you need to know

### Core ideas


**Object destructuring basics**: Object destructuring extracts named properties into variables in one pattern, matching by property name rather than by position. Missing properties yield undefined unless a default is supplied in the pattern. The extracted variables are new bindings, so later mutation of the source object follows normal reference rules for nested values. Match destructured names to source property names exactly.

**Renaming and defaults**: A colon in a pattern renames the local variable while keeping the source name as the key. A default after an equals sign applies when the extracted value is undefined. Renaming plus defaults expresses both the external interface name and the local naming preference in a single declaration. Use colon renaming for local names and equals defaults for undefined cases.

**Array destructuring**: Array destructuring matches by position and can skip entries with empty slots, collect tails with rest, and supply defaults per position. Nested patterns destructure elements that are themselves arrays or objects. Position based matching makes order mistakes silent, so array patterns suit ordered tuple style data. Track positions carefully in array patterns including skipped slots.

### How the pieces fit together


**Nested destructuring**: Patterns can nest to reach deep fields in one declaration, extracting leaf values directly. Each level must exist or supply a default object pattern to avoid reading properties of undefined. Optional chaining alternatives exist for single reads, while nested patterns suit declarations that need several leaves at once. Guard nested patterns when intermediate objects may be absent.

**Options object parameters**: A single options object parameter turns positional arguments into named fields, eliminating swap errors between same typed values. Destructuring the parameter with defaults gives a clean signature and extensible fields. Callers write field names at the call site, making intent visible in review. Prefer one destructured options object for many optional settings.

**Swap and rest patterns**: Array destructuring supports the classic temporary free swap idiom for two variables. Rest elements in patterns collect remaining properties or elements into a fresh container. Object rest omits extracted keys from the remainder, which suits excluding known fields while forwarding the rest. Use pattern rest to collect leftovers after named extraction.

| Pattern part | Effect |
|---|---|
| {theme} | binds property theme |
| {theme: mode} | binds theme as local mode |
| {theme = "dark"} | default when undefined |
| [first, , third] | skips second position |
| {...rest} | collects remaining own properties |

### Checking your understanding

Refactor a six parameter positional function in a lab exercise by converting the signature to a destructured options object and updating two call sites that intentionally swapped arguments. The converted calls now produce correct output because field names travel with values. Next, destructure the same options object with a missing field, an explicit undefined field, and a null field, recording which defaults trigger. Undefined triggers defaults in destructuring just as in parameters, while null does not and instead binds null. That trio of calls is a compact reference for options handling. A final pass uses object rest to exclude a known field while forwarding remaining settings, showing how extraction and forwarding compose in one pattern.

## How it works in practice

The options parameter destructures with defaults and renaming, while the array pattern skips a position and collects the tail with rest.

```js
function chart({ width = 640, title = "Untitled", theme: mode = "light" }) {
  return [width, title, mode];
}
console.log(chart({ title: "Sales", theme: "dark" }));
const [lead, , third, ...tail] = [1, 2, 3, 4, 5];
console.log(lead, third, tail);
```

The chart call omits width so the default 640 applies, renames theme to the local mode variable, and keeps the supplied title. The array pattern binds 1 and 3 while skipping the second position, and rest collects 4 and 5 into tail. No positional swap between theme and locale can occur in the options form because fields are named at the call site. Exam questions combine renaming, defaults triggered by undefined, skipped positions, and rest collection, and each element is predicted by reading the pattern grammar rather than by remembering whole examples. Stating the pattern contract first makes those predictions routine.

In review, ask one question about the options object: what happens when the caller omits it entirely, and what happens when it contains a name the function does not know? A default of an empty object answers the first case, and an explicit list of supported names answers the second. Destructuring with defaults then gives every option a predictable value. That small discipline turns a flexible parameter into a documented interface, and it makes misuse visible in testing instead of silent in production behaviour.

### Diagnostic follow-up

A chart call omits the entire options argument and throws before width or title defaults run. Destructuring defaults on object properties do not protect a missing object parameter. Compare the function signature with the call shape; provide a default empty object for the parameter, then retain field defaults inside the pattern. Also check the supported option names, because unknown object properties are ignored unless the function validates them. Test omitted object, empty object, explicit undefined fields, and a misspelled field to make the contract observable.

:::predict Calling `chart()` throws before property defaults apply, while `chart({})` works. What signature and tests should be reviewed?
Give the whole options parameter a default empty object, then keep per-property defaults. Test no argument, empty object, explicit undefined, and an unknown or misspelled field; property defaults do not protect a missing object parameter.
:::

:::warning Common pitfalls
- **Swapping same typed positional arguments.** Options objects remove the ambiguity by naming fields at call sites.
- **Expecting destructuring defaults to trigger on null.** Defaults apply to undefined extractions only, so null binds as null.
- **Skipping positions without counting.** Empty slots in array patterns still advance the position counter.
- **Destructuring nested paths through absent objects.** Intermediate undefined values throw unless defaults or guards are supplied.
- **Renaming without tracking source names.** The left side of a colon is the property key, while the right side is only the local variable name.
:::

:::exam-lens Exam focus
- Extract named fields with renaming and defaults in object patterns.
- Predict array pattern results with skipped slots, defaults, and rest tails.
- Replace many positional parameters with a destructured options object.
- Collect remaining properties with object rest after named extraction.
:::

## Summary

- **Object destructuring basics**: Match destructured names to source property names exactly.
- **Renaming and defaults**: Use colon renaming for local names and equals defaults for undefined cases.
- **Array destructuring**: Track positions carefully in array patterns including skipped slots.
- **Nested destructuring**: Guard nested patterns when intermediate objects may be absent.
- **Options object parameters**: Prefer one destructured options object for many optional settings.
- **Swap and rest patterns**: Use pattern rest to collect leftovers after named extraction.
