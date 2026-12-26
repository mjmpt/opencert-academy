---
id: devops-l-3.1
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-3.1]
lang: en
title: "Choose YAML or JSON for network automation data"
summary: "Compare YAML and JSON as serialization formats and validate input before a Junos automation task uses it."
scenario: "A team keeps device inventory in YAML but receives API responses as JSON, and a malformed value caused a change job to target the wrong interface."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Data Serialization", "YAML", "JavaScript Object Notation (JSON)"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-tables-config-defining.html
    title: "Define Junos PyEZ Configuration Tables"
    checked: 2026-12-19
    expect: ["Tables are formatted using YAML", "Configuration scope"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A network team stores device inventory in a reviewed YAML file. A new job reads the file and applies a description to a named interface. One row contains a number where the job expects a string, and another omits the interface field. A careless script converts both values and starts connecting to devices. You must make the data format and validation rules explicit before any connection occurs.
:::

## What you need to know

### Serialization turns data into a portable representation

Serialization represents structured values in a form that can be stored, transmitted, and reconstructed by software. YAML and JSON are both used to express mappings, lists, strings, numbers, and boolean values. The format does not define whether a change is safe. That meaning comes from the program's schema and validation rules.

YAML uses indentation to express nesting and is often convenient for people editing configuration or inventory. A mapping associates keys with values; a sequence lists repeated items. Because indentation carries structure, inconsistent spaces can change meaning or cause a parse error. Values that look like dates, booleans, or numbers can also be interpreted differently by parsers. Quote values when the automation expects literal text, such as an interface description containing punctuation.

JSON uses braces for objects, brackets for arrays, quoted strings, and explicit separators. It is common in HTTP API requests and responses. JSON is comparatively strict and does not permit comments. This strictness helps clients exchange data predictably, but it can be less convenient for a human-maintained file with explanatory notes.

### Formats carry values, not operational intent

For example, these records describe a device and an interface:

```yaml
device: edge-01
interface: ge-0/0/0
description: "WAN handoff, circuit 8421"
```

```json
{
  "device": "edge-01",
  "interface": "ge-0/0/0",
  "description": "WAN handoff, circuit 8421"
}
```

The structures are equivalent for this simple record. Neither says that `edge-01` is authorized for the current change window. Neither checks that the interface exists. The automation must validate those constraints separately.

Juniper's exam objective calls out YAML and JSON as data serialization formats. Junos PyEZ also uses YAML for some table definitions. That does not mean every YAML file is a PyEZ table, or that JSON is only for REST. A format can appear at different boundaries: a human-maintained inventory file, a programmatic request, or an API response.

### Validate structure and meaning

Parsing checks whether the document is valid according to the format grammar. Schema validation checks whether expected keys and value types exist. Semantic validation checks whether values make sense for the requested operation. A file can parse while still containing a typo in a hostname or an invalid interface name. Use all three checks.

Before a job makes a network connection, reject unknown keys, missing required values, duplicate device names, and values of the wrong type. Check that the selected devices belong to the approved inventory. Where possible, compare the requested interface and configuration hierarchy against device facts gathered in a read-only phase. Never treat a parser's implicit type conversion as approval to change a device.

| Format | Strength | Caution |
|---|---|---|
| YAML | Readable for human-edited nested data; supports comments | Indentation and implicit scalar interpretation can surprise readers |
| JSON | Strict, widely used at API boundaries | Comments are not part of standard JSON syntax |
| Both | Represent structured values in portable text | Neither format validates device identity or change safety by itself |

Consider type ambiguity. A value such as `00123` may be a circuit identifier, not the integer 123. A parser that converts it to a number can remove leading zeroes. A value such as `no` may be interpreted as a Boolean by some YAML parsers, although the ticket may require the literal string `no`. Quote identifiers and text fields whose exact spelling matters. Then check their types after parsing rather than relying on how the source file looks in an editor.

The schema should define which fields are required, which are optional, and what each value means. A `devices` key might contain a list of records. Each record might require a unique `name`, a `management_address`, and a set of requested operations. A list should remain a list, even when it contains one element. If automation accepts both a scalar and a list for convenience, normalize that variation at the input boundary and test both forms. Keep the rest of the workflow working with one predictable internal representation.

Unknown fields deserve a deliberate policy. Rejecting them catches misspellings such as `interfase` before they become silent no-ops. In some public API clients, forward-compatible parsers may preserve fields they do not recognize. For a human-authored change file, strict validation is usually easier to review because a typo should stop the job. The correct choice depends on the boundary, but it should be intentional and documented.

## How it works in practice

The change job first parses the inventory into internal values. It then validates each record against a simple contract: `device`, `interface`, and `description` must be strings; all must be present; device names must be unique; and the description cannot be blank. It prints a plan with the count and names of target devices. The operator compares this plan with the ticket before the job opens a session.

If the data arrives from an API as JSON, the same internal validation applies. Do not write separate, weaker validation for the JSON path. If the task exports a report as JSON, encode values with a JSON library instead of concatenating strings. This prevents quotation marks or backslashes in a description from corrupting the output.

Keep secrets out of the inventory. Store references to an approved credential source and resolve them at run time. A serialized file is easy to copy, review, and retain, so it must not become an accidental password store.

When input originates from more than one system, normalize it before generating a device operation. An API may return a JSON number for a port identifier while a human-maintained YAML file stores the identifier as text. The application should define one canonical type and conversion rule. If conversion could change the value, reject it and ask for corrected source data. Avoid silent truncation, defaulting, or coercion because those behaviors make a malformed request appear valid.

Review should include the rendered plan, not only the raw YAML or JSON. A plan translates serialized values into the exact actions the automation intends to take. For example, it can list device, hierarchy, and requested description. The person approving the plan can compare it with the ticket and catch a wrong target even when the file is syntactically valid. For destructive operations, require an additional explicit confirmation step tied to the reviewed plan.

Generated outputs should also use a serializer. Manual string concatenation can produce invalid JSON when values contain quotes, newlines, or backslashes. A library handles escaping and encoding rules. After writing an output document, parse it again in a verification step or run it through the same schema check used by consumers. This catches serialization errors before another system consumes the file.

:::warning Common pitfalls
- Assuming valid YAML means a correct device change. Parsing and operational validation are separate steps.
- Changing indentation while editing nested YAML. Review the parsed structure before running a job.
- Treating numbers or booleans as strings without an explicit schema. Confirm types at the input boundary.
- Building JSON by joining strings. Use a serializer so special characters remain valid.
- Putting passwords into inventory because it is convenient. Keep credentials in an approved secret store.
:::

## Case evidence and diagnosis

When YAML inventory and JSON API data meet, define the conversion boundary explicitly. Suppose the inventory names `edge-17` and stores a port identifier as text, while the API returns a JSON object with an integer field called `port`. A parser can accept both documents and still leave the application with values that have different types and meanings. Before combining them, map each source field to a canonical internal field, state whether conversion is permitted, and reject values that lose information. A competing explanation for a wrong target is a stale inventory entry rather than a type conversion defect. Resolve that by printing a proposed plan containing the source record, normalized target, and intended interface before opening a device session. Check the plan against the change ticket and approved device list. Syntax checks answer whether the documents parse. Schema checks answer whether required fields and types exist. Semantic checks answer whether the values make sense for this task and this device. These checks are complementary. YAML's readability does not make indentation harmless, and JSON's strict syntax does not establish correct scope. Use a schema specific to each producer, log validation failures with a field path, and keep the original input available for audit without including secrets. This makes a bad value traceable to its source rather than silently converting it into a plausible but unintended request.

:::predict A YAML inventory contains `port: "007"`, while an API JSON response supplies `port: 7`; the change ticket identifies port `007` as a text-coded circuit field. Should the job normalize both values to integer 7 and continue?
No. The ticket defines a text identifier whose leading zero is meaningful. Preserve the YAML value as text and reject or explicitly map the API field until its contract can carry the identifier without loss. Show the unresolved mapping in the rendered plan and hold the device operation.
:::

:::exam-lens Exam focus
- Identify YAML and JSON as data serialization formats.
- Compare YAML's human-editable structure with JSON's strict API-friendly syntax.
- Separate parsing, schema validation, and semantic checks.
- Recognize that a data format does not supply authorization or change safety.
:::

## Summary

- YAML and JSON represent structured data for storage and exchange.
- YAML is often used for readable configuration files; JSON is common at API boundaries.
- Validate syntax, required fields, types, and operational meaning before connecting to devices.
- Use a serializer for generated JSON and keep secrets outside ordinary inventory files.
