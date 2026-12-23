---
id: pcpp1-l-037
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-4.3
lang: en
title: Exchange JSON and XML with a service
summary: Serialize structured Python data and validate JSON or XML responses before using them.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/json.html
  title: json, JSON encoder and decoder
  checked: '2026-12-23'
  expect:
  - JSON encoder and decoder
  - Be cautious when parsing JSON data from untrusted sources
- url: https://docs.python.org/3/library/xml.etree.elementtree.html
  title: xml.etree.ElementTree, The ElementTree XML API
  checked: '2026-12-23'
  expect:
  - The ElementTree XML API
  - implements a simple and efficient API for parsing and creating XML data
- url: https://docs.python.org/3/library/urllib.request.html
  title: urllib.request, Extensible library for opening URLs
  checked: '2026-12-23'
  expect:
  - The urllib.request module defines functions and classes which help in opening URLs
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Two service formats carry the same report record

A regional operations team receives device inventory from two suppliers. One endpoint returns JSON, while an older inventory gateway exports XML. A nightly Python job must normalize both into the same internal records without confusing missing values, malformed payloads, or text that only looks numeric.

## JSON values, XML elements, and scoped parsing

### JSON maps naturally to Python values

JSON represents objects, arrays, strings, numbers, booleans, and null. Python's `json` module converts those structures to dictionaries, lists, strings, numbers, booleans, and `None`. Use `json.loads` when the input is text and `json.load` when reading a text stream. The corresponding output methods are `json.dumps` and `json.dump`. The distinction matters at network boundaries: an HTTP response body is bytes, and must be decoded using its declared or documented character encoding before passing text to `json.loads`.

The JSON object type becomes a Python dictionary. Array values become lists. JSON `null` becomes `None`, which is different from an absent object key. Code should check both key presence and value validity when the schema distinguishes “not supplied” from “explicitly empty.” A dictionary lookup with `record.get("rack")` returns `None` for both an absent key and a present key whose value is null, so use `"rack" in record` when the distinction affects a decision.

### XML is a tree, not a dictionary

XML expresses nested elements, attributes, and text. `xml.etree.ElementTree` parses the document into `Element` nodes. An element has a tag, an attribute dictionary, text, and children. This model differs from JSON: repeated XML tags are separate child elements, attributes are not children, and the same tag name may occur at different nesting levels.

Use `ET.fromstring(text)` for a document already held in a string. Use `ET.parse(file)` for a file and call `getroot()` on the resulting tree. `root.findall("device")` selects matching direct children, while `root.iter("device")` searches descendants. Choose deliberately. A nested `<device>` in a history section should not accidentally be treated as a current inventory record just because it has the same tag.

XML element text is generally text, even when it contains digits. Convert it explicitly and handle empty or malformed values. Attributes are accessed with `element.get("serial")`; an absent attribute returns `None` unless a default is supplied. Namespaces change the expanded tag name, which means a query for the bare tag can return no results. For a known namespace, bind a prefix in the namespace map supplied to the query.

### Validate the contract after parsing

Parsing confirms that the payload is syntactically valid. It does not prove that the payload matches the application's contract. A JSON decoder can return a list where your code expected an object. XML can be well-formed while omitting a required serial number. Validate the top-level type, required fields, field types, allowed values, and reasonable input size before acting on the data.

| Format or stage | Python representation | Useful operation | Check before use |
|---|---|---|---|
| JSON object | `dict` | `json.loads(text)` | Top-level type and required keys |
| JSON array | `list` | Iterate in received order | Item type and count |
| XML document | Element tree | `ET.fromstring(text)` | Root tag and expected namespace |
| XML attribute | `str` or `None` | `element.get(name)` | Presence and allowed format |
| XML child text | `str` or `None` | `element.find(path)` | Empty value and conversion errors |

### Keep a normalized internal record

The supplier formats are external contracts, not ideal internal models. Convert them to one small, documented record shape after validation. A normalized record might contain a string asset identifier, a location string, and a boolean active flag. The JSON adapter and XML adapter can differ in parsing but should produce the same keys and types. Downstream inventory reconciliation then has one path rather than format-specific branches throughout the application.

Decide how to handle unknown fields. A documented policy may ignore unused fields for compatibility or reject them to surface contract changes. Keep required identifiers strict because inventing one can merge unrelated equipment. Create XML elements and assign text or attributes through ElementTree to handle escaping. JSON serialization uses `json.dumps`. Define how optional values map because tuples become JSON arrays and XML has no JSON-style null value.

## Validate parsed types and extract expected data

The operations job accepts one JSON response and one XML export, validates each, then returns the same compact internal shape. The example uses fixture strings so it can be run without contacting a live supplier.

```python
import json
import xml.etree.ElementTree as ET

json_payload = '{"assets":[{"id":"sw-104","site":"west","active":true}]}'
xml_payload = """<inventory>
  <asset id="sw-205"><site>east</site><active>false</active></asset>
</inventory>"""

def from_json(text):
    document = json.loads(text)
    if not isinstance(document, dict) or not isinstance(document.get("assets"), list):
        raise ValueError("JSON inventory must contain an assets list")
    result = []
    for item in document["assets"]:
        if not isinstance(item, dict) or not isinstance(item.get("id"), str):
            raise ValueError("each JSON asset needs a string id")
        site = item.get("site")
        active = item.get("active")
        if not isinstance(site, str) or not isinstance(active, bool):
            raise ValueError("site must be text and active must be boolean")
        result.append({"id": item["id"], "site": site, "active": active})
    return result

def from_xml(text):
    root = ET.fromstring(text)
    if root.tag != "inventory":
        raise ValueError("unexpected XML root")
    result = []
    for asset in root.findall("asset"):
        asset_id = asset.get("id")
        site_node = asset.find("site")
        active_node = asset.find("active")
        if not asset_id or site_node is None or active_node is None:
            raise ValueError("each XML asset needs id, site, and active")
        if active_node.text not in ("true", "false"):
            raise ValueError("active must be true or false")
        result.append({
            "id": asset_id,
            "site": (site_node.text or "").strip(),
            "active": active_node.text == "true",
        })
    return result

records = from_json(json_payload) + from_xml(xml_payload)
print(records)
```

Each adapter checks the document and required fields before producing the same three-field record. The active flag is a Boolean internally, although XML encodes it as text.

For real responses, enforce a timeout and maximum body size, then decode, parse, and validate. Catch `json.JSONDecodeError` or `ET.ParseError` at the format boundary. Record supplier and batch identifiers without logging the full body. Report validation `ValueError` as a contract problem, not a network outage.

If the supplier adds a field such as `model`, decide whether the adapter should preserve it. If that field is needed by inventory search, add it to the normalized shape and update both format adapters. If it is not needed, ignoring it may be the deliberate compatibility policy. Avoid passing raw parsed structures directly into database writes, because that couples persistence to whichever supplier happened to provide the current payload.

Use `findall("asset")` because records are immediate children of the root. If the supplier adds `<region>` wrappers, update the path to `findall("region/asset")`. Reflect the documented schema rather than returning whichever nodes happen to match.

| Decision | JSON example | XML example | Why it matters |
|---|---|---|---|
| Required identifier | `item.get("id")` plus type check | `asset.get("id")` | Prevent records without stable identity |
| Boolean conversion | Require a Python `bool` | Accept only defined text values | Avoid treating nonempty text as true |
| Malformed input | `json.JSONDecodeError` | `ET.ParseError` | Classify the source and reject bad batch |
| Optional field | Check key membership | Check attribute or child existence | Preserve absent versus empty policy |

## Compare a JSON object and a controlled XML element

The [Python JSON encoding and decoding examples](https://docs.python.org/3/library/json.html#basic-usage) document objects, arrays, and scalar values. The [ElementTree tutorial](https://docs.python.org/3/library/xml.etree.elementtree.html#parsing-xml) shows parsing XML text with `fromstring()`. The fixture uses two short, trusted strings representing the same status, and requires the expected application shape.

```python
import json
from xml.etree import ElementTree

json_input = '{"id": "R14", "state": "ready"}'
xml_input = '<report id="R14"><state>ready</state></report>'
record = json.loads(json_input)
root = ElementTree.fromstring(xml_input)

assert isinstance(record, dict)
assert root.tag == "report"
assert (record["id"], record["state"]) == (root.get("id"), root.findtext("state"))
print(record["state"])
```

Both parsers reconstruct different in-memory representations. The subsequent comparisons check the precise fields shared by the report contracts. Valid syntax alone does not guarantee that the JSON top level is an object or that the XML root is report. Apply input limits and a parser appropriate to the trust boundary before processing external documents. These examples verify local, known values and do not load external XML resources.

## Bound and validate inputs separately from syntax

- Calling `json.loads` with response bytes that were decoded using an assumed encoding. Follow the service's content contract and decode explicitly.
- Assuming successful parsing means the payload is valid for the application. Check the top-level type and required fields.
- Treating `None`, a missing key, and an empty string as interchangeable. Define what each means in the supplier contract.
- Using `root.iter("asset")` when only direct inventory children are records. Match the documented hierarchy.
- Converting XML text with `bool(text)`. The string `"false"` is nonempty and therefore truthy in Python.
- Catching every exception and continuing with an empty list. That makes a broken integration look like an empty inventory.

## Recognize JSON and XML parsing behavior for the exam

- Distinguish JSON text loading and dumping from stream-based `load` and `dump` operations.
- Map JSON values to Python built-in types and recognize that JSON null maps to `None`.
- Parse XML into an ElementTree and distinguish tags, attributes, text, and children.
- Separate syntax parsing from schema validation and normalize external formats into a consistent model.
- Handle malformed JSON and XML with their format-specific exceptions.

## Check both formats against the same application contract

- JSON objects and arrays become Python dictionaries and lists.
- ElementTree models XML as nested elements with tags, attributes, text, and children.
- Valid syntax does not guarantee a valid application record.
- Validate identity, types, optional values, and size before processing external data.
- Use separate adapters to map different wire formats to one internal record shape.
- Treat malformed input as an ingestion problem with a useful source context.
