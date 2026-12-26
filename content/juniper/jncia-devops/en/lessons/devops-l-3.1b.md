---
id: devops-l-3.1b
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-3.1]
lang: en
title: "Exchange JSON data with Junos automation tools"
summary: "Read JSON objects and arrays, validate values, and use JSON configuration input deliberately with PyEZ."
scenario: "An inventory service returns JSON containing per-device settings that must be checked before PyEZ loads configuration."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Data Serialization", "JavaScript Object Notation (JSON)"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["JSON", "format parameter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A controller system exports a JSON document with device names, interface settings, and descriptions. A PyEZ job reads the document and uses the values to prepare candidate configuration. The job fails on one device because the controller encoded an interface list as a string, while the script expected an array. You need to understand JSON's structure and explain how to validate it before using it as configuration input.
:::

## What you need to know

### JSON uses objects and arrays to organize values

JSON is a text format for representing data. An object contains name-value pairs inside braces. An array contains ordered values inside brackets. Strings use double quotes. JSON also supports numbers, Boolean values, and `null`. A parser converts the text representation into program values, but the application must still decide whether the parsed structure matches the expected contract.

For example, an object may describe one device, and an array may hold several interfaces:

```json
{
  "device": "edge-01",
  "interfaces": [
    {"name": "ge-0/0/0", "description": "WAN handoff"},
    {"name": "ge-0/0/1", "description": "Backup circuit"}
  ]
}
```

The field `interfaces` is an array of objects. If the controller instead sends one string, the document may still be valid JSON but it has a different shape. The client should reject it or handle the documented alternate form explicitly. It should not guess based on a value's first character.

### JSON syntax is strict

JSON uses double-quoted property names and string values. It does not include comments in the standard syntax. Commas separate members and array entries, but a trailing comma is invalid. These rules make JSON predictable for software exchange. They also mean a human-maintained JSON file is less convenient for annotations than YAML.

When generating JSON, use a library rather than building it by joining strings. A description might contain a quotation mark, backslash, or newline. A serializer escapes those characters correctly. Hand-built strings can produce invalid output or alter the intended value. After generating a document, parse it again or validate it against a schema before another service uses it.

### JSON can represent Junos configuration input

Junos PyEZ supports configuration data in JSON as well as other formats. The `Config` utility can load data from supported sources, and the format can be selected explicitly or indicated through an appropriate file extension. Juniper documents JSON configuration support for devices running Junos OS Release 16.1R1 or later. A client should still validate platform capability and the required input shape for the target operation.

Using JSON as configuration data does not make the change safe by itself. Validate the values, render a plan, load the narrow candidate, inspect the diff, and commit only through the approved process. If the JSON contains a complete configuration object when the task needs one interface statement, the data may be broader than intended. Scope is determined by the content and load operation, not by the fact that the input is JSON.

### Validate data before mapping it to a device

Check that required keys exist, value types match, lists are not empty when the task requires entries, and device identifiers are unique. Validate allowed values such as interface names against device facts or an approved inventory. Reject unexpected keys in a change file when they may indicate a spelling error. If data comes from an API that evolves, make the forward-compatibility policy explicit and preserve unknown values only when the application can safely ignore them.

| JSON value | Example | Validation concern |
|---|---|---|
| Object | `{"name":"edge-01"}` | Required keys and unknown fields |
| Array | `["ge-0/0/0","ge-0/0/1"]` | Expected element type and allowed members |
| String | `"WAN handoff"` | Exact content and quoting in generated configuration |
| Number | `90` | Range and whether the value is truly numeric |
| Boolean | `true` | Whether the application expects a Boolean or text value |
| Null | `null` | Whether omission or explicit absence is permitted |

## How it works in practice

The job receives the controller response and first parses it as JSON. It then validates that `device` is a string, `interfaces` is an array, and each array member contains a valid `name` and `description`. It rejects an unexpected string in place of the array and reports the schema mismatch without opening a device session.

Treat `null`, an absent key, an empty array, and an empty string as different conditions. An absent key means the producer did not supply the field. `null` means the producer supplied an explicit null value. An empty array says that the collection exists but has no members. An empty string is still a string, but may be invalid for a required name. The schema and task contract should determine which conditions are accepted. Avoid code that converts every one of them into the same default value.

Numeric values deserve similar care. JSON numbers do not preserve formatting such as leading zeroes, and a port identifier may be a string even when it contains digits. Do not parse every digit-like field as an integer. Define the intended type based on its meaning. A duration or count may be numeric and need range checks; a circuit code or device identifier may be text whose spelling must remain exact.

For accepted input, the program maps values into its internal configuration model. It does not pass arbitrary response fields directly to a device. It creates a candidate for one pilot router, checks the generated statements and diff, and verifies that the output contains only the requested interfaces. After approval, it applies the change and reads the active configuration back.

If the job exports results to another service, it uses a JSON serializer to produce the report. It includes a status for each device and escapes values correctly. The report does not include credentials or full configuration. A separate schema check confirms that downstream consumers receive the expected object and field types.

:::warning Common pitfalls
- Treating valid JSON syntax as proof that the data has the expected schema. Validate types and required fields.
- Assuming an array and a single value are interchangeable. Normalize only documented variations.
- Building JSON through string concatenation. Use a serializer for escaping.
- Expecting standard JSON to accept comments. Keep annotations in documentation or use another format.
- Assuming JSON input makes a broad configuration load safer. Review its scope and candidate diff.
:::

## Case evidence and diagnosis

A JSON document can be syntactically valid and operationally unsuitable. The distinction matters when an upstream service changes a field from an array to a string, or sends `null` when the consumer expects a list. A permissive loop may iterate over characters in a string and produce several invalid interface names. A permissive default may turn `null` into an empty list and make the job report success with no work performed. These behaviors hide the producer change. Validate top-level object shape, required keys, exact types, allowed values, and target scope before PyEZ loads configuration. A competing explanation for a failed load is that the JSON configuration syntax is wrong for the target release. Resolve it by validating the API contract first, then testing the accepted configuration document with the documented PyEZ format and a representative device. Keep these stages separate so a schema mismatch is not misreported as a Junos load failure. The generated plan should identify the device and each interface statement. Review the candidate diff after loading and before committing. A successful parse and a successful load are separate evidence points, and neither replaces the approved commit process. For exported results, use a serializer and parse the output again so quotes and line breaks in descriptions do not corrupt the report.

```oca-lab
{
  "id": "devops-l-3.1b-branch",
  "type": "branch",
  "title": "Validate the JSON boundary",
  "prompt": "Use the case evidence to select a safe administrative decision at each step.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A producer sends a string for the interfaces field. The JSON parses, but the approved schema requires an array. The deployment window has opened. What should the consumer do?",
      "choices": [
        {
          "label": "Coerce the string to an array and load configuration during the active window.",
          "verdict": "avoid",
          "outcome": "A silent conversion masks producer drift",
          "explain": "The schema explicitly requires an array, and an unreviewed load can broaden or misdirect the change."
        },
        {
          "label": "Reject the record, report the field path, and request a contract correction or approved versioned rule.",
          "next": "second",
          "verdict": "best",
          "outcome": "The device boundary remains closed",
          "explain": "Schema failure is actionable before a device session; preserve the source record and rerun validation after correction."
        }
      ]
    },
    "second": {
      "prompt": "The producer corrects the type. The record now names two interfaces, and the change ticket covers only the branch uplink. What checks are still needed?",
      "choices": [
        {
          "label": "Accept any valid JSON object because parsing succeeded.",
          "verdict": "avoid",
          "outcome": "Syntax does not establish operation scope",
          "explain": "The consumer still needs required keys, types, allowed values, and a reviewed target plan."
        },
        {
          "label": "Stop on the scope mismatch. After correction, validate the approved object, render the statements, and inspect the candidate diff before activation.",
          "verdict": "best",
          "outcome": "Each stage has reviewable evidence",
          "explain": "Schema and semantic checks precede loading; the candidate diff verifies the resulting scope before commit."
        }
      ]
    }
  }
}
```

:::predict The API returns valid JSON with `interfaces` set to the string `"ge-0/0/7"`; the job schema requires an array, and the deployment window is active. Should the job coerce the string into a one-item list and load it?
No. Reject the record as a schema mismatch and keep the device session closed. Ask the API owner to restore the documented array shape or approve a versioned compatibility rule, then rerun validation and inspect the rendered plan before loading any configuration.
:::

:::exam-lens Exam focus
- Recognize JSON as a data serialization format alongside YAML.
- Distinguish objects, arrays, strings, numbers, Booleans, and null values.
- Explain why parsing and schema validation are different checks.
- Identify JSON as one supported Junos PyEZ configuration data format.
:::

## Summary

- JSON represents structured values with objects and arrays.
- Its strict syntax suits API exchange, while comments are not standard JSON data.
- Use a parser, schema checks, and semantic validation before device operations.
- Junos PyEZ supports JSON configuration input, but the data scope still needs review.
- Serialize output with a library and verify the resulting document.
