---
id: redis-l-019
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-3.2
lang: en
title: Inventory keys with cursor-based scans
summary: Audit a production keyspace using bounded SCAN iterations and verify candidates before acting.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/commands/scan/
  title: SCAN command reference
  checked: '2026-12-13'
  expect:
  - Iterates over the key names in the database.
  - O(1) for every call.
- url: https://redis.io/docs/latest/develop/using-commands/keyspace/
  title: Keys and values
  checked: '2026-12-13'
  expect:
  - Managing keys in Redis
  - you must take care to avoid name collisions
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A marketplace team receives a ticket about abandoned checkout records that appear to remain after their expected retention period. The Redis database also serves live carts, sessions, and rate-limit counters, so an audit must not pause request traffic. You need to enumerate likely keys, inspect a small sample, and give the application owner evidence without deleting data during discovery.

## What you need to know

### Why a cursor matters

Redis stores each object under a key. Keys are not arranged in application namespaces by the server, so a textual convention such as `checkout:abandoned:<id>` is a naming discipline maintained by the application. An operator who needs an inventory should use `SCAN`, which iterates through key names with a cursor. Each call returns a next cursor and a batch of keys. Continue with that returned cursor until Redis returns zero. The cursor is an iteration position, not a row number and not a durable snapshot token.

A complete iteration takes enough calls for the cursor to return to zero. Redis documents each call as O(1) and a complete iteration as O(N), where N is the number of elements. That does not mean every call has identical response size or that the full iteration is free. `COUNT` is a work hint, not a strict maximum number of results. Choose a modest value, monitor latency, and adapt based on production load. A `MATCH` pattern filters returned key names, but it does not turn the operation into an indexed lookup. Sparse matches can still require scanning the keyspace.

Iteration can return a key more than once, and keys created or removed during iteration affect what the audit observes. Treat the results as an operational sample over time, not an atomic inventory. If exact reconciliation is required, coordinate an application-level snapshot or use an authoritative data source designed for that purpose. Never infer that a key is absent just because it did not appear in one partial batch.

### Match names and inspect types

A prefix narrows what the operator reviews. It is not proof that each matching key belongs to a particular schema version. Naming conventions can drift, and a pattern may also match unexpected names. Use `TYPE` to learn the stored value type before choosing a type-specific read. A hash key needs hash commands; applying a list command to it yields a wrong-type error. `TYPE` provides a quick check, but it does not describe field meanings or validate business correctness.

The `SCAN` command supports `MATCH`, `COUNT`, and, on supported Redis versions, a `TYPE` filter. Use `TYPE` only when the Redis version and command support are established. It reduces irrelevant results for a type-focused review, but it is still an iteration. A production audit should record the selected database, pattern, cursor completion, count hint, time window, and any filters. Keep that evidence separate from credentials and sensitive values.

### Read-only inventory is safer than a cleanup

An audit has two stages: identify candidates and decide what to do. Do not mix them by issuing `DEL` as soon as a key name looks old. A matching prefix can include active records, and a missing expiration does not necessarily mean a record is abandoned. Confirm retention policy with the service owner, inspect only approved metadata, and use the owning application’s cleanup mechanism where possible. If removal is approved, schedule it under a change record and use bounded batches with an explicit rollback or recovery plan.

| Method | Operational behavior | Suitable use |
|---|---|---|
| `SCAN` | Cursor iteration, incremental responses | Routine production inventory |
| `KEYS pattern` | Returns matching key names in one command | Small isolated test database only |
| Application index | Query by a deliberately maintained index | Reconciliation needing business fields |

`KEYS` can block the server while it processes a large keyspace. Avoid it for broad production inspection. An application-maintained index can be more selective, but only if writes and deletions keep that index accurate. `SCAN` is the safer general operational primitive, not a substitute for application data modeling.

## How it works in practice

The checkout service uses a `checkout:abandoned:` prefix. First identify the target endpoint and database through the approved connection configuration. Do not paste a production password into a command line or lesson log. Use redis-py with response decoding for readable key strings, and iterate with the library’s scan iterator. The following example collects only a bounded sample and performs no writes:

```python
import redis

client = redis.Redis.from_url(redis_url, decode_responses=True)
seen = 0
for key in client.scan_iter(match="checkout:abandoned:*", count=100):
    kind = client.type(key)
    print(key, kind)
    seen += 1
    if seen == 25:
        break
client.close()
```

This is a sample, not a complete audit, because the loop deliberately stops at 25. For a full enumeration, omit the break and retain only approved metadata. `scan_iter` hides cursor management while continuing until the cursor cycle completes. A modest `count` gives Redis a hint for each step; it does not guarantee exactly 100 names per response. Keep output bounded so an operator does not flood a terminal or ticket with a huge inventory.

For an explicit cursor workflow, the lower-level shape is:

```python
cursor = 0
while True:
    cursor, keys = client.scan(cursor=cursor, match="checkout:abandoned:*", count=100)
    for key in keys:
        print(key, client.type(key))
    if cursor == 0:
        break
```

The returned cursor must be supplied to the next call. Starting at zero begins an iteration; receiving zero ends it. Do not assume a non-empty batch means the iteration is complete, or that an empty batch means it is complete. A scan call can return no matching keys and still return a nonzero cursor. Also do not persist a cursor for a later maintenance window and assume the next run resumes the same inventory. It is meaningful only in the current iteration context.

Suppose the service owner confirms that the naming pattern covers two schema generations. Add a read-only sampling step before proposing cleanup. For a hash, `HGETALL` may return all fields and values, so avoid it when a record can be large or contains personal data. Prefer an approved field-level read such as `HGET key status`, or inspect a staging copy. Record counts by type and sanitized key samples. The audit report should state that concurrent writes may have changed membership during the scan.

Production load changes the right batch size. A maintenance operator can begin with a small `COUNT`, observe command latency and server health, and stop if the application shows pressure. Increasing `COUNT` can reduce round trips but may increase work in one call. Decreasing it can spread work across more calls, while still requiring a full pass. Do not run several full scans concurrently merely to finish sooner. Coordinate with the service owner and use one controlled scan unless a documented need justifies more.

## Common pitfalls

- **Using `KEYS` against a busy database.** It may hold up other work. Use cursor-based scanning for production inventories.
- **Treating `COUNT` as a page size.** It is a hint. Handle variable and empty batches.
- **Stopping after the first response.** Continue with each returned cursor until zero.
- **Assuming the result is a snapshot.** Concurrent key changes can affect the iteration. State that limitation in the report.
- **Deleting as soon as a name matches.** Confirm ownership, retention policy, type, and approval before any mutation.

## Exam focus

- Choose cursor iteration for an operational keyspace audit.
- Explain why a pattern and count hint do not make a scan an indexed query.
- Recognize that a full scan is O(N), even though individual calls are O(1).
- Distinguish inventory from a snapshot or a deletion workflow.

## Summary

- `SCAN` provides incremental iteration over key names.
- Pass each returned cursor forward and stop when it returns to zero.
- `MATCH` filters results but does not avoid traversing the keyspace.
- `COUNT` is a hint, not a strict response limit.
- Verify candidates with their owner before proposing a destructive action.
