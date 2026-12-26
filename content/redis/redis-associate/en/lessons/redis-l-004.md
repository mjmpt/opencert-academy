---
id: redis-l-004
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.2
lang: en
title: Update hash records without losing neighboring fields
summary: Apply field-level changes, use numeric hash commands for counters, and plan compatible record evolution
  with redis-py.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/hashes/
  title: Redis hashes
  checked: '2026-12-13'
  expect:
  - Creates or modifies the value of a field in a hash.
  - Increment hash field values for counters using HINCRBY
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python)
  checked: '2026-12-13'
  expect:
  - Store and retrieve hash data structures using HSET and HGETALL
  - Store and retrieve hash data structures using HSET and HGETALL
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types
  checked: '2026-12-13'
  expect:
  - The field values are strings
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
A community health platform stores one compact profile per clinic. A nightly import adds a new `region_code` field, while the live portal updates `contact_phone` throughout the day. A support engineer has also found that two portal workers sometimes overwrite each other's update after reading the same old profile. The team needs a safe field update pattern and a deliberate migration plan that keeps older and newer application instances compatible.
:::

## What you need to know

### Field updates preserve unrelated attributes

A hash is a record made from field and value pairs. `HSET` creates a field if it is absent and replaces its value if it already exists. Supplying several field/value pairs in one command updates them together as one command on the Redis server. Fields omitted from the request remain in the hash. This is important during partial updates: a request that owns `contact_phone` should not rewrite a stale copy of `region_code` fetched earlier.

This also means that `HSET` is not a record replacement operation. If an import is intended to remove an obsolete field, it must explicitly remove that field or write a new record under a controlled migration. Merely omitting a field from a mapping does not delete it. Conversely, issuing a broad cleanup without checking ownership could remove a field another application still needs.

Use a narrow update function per field owner. Validate input, normalize it, then issue the change. A service that receives a phone change should not accept arbitrary hash fields from an untrusted request body. Allowlisting fields avoids mass assignment, where a caller can change internal state by submitting an unexpected attribute such as `account_state`.

### Numeric values need numeric commands

Hash values are stored as strings, but Redis provides commands that operate on numeric fields. `HINCRBY` increments an integer field on the server. If the field is missing, it behaves as an integer counter starting at zero before applying the increment. Using a server-side increment avoids the classic read-modify-write race in which two clients read the same value and each writes a result based on that stale value.

Use `HINCRBYFLOAT` only when decimal arithmetic is appropriate and the application accepts its numeric representation. For money, floating point arithmetic can create rounding surprises. Store minor currency units as integers when the domain permits, such as cents, and increment the integer field. Do not fetch a counter, parse it in Python, add one, and write the result back when concurrent updates are possible.

A numeric hash command fails if the existing field contains a non-numeric value. This is a useful signal of data corruption or a schema mismatch. Do not catch that error and silently reset the value. Investigate how the field was written, preserve evidence, and correct the bad record through a reviewed repair process.

### Plan record evolution across application versions

Redis does not declare a fixed schema for a hash. The application defines the meaning of fields and how missing fields are interpreted. A safe migration has three stages: deploy readers that tolerate both old and new records, begin writing the new field, then remove old behavior only after all writers and records are accounted for. The exact stages depend on the application deployment pattern, but compatibility should be explicit.

Do not change a field's meaning while retaining its name. If `region` once meant a sales region and now means a regulatory region, the same field becomes ambiguous. Prefer a new field name, populate it with a controlled backfill, and keep the old one until all readers are migrated. This creates a temporary larger record, but makes the migration inspectable.

Missing values and empty values are different states. A missing field has not been stored. An empty string is a stored value with zero characters. The application must decide whether to omit a field, store an empty string, or use a defined sentinel. Avoid using the string `None` as a substitute for a missing value, because it is an ordinary string and can be mistaken for real data.

### Hash commands for update work

| Need | Command pattern | Important behavior |
|---|---|---|
| Add or replace one field | `HSET key field value` | Other fields remain untouched |
| Add or replace several fields | `HSET key field value ...` | Supplied fields are handled in one command |
| Increment an integer field | `HINCRBY key field amount` | Server-side operation, creates a missing counter from zero |
| Read one field | `HGET key field` | Missing field returns no value |
| Read all fields | `HGETALL key` | Returns the complete hash, so use with record size in mind |
| Remove a field | `HDEL key field` | Explicitly changes record shape |

A transaction may be needed when several commands must be grouped into one execution unit. It is not a replacement for choosing a safe update boundary. If the update is a single `HSET` or `HINCRBY`, that command is already the correct atomic operation for that individual field operation. If application logic depends on a value read earlier, use a concurrency strategy such as `WATCH` with a transaction or redesign around a single server-side operation.

## How it works in practice

The nightly importer owns `region_code`. The portal owns `contact_phone`. Each uses `HSET` with only its field, so the two writes do not replace one another's view of the entire record. The portal also tracks a count of approved contact changes for operational reporting. It uses `HINCRBY` rather than reading the counter into Python and saving a calculated value.

```python
import redis

client = redis.Redis(
    host="redis.internal.example",
    port=6379,
    decode_responses=True,
)
profile_key = "clinic:{CL-208}"

# Importer writes only the field it owns.
client.hset(profile_key, "region_code", "NW-4")

# Portal writes a separate field and increments an integer counter.
client.hset(profile_key, "contact_phone", "+1-555-0108")
new_count = client.hincrby(profile_key, "contact_changes", 1)
print(new_count)
```

The `HINCRBY` call returns the new integer value. It is not necessary to read the old count first. If the existing value is `7`, an increment of `1` produces `8`. If the field is absent, the result is `1`. If the field contains `unknown`, Redis reports an error instead of guessing how to add one.

To introduce `region_code`, the team first deploys code that treats it as optional. It can read a missing value as “not migrated yet” and show a clear fallback. Then the importer begins writing the field. A backfill can update older records in controlled batches. The team measures how many records still lack the field before changing the reader contract. This is safer than deploying a reader that assumes the new field exists before the import has populated it.

For data verification, a service can request the complete record in a restricted maintenance path:

```python
record = client.hgetall(profile_key)
print(sorted(record))
```

The sorted keys help confirm the expected shape without relying on the order of returned mapping entries. Avoid printing full production values when the maintenance task only needs to know which fields exist. If values must be compared, use a controlled tool and redact personal data from logs and tickets.

If a field is renamed, the migration should document which process writes each name and which application versions read them. During the transition, a compatibility layer may write both names from one validated input. Once old readers are gone and the backfill is complete, remove the old field explicitly. The sequence should be rehearsed on representative records, with a rollback plan for the application release. Redis stores the fields you send; it does not coordinate deployment order or infer migration intent.

### Diagnostic follow-up

Two portal workers read `contact_changes` as 7 and each computes 8 in Python before writing. The final value may be 8 even though two approved changes occurred. Compare the write path with the importer: separate `HSET` calls to distinct fields preserve one another, but read-modify-write of the same counter can lose an increment. Use `HINCRBY` for an integer counter and verify that the stored value is numeric. For the new `region_code`, keep readers tolerant of absence until backfill and old writers are gone. Do not make a new field mandatory in every reader before the migration has populated existing records.

:::predict Two workers each read a counter of 7 and both write 8 after separate updates. What should change, and what should be verified before the migration makes a new field required?
Use `HINCRBY` so Redis performs the increment without an application-side read-modify-write. Confirm the field contains an integer-compatible value. Keep `region_code` optional until the importer/backfill coverage is measured and old application versions no longer require compatibility.
:::

```oca-lab
{
  "id": "redis-l-004-protect-field-updates-dur",
  "type": "branch",
  "title": "Protect field updates during schema evolution",
  "prompt": "Use atomic numeric updates and staged reader compatibility.",
  "trademark": "Illustrative Redis administration exercise based on Redis documentation. OpenCert Academy is independent of Redis.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Two portal workers read counter 7 and each saves 8. What should replace this operation?",
      "choices": [
        {
          "label": "Add a short delay between each Python write.",
          "verdict": "avoid",
          "outcome": "Timing delays do not make competing read-modify-write operations safe.",
          "explain": "Use the numeric Redis command for the counter."
        },
        {
          "label": "Have each worker replace the entire hash with its copy.",
          "verdict": "avoid",
          "outcome": "Whole-record replacement can overwrite other fields.",
          "explain": "Use a field-level operation with the right numeric semantics."
        },
        {
          "label": "Use HINCRBY for the integer field and verify the stored value is numeric.",
          "verdict": "best",
          "outcome": "Redis performs the increment without a client-side read-modify-write race.",
          "explain": "The command returns the new count.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The new `region_code` field is absent from some existing clinic hashes. When can readers safely require it?",
      "choices": [
        {
          "label": "After the importer/backfill coverage is verified and old application readers are retired, with a staged compatibility plan.",
          "verdict": "best",
          "outcome": "The requirement follows measured migration completion.",
          "explain": "Until then, handle absence intentionally and avoid breaking mixed-version deployments."
        },
        {
          "label": "Immediately after deploying code that reads the field.",
          "verdict": "avoid",
          "outcome": "Existing records and older writers may not yet contain it.",
          "explain": "Deploy tolerant readers before writing and backfilling."
        },
        {
          "label": "After one sample hash contains the field.",
          "verdict": "avoid",
          "outcome": "One record does not establish fleet-wide coverage.",
          "explain": "Measure the remaining population before changing the contract."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Rewriting the whole hash from a stale object.** Update only the fields owned by the current operation.
- **Assuming omitted mapping entries are deleted.** Remove obsolete fields explicitly after checking readers and ownership.
- **Incrementing with Python read, add, write logic.** Use `HINCRBY` for integer counters that can be changed concurrently.
- **Storing text in a numeric counter.** Validate writes and investigate numeric command errors instead of resetting data.
- **Changing a field's meaning in place.** Add a new field, migrate readers and data, then remove the old field deliberately.
- **Treating missing and empty as equivalent.** Specify how the application handles each state.
:::

:::exam-lens Exam focus
- Select `HSET` for field-level creation and replacement while preserving other fields.
- Recognize why one numeric Redis command is safer than client-side read-modify-write for a counter.
- Distinguish an absent hash field from an empty string value.
- Explain a staged field migration that keeps older records readable.
- Identify when a multi-command workflow needs transaction or optimistic concurrency controls.
:::

## Summary

- Hash fields can be updated independently, which helps separate ownership across services.
- `HSET` does not delete fields that are omitted from its arguments.
- `HINCRBY` performs integer counter updates on the server and avoids stale client calculations.
- Hash schema changes require application-level compatibility and explicit cleanup.
- Validate field types and treat command errors as evidence to investigate.
