---
id: ccnaauto-l-1.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.1, ccnaauto-1.2]
title: "Choose and parse structured data formats"
summary: "A network team receives inventory exports in JSON, YAML, and XML."
scenario: "A network team receives inventory exports in JSON, YAML, and XML. An automation job must validate the fields before it changes device settings."
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8259
    title: "RFC 8259: The JavaScript Object Notation (JSON) Data Interchange Format"
    checked: 2026-12-19
    expect: ["JSON", "object is an unordered collection"]
  - url: https://netascode.cisco.com/docs/guides/branch/03_understanding-nac/
    title: "Introduction to Cisco Network as Code"
    checked: 2026-12-19
    expect: ["Declarative models can be represented in various formats, such as YAML, JSON, or XML", "YAML as the primary format"]
  - url: https://developer.cisco.com/docs/catalyst-center/quickstart/
    title: "Cisco Catalyst Center API quickstart"
    checked: 2026-12-19
    expect: ["parsed and represented in Python using dictionaries"]
  - url: https://www.rfc-editor.org/rfc/rfc7303
    title: "RFC 7303: XML Media Types"
    checked: 2026-12-19
    expect: ["application/xml", "Extensible Markup Language (XML)"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A network operations team gets device inventory from three systems. One exports JSON, another YAML, and a legacy controller sends XML. A Python job reads each file, checks required fields, and creates a review report. It must not treat a missing value as an instruction to erase a device setting.
:::

## What you need to know
### Structured data represents values and relationships
Structured formats encode data so software can parse it without guessing from visual layout. A parser turns the text into native values such as dictionaries, lists, strings, numbers, booleans, and null-like values. The format does not guarantee that the data is correct for your application. A successful parse only means the syntax is acceptable.

JSON represents objects as name and value pairs and arrays as ordered sequences. It has a small set of value types and is common in HTTP APIs. Object member order does not carry meaning. A consumer should find values by key, not by assuming that a field appears in a certain position. JSON strings require double quotes. The tokens for true, false, and null are lowercase.

YAML is designed to be readable in configuration files. Indentation expresses nesting, lists use a leading dash, and mappings pair keys with values. A YAML parser can accept constructs that look simple but have implicit typing rules. Use explicit strings for identifiers that could be mistaken for numbers, dates, or booleans. For example, a switch name such as `on` should be quoted if the parser or toolchain might interpret it as a boolean.

XML marks elements with start and end tags. It can represent nested elements and attributes. Namespaces distinguish elements that share a local name but come from different vocabularies. When reading XML, inspect the document structure and namespace handling instead of searching raw text for a tag name. A tag may appear in more than one namespace or at a different nesting level.

### Parsing is separate from validation
A parser checks syntax and creates values. Your program must then validate the expected shape and meaning. Check that the root is the expected object or list, required keys are present, values have suitable types, and identifiers match an allowed pattern. Validate ranges and allowed choices before using a value in a configuration change.

Treat external data as untrusted input. Do not execute parsed strings. Do not pass an API field directly into a shell command or configuration template. Keep parsing errors, schema errors, and business rule failures distinct in logs. That makes a malformed export easier to diagnose than a generic automation failure.

| Format | Useful strength | Operational concern |
| --- | --- | --- |
| JSON | Common API payload format with direct mapping to basic data types | Strict quoting and no comments in standard JSON |
| YAML | Readable by operators and convenient for configuration | Indentation and implicit typing can change how a value is read |
| XML | Explicit element structure and attributes, often used by established interfaces | Namespaces and nested structure require deliberate traversal |

## How it works in practice
Suppose a change ticket supplies this JSON document:

```json
{
  "device": "edge-rtr-07",
  "site": "west",
  "enabled": true,
  "interfaces": ["GigabitEthernet0/0", "GigabitEthernet0/1"]
}
```

A small Python program can parse JSON and check fields before creating a proposed change:

```python
import json
from pathlib import Path

record = json.loads(Path("inventory.json").read_text(encoding="utf-8"))
required = {"device", "site", "enabled", "interfaces"}
if not isinstance(record, dict) or not required.issubset(record):
    raise ValueError("inventory record is missing required fields")
if not isinstance(record["device"], str) or not record["device"]:
    raise ValueError("device must be a non-empty string")
if not isinstance(record["enabled"], bool):
    raise ValueError("enabled must be a boolean")
if not isinstance(record["interfaces"], list):
    raise ValueError("interfaces must be a list")
```

Parsing does not prove that `west` is a valid site or that each interface exists. Those checks need an authoritative inventory or an API lookup. A safe workflow produces a proposed change, records the source ticket, and waits for the normal approval before applying it.

For YAML or XML, use a maintained parser rather than hand-written splitting or regular expressions. Confirm the parser's security guidance before loading data from outside the team. Avoid features that construct arbitrary objects when a basic data parser is sufficient. Keep a small sample file for each format in version control so a change to the input shape is visible during review.

A useful contract describes both field names and allowed values. For example, an inventory contract can say that `device` is a non-empty string, `enabled` is a boolean, and `interfaces` is a list of strings. It should also state whether an absent field means “unknown,” “leave unchanged,” or “clear the value.” Those meanings are application rules. JSON, YAML, and XML do not decide them for you. Write the contract beside the code that consumes the document, then test valid and invalid samples against it.

When two formats carry the same record, compare the parsed result instead of comparing their text. YAML permits comments and whitespace choices that do not alter its data model. XML has explicit elements and can carry attributes, while JSON groups values into objects and arrays. A conversion tool may normalize whitespace or key order. It must not silently change a string identifier into a number or turn a missing property into an empty string. Preserve the source file with the ticket so a reviewer can trace an unexpected value to its origin.

For network automation, validation should also enforce operational boundaries. A parsed interface name can be syntactically valid but absent from the device. A site field can be a string but not a site in the inventory. Check those references against the approved source of truth. If validation fails, stop before generating device commands. Report the record key and failed rule, while redacting tokens, shared secrets, and personal data. This separates data-quality failures from connection failures and makes retries safer.

When a job fails, preserve the original input and report the file name, record identifier, and validation reason. Avoid logging credentials or full payloads if they can contain sensitive values. A useful error says which required field failed and why, while redacting secret fields.

:::warning Common pitfalls
- Treating valid syntax as proof that the payload meets the automation schema. Parse first, then validate structure and meaning.
- Depending on JSON object ordering. Look up fields by key.
- Leaving YAML identifiers unquoted when they resemble booleans or numbers. Quote values whose string type matters.
- Searching XML by a local tag name without accounting for namespaces. Use a parser and match the full namespace and path.
- Converting every value to a string. Preserve booleans, numbers, lists, and null values as their actual types.
- Applying changes immediately after parsing. Validate against authoritative state and follow the change approval process.
:::

:::exam-lens Exam focus
- Choose JSON, YAML, or XML based on the interface and the task, not personal preference.
- Recognize mappings, sequences, nested values, and basic scalar types.
- Explain why parsing and schema validation are different steps.
- Read a Python data structure produced from a parsed document.
:::

:::predict A controller export lists site `harbor-07` with VLAN ID `"210"` as text, while the approved schema requires an integer and the neighboring JSON record uses `210`; what should the validation step report before any device change?
The parser should preserve the source value long enough to report a type mismatch for `harbor-07`, reject or explicitly normalize it according to the schema, and stop the change workflow until the record passes validation. A syntactically valid JSON document can still violate the data contract.
:::

## Summary
- Structured formats let programs exchange data without relying on visual layout.
- JSON is common in APIs, YAML is common in readable configuration, and XML uses tagged elements and attributes.
- Parsers create program values but do not validate operational meaning.
- Validate required fields, types, ranges, and identifiers before using input.
- Treat imported data as untrusted and keep secrets out of logs.
