---
id: jsa-l-3.3b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-3.3]
lang: en
title: "String methods powered by regular expressions"
summary: "Match, replace, search, and split strings with pattern methods, handle capture substitution in replacements, and choose between string and pattern arguments."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/match
    title: "String.prototype.match() (MDN)"
    checked: 2026-12-09
    expect: ["match()"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/replace
    title: "String.prototype.replace() (MDN)"
    checked: 2026-12-09
    expect: ["replace()"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp
    title: "RegExp (MDN)"
    checked: 2026-12-09
    expect: ["regular expression"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A cleanup script extracts product codes from free text, redacts card shaped digit groups, finds the position of a separator, and splits a comma separated row that contains quoted commas. Inline string arguments work for simple cases, yet capture substitution in a replacement string and regex based splitting need precise rules. The ticket asks for the four pattern facing string methods, their return values, and the cases where plain string arguments are safer.
:::

## What you need to know

### Core ideas


**match and matchAll**: String match without the global flag returns the first match with capture details and index information. With the global flag it returns an array of full match strings without group details. matchAll requires the global flag and yields an iterator of detailed matches, which suits processing every occurrence with context. Choose match, global match, or matchAll by the detail needed per occurrence.

**replace with captures**: String replace substitutes the first match, or every match with the global flag, using either a string pattern or a regular expression. Replacement strings interpret dollar patterns such as $1 for capture groups and $& for the whole match. A replacer function receives match details and returns the replacement text for computed substitutions. State dollar patterns or replacer arguments before predicting replacement text.

**search positions**: String search returns the index of the first match for a pattern, or negative one when nothing matches. It accepts only a regular expression argument and ignores a global flag for positioning purposes. Search answers where questions, while test answers whether questions, and the two should not be interchanged in validation code. Use search for positions and test for boolean presence.

### How the pieces fit together


**split with patterns**: String split divides text at separator matches, where the separator may be a string or a regular expression. Regex separators can consume surrounding spaces or delimiters through the pattern itself. A limit argument caps the number of returned pieces, with the remainder discarded rather than merged. Design the separator pattern to consume exactly the intended delimiter text.

**String versus pattern arguments**: Plain string arguments to replace and split match literally, which avoids escaping work for fixed delimiters. Pattern arguments gain classes, quantifiers, and captures at the cost of escaping concerns for literal text. Choosing literal arguments for comma and space separators removes a class of accidental pattern bugs. Prefer literal string arguments when the separator or target is fixed text.

**Function replacers**: A replacer callback receives the full match followed by capture groups, offset, and the whole string. It can format each occurrence differently, such as padding numbers or uppercasing codes. Returning a value from the callback decides each replacement independently, which string dollar patterns cannot express. Use callback replacers when each match needs computed replacement text.

| Method | Global effect | Returns |
|---|---|---|
| match without g | first only with details | match result or null |
| match with g | all full matches | array of strings |
| replace | first or all with g | new string |
| search | first position only | index or negative one |
| split | all separators | array of pieces |

### Checking your understanding

Run the same text through match with and without the global flag and record the shape of each result, including whether group details and an index property accompany the output. The contrast explains why extraction code must pick the form matching its needs rather than treating match as one fixed behaviour. Next, replace with a dollar pattern and then with a callback that uppercases each match, comparing outputs when captures guide the substitution. A final split exercise applies a literal comma separator and then a pattern separator that also consumes spaces, showing how pattern design controls piece cleanliness. Recording those three contrasts builds a decision table learners can reproduce under exam pressure without memorising isolated facts.

## How it works in practice

Global matching extracts both codes, a capture substitution redacts the digits while keeping letters, search finds the keyword position, and a pattern split consumes the optional space after commas.

```js
const text = "code AB-12 and CD-34";
const codes = text.match(/[A-Z]{2}-[0-9]{2}/g);
const redacted = text.replace(/([A-Z]{2})-[0-9]{2}/g, "$1-XX");
const at = text.search(/and/);
const parts = "a, b,c".split(/,\s*/);
console.log(codes, redacted, at, parts);
```

The global match returns the two code strings without group detail, which suits collection tasks. The replacement keeps each captured letter pair through the $1 pattern and writes XX in place of the digits for both occurrences. Search returns 15 as the index where the word and begins. The split pattern consumes the comma plus following spaces, producing clean pieces without leading blanks. Exam questions distinguish these return shapes and the dollar substitution rules, and they include literal argument cases where pattern behaviour would be a wrong prediction. Naming method, flag state, and argument kind settles each prediction before any substitution is traced.

### Diagnostic follow-up

A cleanup routine splits `"a,b",c` on commas and produces three pieces, even though the first comma is inside quotes. The current `.split(/,\s*/)` handles a simple unquoted row only; it is not a CSV parser and does not track quote state. Use an approved CSV parser for quoted fields and keep the current regex for the documented simple input. Separately, verify the redaction replacement against both matches: `$1-XX` preserves the two captured letters and replaces the digits. Test a nonmatching string and a quoted comma row so a passing simple case does not imply full CSV support.

:::predict Splitting `"a,b",c` on commas gives three pieces, but the first comma is quoted. What should be changed?
Use a CSV parser that handles quoted fields; the simple split pattern only handles unquoted rows. Separately verify `$1-XX` preserves the captured letters for each match, and test both a simple row and a quoted-comma row.
:::

```oca-lab
{
  "id": "jsa-l-3.3b-branch",
  "type": "branch",
  "title": "Redact codes without claiming CSV support",
  "prompt": "Follow replacement capture evidence and choose a parser for quoted fields.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language specification. OpenCert Academy is independent of JavaScript standards bodies.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "For `code AB-12 and CD-34`, the replacement is `$1-XX`. What exact output is expected?",
      "choices": [
        {
          "label": "`code $1-XX and $1-XX`; replacement text is always literal.",
          "verdict": "avoid",
          "outcome": "In a replacement string, `$1` refers to the first capture group.",
          "explain": "Verify the capture group and replacement syntax."
        },
        {
          "label": "`code XX and XX`; the capture is deleted.",
          "verdict": "avoid",
          "outcome": "The replacement explicitly includes the captured letters.",
          "explain": "Trace the replacement string from left to right."
        },
        {
          "label": "`code AB-XX and CD-XX`; each `$1` inserts its two-letter capture.",
          "verdict": "best",
          "outcome": "The result follows both global matches and the replacement token.",
          "explain": "The original digits are replaced for each occurrence.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A different row is `\"a,b\",c` and must produce two CSV fields. What should the script use?",
      "choices": [
        {
          "label": "Use a CSV parser that understands quoted fields; keep regex split only for the documented unquoted form.",
          "verdict": "best",
          "outcome": "The chosen tool matches the input grammar.",
          "explain": "A comma inside quotes is data, not a delimiter."
        },
        {
          "label": "Use `.split(/,\\s*/)` and remove the extra field afterward.",
          "verdict": "avoid",
          "outcome": "The split has already lost quote context and field boundaries.",
          "explain": "Parse quoting as part of CSV syntax."
        },
        {
          "label": "Replace every comma with a semicolon before splitting.",
          "verdict": "avoid",
          "outcome": "A delimiter inside quoted data would still be changed.",
          "explain": "Use a parser that tracks quote state."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting group details from a global match.** Global match returns full match strings only, while matchAll yields detailed results per occurrence.
- **Forgetting dollar pattern meaning in replacements.** Sequences such as $1 and $& refer to captures and the whole match, not literal text.
- **Using search where a boolean test belongs.** Search returns a position index, so presence checks need test or an explicit index comparison.
- **Splitting with a pattern that leaves delimiter spaces.** Separator patterns should consume spaces that are part of the delimiter.
- **Escaping fixed literal text into patterns unnecessarily.** String arguments to replace and split already match literally and safely.
:::

:::exam-lens Exam focus
- Predict results for match with and without the g flag, plus matchAll iteration needs.
- Trace replace substitutions using capture dollar patterns and callback replacers.
- Choose search for positions and test for presence questions in validation code.
- Design split separators as literal strings or patterns and predict piece contents.
:::

## Summary

- **match and matchAll**: Choose match, global match, or matchAll by the detail needed per occurrence.
- **replace with captures**: State dollar patterns or replacer arguments before predicting replacement text.
- **search positions**: Use search for positions and test for boolean presence.
- **split with patterns**: Design the separator pattern to consume exactly the intended delimiter text.
- **String versus pattern arguments**: Prefer literal string arguments when the separator or target is fixed text.
- **Function replacers**: Use callback replacers when each match needs computed replacement text.
