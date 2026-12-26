---
id: redis-l-015
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.3
lang: en
title: Set cache lifetimes with redis-py
summary: Choose TTLs, write cache values with expiration, and interpret Redis lifetime checks.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/commands/expire/
  title: EXPIRE command reference (Redis)
  checked: '2026-12-13'
  expect:
  - Set a timeout on key
  - The timeout will only be cleared by commands that delete or overwrite the contents of the key
  - NX | XX | GT | LT
- url: https://redis.io/docs/latest/commands/set/
  title: Basic set and get operations (redis-py)
  checked: '2026-12-13'
  expect:
  - Sets the string value of a key, ignoring its type.
  - EX seconds
- url: https://redis.io/docs/latest/commands/ttl/
  title: TTL command reference (Redis)
  checked: '2026-12-13'
  expect:
  - Returns the remaining time to live of a key that has a timeout
  - -2 if the key does not exist
  - -1 if the key exists but has no associated expire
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
A regional ticketing service caches a customer's active reservation view in Redis. During a busy event, staff correct a reservation in the database, but the cached page still shows the old seat. The team needs a bounded freshness window and a way to confirm that every cache write receives that lifetime. The application uses the Python track of Redis Associate Developer, with redis-py; the exam itself is in English, and this lesson covers only the Python client track plus Redis core behavior.
:::

## What you need to know

### A key lifetime is a freshness policy

A Redis key can have a timeout, commonly called a time to live or TTL. When that timeout elapses, Redis treats the key as expired and removes it. A cache entry's TTL is therefore a maximum age bound, not a promise that an entry remains available for the full interval. An application should be ready for a cache miss at any read, including before an operator expects the exact expiration instant.

Choose the lifetime from the cost of stale data and the cost of refreshing it. A reservation display may need a short bound because a stale seat creates support work. A static country-code lookup may tolerate a longer bound. If a business correction must become visible immediately, expiration alone is insufficient: use an explicit invalidation or update path as well. TTL is a safety limit on stale cache data, not a substitute for application consistency design.

Redis supports relative expiration in seconds with `EXPIRE`, milliseconds with `PEXPIRE`, and absolute Unix times with `EXPIREAT` or `PEXPIREAT`. `SET` can set a string and its expiration together with `EX` or `PX`. A relative lifetime is usually easier for a cache fill because the application does not need to compute an absolute timestamp. Use a single write that carries the value and expiration when possible. A separate write followed by expiration can leave an immortal value if the process fails between the two commands.

### Understand the TTL result

The `TTL` command reports whole seconds remaining. `PTTL` reports milliseconds. In current Redis behavior, `-2` means the key does not exist, while `-1` means the key exists without an expiration. A nonnegative number is remaining time at the instant Redis answered. It is not a stable property: time continues to pass after the reply, and the next request can observe a smaller value or no key at all.

These negative values are operationally different. `-2` can mean a cache miss or a key already expired. `-1` can expose a correctness defect in a cache namespace intended to be temporary. Avoid treating any negative result as simply “no cache.” When checking application state, pair existence or value reads with the TTL observation and account for race conditions between commands.

### Expiration and writes

An expiration belongs to the key. Commands that modify a value in place, such as incrementing a string number or changing a hash field, preserve the timeout. A command that replaces the key's value, including ordinary `SET`, clears the previous timeout unless the write explicitly preserves it. This difference is easy to miss in a cache refresh path: a developer reads a key, writes a replacement with `SET`, and accidentally turns a temporary entry into a persistent one.

The `SET` option `KEEPTTL` retains the key's existing lifetime while replacing its string value. Use it only when carrying the old deadline forward is the intended policy. A refresh that should grant a fresh full lifetime should instead set a new expiration explicitly. Conversely, if expiry is deliberately set only on initial creation, `EXPIRE key seconds NX` applies a timeout only when none exists. The `XX` option requires an existing timeout. `GT` and `LT` conditionally change the deadline based on whether it is later or earlier than the current one. These conditions can protect a deadline policy from an unintended extension or shortening.

Expiration is asynchronous from the application's perspective. Redis removes expired keys when accessed and also samples expiring keys in the background. Applications must still handle absent values normally. Do not schedule a cleanup job as the only mechanism for cache expiry, and do not assume a key will be physically removed at a precisely observed second.

### Client-track scope

In redis-py, methods such as `set`, `setex`, `expire`, and `ttl` expose the corresponding Redis operations. The exact client call should reflect the intended atomicity and lifetime. For a string cache entry, `set(name, value, ex=seconds)` sends a value write with an expiration option. `setex(name, seconds, value)` is another explicit form. The Redis server defines the semantics; using Python does not change expiration rules. Client return values also need interpretation: a failed conditional write can differ from a network failure, so handle both deliberately.

## How it works in practice

The ticketing service caches one serialized view for a customer and reservation version. It uses a namespace that makes the object and version apparent. A successful database read produces a short-lived Redis value in one command:

```python
import json
import redis

client = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)
key = "ticket-view:customer-482:reservation-v17"
payload = {"seat": "B14", "status": "confirmed"}
client.set(key, json.dumps(payload), ex=300)
```

The `ex` parameter is a relative lifetime in seconds. A write with an expiration avoids the gap created by `SET` followed by a separate `EXPIRE`. The 300-second value is a policy choice for this scenario, not a Redis default. The application should fetch fresh reservation data on a miss, then populate the cache again.

To inspect a suspected immortal entry during a controlled diagnostic, query the value and lifetime without changing the key:

```python
value = client.get(key)
remaining = client.ttl(key)
if remaining == -1:
    print("key exists without an expiration")
elif remaining == -2:
    print("key is absent or has expired")
else:
    print(f"about {remaining} seconds remain")
```

The pair of diagnostic reads is not atomic. Another worker can replace or expire the key between calls. The actual read must handle a missing key.

A refresh has two different valid policies. If each successful refresh should get a fresh five-minute window, write with `ex=300`. If a worker must replace a value without extending the original deadline, preserve the old TTL deliberately or use an update operation whose semantics are appropriate. Blindly applying `KEEPTTL` to every cache write can preserve a nearly expired deadline and cause immediate misses after a refresh. Blindly omitting it can remove expiration.

For an existing key where the policy says “add a timeout only if it currently has none,” redis-py can call `expire` with the conditional flag supported by the installed version:

```python
client.set("migration:checkpoint", "ready")
changed = client.expire("migration:checkpoint", 900, nx=True)
```

Check the redis-py version and API reference used by the application before adopting keyword parameters. This conditional operation is for a specific policy; it is not the normal cache-fill path. Its return indicates whether Redis applied the timeout, not whether the application data is current.

### Compare expiration choices

| Need | Redis operation | Effect to remember |
|---|---|---|
| Write string with seconds lifetime | `SET key value EX seconds` | Value and timeout are part of one write |
| Apply seconds lifetime later | `EXPIRE key seconds` | Fails when key is absent; may replace an existing deadline |
| Inspect seconds remaining | `TTL key` | `-1` is persistent, `-2` is absent |
| Inspect finer remaining time | `PTTL key` | Millisecond unit, same negative meanings |
| Replace while retaining deadline | `SET key value KEEPTTL` | Existing timeout is carried forward |

### Worked incident: reservation freshness regression

At 14:05, support reports one confirmed reservation still displaying its former seat. The database row says B14, the cached JSON also says B14, and `TTL` returns `-1`. A sampled key for another reservation returns 214 seconds. The deployment diff shows that one refresh worker changed from `SET` with expiration to plain replacement `SET`. Competing explanations include a stale database read and deadline loss. The corrected payload weakens the stale-read explanation for this sample. The persistent TTL and changed writer are consistent with deadline loss, but do not establish that all reservation keys are affected.

The operator checks the exact key and writer path in the approved environment. The team restores an atomic value-plus-expiration write for this cache family. It avoids applying a blanket expiration command because keys with other lifecycles may share the database. A targeted test writes a known reservation value, observes a positive TTL, refreshes the value, and confirms a bounded lifetime again. The owner separately verifies that a database correction invalidates or refreshes the relevant key promptly. Expiration remains a backstop, while the update path addresses immediate freshness.

The incident record includes key family, observation time, deployment change, before and after TTL readings, and verification result. It excludes customer payloads. A persistent-entry diagnostic is added for this family. One `-1` establishes that the observed key had no expiration at that moment. It does not prove that all cache writes share the defect.

:::predict A reservation cache key returns the corrected payload, but `TTL` now returns `-1`. The writer uses ordinary `SET` after refresh. What explains this evidence, and what should the next write do?
The replacement `SET` cleared the old timeout. Use a value write that supplies the intended expiration in the same command, such as `set(key, payload, ex=300)` when each refresh starts a new five-minute window. Verify a nonnegative TTL on a controlled key, and keep reads ready for misses because expiration can occur after any check. A correct payload does not prove that the lifetime policy is intact.
:::


:::warning Common pitfalls
- **Setting then expiring in separate application calls.** A crash between calls leaves an immortal cache value. Attach the lifetime to the initial `SET` when possible.
- **Assuming ordinary `SET` preserves the old timeout.** Replacement clears the timeout unless the write uses `KEEPTTL` or includes a new expiration.
- **Confusing `-1` and `-2`.** One points to an existing persistent key; the other means no key exists.
- **Treating TTL as an exact availability guarantee.** The key can disappear during the next request, so every read path handles misses.
- **Using a long TTL to solve immediate invalidation.** Add a deliberate invalidation or refresh mechanism when changes must appear sooner.
:::

:::exam-lens Exam focus
- Distinguish seconds from milliseconds and relative from absolute expiration commands.
- Interpret `TTL` values `-1` and `-2` correctly.
- Predict whether a value update preserves, clears, or replaces an expiration.
- Choose an atomic value-plus-expiration write for a cache fill.
:::

## Summary

- TTL bounds the age of a cache entry; it does not guarantee availability until the final second.
- `SET` with `EX` or `PX` couples the value and timeout in one server command.
- `TTL` returns seconds, while `PTTL` returns milliseconds.
- A negative `TTL` distinguishes a persistent key from a missing key.
- In-place mutations keep expiry, while replacement writes can clear it.
- Redis core semantics apply equally to the Python redis-py track.
