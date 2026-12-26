---
id: redis-l-006
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.3
lang: en
title: Read and update nested Redis JSON paths
summary: Use JSONPath to target nested properties and array values while preserving the rest of a document.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/json/
  title: JSON (Redis)
  checked: '2026-12-13'
  expect:
  - JSON documents
  - JSON documents
  - JSON.ARRAPPEND
  - JSONPath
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
A maintenance company stores service assets in Redis JSON. Each asset has a location object and a checks array. A dispatch update changes the city for one asset, while a technician app appends a completed inspection. The incident review found that an older endpoint fetched the entire document, changed one property, and wrote the whole value back, occasionally erasing a concurrent update.
:::

## What you need to know

### Paths name the intended target

A JSON document is stored at a Redis key, and a path identifies a value within that document. `$` refers to the root. Dot notation selects a named property, such as `$.location.city`; bracket notation can select an array element, such as `$.checks[0]`. This creates a distinction between the identity of the Redis key and the identity of a field inside its JSON value. A path update targets the latter. It does not create a new Redis key for the property.

A path should reflect the intended update boundary. Setting `$.location.city` changes that property while leaving sibling values in the document alone. Setting `$` replaces the root value, which may remove fields added by a different code path. This is a material difference during rolling deployments, when old and new application versions may not use identical schemas. Narrow writes lower the chance that an application overwrites fields it did not read, but they do not automatically enforce business rules or resolve every concurrent-write race.

### JSONPath can select more than one value

Simple paths point to one location, while JSONPath expressions can select multiple matches. For example, a wildcard can address a property across elements of an array. Read operations may return multiple results. Write operations then apply according to the command and path semantics. Before using a broad expression in a mutation, test it against a representative document and confirm exactly which values match.

The returned shape matters in Python. A `json().get(key, path)` call can return a nested structure or a collection of matches. Do not equate “one logical field” with “one Python scalar” without checking the API behavior for that path. Write a narrow integration test with zero, one, and multiple matching items. This guards against code that happens to work for one sample document and fails after a second array element is added.

### Arrays need explicit semantics

JSON arrays are ordered. An index addresses a position, not a durable identity. If the application inserts an item at the front, the item previously at index zero moves. Store a stable identifier in each array object and use an appropriate query or application strategy when an item must be found by identity. RedisJSON provides array commands such as append, insert, trim, and pop for structural array operations. Use a path that identifies the target array, not the entire document unless the array itself is the root.

An append is different from replacing an array. `ARRAPPEND` adds values to the end of the selected array. `JSON.SET` at the array path replaces that path with the supplied JSON value. Pick based on the desired outcome. If duplicate inspections are harmful, define deduplication or idempotency at the application layer. A successful append alone does not establish that the inspection event was submitted only once.

### Compare update approaches

| Operation | Target | Effect | Typical use |
|---|---|---|---|
| `JSON.SET` at `$` | Whole document | Replaces the root value | Create or intentionally replace a complete record |
| `JSON.SET` at nested path | One property or subvalue | Sets the selected path | Correct one known field while retaining siblings |
| `JSON.ARRAPPEND` | Existing array path | Adds supplied values at the end | Add a new event or list member |
| Fetch, edit, then root `JSON.SET` | Whole document after client work | Rewrites the fetched snapshot | Use only with a deliberate concurrency strategy |

## How it works in practice

A dispatcher receives a verified status update for asset `A-318`. The service should use an asset key derived from the validated identifier and set only the requested property. A technician then appends an inspection object to the existing checks array. The document is shown first so the path and array behavior are concrete.

```python
import redis

client = redis.Redis.from_url(
    "redis://localhost:6379/0",
    decode_responses=True,
)
key = "service:asset:A-318"

client.json().set(key, "$", {
    "asset_id": "A-318",
    "location": {"city": "York", "site_code": "YRK-2"},
    "checks": [{"id": "CHK-100", "result": "pass"}],
})

client.json().set(key, "$.location.city", "Leeds")
client.json().arrappend(key, "$.checks", {
    "id": "CHK-101",
    "result": "pass",
})

city = client.json().get(key, "$.location.city")
checks = client.json().get(key, "$.checks")
client.close()
```

The first call deliberately creates or replaces the full root. In a request handler, that initialization should not run every time an update arrives. The city call sets one nested value. The append call operates on the checks array and leaves location fields unchanged. The final reads demonstrate targeted retrieval. In a real service, confirm the shape returned for each path in the chosen redis-py and RedisJSON versions, then convert it to the response schema expected by the caller.

Input validation belongs before mutation. Confirm that the caller may update this asset, that the city is an allowed value, and that an inspection has the required fields and types. Avoid using an untrusted string to assemble a path. Treat a missing key or path as an explicit condition. A missing asset may indicate a stale ticket; a missing `checks` array may call for a schema repair or a rejected update. Silently replacing the whole record to make a path operation succeed can discard useful data.

For nested updates in a multi-service system, document field ownership. If dispatch owns `location` and the technician service owns `checks`, narrow paths express those boundaries clearly. A migration can add a new optional object, then update readers before writers depend on it. If two writers can change the same field based on earlier reads, path-specific writes do not eliminate last-writer-wins behavior for that field. Use a transaction, optimistic check, or application-level serialization when the business operation requires coordinated decisions. Choose that mechanism from the actual invariant, not as a substitute for precise paths.

A safe rollout starts in a test deployment with representative documents: empty arrays, missing optional properties, multiple array entries, and documents from the previous schema. Verify root reads, leaf reads, and mutations. Capture before-and-after values for a controlled test record. In production, monitor command errors and validation failures without logging the full document if it contains personal or operationally sensitive data. Establish a rollback path before a schema change, especially if a new writer makes old application versions unable to parse the record.

### Diagnostic follow-up

A technician update appends a check, but dispatch later reports that the asset city reverted. The append operation targets the checks array and should not replace the location object, so inspect the actual command sequence and the older endpoint's full-document write. Compare before-and-after values for a controlled record and review whether a concurrent root replacement followed the path update. Keep each service's field ownership clear; if both writers must update shared state based on prior reads, use a coordinated transaction or application serialization. Do not repeat the full-document write as a repair, because it can reproduce the lost update.

:::predict The checks array gained an entry, but the city reverted after an older endpoint handled the asset. What should be traced before another write?
Inspect the exact command order and compare controlled before-and-after documents, especially for a concurrent root replacement by the older endpoint. Keep path ownership clear and use coordination if writers share a decision. Do not repeat a full-document write that can erase newer state.
:::

```oca-lab
{
  "id": "redis-l-006-trace-an-overwritten-json",
  "type": "branch",
  "title": "Trace an overwritten JSON path",
  "prompt": "Diagnose competing root and path writes before recovery.",
  "trademark": "Illustrative Redis administration exercise based on Redis documentation. OpenCert Academy is independent of Redis.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A check append succeeded, then a different service's full-document save reverted the city. What should be inspected?",
      "choices": [
        {
          "label": "Append the check again and assume the city will repair itself.",
          "verdict": "avoid",
          "outcome": "The append does not set the location and may duplicate the check.",
          "explain": "Trace the writer that changed the city."
        },
        {
          "label": "Compare command order and before-and-after state for the specific asset, including any root replacement.",
          "verdict": "best",
          "outcome": "The check tests the likely writer conflict without repeating a destructive mutation.",
          "explain": "Path writes and full-root writes can interact when one writer saves stale data.",
          "next": "second"
        },
        {
          "label": "Replace the root with a partial object containing only the city.",
          "verdict": "avoid",
          "outcome": "A partial root replacement can erase checks and other fields.",
          "explain": "Use the intended path and coordinated writer contract."
        }
      ]
    },
    "second": {
      "prompt": "The older endpoint must remain during a staged rollout. What control reduces the chance of another lost update?",
      "choices": [
        {
          "label": "Allow both services to write complete documents more frequently.",
          "verdict": "avoid",
          "outcome": "More full-document writes increase collision opportunities.",
          "explain": "Narrow write scope or coordinate shared state."
        },
        {
          "label": "Log every full document in the general application log.",
          "verdict": "avoid",
          "outcome": "This exposes data and does not prevent overwrites.",
          "explain": "Use controlled, redacted before-and-after evidence."
        },
        {
          "label": "Define field ownership and prevent stale full-root saves, or serialize/coordinate writes where shared decisions require it.",
          "verdict": "best",
          "outcome": "The design addresses competing writers instead of patching symptoms.",
          "explain": "Test representative old and new clients and verify unrelated fields survive."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Replacing `$` for a leaf update.** A root write can erase sibling fields; target the nested path instead.
- **Assuming array positions are identifiers.** Insertions and removals shift indexes; store stable item IDs.
- **Using wildcard mutation without checking matches.** Test the expression against zero, one, and multiple elements first.
- **Treating append as idempotent.** Repeated requests can create duplicates; add a deduplication rule if required.
- **Assuming one path result is a scalar.** Verify the Python result shape and normalize it at the boundary.
- **Trusting caller-provided paths.** Validate authorization and keep path construction under application control.
:::

:::exam-lens Exam focus
- Distinguish root replacement from a nested JSON path update.
- Match array append operations to a request that adds elements without replacing the array.
- Recognize that JSONPath can yield multiple matches and that response shape must be handled.
- Explain why stable identifiers are safer than array indexes for logical record identity.
:::

## Summary

- `$` selects the whole document, while nested paths select properties and array locations.
- A narrow `JSON.SET` can preserve unrelated sibling values during a targeted field update.
- Array commands express append and positional operations with different effects.
- Wildcards and array paths require tests for multiple matches and result shape.
- Path precision helps express field ownership but does not solve every concurrent update race.
- Validate input, test schema variations, and avoid exposing full sensitive documents in logs.
