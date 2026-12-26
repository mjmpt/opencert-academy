---
id: encor-l-6.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.2]
lang: en
title: "Constructing valid JSON encoded files for automation payloads"
summary: "JSON objects pair double quoted names with values inside braces. Arrays, nesting and commas follow strict separator rules with no trailing comma. Booleans use true and false spellings on the wire. Python dictionaries serialize to JSON through a library encoder reliably. Parser validation separates syntax faults from model validity faults."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8259.txt
    title: "RFC 8259, The JavaScript Object Notation Data Interchange Format (IETF)"
    checked: 2026-12-10
    expect: ["JavaScript Object Notation"]
  - url: https://docs.python.org/3/library/json.html
    title: "Python json module documentation"
    checked: 2026-12-10
    expect: ["JSON"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An automation script fails when it posts an interface change to a controller API. The error response points at the payload, and inspection shows trailing commas, unquoted strings and a nested object closed with the wrong bracket. The engineer must rebuild the request body as valid JSON, with correct string quoting, number formats, booleans and nesting. The lesson teaches the grammar rules that API servers enforce before any device logic runs.
:::

## What you need to know

### JSON values, objects and arrays form the grammar

JSON text represents values in a small grammar. Objects pair a quoted name with a value inside braces. Arrays list values inside brackets separated by commas. Strings use double quotes. Numbers follow a decimal format with no leading plus sign and no unquoted special values. The literals true, false and null express booleans and absence. Object names must be strings, so bare words such as name without quotes are invalid. Trailing commas after the last member or element are invalid in strict JSON. Comments are not part of the grammar. Exam construction questions test those rules by presenting payloads with one violation each. The disciplined repair method checks structure from the outside inward: outermost brackets match, each object member has a quoted name, a colon and a value, separators appear only between members and strings never contain unescaped control characters. A parser error position often points near the violation, which helps locate the offending comma or quote during debugging

### Nesting mirrors the data model tree

API payloads nest objects and arrays to mirror resources. An interface resource may contain a name, type object, enabled boolean and an addresses array holding address objects. Each nested object repeats the name, colon and value pattern with its own braces. Indentation helps humans read structure but carries no grammatical meaning. Matching bracket pairs by indentation is the practical construction habit. A missing closing brace at the innermost object shifts every later member into the wrong parent and produces errors far from the typo. Python json tooling helps by serializing dictionaries to valid text and parsing text back to dictionaries, which removes manual bracket errors in generated payloads. Exam stems at this level may show a Python dictionary and ask for the JSON text, or show JSON text and ask which Python structure it becomes. The mapping is direct: JSON object to Python dict, JSON array to Python list, true to True, false to False and null to None. Numbers pass through as int or float values depending on format

### Strings, numbers and booleans cause most faults

String faults include single quotes instead of double quotes, unescaped double quotes inside text and raw line breaks inside a string value. Valid text can escape quotes and backslashes where needed. Number faults include leading zeros in integers, unquoted numeric strings presented as numbers and missing values after colons. Boolean faults include capitalized True and False forms copied from Python literals into JSON text. Those values look correct to a programmer and fail strict parsers immediately. Construction discipline therefore separates serialization language from wire language. Python code writes True in a dictionary, and the json encoder emits true on the wire. Handwritten payloads in shell examples must use JSON spellings directly. Exam options exploit that boundary relentlessly. A payload with True, a trailing comma and single quoted keys contains three faults, and the correct option is often the only payload with zero faults rather than the payload that looks most familiar to a Python reader

### Validation closes the construction loop

Valid construction ends with validation, not with visual confidence. A parser load checks the file or request body. A schema aware API then checks required fields, types and allowed values after JSON syntax passes. Syntax validity and model validity are separate gates. A payload can be perfect JSON and still fail because a required interface name is absent or an enum value uses an unsupported spelling. Exam questions respect that order by presenting a syntax error option and a semantic error option as different faults. Operational debugging follows the same order: parse locally first, then send, then read the API error body which often names the model path. Pretty printing with indentation is useful during review and harmless to parsers. Minification is useful for transport size and harmful to human review. The objective verb is construct, so students should practice producing a complete small payload from a field list without a template. That production skill transfers directly to RESTCONF and controller API work in later lessons

## How it works in practice

The failed interface payload is rebuilt as a small valid JSON object with nested type data and one address entry. The text below follows the grammar rules from this lesson and parses cleanly.

```text
{
  "name": "GigabitEthernet0/0/1",
  "type": "iana-if-type:ethernetCsmacd",
  "enabled": true,
  "description": "Uplink to Plant B peer",
  "mtu": 1500,
  "ipv4": {
    "address": [
      {
        "ip": "10.255.1.1",
        "netmask": "255.255.255.252"
      }
    ]
  }
}
```

Structural reading confirms validity in passes. The outermost braces pair correctly. Each object member uses a double quoted name, a colon and a value. The enabled field uses the JSON literal true rather than a Python spelling. The mtu value is an unquoted number. The ipv4 object contains an address array with one address object, and every bracket closes at the level indentation suggests. A local parser accepts the text, which separates syntax validity from the model question of whether the controller accepts the chosen type enumeration value.

The script repair then serializes a Python dictionary through the json library during generation, so future payloads inherit valid quoting and literal spellings from the encoder. Handwritten examples in run books still follow the strict grammar because operators copy them into test tools. Recording both habits in the automation standard prevents recurrence: generated payloads come from serializers, documented examples pass a parser check before publication. The payload fault class disappears from the team error log after that standard is adopted.

### Comparison

| Grammar element | Valid form | Typical invalid form |
| --- | --- | --- |
| Object member | Double quoted name, colon, value | Bare name or equals sign |
| String | Double quotes with escapes where needed | Single quotes or raw line breaks |
| Number | Decimal digits without leading plus | Quoted number presented as a numeric field |
| Boolean and null | true, false, null spellings | Python True, False, None spellings in JSON text |

:::warning Common pitfalls
- Adding trailing commas after the last member because another programming language allows them.
- Copying Python True and False literals into a handwritten JSON payload.
- Quoting object names with single quotes in shell examples copied from Python code.
- Closing a nested object with a bracket and shifting later members to the wrong parent.
- Declaring a payload correct after visual inspection without running a parser check.
:::

:::exam-lens Exam focus
- Build objects, arrays, strings, numbers, booleans and null with strict JSON grammar.
- Match nested brackets by structure rather than by visual indentation alone.
- Convert between Python dictionaries and JSON text with correct literal spellings.
- Validate syntax locally before treating an API model error as a payload fault.
:::

:::predict An API rejects a payload before applying any change. The body contains a bare word for a device name and a trailing comma after the final object member. What should be corrected before retrying?
Quote the device name as a JSON string and remove the trailing comma. Validate the complete JSON structure before sending another request.
:::

```oca-lab
{
  "id": "encor-l-6.2-branch",
  "type": "branch",
  "title": "Repair and verify a JSON payload",
  "prompt": "Choose the response supported by the operational evidence, then reassess after the follow-up fact.",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "A controller rejects a request body containing an unquoted device name and a trailing comma. What is the next step?",
      "choices": [
        {
          "label": "Retry the same request because the controller may accept it on another attempt.",
          "verdict": "avoid",
          "outcome": "Invalid payload repeated",
          "explain": "Syntax errors are deterministic and do not recover through retries."
        },
        {
          "label": "Quote the name as a string, remove the trailing comma, and validate the JSON before sending.",
          "verdict": "best",
          "outcome": "Payload corrected",
          "explain": "Both reported issues violate JSON syntax; validation catches them before another API call.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The corrected payload parses, but the API reports a missing required field. What should the engineer inspect?",
      "choices": [
        {
          "label": "Compare the payload fields with the documented API model and add the required field with the correct type.",
          "verdict": "best",
          "outcome": "Model-aligned payload",
          "explain": "The API model defines required fields and their expected types."
        },
        {
          "label": "Keep changing punctuation until the server accepts the body.",
          "verdict": "avoid",
          "outcome": "Schema issue misclassified",
          "explain": "A missing required field is a payload completeness issue after syntax validation."
        }
      ]
    }
  }
}
```

## Summary

- JSON objects pair double quoted names with values inside braces.
- Arrays, nesting and commas follow strict separator rules with no trailing comma.
- Booleans use true and false spellings on the wire.
- Python dictionaries serialize to JSON through a library encoder reliably.
- Parser validation separates syntax faults from model validity faults.
