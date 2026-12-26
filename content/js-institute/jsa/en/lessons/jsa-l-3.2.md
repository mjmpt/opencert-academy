---
id: jsa-l-3.2
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.2]
lang: en
title: "JSON serialisation, parsing, and data safety"
summary: "Serialise values with JSON.stringify options, parse text back safely, and account for conversion losses and error handling."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON
    title: "JSON (MDN)"
    checked: 2026-12-09
    expect: ["JSON"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date
    title: "Date (MDN)"
    checked: 2026-12-09
    expect: ["Date"]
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
A settings exporter writes form state to local storage as JSON text. A callback valued field disappears from the saved text without warning, a date becomes a plain string, and reloaded state contains values of unexpected types. Malformed text from an older version then reaches the parser and throws, crashing the loader. The ticket asks for a serialisation pattern that states what JSON preserves, what it drops or converts, and how parse failures are contained.
:::

## What you need to know

### Core ideas


**Stringify basics**: JSON.stringify converts a supported value to JSON text, quoting strings, writing numbers, booleans, and null, and iterating arrays and plain objects. Top level undefined, functions, and symbols produce undefined rather than text and cannot be parsed back. Nested unsupported values inside objects are dropped, while inside arrays they become null. Name dropped and converted kinds before relying on a round trip.

**Replacer and spacing**: The second argument to stringify can be a replacer function or an array of allowed keys, and the third argument indents output for readability. A replacer can omit sensitive fields or convert special values before writing. Spacing changes only presentation, never the parsed meaning of the text. Use replacers for filtering and spacing for human readable saved text.

**Parse and revival**: JSON.parse converts valid JSON text back to values, building fresh objects and arrays with no shared references to the source. An optional reviver function can convert strings back into dates or other rich types during parsing. Revivers run bottom up through the structure, which matters when parent values depend on converted children. Use revivers deliberately when text must become rich types again.

### How the pieces fit together


**Conversion losses**: Dates serialise to ISO strings through their toJSON behaviour, regular expressions become plain empty objects, and Maps and Sets serialise as empty objects without custom handling. Numbers follow JSON numeric rules, so special numeric values become null. A round trip therefore preserves plain data shapes rather than runtime object kinds. List kinds that a JSON round trip cannot restore faithfully.

**Parse errors and safety**: Malformed JSON text throws a SyntaxError from JSON.parse, so loaders must catch failures and fall back to defaults or report corruption. Text from untrusted sources should never be evaluated as code, and parsing alone does not make hostile keys safe for later merging. Containment means catching, validating shape, and only then using parsed data. Wrap parsing in error handling and validate parsed shape before use.

**Circular structures**: Stringify throws a TypeError on circular references because text cannot represent object graphs with back links. Shared but non circular references simply duplicate during serialisation, losing alias identity on parse. Graph shaped data needs a deliberate encoding rather than direct stringify calls. Check for cycles before serialising object graphs.

| Original kind | After round trip | Note |
|---|---|---|
| plain object and arrays | same shapes | fresh references |
| Date | ISO string | reviver can restore |
| Map or Set | empty object | needs custom encoding |
| function property | dropped in objects | becomes null in arrays |

### Checking your understanding

Build a round trip table for values containing a date, a regular expression, a Map, a function, a symbol, undefined in an object, and undefined in an array. Serialise once, parse once, and record the type and value of each entry after the trip. The completed table becomes a reference for deciding whether JSON storage suits a data shape before any code is written. A second exercise feeds truncated and corrupted text to the parser and records the thrown error type, then wraps the call with validation that falls back to defaults. Observing the exception once makes containment habits concrete, because unhandled parse errors otherwise surface as loader crashes in production style scenarios.

## How it works in practice

Serialisation drops the callback, converts the date to text, turns undefined inside an array to null, and parsing then revives the date through a reviver.

```js
const state = {
  name: "Ada",
  when: new Date(Date.UTC(2026, 0, 15)),
  tags: ["a", undefined, "b"],
  callback: () => 1,
  nested: { level: 2 }
};
const text = JSON.stringify(state, null, 2);
const restored = JSON.parse(text, (key, value) =>
  key === "when" ? new Date(value) : value);
console.log(restored.when instanceof Date, restored.tags, "callback" in restored);
```

The restored when value is a Date again because the reviver converted its key during parsing. The tags array contains null in the middle where undefined stood before serialisation. The callback key is absent from the restored object after being dropped from objects during stringify. Pretty spacing with two spaces affects only the saved text layout. Exam questions enumerate exactly these conversion classes and pair them with a throwing parse scenario, so learners must state both the faithful plain data path and the lossy kinds that need custom handling.

A practical habit ties this section together. After any `JSON.parse` call, inspect the result with a small known sample before trusting it in production code: check the type of the top level value, the type of one nested field, and the handling of a missing key. That thirty second check catches the most common failures early, namely text that was never JSON, a number that arrived as a string, and a field whose name changed between the writer and the reader. Print the shape, not the whole payload, when the data is large.

### Diagnostic follow-up

The saved settings contain the date as text, omit the callback, and turn the undefined array entry into null. A later stored string from an older release is malformed, so `JSON.parse` throws before the loader can validate its shape. Separate these findings: `JSON.stringify` has documented conversion behavior, while parse failure needs a guarded boundary. Catch `SyntaxError` around parsing, then verify the top-level type and required fields before using the result. If validation fails, use a documented default or recovery flow rather than treating parse success as schema validity. Keep a small synthetic round-trip test for the date reviver, omitted property, array null, and malformed input.

:::predict The saved callback is absent, an undefined array slot became null, and an older malformed string makes `JSON.parse` throw. What should the loader distinguish?
Expect stringify's documented conversions, then catch parse `SyntaxError` at the storage boundary and validate the parsed shape separately. Parse success does not prove schema validity. Test the reviver, missing property, array slot, and malformed text with a small synthetic value.
:::

```oca-lab
{
  "id": "jsa-l-3.2-branch",
  "type": "branch",
  "title": "Guard a JSON storage boundary",
  "prompt": "Distinguish malformed text from valid JSON with an invalid application shape.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language specification. OpenCert Academy is independent of JavaScript standards bodies.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A stored string is `{\"name\":`, and `JSON.parse` throws before the loader reads a field. What should happen first?",
      "choices": [
        {
          "label": "Use the partial text as an object because its opening looks valid.",
          "verdict": "avoid",
          "outcome": "A failed parse produced no trusted object.",
          "explain": "Do not continue with malformed input."
        },
        {
          "label": "Catch the parse error at the storage boundary and return the documented recovery path without trusting partial data.",
          "verdict": "best",
          "outcome": "Malformed text is contained before application use.",
          "explain": "Parsing failures are separate from schema checks.",
          "next": "second"
        },
        {
          "label": "Disable the error and keep the previous object reference without checking its age.",
          "verdict": "avoid",
          "outcome": "A stale object may not match the stored schema or version.",
          "explain": "Use an explicit fallback and validate it."
        }
      ]
    },
    "second": {
      "prompt": "The string parses as `[]`, but the loader requires an object with a string `name`. What evidence closes validation?",
      "choices": [
        {
          "label": "Treat every parse success as a valid settings record.",
          "verdict": "avoid",
          "outcome": "JSON syntax does not enforce the application's schema.",
          "explain": "Validate top-level and required field types."
        },
        {
          "label": "Add a reviver that converts every string to a Date.",
          "verdict": "avoid",
          "outcome": "A broad conversion changes unrelated values and does not validate shape.",
          "explain": "Revive only documented fields."
        },
        {
          "label": "Check `Array.isArray` and the required field type, then reject or recover from the valid JSON value with the wrong schema.",
          "verdict": "best",
          "outcome": "Parse success is separated from application-shape validation.",
          "explain": "Test a valid object and this valid-but-wrong top-level value."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting functions to survive serialisation.** Functions drop from objects and become null in arrays during stringify.
- **Saving Dates without a revival plan.** Reloaded dates arrive as strings unless a reviver converts them back.
- **Serialising Maps and Sets directly.** Both become empty objects, so contents are silently lost.
- **Parsing without error containment.** Malformed text throws SyntaxError and crashes loaders that lack a fallback.
- **Stringifying circular graphs.** Circular references throw TypeError because JSON text cannot encode back links.
:::

:::exam-lens Exam focus
- List values dropped, converted, or rejected by JSON.stringify in each container position.
- Use replacer and reviver functions to filter fields and restore rich types.
- Handle SyntaxError from malformed text with a safe fallback path.
- Explain why Maps, Sets, and circular graphs need custom encoding for JSON storage.
:::

## Summary

- **Stringify basics**: Name dropped and converted kinds before relying on a round trip.
- **Replacer and spacing**: Use replacers for filtering and spacing for human readable saved text.
- **Parse and revival**: Use revivers deliberately when text must become rich types again.
- **Conversion losses**: List kinds that a JSON round trip cannot restore faithfully.
- **Parse errors and safety**: Wrap parsing in error handling and validate parsed shape before use.
- **Circular structures**: Check for cycles before serialising object graphs.
