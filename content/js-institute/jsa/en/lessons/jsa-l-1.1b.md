---
id: jsa-l-1.1b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.1]
lang: en
title: "Property keys, membership tests, and safe access patterns"
summary: "Convert keys to strings predictably, test own and inherited membership, and read possibly missing fields without accidental errors."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/hasOwn
    title: "Object.hasOwn() (MDN)"
    checked: 2026-12-09
    expect: ["Object.hasOwn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/in
    title: "in operator (MDN)"
    checked: 2026-12-09
    expect: ["in operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A configuration loader merges defaults with user supplied settings. A setting named `2fa` and a setting named `true` both arrive as data, and the loader must store them without collisions. A second module checks whether a feature flag exists by reading its value, and a flag explicitly set to false is mistaken for a missing flag. A third call site reads a nested setting through a chain of possible objects and crashes when an intermediate object is absent. The ticket requires one consistent explanation of key conversion, membership, and safe reading for optional fields in plain objects.
:::

## What you need to know

### Core ideas


**Property keys**: Property keys are strings or symbols, and numeric keys are converted to strings when used on an object. The keys 1 and "1" therefore address the same property on a plain object, unlike a Map where they remain distinct. This conversion explains why object keys drawn from data must be treated as text even when the source data looks numeric. State that plain object keys become strings, while Map keys keep their original type.

**Own versus inherited properties**: An own property belongs directly to the object, while an inherited property is found by walking the prototype chain. Access reaches inherited values transparently, which hides the difference until membership tests or enumeration are used. Methods inherited from Object.prototype, such as toString, are reachable on plain objects for exactly this reason. Distinguish reachable through access from owned by the object.

**The in operator**: The in operator reports whether a property exists anywhere in the prototype chain, own or inherited. It answers the existence question that a value read cannot answer, including the case of a property holding undefined or false. Its breadth is also its limit, because inherited names such as toString will report true on ordinary objects. Use in when inherited presence counts as presence.

### How the pieces fit together


**Object.hasOwn**: Object.hasOwn reports only own property presence and ignores the prototype chain. It fits validation code that must know whether data supplied a field itself rather than merely inheriting a default from a prototype. Comparing in and hasOwn on the same object exposes the own versus inherited distinction in one experiment. Use hasOwn when only fields supplied on the object itself should count.

**Computed property names**: Computed names in an object literal, written with brackets around an expression, evaluate that expression at creation time and use it as the key. This creates properties whose names are known only while the literal runs, such as a field name read from a form. The evaluated result then follows the normal key conversion rules for the new property. Use computed names when the key must be decided during literal creation.

**Optional chaining reads**: Optional chaining with the question dot operator stops a chain and yields undefined when an intermediate value is null or undefined. It prevents the common crash from reading a property of an absent object, while leaving ordinary present values untouched. It does not create missing properties and does not turn undefined results into other defaults. Use optional chaining to guard a chain, then handle undefined explicitly.

| Test or access | Sees inherited | Sees own only | Missing result |
|---|---|---|---|
| obj.key | yes |  | undefined |
| "key" in obj | yes |  | false |
| Object.hasOwn(obj, "key") |  | yes | false |
| Object.keys(obj) |  | yes | empty array |

### Checking your understanding

Build a small membership table by hand for one object that has an own false flag, an own undefined flag, and no other fields. For each flag, record the value read, the in result, the hasOwn result, and whether the key appears in Object.keys output. The false flag reads as false while both presence tests pass, the undefined flag reads as undefined while both presence tests still pass, and a truly absent flag fails both tests. Writing that table once makes the later exam pattern easy to spot: value reads describe content, membership describes presence, and enumeration describes own present keys. A second pass with toString added shows why inherited names need care in membership tests that intend to validate supplied data.



## How it works in practice

The example stores numeric and boolean shaped keys, contrasts prototype aware and own only membership, and reads a nested field that does not exist.

```js
const settings = { 2: "two", true: "yes" };
settings[1] = "none";
const hasTwo = "2" in settings;
const ownMissing = Object.hasOwn(settings, "toString");
const nested = settings.ui?.theme;
console.log(settings["2"], hasTwo, ownMissing, nested);
console.log(Object.keys(settings));
```

The keys 2 and 1 are stored as the strings "2" and "1", so reading settings["2"] returns the text two and membership for "2" is true. Object.hasOwn reports false for toString even though settings.toString is reachable through the prototype, which proves that access and ownership answer different questions. The optional chain settings.ui?.theme yields undefined instead of a TypeError because ui is absent, so the caller still must decide what undefined means for display. Object.keys confirms the stored keys as strings. Exam questions exploit each layer separately: key conversion, inherited reachability, own membership, and guarded chain reads, and options that merge them produce confident wrong answers.


### Worked diagnostic: false is configured, not missing

A configuration loader inherits a default enabled: true value. A user explicitly supplies enabled: false to disable a feature, but the merge code uses if (settings.enabled) as its presence test. The false value fails that condition, so the loader falls back to the inherited true value and enables the feature. This is a membership defect, not a key-conversion defect. The property is present on the configuration object even though its value is false.

The example makes the distinction visible. Before deleting the own override, in and Object.hasOwn are both true, and the read is false. After deletion, in remains true because the prototype supplies a default, while Object.hasOwn becomes false and the read returns true from inheritance. A configuration layer should use Object.hasOwn to determine whether the user supplied the field, then apply the user value even when it is false. Use in only if inherited presence is intentionally part of the contract.

The same loader also receives keys such as 2fa or true from data. Object keys convert numeric and boolean values to strings, while Map preserves the original key type. Normalize at the boundary when the contract requires text keys, and avoid using truthiness to infer presence. For optional nested reads, optional chaining prevents an error when an intermediate object is absent, but the result still needs an explicit fallback or validation decision. Test own false, own undefined, inherited default, and fully missing cases separately.

For incoming JSON, treat key normalization as part of the schema rather than an incidental JavaScript conversion. A number and its text form collide as plain-object keys, so a migration that changes one to the other can overwrite data. If the application must distinguish those types, use Map or normalize them into distinct documented strings before creating the object.

```js
const defaults = { enabled: true };
const settings = Object.create(defaults);
settings.enabled = false;
console.log("enabled" in settings, Object.hasOwn(settings, "enabled"), settings.enabled);
delete settings.enabled;
console.log("enabled" in settings, Object.hasOwn(settings, "enabled"), settings.enabled);
```

```text
true true false
true false true
```

:::predict Evidence: the user supplies enabled: false, but a truthiness check falls through to inherited enabled: true. Which check should control the merge?
Use Object.hasOwn(settings, "enabled") to detect the user-supplied field, then preserve its false value. Use in only when inherited presence should count.
:::

```oca-lab
{
  "id": "jsa-l-1.1b-own-membership",
  "type": "branch",
  "title": "Preserve an explicit false configuration value",
  "prompt": "Use own-property evidence to decide whether a supplied setting overrides a default.",
  "start": "presence",
  "nodes": {
    "presence": {
      "prompt": "A user supplies enabled: false, but the loader uses a truthiness check and reads the inherited default true. What should determine whether the user supplied the field?",
      "choices": [
        {
          "label": "Use Object.hasOwn(settings, 'enabled'), then preserve the stored false value.",
          "verdict": "best",
          "outcome": "The explicit user setting overrides the inherited default.",
          "explain": "Presence is separate from truthiness and from the value read.",
          "next": "fallback"
        },
        {
          "label": "Keep if (settings.enabled) because false means there is no setting.",
          "verdict": "avoid",
          "outcome": "The inherited true value can incorrectly enable the feature.",
          "explain": "A false value is still a present own property."
        },
        {
          "label": "Use Object.keys(defaults) to decide whether the user supplied the setting.",
          "verdict": "avoid",
          "outcome": "The defaults object does not establish which keys the user supplied.",
          "explain": "Test the actual settings object’s own membership."
        }
      ]
    },
    "fallback": {
      "prompt": "The setting may be absent and settings.ui may also be missing. How should the nested read be handled?",
      "choices": [
        {
          "label": "Use optional chaining for the read, then handle an undefined result with an explicit default or validation.",
          "verdict": "best",
          "outcome": "The read does not throw, and the caller still makes a clear absence decision.",
          "explain": "Optional chaining guards a chain but does not create values or defaults."
        },
        {
          "label": "Use a direct settings.ui.theme read and catch every error as false.",
          "verdict": "avoid",
          "outcome": "Different failures are hidden as one configuration value.",
          "explain": "Guard the optional chain and distinguish missing data deliberately."
        },
        {
          "label": "Change every false setting to undefined before reading it.",
          "verdict": "avoid",
          "outcome": "A valid explicit false setting is lost.",
          "explain": "Do not collapse presence and value into one signal."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming numeric object keys stay numeric.** Plain objects convert them to strings, so 1 and "1" collide.
- **Using a value read as a presence test.** False and undefined are both real stored values that reads alone cannot separate from absence.
- **Forgetting inherited names in in checks.** Property names from Object.prototype report present even when data never supplied them.
- **Expecting optional chaining to supply defaults.** It only stops the chain; the caller must still replace undefined when a display value is required.
- **Creating dynamic keys with dot notation.** Computed access needs brackets in literals and in ordinary reads and writes.
:::

:::exam-lens Exam focus
- Predict the stored key when a number or boolean is used as a plain object key.
- Choose between the in operator and Object.hasOwn based on whether inherited presence should count.
- Read a nested optional field without a TypeError and state the result when an intermediate object is absent.
- Explain why a stored false value is present even though a truthiness check treats it like absence.
:::

## Summary

- **Property keys**: State that plain object keys become strings, while Map keys keep their original type.
- **Own versus inherited properties**: Distinguish reachable through access from owned by the object.
- **The in operator**: Use in when inherited presence counts as presence.
- **Object.hasOwn**: Use hasOwn when only fields supplied on the object itself should count.
- **Computed property names**: Use computed names when the key must be decided during literal creation.
- **Optional chaining reads**: Use optional chaining to guard a chain, then handle undefined explicitly.
