---
id: redis-l-010
exam: redis-associate
objective_ids:
- redis-associate-1.5
lang: en
title: Key naming for versions and operational discovery
summary: Balance stable identity, schema evolution, and practical key discovery with explicit versioned naming conventions.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/using-commands/keyspace/
  title: Keys and values (Redis)
  checked: '2026-12-13'
  expect:
  - convention for using the colon
  - 1024 bytes is a bad idea
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types (Redis)
  checked: '2026-12-13'
  expect:
  - different tradeoffs in terms of performance, memory usage, and functionality
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Redis)
  checked: '2026-12-13'
  expect:
  - redis-py is the Python client for Redis
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
---

:::brief Scenario
A ticketing platform changes the shape of its cached ticket summary after a release. Old workers expect a text value, while new workers expect a Hash with separate fields. During a rolling deployment, the same key name cannot safely represent both formats. The team must choose a versioning convention and a discovery approach that support the rollout without making every key unwieldy.
:::

## What you need to know

### Version the meaning when the meaning changes

A key name should identify one logical value with one understood representation. If a reader interprets `ticket:acme:summary:731` as a String and another interprets it as a Hash, the shared name is ambiguous. Redis commands also enforce type-specific operations. A command written for one type can fail when the key currently holds another type.

When a breaking change alters the representation or interpretation, a version segment can separate the formats: `ticket:v1:acme:summary:731` and `ticket:v2:acme:summary:731`. The version belongs in the key only when concurrent compatibility or a controlled migration needs both names. A version prefix should not become a substitute for defining the schema or removing obsolete data. The application still needs an expiry, cleanup, or migration policy for old versions.

Do not version every deployment automatically. A routine bug fix that preserves the stored shape does not normally need a new key namespace. Excessive versions multiply readers, cleanup work, and operational ambiguity. Record what a version means and which writers and readers own it. A short schema note beside the code can prevent a future team from reusing `v2` for an unrelated format.

### Choose what discovery must answer

Operators often ask for one of three different things: retrieve a known record, find keys matching a bounded pattern, or enumerate all records of a category. A direct key lookup is efficient when the full identity is known. A prefix pattern can help with diagnosis. A durable category listing is a data-model requirement and should usually be represented by an explicit index or collection rather than inferred from names.

Redis key naming conventions do not create a hierarchical index. A key pattern such as `ticket:v2:acme:summary:*` can be used with scanning commands, but it does not make the matching keys a first-class set. Scanning is incremental and can return duplicates while the keyspace changes; callers should tolerate that behavior and avoid assuming one call is a complete snapshot. If the application repeatedly needs the same membership query, an explicit Set or Sorted Set may be a more suitable representation, depending on whether ordering is required.

### Keep identity compact and predictable

Redis keys can contain many byte sequences, but permissive syntax is not a reason to use arbitrary user text. Long names consume memory and can make comparisons and logs costly. Use a compact stable ID instead of a full URL, JSON blob, or descriptive phrase. Keep delimiters and escaping rules fixed so a component cannot be confused with a neighboring segment.

Version labels and tenant IDs should use a canonical form. If version strings sometimes appear as `V2`, `v2`, and `2`, humans and code may disagree about whether they identify the same format. Make the representation explicit, validate it at the boundary, and keep key construction in a shared helper. Treat keys as identifiers, not as the only documentation of the data model.

### Separate record names from lookup indexes

Suppose the support dashboard must list all open tickets for tenant `acme`. A key per ticket can support direct access, but a naming prefix alone does not efficiently answer “which tickets are open?” The status may change independently from the identity. Maintain an index such as a Set of IDs for a simple unordered group or a Sorted Set when a score-based order is needed. Update the record and index with a consistency plan appropriate to the workflow.

Indexes introduce their own lifecycle. A stale member can point to a missing record, and a record update can fail after index mutation. Define repair and expiration behavior. Do not put mutable state into the key name merely to avoid updating an index. A key like `ticket:open:731` becomes misleading when the ticket closes, and moving it requires coordinated renaming.

| Need | Key convention or structure | Operational consideration |
|---|---|---|
| Retrieve a known record | Stable tenant, type, ID segments | Build the exact key deterministically |
| Support a breaking format rollout | Explicit schema version segment | Retire old versions after readers migrate |
| Diagnose a bounded group | Prefix and scan pattern | Scan incrementally; do not treat it as authorization |
| Repeatedly list category members | Set or Sorted Set index | Keep membership synchronized with record lifecycle |
| Store changing status | Field in the value or index membership | Avoid encoding mutable status as permanent identity |

### Apply the rule to redis-py

The Python client sends Redis commands and maps responses into Python values. Key formatting remains application code. A helper can make the format auditable and testable. `redis-py` also allows response decoding choices, but decoding does not alter the server-side identity or turn colon segments into folders.

When operating on versioned keys, make the version parameter explicit or keep separate named functions. Avoid silently defaulting a caller to a new format during a rolling release if old workers still write the former one. Metrics can record the version path used without exposing full key values. If keys are tenant-sensitive, log a safe identifier or a count instead of dumping the raw keyspace.

## How it works in practice

The ticket service introduces a versioned Hash representation. New workers read v2 first and temporarily fall back to v1 only when a migration policy allows it. The rollout's writer behavior is deliberately explicit.

```python
import redis

client = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)

def summary_key(version: int, tenant_id: str, ticket_id: str) -> str:
    if version not in (1, 2):
        raise ValueError("unsupported summary version")
    if not tenant_id or ":" in tenant_id or not ticket_id or ":" in ticket_id:
        raise ValueError("identifiers must be nonempty and colon-free")
    return f"ticket:v{version}:{tenant_id.lower()}:summary:{ticket_id}"

key = summary_key(2, "ACME", "731")
client.hset(key, mapping={"subject": "Invoice mismatch", "status": "open"})
summary = client.hgetall(key)
```

The helper constrains the accepted version and normalizes the tenant. A real migration should define whether the new worker writes only v2, dual-writes both formats, or converts on read. Each choice has failure modes. Dual writes can partially succeed. Convert-on-read may leave untouched records in v1 indefinitely. A batch migration needs checkpoints and retry behavior. The key naming decision makes coexistence possible, but it does not solve migration consistency by itself.

For recurring support queries, the team maintains an index of open ticket IDs per tenant rather than assuming a scan over names is a durable listing API. The index update is part of the ticket lifecycle path. A reconciliation job checks the index against records using bounded batches. It does not run broad keyspace commands on every web request. If the category is ordered by update time, a Sorted Set can encode that order as scores, while a plain Set fits unordered membership.

Before release, tests assert exact key strings, reject delimiter-containing IDs, and verify that v1 and v2 cannot collide. A staging exercise checks the behavior when a record exists only in v1, only in v2, or in both. The operations runbook documents which version is current and when old keys may be deleted. This gives on-call staff a predictable path during a mixed-version deployment.

:::predict During a rolling release, old workers read `ticket:42:summary` as a string while new workers expect a Hash. Redis reports a WRONGTYPE error for the new reader, and the deployment dashboard confirms both versions are active. Should the team convert the shared key in place immediately, or isolate the new representation while the rollout completes?
The conflicting readers demonstrate a schema overlap, not evidence that the stored ticket is corrupt. Keep the existing representation available to old workers and give the new shape a distinct versioned key, for example `ticket:v2:42:summary`. Route new workers to that key, populate it from the authoritative record, and verify both versions during the rollout. Remove the old representation only after old workers are drained and the retention plan is satisfied. An in-place conversion can make the old worker fail again or overwrite the new representation. Versioning the meaning of a key gives operators a clear boundary; it does not automatically migrate data or make a deployment safe without reader and writer coordination.
:::

:::warning Common pitfalls
- **Changing value type under the same name.** Use a controlled migration or separate versions for incompatible formats.
- **Adding a version for every code release.** Version only a real representation or compatibility boundary.
- **Using a key scan as an application index.** Maintain a collection when membership is a repeated product requirement.
- **Putting mutable status in the identity.** Store status in the value or update an index deliberately.
- **Assuming a versioned key expires by itself.** Define cleanup and retirement for the old format.
- **Logging raw keys indiscriminately.** Names may reveal tenant or business information.
:::

:::exam-lens Exam focus
- Decide when a key naming convention should distinguish incompatible stored representations.
- Recognize that scanning patterns support discovery but do not create namespaces or access controls.
- Choose an explicit Set or Sorted Set index when the application needs repeatable membership or ordering.
- Keep mutable attributes in values or maintained indexes rather than unstable identity segments.
:::

## Summary

- A key should have one understood identity and value representation.
- Version segments can support a breaking migration when old and new readers overlap.
- Prefixes help diagnosis, but category membership is better modeled explicitly when repeatedly needed.
- Keep names compact, canonical, and free of sensitive display data.
- Test key construction and document the retirement path for old formats.
