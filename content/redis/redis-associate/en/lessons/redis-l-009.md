---
id: redis-l-009
exam: redis-associate
objective_ids:
- redis-associate-1.5
lang: en
title: Namespaces for tenant and resource identity
summary: Design readable colon-delimited keys that expose tenant, resource type, and identifier without implying
  Redis-enforced namespaces.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/using-commands/keyspace/
  title: Keys and values (Redis)
  checked: '2026-12-13'
  expect:
  - There is a convention for using the colon
  - Redis doesn't support namespaces
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types (Redis)
  checked: '2026-12-13'
  expect:
  - store key-value pairs within a single key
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
A regional property-management service stores tenants, buildings, and maintenance tickets in one Redis database. An incident review finds that two services both wrote a key named `status:42`, so one service overwrote the other's value. The team needs a naming convention that makes ownership and entity identity visible to Python developers and operators.
:::

## What you need to know

### A key is the whole lookup name

Redis associates each stored value with a unique key. The key is a string of bytes, not a path interpreted by the server. Redis does not create folders or enforce tenant boundaries from punctuation. A colon in `tenant:acme:building:42` is just a readable separator. The application gains a convention; Redis still sees one key.

That distinction matters during design. A key prefix can help a team group related names, but it does not grant access control, isolate memory, or make a command operate only within a logical subtree. Authorization must come from the deployment and its credentials or application logic. A tenant prefix helps people inspect and reason about data, but it is not a security boundary.

### Put stable identity before the changing part

A practical pattern is `application:tenant:type:id`. For example, `property:acme:building:42` identifies one building record. The stable application name prevents collision with another application sharing the database. The tenant segment helps the support team recognize ownership. The type segment distinguishes buildings from tickets. The final identifier selects one record.

Choose segments that help answer likely operational questions. If support staff commonly investigate a tenant, tenant identity should be easy to spot. If services are independently deployed, include a service or bounded context name. Avoid putting a volatile status or display label into the identity. A key is an address. If an object's name changes, changing the key may require a data migration.

Identifiers should be unambiguous. If an identifier can contain a colon, either encode it consistently or use a delimiter-safe representation. Do not sometimes escape a value and sometimes insert it raw. Keep the same normalization rules across every writer and reader. Case normalization is also a policy choice: `Acme` and `acme` are different byte sequences, so decide once whether tenant IDs are canonicalized.

### Keep names useful without making them huge

Very short names save a little space but are difficult to recognize in incident output. Very long names cost memory and make comparisons and logs harder. Redis documentation calls out both extremes. Aim for a compact, stable vocabulary rather than embedding descriptions, timestamps, or serialized objects in each key.

Names should describe the entity, not duplicate its fields. A building's address belongs in the value, not usually in the key. If the address changes, a key based on it becomes stale. A stable database identifier is better. Key names can appear in monitoring, debugging output, and operational tooling, so avoid placing personal or secret data in them.

### A namespace does not determine the value type

The prefix describes how the application organizes names. It does not say whether the value is a String, Hash, JSON document, or another data type. The service should choose the value representation based on read and update patterns. A building Hash might use `property:acme:building:42` as its key and fields such as `address` and `region` as the value's members.

This separation prevents a common modeling error: encoding every field as another key segment. If each field becomes its own key, a read may need several commands and updates can become harder to coordinate. Conversely, putting a large nested structure in one value is not automatically better. Consider which fields are read together and which updates need independent behavior.

### Naming patterns and their limits

Colons are a convention, not a grammar. Teams can use another separator, but consistency matters more than the chosen character. A prefix can support deliberate discovery with commands such as `SCAN` patterns, though discovery should be planned for production scale and must not be confused with a server-side namespace index. Use explicit identifiers and maintain an application-side index when the workflow needs a reliable list of a category.

| Pattern | Example | Benefit | Limitation |
|---|---|---|---|
| Type then ID | `building:42` | Short within a single-purpose database | Can collide across applications or tenants |
| Tenant, type, ID | `property:acme:building:42` | Ownership and entity are visible | Prefix does not enforce isolation |
| Display label as identity | `property:Acme Towers` | Familiar to a person | Renames and punctuation complicate lookup |
| One key per field | `property:acme:building:42:address` | Individual fields are addressable | More names and separate reads or writes |

## How it works in practice

The property service standardizes a key builder and uses a Hash for building attributes. The builder validates components before joining them. The service uses a stable tenant ID, not a user-provided display label. It also avoids logging a complete key if tenant identifiers are sensitive under the organization's policy.

```python
import redis

client = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)

def building_key(tenant_id: str, building_id: str) -> str:
    parts = ("property", tenant_id.lower(), "building", building_id)
    if any(not part or ":" in part for part in parts):
        raise ValueError("key components must be nonempty and colon-free")
    return ":".join(parts)

key = building_key("ACME", "42")
client.hset(key, mapping={"region": "north", "status": "active"})
record = client.hgetall(key)
print(record)
```

In this example, `decode_responses=True` makes returned string data convenient for text-oriented application code. The key builder is ordinary Python. Redis does not validate its segments or infer that `property` identifies an application. Every code path that constructs the same logical key must follow the same rule, so production code should place the builder in a shared module rather than copy it into unrelated services.

Before rollout, the team inventories existing writers and searches for unqualified names such as `status:42`. It introduces the new key format behind a migration plan. A safe migration can write the new key while continuing to read the old key temporarily, then reconcile records and remove the old name after verifying consumers. The exact dual-read window depends on the application's traffic and deployment process. Do not blindly rename a live key without knowing which readers and writers depend on it.

For a support investigation, an operator can use a narrow scan pattern in a controlled environment to locate matching names. The pattern is a discovery aid, not a tenant authorization filter. Avoid using `KEYS` for broad production enumeration because it can block while examining the keyspace. For application requirements that need a full tenant inventory, maintain an explicit index or queryable structure with a defined update lifecycle.

:::predict Two services report the same Redis database and both write `status:42`. A maintenance ticket changed from `open` to `closed`, but the building-status page now displays the ticket state. The key listing contains only one `status:42` entry. Is this evidence of Redis namespace isolation failing, or of an application naming collision, and what evidence should guide the correction?
This is an application naming collision. Redis keys share one keyspace in the database; a colon is a naming convention and does not create an enforced namespace. The single key and the competing meanings show that both services used the same lookup name. Trace each caller’s key construction and value type, then assign names that include service ownership, resource type, and identifier, such as `property:building:42:status` and `maintenance:ticket:42:status`. Before renaming, check both read and write paths so the new key is used consistently. Do not infer isolation from a prefix or delete the shared key until the authoritative owners and recovery steps are known.
:::

:::warning Common pitfalls
- **Treating a colon prefix as isolation.** It only organizes names. Enforce access boundaries separately.
- **Using a display name as the permanent ID.** Names change. Prefer an immutable identifier.
- **Building names differently in each service.** Centralize normalization and component rules.
- **Putting secrets or personal details in keys.** Keys can surface in logs and operational tools.
- **Assuming a prefix automatically lists its members.** Plan discovery or maintain an index.
- **Changing a convention without a migration.** Identify old readers and writers before cutover.
:::

:::exam-lens Exam focus
- Explain that Redis keys are unique names and colon-separated segments are an application convention.
- Select a readable pattern that includes application, tenant, entity type, and stable identifier where useful.
- Recognize that prefixes do not create access-control boundaries or server-side folders.
- Keep key identity separate from the value's data structure and fields.
:::

## Summary

- Redis stores values under unique byte-string keys and does not enforce named namespaces.
- Colons make names readable, but their meaning comes from application convention.
- Stable, bounded segments reduce collisions and simplify support work.
- A key prefix is not authorization, indexing, or a substitute for choosing a suitable value type.
- Key format changes need a migration that accounts for every reader and writer.
