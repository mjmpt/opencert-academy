---
id: redis-l-005
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.3
lang: en
title: Model application records as Redis JSON documents
summary: Choose JSON documents when an application record has nested objects or arrays that need structured access.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/json/
  title: JSON (Redis)
  checked: '2026-12-13'
  expect:
  - JSON.SET
  - JSON.GET
  - JSONPath
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python) (Redis)
  checked: '2026-12-13'
  expect:
  - decode_responses=True
  - Close the Redis connection
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types (Redis)
  checked: '2026-12-13'
  expect:
  - structured, hierarchical arrays and key-value objects
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional equipment rental company is replacing a Python service that stored each rental contract as a JSON string. Support staff need to read a customer address and a list of rented devices, while another endpoint updates the contract status. The team wants to keep those values in one structured record and avoid decoding and rewriting the whole string for every field change.
:::

## What you need to know

### Pick JSON for nested records

Redis JSON stores a document made from JSON values such as objects, arrays, strings, numbers, booleans, and null. It fits application records whose fields have meaningful nesting. A rental record might contain a customer object and a devices array. JSON paths let a client address part of that record. Redis can return or update a selected path without making the application parse and serialize a string for every field-level operation.

A Redis String can also hold serialized JSON text. In that design, Redis treats the document as an opaque byte sequence. The application must fetch the value, decode it, modify a Python object, encode the whole result, and write it back. That approach can be reasonable when the application always reads and replaces the complete value and has no need for server-side path operations. It is a poor fit when multiple parts of an application need independent structured access or when a narrow update should not overwrite unrelated fields.

A Hash models a flat collection of string fields and values. It works well for compact records with a small set of top-level attributes, such as a session with an owner, status, and timestamp. It does not natively express a nested array of devices or a nested address object. Splitting such a record across a Hash plus separate keys is possible, but it creates more key lifecycle and consistency decisions. Use JSON when hierarchical shape is part of the application model, rather than choosing it just because the input arrived as JSON.

### Root values and paths

The JSONPath root is `$`. It identifies the entire document. A path such as `$.customer.city` addresses a nested object member, and a path such as `$.devices[0].serial` addresses a member inside the first array item. Paths are not Python expressions. They are arguments understood by RedisJSON commands and the client API.

The meaning of a read can depend on the path syntax and command behavior. With JSONPath, a read may return matches in an array-shaped result, even when the path selects one value. A whole-document read at `$` therefore commonly has an outer list containing the root object. Code should inspect returned values rather than assume that every `json().get()` result is a dictionary. For a known single property, write a helper that handles no match and the expected result shape explicitly.

### The client track

This course follows the Python `redis-py` client track and Redis's shared data model. Other client-library names are not programming exam languages. In redis-py, `client.json()` exposes JSON commands when the connected Redis deployment provides JSON support. The client library does not make JSON commands available on a server that lacks the required capability. Confirm that the target deployment supports Redis JSON before a rollout, and test a harmless read or capability check in the intended environment.

For normal redis-py values, response decoding is a separate choice. `decode_responses=True` converts byte responses from ordinary commands into Python strings. JSON commands return structured values through their JSON-aware interface, but response settings can still affect ordinary String or Hash operations in the same application. Configure decoding deliberately and keep binary data clients separate if those responses must remain bytes.

### Comparison for a rental record

| Representation | Shape and access | Good fit | Main cost |
|---|---|---|---|
| Redis String with encoded JSON | Opaque text to Redis | Whole-document reads and replacements | Application decodes and rewrites the value |
| Redis Hash | Flat field/value map | Small, shallow records | Nested structures need a different model |
| Redis JSON | Nested objects and arrays with paths | Records with independently accessed nested values | Requires JSON support and deliberate path handling |

## How it works in practice

Assume the service receives a validated contract object. Use a namespaced key that identifies the record, and set the root document with the redis-py JSON interface. The example uses a Python dictionary rather than hand-built JSON text, which avoids quoting and escaping mistakes in application code.

```python
import redis

client = redis.Redis.from_url(
    "redis://localhost:6379/0",
    decode_responses=True,
)
contract = {
    "contract_id": "R-8042",
    "status": "active",
    "customer": {"name": "Mina Shah", "city": "Leeds"},
    "devices": [
        {"serial": "EQ-104", "kind": "meter"},
        {"serial": "EQ-219", "kind": "router"},
    ],
}
key = "rental:contract:R-8042"
client.json().set(key, "$", contract)
record = client.json().get(key, "$")
client.close()
```

The root path makes the intent explicit: create or replace the document at that key. The key names the contract; fields inside the JSON value describe it. A useful namespace includes the entity and stable identifier, not a user-provided display name that may change. The application should validate the identifier before building the key and apply authorization before accessing customer data. A predictable key is not an authorization boundary.

In a production service, create the client at application startup and close it during orderly shutdown, rather than constructing a new connection for every request. Keep credentials outside source code and use the deployment's approved TLS and authentication settings. These are operational controls around the client. They do not change JSON path semantics. Handle connection and command errors at the service boundary, and return a controlled response instead of exposing connection strings or sensitive document contents to callers.

A path read can limit returned data when a caller needs only one part of a large record. For example, reading `$.customer.city` avoids returning the device list to a code path that only renders a shipping label. Keep the result shape in mind: JSONPath returns results as a collection of matches. A service can normalize that response into the domain type it promises to downstream code. If a missing field is valid, represent that case intentionally. If the field is required, treat the absence as a data validation or migration problem rather than silently inventing a value.

Before changing an existing key from serialized String to Redis JSON, inventory every reader and writer. The same key cannot safely be treated as both an opaque String and a JSON value at once. Plan a migration that writes the new representation under a versioned or separate namespace, verifies sample records, switches readers, and retires the old key after the application no longer depends on it. During a dual-read phase, define which representation wins and how failed conversions are logged. Do not have two services concurrently write different representations to the same key.

### Diagnostic follow-up

A contract endpoint returns the correct customer city but unexpectedly receives a collection-shaped response, while a different code path expects a single domain object. Check the JSONPath used and the redis-py JSON interface's documented response shape for the deployed versions. A path can select multiple matches, and the application may need to normalize the result before returning its own schema. Also verify the key contains Redis JSON rather than an older opaque String representation. Do not rewrite the root document just to simplify one read; that risks removing nested data. If a format migration is involved, verify which reader and writer version owns each namespace first.

:::predict A path read returns a collection where the endpoint expects one city, and the key may have an older representation. What should be inspected before changing stored data?
Confirm the exact path and response shape for the deployed client, and verify whether the key is Redis JSON or an opaque String. Normalize the application response deliberately. Avoid root replacement until format ownership and migration state are known.
:::

:::warning Common pitfalls
- **Choosing JSON solely because input is JSON.** Decide from access patterns and nested structure; a whole-value String may be simpler for whole-value use.
- **Treating a Hash as nested storage.** Hash fields are a flat field/value collection, so nested arrays need another design.
- **Assuming the root read is a dictionary.** JSONPath results may wrap matches in a list; test and normalize the actual response shape.
- **Using `$` for every operation.** Root replacement can overwrite the entire document. Use a narrower path when a field-level update is intended.
- **Ignoring server capability.** Verify JSON support in the deployment before calling `json()` methods.
- **Reusing one key across encodings.** Migrate key representation deliberately; do not let old and new writers compete.
:::

:::exam-lens Exam focus
- Match nested documents and arrays to Redis JSON rather than a flat Hash or opaque String.
- Recognize `$` as the document root and distinguish it from a nested JSONPath.
- Identify when application-side decode and rewrite makes a serialized String inconvenient.
- Remember that the selected client track here is Python with redis-py, while data structure concepts are shared Redis behavior.
:::

## Summary

- Redis JSON represents nested objects and arrays as structured data.
- The root path `$` refers to the document stored at a Redis key.
- Use Hashes for flat records and Strings for opaque or whole-value data when those shapes fit.
- JSON paths can focus reads on the part of a document a code path needs.
- redis-py provides a JSON command interface when the connected deployment supports Redis JSON.
- Treat key naming, migration, response shape, and access controls as application design decisions.
