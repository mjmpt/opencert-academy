---
id: redis-l-003
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.2
lang: en
title: Model flat application records with Redis hashes
summary: Represent a frequently accessed record as named fields, retrieve only what a request needs, and choose
  a hash over an opaque serialized value when field access matters.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/hashes/
  title: Redis hashes
  checked: '2026-12-13'
  expect:
  - Creates or modifies the value of a field in a hash.
  - Returns all fields and values in a hash.
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types
  checked: '2026-12-13'
  expect:
  - Hashes are mainly useful for storing objects with a small number of fields
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python)
  checked: '2026-12-13'
  expect:
  - decode_responses=True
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
A regional equipment rental company is replacing a database lookup on its service desk screen. Each request needs the current status, assigned depot, and a few descriptive fields for one rental asset. The team wants to update a single field without decoding and rewriting a whole JSON string. It also needs a clear rule for which values belong in this record and which belong in other Redis structures.
:::

## What you need to know

### A hash is a record of named fields

A Redis hash associates one key with multiple field and value pairs. The key identifies a logical record, such as `asset:{A-1042}`. Fields identify attributes such as `status`, `depot`, or `model`. Values are strings at the Redis data model boundary, even when the application passes a Python integer. This makes the structure useful for compact, mostly flat records that the application retrieves or changes by field.

A hash is not a Python dictionary stored as one opaque blob. Redis can address a field directly through commands such as `HGET` and `HSET`. That lets a request read the status without retrieving the serial number, maintenance note, and every other attribute. A field update does not require the application to fetch the full hash first. The server applies the command to the named field.

Redis hashes are most suitable when the record has simple fields and the application needs convenient field access. They are less suitable when the data has deep nesting, arbitrary nested queries, or a complex document shape. Those requirements may point to Redis JSON or a different model. The selection is based on access patterns, not on a claim that one type is universally better.

### Keys, fields, and values have different roles

The Redis key is the address used to find the complete record. A field is a name inside that record. A value is the stored content for that field. Avoid putting the entire serialized record into a single hash field if your goal is independent field reads and writes. That design removes much of the benefit of a hash and forces the application to handle serialization and partial updates itself.

The runtime field set can change. `HSET` with a new field adds it. `HSET` with an existing field replaces that field's value, while leaving other fields unchanged. If a record is created in several calls, a reader could observe an intermediate shape unless the application controls when the record becomes visible. For a regular single command containing a mapping, create the initial fields together. For a migration, document which old and new application versions can read each shape.

Use stable, concise field names. A field name is part of the application data contract, so changing `depot` to `location` is a schema change even if Redis does not enforce a schema. Keep names consistent across all records. Do not mix units in an ambiguous number field. `weight_grams` communicates more than `weight`. Keep sensitive values out of broad record reads when access controls or retention rules require a separate boundary.

### Choose field reads and whole-record reads intentionally

`HGET` reads one named field. `HMGET` reads a selected set of fields. `HGETALL` reads every field and value. The latter is convenient for small records or administrative inspection, but it transfers the entire hash. If a record grows or a hot request needs just two attributes, prefer selected field reads. This keeps the response aligned with the request and limits unnecessary data transfer.

When `HGET` targets a field that is not present, the result indicates absence rather than supplying a business default. The application must decide whether absence means an older record, a not-yet-created record, or an invalid request. Do not silently interpret an absent `status` as `active` unless that default is explicit in the data contract. For multi-field records, validate required fields at the application boundary and report incomplete records clearly.

### Compare a hash with nearby choices

| Requirement | Hash fit | Alternative to consider |
|---|---|---|
| Read or update named flat attributes | Strong fit | A string requires application-side serialization |
| Store deeply nested objects | Limited fit | Redis JSON supports nested paths when available |
| Keep one opaque value and replace it as a unit | Often unnecessary | A string may be simpler and more compact |
| Maintain membership or rank across records | Not a collection role | Use a Set or Sorted Set alongside hashes |
| Increment a numeric field atomically | Supported by hash commands | Avoid client-side read, add, write sequences |

A hash can be paired with other structures. For example, asset metadata may live in a hash while a Set tracks assets assigned to a depot. The hash answers questions about one asset; the Set represents membership. Do not force one structure to serve unrelated access patterns merely to reduce the number of keys.

## How it works in practice

The service desk request needs status and depot for asset `A-1042`. The team defines one namespaced key and stores attributes as a mapping. The following example uses the Python `redis-py` client. `decode_responses=True` makes returned string data usable as Python strings instead of byte strings.

```python
import redis

client = redis.Redis(
    host="redis.internal.example",
    port=6379,
    decode_responses=True,
)

asset_key = "asset:{A-1042}"
client.hset(asset_key, mapping={
    "model": "Lift-20",
    "status": "ready",
    "depot": "north",
    "weight_grams": 184000,
})

status = client.hget(asset_key, "status")
summary = client.hmget(asset_key, "status", "depot")
print(status)   # ready
print(summary)  # ['ready', 'north']
```

The call sends a hash update. It does not first download the old record. If the hash already had `inspection_due`, this mapping does not remove that field. A developer who expects whole-record replacement must not infer that behavior from `HSET`. Verify with a targeted read during a controlled test, and make any removal explicit with the appropriate hash-field command.

For an operator investigating a support ticket, the full mapping can be inspected with `hgetall`. Keep this limited to small, known records because the result contains every field. If output is logged, consider whether it includes private data. A record can be technically convenient and still be inappropriate to copy into general application logs.

```python
record = client.hgetall(asset_key)
required = {"status", "depot"}
missing = required.difference(record)
if missing:
    raise ValueError(f"Incomplete asset record: {sorted(missing)}")
```

The validation belongs to the application because Redis hashes do not impose a required-field schema. For a new record, write all required attributes in one `hset` mapping. For an update, name the field or fields that changed. That avoids overwriting unrelated attributes that another service may own.

The team can now define an API contract: status values come from a fixed set, `weight_grams` is an integer represented as text in Redis, and `depot` uses a controlled depot code. Application code validates those constraints before writing. A Redis hash stores values; it does not validate that `status` is a permitted value or that two fields agree. Validation should happen where the application has enough business context to reject bad input.

### Diagnostic follow-up

A service desk request reads `status` as `ready`, but the support screen lacks the depot field. A targeted `HGET` can succeed even when a different field is absent, because Redis hashes do not enforce a schema. Inspect only the named record with `HMGET` or a controlled `HGETALL`, then compare the result with the application contract and the writer responsible for depot. Do not infer that the whole record is complete from one successful field read. If the field is missing, determine whether this asset predates the migration or a writer omitted it. Backfill with validated data and keep unrelated fields intact.

### Check the service desk record

The equipment desk wants to know whether a change to the status field will erase the depot or the inspection date. This example starts with the same asset in the north depot and an inspection date of 2027-01-08.

```oca-lab
{
  "id": "redis-l-003-asset-check",
  "type": "terminal",
  "cwd": "/lab",
  "title": "Verify an equipment status update",
  "prompt": "An inspection starts for asset A-1042. Its record includes the next inspection date. Use this isolated simulation to update the status and verify the other fields.",
  "promptText": "127.0.0.1:6379>",
  "hostTitle": "redis-cli",
  "envBadge": "Simulation",
  "welcome": "An inspection starts for asset A-1042. Its record includes the next inspection date. Use this isolated simulation to update the status and verify the other fields.",
  "tasks": [
    {
      "id": "status",
      "prompt": "Read just the status field of asset:{A-1042} with HGET.",
      "hint": "HGET asset:{A-1042} status",
      "accept": [
        "^HGET\\s+asset:\\{A\\-1042\\}\\s+status$"
      ]
    },
    {
      "id": "update",
      "prompt": "Set the existing status field to inspection using HSET.",
      "hint": "HSET asset:{A-1042} status inspection",
      "accept": [
        "^HSET\\s+asset:\\{A\\-1042\\}\\s+status\\s+inspection$"
      ]
    },
    {
      "id": "verify",
      "prompt": "Read status, depot and inspection_due in that order using HMGET.",
      "hint": "HMGET asset:{A-1042} status depot inspection_due",
      "accept": [
        "^HMGET\\s+asset:\\{A\\-1042\\}\\s+status\\s+depot\\s+inspection_due$"
      ]
    }
  ],
  "commands": {
    "HGET asset:{A-1042} status": "\"ready\"",
    "HSET asset:{A-1042} status inspection": "(integer) 0",
    "HMGET asset:{A-1042} status depot inspection_due": "1) \"inspection\"\n2) \"north\"\n3) \"2027-01-08\""
  }
}
```

The integer reply counts newly added fields. Updating an existing status returns zero even though the value changed. The final read shows the new status, the original depot and the scheduled date. A client that treats zero as a failed update would raise a false alarm.

:::predict The asset status reads correctly, but the depot is absent. What should be checked before declaring the hash healthy?
Read the required fields explicitly and compare them with the application contract and migration state. A successful `HGET` proves only that field was returned. Identify the owning writer or backfill source, validate the depot value, and update that field without replacing unrelated attributes.
:::

:::warning Common pitfalls
- **Treating a hash as a nested document.** Hash fields are named values, not nested paths. Choose JSON when nested structures and path operations are central.
- **Assuming HSET replaces the entire record.** It creates or updates the supplied fields and preserves fields omitted from the command.
- **Calling HGETALL for every small screen.** Read only the fields needed when records can grow or include unnecessary data.
- **Relying on implicit defaults for absent fields.** Define absence handling in the application contract.
- **Mixing unrelated data in one hash.** Keep record ownership and access patterns understandable.
- **Forgetting redis-py response decoding.** Without decoding configuration, code may receive bytes and compare them incorrectly with Python strings.
:::

:::exam-lens Exam focus
- Identify a Redis hash as a fit for a mostly flat object with field-level access.
- Distinguish the Redis key from a field name and its stored value.
- Choose `HGET`, `HMGET`, or `HGETALL` based on the fields a request needs.
- Explain that `HSET` changes supplied fields and does not erase omitted fields.
- Recognize when nested document requirements call for a different data type.
:::

## Summary

- A hash stores named fields under one Redis key and supports direct field operations.
- `HSET` creates or changes fields while leaving unmentioned fields intact.
- Use selected reads for request paths that need only part of a record.
- Treat field names and value conventions as an application schema.
- Use Python `redis-py` mappings for clear multi-field writes, with response decoding configured deliberately.
